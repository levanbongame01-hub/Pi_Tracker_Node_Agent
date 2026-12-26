# Build the Agent as a static Linux binary with the pinned PQC-capable Go toolchain.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/pi-node-agent ./cmd/agent
RUN mkdir -p /runtime-data /runtime-keys \
    && chown 65532:65532 /runtime-data /runtime-keys

# Minimal non-root runtime; no Docker socket or host filesystem is mounted.
FROM scratch
COPY --from=build --chown=65532:65532 /out/pi-node-agent /pi-node-agent
COPY --from=build --chown=65532:65532 /runtime-data /var/lib/pi-node-agent/data
COPY --from=build --chown=65532:65532 /runtime-keys /var/lib/pi-node-agent/keys
USER 65532:65532
ENTRYPOINT ["/pi-node-agent"]
