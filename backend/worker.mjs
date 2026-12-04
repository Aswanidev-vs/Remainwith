import generated from "./build/worker.mjs";

const encoder = new TextEncoder();
const decoder = new TextDecoder();

function base64UrlToBytes(value) {
  let normalized = value.replace(/-/g, "+").replace(/_/g, "/");
  const remainder = normalized.length % 4;
  if (remainder) normalized += "=".repeat(4 - remainder);
  const binary = atob(normalized);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i += 1) bytes[i] = binary.charCodeAt(i);
  return bytes;
}

async function verifyRoomToken(token, secret, roomId) {
  if (!secret || typeof token !== "string") return null;
  const parts = token.split(".");
  if (parts.length !== 3) return null;
  try {
    const key = await crypto.subtle.importKey(
      "raw",
      encoder.encode(secret),
      { name: "HMAC", hash: "SHA-256" },
      false,
      ["verify"],
    );
    const valid = await crypto.subtle.verify(
      "HMAC",
      key,
      base64UrlToBytes(parts[2]),
      encoder.encode(`${parts[0]}.${parts[1]}`),
    );
    if (!valid) return null;
    const claims = JSON.parse(decoder.decode(base64UrlToBytes(parts[1])));
    if (claims.exp && claims.exp < Math.floor(Date.now() / 1000)) return null;
    if (String(claims.room_id) !== String(roomId)) return null;
    return claims;
  } catch {
    return null;
  }
}

export class RateLimitDO {
  constructor(state) { this.state = state; }

  async fetch(request) {
    const body = await request.json().catch(() => ({}));
    const max = Number(body.max ?? 120);
    const windowMs = Number(body.windowMs ?? 60000);
    const now = Date.now();
    let bucket = await this.state.storage.get("bucket");
    if (!bucket || now >= bucket.reset) bucket = { count: 0, reset: now + windowMs };
    bucket.count += 1;
    await this.state.storage.put("bucket", bucket);
    const ok = bucket.count <= max;
    return Response.json({ ok, remaining: Math.max(0, max - bucket.count), reset: bucket.reset }, { status: ok ? 200 : 429 });
  }
}

async function distributedRateLimit(request, env) {
  if (!env.RATE_LIMIT) return true;
  try {
    const ip = request.headers.get("CF-Connecting-IP") || request.headers.get("X-Forwarded-For") || "unknown";
    const id = env.RATE_LIMIT.idFromName(`ip:${ip}`);
    const stub = env.RATE_LIMIT.get(id);
    const res = await stub.fetch(new Request("https://rate-limit/check", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ max: 120, windowMs: 60000 }),
    }));
    return res.status !== 429;
  } catch {
    return true; // keep app available; Cloudflare/WAF still applies edge protection
  }
}

// Authenticated room fanout. Each group room maps to one Durable Object instance.
export class ChatRoom {
  constructor(state, env) {
    this.state = state;
    this.env = env;
    this.rate = new Map();
  }

  allow(userId) {
    const now = Date.now();
    const bucket = this.rate.get(userId) || { tokens: 10, last: now };
    bucket.tokens = Math.min(10, bucket.tokens + ((now - bucket.last) / 1000) * 5);
    bucket.last = now;
    if (bucket.tokens < 1) {
      this.rate.set(userId, bucket);
      return false;
    }
    bucket.tokens -= 1;
    this.rate.set(userId, bucket);
    return true;
  }

  async fetch(request) {
    const url = new URL(request.url);
    if (url.pathname !== "/ws") return new Response("not found", { status: 404 });
    if (request.headers.get("Upgrade") !== "websocket") {
      return new Response("Expected Upgrade: websocket", { status: 426 });
    }
    const roomId = url.searchParams.get("roomId") || "";
    const claims = await verifyRoomToken(url.searchParams.get("token") || "", this.env.JWT_SECRET, roomId);
    if (!claims) return new Response("unauthorized", { status: 401 });

    const pair = new WebSocketPair();
    const [client, server] = Object.values(pair);
    this.state.acceptWebSocket(server);
    server.serializeAttachment({ userId: claims.user_id, roomId, name: claims.name || "" });
    this.broadcast(roomId, { type: "presence.join", roomId, userId: claims.user_id, ts: Date.now() });
    return new Response(null, { status: 101, webSocket: client });
  }

  async webSocketMessage(ws, message) {
    const meta = ws.deserializeAttachment() || {};
    if (!this.allow(String(meta.userId))) {
      ws.send(JSON.stringify({ type: "error", error: "rate_limit" }));
      return;
    }
    let msg;
    try {
      msg = JSON.parse(typeof message === "string" ? message : decoder.decode(message));
    } catch {
      ws.send(JSON.stringify({ type: "error", error: "invalid_json" }));
      return;
    }
    if (!msg || typeof msg.type !== "string") {
      ws.send(JSON.stringify({ type: "error", error: "invalid_message" }));
      return;
    }

    if (msg.type === "chat.message") {
      const body = String(msg.body || "").trim();
      if (!body || body.length > 2000) {
        ws.send(JSON.stringify({ type: "error", error: "invalid_body" }));
        return;
      }
      try {
        await this.env.DB.prepare(
          "INSERT INTO messages (group_id, sender_id, body, kind, created_at) VALUES (?, ?, ?, ?, ?)",
        )
          .bind(meta.roomId, meta.userId, body, "text", new Date().toISOString())
          .run();
      } catch {
        ws.send(JSON.stringify({ type: "error", error: "persist_failed" }));
        return;
      }
      this.broadcast(meta.roomId, {
        type: "chat.message",
        roomId: meta.roomId,
        userId: meta.userId,
        body,
        ts: Date.now(),
      });
      return;
    }

    if (msg.type === "presence.ping") {
      ws.send(JSON.stringify({ type: "presence.pong", ts: Date.now() }));
      return;
    }

    ws.send(JSON.stringify({ type: "error", error: "unsupported_type" }));
  }

  webSocketClose(ws) {
    const meta = ws.deserializeAttachment() || {};
    this.broadcast(meta.roomId, {
      type: "presence.leave",
      roomId: meta.roomId,
      userId: meta.userId,
      ts: Date.now(),
    });
  }

  webSocketError(ws) {
    this.webSocketClose(ws);
  }

  broadcast(roomId, message) {
    const payload = JSON.stringify(message);
    for (const socket of this.state.getWebSockets()) {
      const meta = socket.deserializeAttachment() || {};
      if (String(meta.roomId) !== String(roomId)) continue;
      try {
        socket.send(payload);
      } catch {
        // A closed socket is cleaned up by the runtime.
      }
    }
  }
}

export default {
  async fetch(request, env, ctx) {
    const url = new URL(request.url);
    if (!(await distributedRateLimit(request, env))) {
      return new Response(JSON.stringify({ error: "rate limit exceeded" }), {
        status: 429,
        headers: { "Content-Type": "application/json" },
      });
    }
    if (url.pathname === "/api/ws") {
      if (request.headers.get("Upgrade") !== "websocket") {
        return new Response("Expected Upgrade: websocket", { status: 426 });
      }
      const roomId = url.searchParams.get("roomId") || "default";
      const id = env.CHAT_ROOM.idFromName(`group:${roomId}`);
      const target = new URL(request.url);
      target.pathname = "/ws";
      return env.CHAT_ROOM.get(id).fetch(new Request(target.toString(), request));
    }
    return generated.fetch(request, env, ctx);
  },
  scheduled: generated.scheduled,
  queue: generated.queue,
  email: generated.email,
  tail: generated.tail,
};
