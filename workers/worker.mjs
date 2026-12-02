// Re-export the generated Go/WASM worker entrypoint.
// Generated file: ./build/worker.mjs (created by workers-assets-gen + build)
export { default } from "./build/worker.mjs";

// Minimal Durable Object used by Phase 1 PoC.
// This is a TypeScript/JS adapter by necessity of workers-go DO pattern.
export class Counter {
  constructor(state, env) {
    this.state = state;
    this.env = env;
  }

  async fetch(request) {
    const url = new URL(request.url);
    let value = (await this.state.storage.get("value")) || 0;

    switch (url.pathname) {
      case "/increment":
        value = Number(value) + 1;
        break;
      case "/decrement":
        value = Number(value) - 1;
        break;
      case "/":
        break;
      default:
        return new Response("Not found", { status: 404 });
    }

    await this.state.storage.put("value", value);
    return new Response(String(value), {
      status: 200,
      headers: { "content-type": "text/plain; charset=utf-8" },
    });
  }
}

// Phase 6 scaffold: room coordination DO (protocol/auth/rate-limit basics).
// Deployed hibernation/scale behavior still requires Cloudflare verification.
export class RoomDO {
  constructor(state, env) {
    this.state = state;
    this.env = env;
    this.sessions = new Map(); // ws -> {userId, roomId, lastSeen}
    this.rate = new Map(); // userId -> {tokens,last}
  }

  allow(userId) {
    const now = Date.now();
    const b = this.rate.get(userId) || { tokens: 10, last: now };
    const elapsed = (now - b.last) / 1000;
    b.tokens = Math.min(10, b.tokens + elapsed * 5);
    b.last = now;
    if (b.tokens < 1) { this.rate.set(userId, b); return false; }
    b.tokens -= 1;
    this.rate.set(userId, b);
    return true;
  }

  async fetch(request) {
    const url = new URL(request.url);
    if (url.pathname === "/ws") {
      const token = url.searchParams.get("token") || "";
      const userId = url.searchParams.get("userId") || "anon";
      const roomId = url.searchParams.get("roomId") || "default";
      // Minimal auth scaffold: require non-empty token; real JWT verification in Go/Worker layer.
      if (!token) return new Response("unauthorized", { status: 401 });
      const pair = new WebSocketPair();
      const [client, server] = Object.values(pair);
      this.state.acceptWebSocket(server);
      server.serializeAttachment({ userId, roomId });
      this.sessions.set(server, { userId, roomId, lastSeen: Date.now() });
      this.broadcast(roomId, { type: "presence.join", userId, roomId, ts: Date.now() }, server);
      return new Response(null, { status: 101, webSocket: client });
    }
    if (url.pathname === "/state") {
      const roomId = url.searchParams.get("roomId") || "default";
      const users = [];
      for (const [, s] of this.sessions) if (s.roomId === roomId) users.push(s.userId);
      return Response.json({ roomId, users: [...new Set(users)] });
    }
    return new Response("not found", { status: 404 });
  }

  webSocketMessage(ws, message) {
    const meta = ws.deserializeAttachment() || {};
    const userId = meta.userId || "anon";
    const roomId = meta.roomId || "default";
    if (!this.allow(userId)) {
      ws.send(JSON.stringify({ type: "error", error: "rate_limit" }));
      return;
    }
    let msg;
    try { msg = JSON.parse(typeof message === "string" ? message : new TextDecoder().decode(message)); }
    catch { ws.send(JSON.stringify({ type: "error", error: "invalid_json" })); return; }
    if (!msg || typeof msg.type !== "string") {
      ws.send(JSON.stringify({ type: "error", error: "invalid_message" })); return;
    }
    // Basic protocol validation
    const allowed = new Set(["chat.message", "presence.ping", "room.leave"]);
    if (!allowed.has(msg.type)) {
      ws.send(JSON.stringify({ type: "error", error: "unsupported_type" })); return;
    }
    const out = { ...msg, userId, roomId, ts: Date.now() };
    if (msg.type === "presence.ping") { ws.send(JSON.stringify({ type: "presence.pong", ts: Date.now() })); return; }
    if (msg.type === "room.leave") { ws.close(1000, "leave"); return; }
    this.broadcast(roomId, out, null);
  }

  webSocketClose(ws) {
    const meta = ws.deserializeAttachment() || {};
    this.sessions.delete(ws);
    if (meta.roomId && meta.userId) this.broadcast(meta.roomId, { type: "presence.leave", userId: meta.userId, roomId: meta.roomId, ts: Date.now() }, null);
  }

  webSocketError(ws) { this.sessions.delete(ws); }

  broadcast(roomId, msg, except) {
    const data = JSON.stringify(msg);
    for (const [ws, s] of this.sessions) {
      if (s.roomId !== roomId || ws === except) continue;
      try { ws.send(data); } catch {}
    }
  }
}
