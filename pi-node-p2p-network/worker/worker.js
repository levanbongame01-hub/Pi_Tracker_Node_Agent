/**
 * PI NODE P2P NETWORK - CLOUDFLARE WORKER (RELAY SHARD & CERT SIGNER)
 * Tối ưu chi phí: Chỉ gọi khi đăng ký, gia hạn, tách vòng 56->50+6 hoặc REJOIN_RELAY
 */

const MASTER_PUBLIC_KEY_HEX = "YOUR_OFFLINE_ROOT_MASTER_PUBLIC_KEY_HEX";

export default {
  async fetch(request, env, ctx) {
    const url = new URL(request.url);
    const corsHeaders = {
      "Access-Control-Allow-Origin": "*",
      "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
      "Access-Control-Allow-Headers": "Content-Type, Authorization",
    };

    if (request.method === "OPTIONS") {
      return new Response(null, { headers: corsHeaders });
    }

    try {
      // 1. ĐĂNG KÝ NODE MỚI / DÙNG THỬ 30 NGÀY / GIA HẠN
      if (url.pathname === "/api/register" && request.method === "POST") {
        const body = await request.json();
        const { node_id, user_id, pub_key, endpoint, tx_hash } = body;

        if (!node_id || !user_id || !pub_key) {
          return jsonRes({ error: "Missing required fields" }, 400, corsHeaders);
        }

        // Kiểm tra chống dùng thử lặp lại theo node_id
        const trialKey = `trial_used:${node_id}`;
        const hasUsedTrial = await env.SHARD_STORE.get(trialKey);
        let durationDays = 0;

        if (!hasUsedTrial && !tx_hash) {
          durationDays = 30; // Miễn phí 30 ngày cho Node vật lý mới
          await env.SHARD_STORE.put(trialKey, "1");
        } else if (tx_hash) {
          // Xác minh giao dịch Pi trên Horizon API (1.000 VNĐ quy đổi Pi / tháng)
          const isValidPayment = await verifyPiPayment(tx_hash, user_id, node_id, env);
          if (!isValidPayment) {
            return jsonRes({ error: "Invalid or insufficient Pi payment" }, 402, corsHeaders);
          }
          durationDays = 30;
        } else {
          return jsonRes({ error: "Trial already used for this node_id. Payment required." }, 403, corsHeaders);
        }

        const expiredAt = Math.floor(Date.now() / 1000) + durationDays * 86400;
        const certPayload = `${node_id}:${user_id}:${expiredAt}`;
        const signature = await signEd25519(certPayload, env.SERVER_PRIVATE_KEY_HEX);

        // Đưa node vào Vòng Chuyển Tiếp (relay_shard) nếu chưa có trong mạng
        const relayData = await joinRelayShard(env, { node_id, pub_key, endpoint, expired_at: expiredAt });

        return jsonRes({
          status: "OK",
          certificate: {
            payload: certPayload,
            signature,
            expired_at: expiredAt,
          },
          shard: relayData,
        }, 200, corsHeaders);
      }

      // 2. LỆNH TÁCH VÒNG TẠI MỐC 56 (56 -> 50 + 6) DO NODE 56 KÍCH HOẠT
      if (url.pathname === "/api/shard/split" && request.method === "POST") {
        const { node_id, signature } = await request.json();
        let relay = JSON.parse((await env.SHARD_STORE.get("relay_shard")) || '{"id":"relay_0","nodes":[]}');

        if (relay.nodes.length < 56) {
          return jsonRes({ status: "IGNORED", reason: "Not enough nodes to split" }, 200, corsHeaders);
        }

        // Xác thực Node kích hoạt đúng là Node thứ 56 (index 55)
        const triggerNode = relay.nodes[55];
        if (triggerNode.node_id !== node_id) {
          return jsonRes({ error: "Unauthorized split trigger" }, 403, corsHeaders);
        }

        // Cắt 50 node đầu (0..49) thành vòng độc lập cố định
        const fixedShardId = `shard_${Date.now()}`;
        const fixedNodes = relay.nodes.slice(0, 50);
        await env.SHARD_STORE.put(fixedShardId, JSON.stringify({
          id: fixedShardId,
          type: "FIXED",
          nodes: fixedNodes,
          updated_at: Date.now(),
        }));

        // Giữ lại 6 node cuối (50..55) làm Vòng Chuyển Tiếp mới
        const newRelayNodes = relay.nodes.slice(50, 56);
        const newRelay = {
          id: `relay_${Date.now()}`,
          type: "RELAY",
          nodes: newRelayNodes,
          updated_at: Date.now(),
        };
        await env.SHARD_STORE.put("relay_shard", JSON.stringify(newRelay));

        return jsonRes({
          status: "SPLIT_SUCCESS",
          fixed_shard_id: fixedShardId,
          new_relay: newRelay,
        }, 200, corsHeaders);
      }

      // 3. TỰ PHỤC HỒI KHI VÒNG RỤNG CÒN <= 2 NODE (REJOIN_RELAY)
      if (url.pathname === "/api/shard/rejoin" && request.method === "POST") {
        const { node_id, pub_key, endpoint, cert_payload, cert_sig } = await request.json();
        const isCertValid = await verifyEd25519(cert_payload, cert_sig, env.SERVER_PUBLIC_KEY_HEX);
        if (!isCertValid) {
          return jsonRes({ error: "Invalid certificate" }, 403, corsHeaders);
        }

        const expiredAt = parseInt(cert_payload.split(":")[2], 10);
        if (expiredAt < Math.floor(Date.now() / 1000)) {
          return jsonRes({ error: "Certificate expired" }, 403, corsHeaders);
        }

        const relayData = await joinRelayShard(env, { node_id, pub_key, endpoint, expired_at: expiredAt });
        return jsonRes({ status: "REJOINED", shard: relayData }, 200, corsHeaders);
      }

      // 4. LẤY DANH BẠ TĨNH CỦA VÒNG (~1.9KB - 3.8KB, CACHE CLOUDFLARE)
      if (url.pathname.startsWith("/api/shard/")) {
        const shardId = url.pathname.replace("/api/shard/", "");
        const data = await env.SHARD_STORE.get(shardId);
        if (!data) return jsonRes({ error: "Shard not found" }, 404, corsHeaders);
        return new Response(data, {
          headers: {
            ...corsHeaders,
            "Content-Type": "application/json",
            "Cache-Control": "public, max-age=15",
          },
        });
      }

      return jsonRes({ error: "Not found" }, 404, corsHeaders);
    } catch (err) {
      return jsonRes({ error: err.message }, 500, corsHeaders);
    }
  },
};

