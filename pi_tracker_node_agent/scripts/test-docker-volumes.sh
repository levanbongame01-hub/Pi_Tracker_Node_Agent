#!/usr/bin/env bash
set -euo pipefail

command -v docker >/dev/null
command -v jq >/dev/null

project_name="pna-volume-test-${GITHUB_RUN_ID:-local}-${GITHUB_RUN_ATTEMPT:-0}-$$"
export PI_AGENT_DATA_VOLUME="${project_name}-data"
export PI_AGENT_KEYS_VOLUME="${project_name}-keys"
compose=(docker compose --project-name "$project_name" --file compose.yaml)

cleanup() {
  "${compose[@]}" down --volumes --remove-orphans >/dev/null 2>&1 || true
}
trap cleanup EXIT

identity_line() {
  docker logs --tail=100 pi-node-agent 2>/dev/null |
    grep '"msg":"agent_identity_ready"' |
    tail -n 1
}

identity_snapshot() {
  local line
  line="$(identity_line)"
  [[ -n "$line" ]] || return 1
  printf '%s\n' "$line" | jq -er '[.agent_id, .public_key_sha256] | @tsv'
}

identity_log_count() {
  docker logs --tail=200 pi-node-agent 2>/dev/null |
    grep -c '"msg":"agent_identity_ready"' || true
}

wait_for_identity() {
  local previous_count="${1:-0}"
  local current_count snapshot
  for attempt in {1..30}; do
    current_count="$(identity_log_count)"
    if (( current_count > previous_count )); then
      if snapshot="$(identity_snapshot 2>/dev/null)"; then
        printf '%s\n' "$snapshot"
        return 0
      fi
    fi
    sleep 1
  done
  echo "Compose service status:" >&2
  "${compose[@]}" ps --all >&2 || true
  container_id="$("${compose[@]}" ps --all --quiet pi-node-agent 2>/dev/null || true)"
  if [[ -n "$container_id" ]]; then
    echo "Container state:" >&2
    docker inspect --format '{{.State.Status}} exit={{.State.ExitCode}} error={{.State.Error}}' "$container_id" >&2 || true
    echo "Container logs:" >&2
    docker logs "$container_id" >&2 || true
  else
    "${compose[@]}" logs --no-color pi-node-agent >&2 || true
  fi
  echo "Timed out waiting for a new Agent identity-ready log entry." >&2
  return 1
}

assert_same_identity() {
  local expected="$1"
  local actual="$2"
  local stage="$3"
  if [[ "$actual" != "$expected" ]]; then
    printf 'Identity changed during %s. Expected: %s; actual: %s\n' "$stage" "$expected" "$actual" >&2
    return 1
  fi
  printf 'PASS: Agent ID and public-key fingerprint survived %s.\n' "$stage"
}

echo "1/5: First start creates an identity in the two named volumes."
"${compose[@]}" up -d --build
first_identity="$(wait_for_identity)"
if [[ ! "$first_identity" =~ ^[0-9a-f]{64}$'\t'[0-9a-f]{64}$ ]]; then
  printf 'Unexpected identity log fields: %s\n' "$first_identity" >&2
  exit 1
fi

mounts="$(docker inspect --format '{{range .Mounts}}{{println .Name .Destination}}{{end}}' pi-node-agent)"
grep -Fq "$PI_AGENT_DATA_VOLUME /var/lib/pi-node-agent/data" <<< "$mounts"
grep -Fq "$PI_AGENT_KEYS_VOLUME /var/lib/pi-node-agent/keys" <<< "$mounts"
echo "PASS: Container mounts the expected separate data and key volumes."

echo "2/5: Restarting the same container preserves identity."
before_count="$(identity_log_count)"
"${compose[@]}" restart pi-node-agent
after_restart="$(wait_for_identity "$before_count")"
assert_same_identity "$first_identity" "$after_restart" "container restart"

echo "3/5: Recreating the container preserves identity."
"${compose[@]}" up -d --force-recreate
after_recreate="$(wait_for_identity)"
assert_same_identity "$first_identity" "$after_recreate" "container recreation"

echo "4/5: Compose down/up without -v preserves both named volumes and identity."
"${compose[@]}" down
docker volume inspect "$PI_AGENT_DATA_VOLUME" >/dev/null
docker volume inspect "$PI_AGENT_KEYS_VOLUME" >/dev/null
"${compose[@]}" up -d
after_down_up="$(wait_for_identity)"
assert_same_identity "$first_identity" "$after_down_up" "Compose down/up without volume deletion"

echo "5/5: Losing only the key volume must fail closed, not create a replacement identity."
"${compose[@]}" down
docker volume rm "$PI_AGENT_KEYS_VOLUME" >/dev/null
failure_log="$(mktemp)"
if docker run --rm --read-only --user 65532:65532 --cap-drop ALL --security-opt no-new-privileges --pids-limit 128 \
  --volume "$PI_AGENT_DATA_VOLUME:/var/lib/pi-node-agent/data" \
  --volume "$PI_AGENT_KEYS_VOLUME:/var/lib/pi-node-agent/keys" \
  pi-node-agent:local >"$failure_log" 2>&1; then
  cat "$failure_log"
  rm -f "$failure_log"
  echo "Agent unexpectedly started after its wrapping-key volume was removed." >&2
  exit 1
fi
cat "$failure_log"
grep -q 'wrapping key is missing while encrypted Agent data exists' "$failure_log"
if grep -q '"msg":"agent_identity_ready"' "$failure_log"; then
  rm -f "$failure_log"
  echo "Agent announced a ready identity after key-volume loss." >&2
  exit 1
fi
rm -f "$failure_log"
echo "PASS: Missing wrapping key causes startup failure; no replacement identity is announced."

echo "Docker named-volume persistence and fail-closed checks all passed."