async function joinRelayShard(env, nodeObj) {
  let relay = JSON.parse((await env.SHARD_STORE.get("relay_shard")) || '{"id":"relay_init","type":"RELAY","nodes":[]}');
  const exists = relay.nodes.findIndex((n) => n.node_id === nodeObj.node_id);
  if (exists >= 0) {
    relay.nodes[exists] = nodeObj;
  } else {
    relay.nodes.push(nodeObj);
  }
  relay.updated_at = Date.now();
  await env.SHARD_STORE.put("relay_shard", JSON.stringify(relay));
  return relay;
}

async function verifyPiPayment(txHash, userId, nodeId, env) {
  const res = await fetch(`https://api.mainnet.minepi.com/transactions/${txHash}`);
  if (!res.ok) return false;
  const tx = await res.json();
  return tx.successful === true && tx.memo && tx.memo.includes(nodeId);
}

async function signEd25519(message, privateKeyHex) {
  const keyBytes = hexToBytes(privateKeyHex);
  const cryptoKey = await crypto.subtle.importKey(
    "pkcs8",
    keyBytes,
    { name: "Ed25519" },
    false,
    ["sign"]
  );
  const sig = await crypto.subtle.sign("Ed25519", cryptoKey, new TextEncoder().encode(message));
  return bytesToHex(new Uint8Array(sig));
}

async function verifyEd25519(message, signatureHex, publicKeyHex) {
  const pubBytes = hexToBytes(publicKeyHex);
  const sigBytes = hexToBytes(signatureHex);
  const cryptoKey = await crypto.subtle.importKey(
    "raw",
    pubBytes,
    { name: "Ed25519" },
    false,
    ["verify"]
  );
  return await crypto.subtle.verify("Ed25519", cryptoKey, sigBytes, new TextEncoder().encode(message));
}

function hexToBytes(hex) {
  const bytes = new Uint8Array(hex.length / 2);
  for (let i = 0; i < hex.length; i += 2) bytes[i / 2] = parseInt(hex.substr(i, 2), 16);
  return bytes;
}

function bytesToHex(bytes) {
  return Array.from(bytes).map((b) => b.toString(16).padStart(2, "0")).join("");
}

function jsonRes(obj, status, headers) {
  return new Response(JSON.stringify(obj), {
    status,
    headers: { ...headers, "Content-Type": "application/json" },
  });
}
