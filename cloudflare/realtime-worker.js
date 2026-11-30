const encoder = new TextEncoder();
const decoder = new TextDecoder();
const MAX_PUBLISH_BYTES = 64 * 1024;
const MAX_SIGNAL_BYTES = 64 * 1024;
const MAX_SDP_BYTES = 48 * 1024;
const ROOM_ID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;
const EVENT_TYPES = new Set([
  "message.created", "message.updated", "message.deleted", "conversation.updated",
  "call.created", "call.participant.joined", "call.participant.left", "call.ended",
]);

function json(body, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      "content-type": "application/json; charset=utf-8",
      "cache-control": "no-store",
      "x-content-type-options": "nosniff",
    },
  });
}

function decodeBase64Url(value) {
  if (typeof value !== "string" || !/^[A-Za-z0-9_-]+$/.test(value)) {
    throw new Error("invalid_base64url");
  }
  const padded = value.replace(/-/g, "+").replace(/_/g, "/") + "=".repeat((4 - value.length % 4) % 4);
  const binary = atob(padded);
  return Uint8Array.from(binary, (char) => char.charCodeAt(0));
}

function decodeUtf8(bytes) {
  return decoder.decode(bytes);
}

async function importHmacKey(secret, usage) {
  if (typeof secret !== "string" || encoder.encode(secret).byteLength < 32 || /[\r\n]/.test(secret)) {
    throw new Error("realtime_secret_not_configured");
  }
  return crypto.subtle.importKey(
    "raw",
    encoder.encode(secret),
    { name: "HMAC", hash: "SHA-256" },
    false,
    [usage],
  );
}

export async function verifyRealtimeTicket(token, expectedRoomId, expectedScope, secret, nowSeconds = Math.floor(Date.now() / 1000)) {
  if (typeof token !== "string" || token.length > 8192 || typeof expectedRoomId !== "string") {
    throw new Error("invalid_realtime_ticket");
  }
  const parts = token.split(".");
  if (parts.length !== 2 || !parts[0] || !parts[1]) throw new Error("invalid_realtime_ticket");
  const key = await importHmacKey(secret, "verify");
  const valid = await crypto.subtle.verify(
    "HMAC",
    key,
    decodeBase64Url(parts[1]),
    encoder.encode(parts[0]),
  );
  if (!valid) throw new Error("invalid_realtime_ticket_signature");

  let claims;
  try {
    claims = JSON.parse(decodeUtf8(decodeBase64Url(parts[0])));
  } catch {
    throw new Error("invalid_realtime_ticket_claims");
  }
  if (
    claims?.iss !== "testagram-backend" ||
    claims?.aud !== "testagram-realtime" ||
    (claims?.scope !== expectedScope || !["media:signal", "conversation:read"].includes(expectedScope)) ||
    typeof claims?.sub !== "string" || claims.sub.length < 1 || claims.sub.length > 128 ||
    claims?.conversation_id !== expectedRoomId ||
    typeof claims?.jti !== "string" || claims.jti.length < 8 || claims.jti.length > 128 ||
    !Number.isSafeInteger(claims?.iat) ||
    !Number.isSafeInteger(claims?.exp) ||
    claims.iat > nowSeconds + 30 ||
    claims.exp <= nowSeconds ||
    claims.exp <= claims.iat ||
    claims.exp - claims.iat > 300
  ) {
    throw new Error("realtime_ticket_expired_or_out_of_scope");
  }
  return claims;
}

export async function verifyPublishSignature(secret, body, signature) {
  if (!(body instanceof Uint8Array) || body.byteLength < 1 || body.byteLength > MAX_PUBLISH_BYTES) return false;
  if (typeof signature !== "string" || signature.length > 128) return false;
  try {
    const key = await importHmacKey(secret, "verify");
    return await crypto.subtle.verify("HMAC", key, decodeBase64Url(signature), body);
  } catch {
    return false;
  }
}

export function normalizeSignalMessage(raw) {
  if (typeof raw !== "string" || encoder.encode(raw).byteLength > MAX_SIGNAL_BYTES) {
    throw new Error("signal_message_too_large");
  }
  let value;
  try {
    value = JSON.parse(raw);
  } catch {
    throw new Error("invalid_signal_json");
  }
  if (!value || typeof value !== "object" || Array.isArray(value)) throw new Error("invalid_signal_message");

  if (value.type === "offer" || value.type === "answer") {
    if (typeof value.sdp !== "string" || value.sdp.length < 1 || encoder.encode(value.sdp).byteLength > MAX_SDP_BYTES || value.sdp.includes("\u0000")) {
      throw new Error("invalid_signal_sdp");
    }
    return JSON.stringify({ type: value.type, sdp: value.sdp });
  }

  if (value.type === "candidate") {
    const candidate = value.candidate;
    if (!candidate || typeof candidate !== "object" || Array.isArray(candidate) ||
        typeof candidate.candidate !== "string" || candidate.candidate.length < 1 ||
        encoder.encode(candidate.candidate).byteLength > 4096 ||
        (candidate.sdpMid != null && (typeof candidate.sdpMid !== "string" || candidate.sdpMid.length > 128)) ||
        (candidate.sdpMLineIndex != null && (!Number.isInteger(candidate.sdpMLineIndex) || candidate.sdpMLineIndex < 0 || candidate.sdpMLineIndex > 64)) ||
        (candidate.usernameFragment != null && (typeof candidate.usernameFragment !== "string" || candidate.usernameFragment.length > 256))) {
      throw new Error("invalid_signal_candidate");
    }
    return JSON.stringify({
      type: "candidate",
      candidate: {
        candidate: candidate.candidate,
        sdpMid: candidate.sdpMid ?? null,
        sdpMLineIndex: candidate.sdpMLineIndex ?? null,
        usernameFragment: candidate.usernameFragment ?? null,
      },
    });
  }

  if (value.type === "ping") return JSON.stringify({ type: "pong" });
  throw new Error("unsupported_signal_type");
}

async function readBoundedBody(request, maximumBytes) {
  if (!request.body) return new Uint8Array();
  const reader = request.body.getReader();
  const chunks = [];
  let total = 0;
  try {
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      total += value.byteLength;
      if (total > maximumBytes) {
        await reader.cancel();
        throw new Error("request_body_too_large");
      }
      chunks.push(value);
    }
  } finally {
    reader.releaseLock();
  }
  const result = new Uint8Array(total);
  let offset = 0;
  for (const chunk of chunks) {
    result.set(chunk, offset);
    offset += chunk.byteLength;
  }
  return result;
}

export function isAllowedWebSocketOrigin(origin, configuredOrigins) {
  // Native clients commonly omit Origin. Browsers must present one exact,
  // explicitly configured HTTPS origin; wildcard and opaque origins are denied.
  if (origin == null || origin === "") return true;
  if (origin === "null" || typeof configuredOrigins !== "string") return false;
  const allowed = configuredOrigins.split(",").map((value) => value.trim()).filter(Boolean);
  let parsed;
  try { parsed = new URL(origin); } catch { return false; }
  if (parsed.origin !== origin || parsed.username || parsed.password ||
      parsed.pathname !== "/" || parsed.search || parsed.hash ||
      (parsed.protocol !== "https:" && !(parsed.protocol === "http:" && ["localhost", "127.0.0.1"].includes(parsed.hostname)))) {
    return false;
  }
  return allowed.some((value) => value === origin);
}

function participantCount(sockets) {
  const now = Math.floor(Date.now() / 1000);
  return new Set(sockets.map((socket) => socket.deserializeAttachment())
    .filter((attachment) => attachment?.scope === "media:signal" &&
      attachment.expires_at > now && attachment.subject)
    .map((attachment) => attachment.subject)).size;
}

function broadcastPresence(sockets) {
  const count = participantCount(sockets);
  const message = JSON.stringify({ type: "presence", participant_count: count });
  for (const socket of sockets) {
    if (socket.deserializeAttachment()?.scope !== "media:signal") continue;
    try { socket.send(message); } catch { /* stale sockets are removed by the runtime */ }
  }
}

export class RealtimeRoom {
  constructor(state, env) {
    this.state = state;
    this.env = env;
  }

  async fetch(request) {
    const url = new URL(request.url);
    if (request.headers.get("upgrade")?.toLowerCase() === "websocket") {
      let claims;
      try {
        claims = JSON.parse(request.headers.get("x-testagram-realtime-claims") || "null");
      } catch {
        return json({ error: "invalid_connect_claims" }, 400);
      }
      if (!claims || typeof claims.subject !== "string" || typeof claims.room_id !== "string" ||
          !["media:signal", "conversation:read"].includes(claims.scope) ||
          !Number.isSafeInteger(claims.expires_at) || claims.expires_at <= Math.floor(Date.now() / 1000)) {
        return json({ error: "invalid_connect_claims" }, 401);
      }
      if (await this.state.storage.get("ended") === true) return json({ error: "call_ended" }, 410);

      const existing = this.state.getWebSockets();
      if (claims.scope === "media:signal") {
        for (const socket of existing) {
          const attachment = socket.deserializeAttachment();
          if (attachment?.scope === "media:signal" && attachment?.subject === claims.subject) {
            try { socket.close(4001, "replaced_by_new_connection"); } catch { /* already closed */ }
          }
        }
      }
      const current = this.state.getWebSockets().filter((socket) => {
        const attachment = socket.deserializeAttachment();
        return attachment?.expires_at > Math.floor(Date.now() / 1000);
      });
      const participantLimit = claims.scope === "media:signal" ? 2 : 200;
      if (participantCount(current) >= participantLimit && !current.some((socket) => socket.deserializeAttachment()?.subject === claims.subject)) {
        return json({ error: "room_full" }, 409);
      }

      const pair = new WebSocketPair();
      const client = pair[0];
      const server = pair[1];
      server.serializeAttachment({
        subject: claims.subject,
        room_id: claims.room_id,
        expires_at: claims.expires_at,
        scope: claims.scope,
        window_started_at: Date.now(),
        window_message_count: 0,
      });
      this.state.acceptWebSocket(server);
      if (claims.scope === "media:signal") broadcastPresence(this.state.getWebSockets());
      return new Response(null, {
        status: 101,
        webSocket: client,
        headers: { "sec-websocket-protocol": "testagram.realtime.v1" },
      });
    }

    if (url.pathname === "/publish" && request.method === "POST") {
      let event;
      try { event = await request.json(); } catch { return json({ error: "invalid_publish_event" }, 400); }
      if (!event || typeof event.event_id !== "string" || event.event_id.length < 1 || event.event_id.length > 256 ||
          typeof event.event_type !== "string" || !EVENT_TYPES.has(event.event_type) ||
          !event.payload || typeof event.payload !== "object" || Array.isArray(event.payload)) {
        return json({ error: "invalid_publish_event" }, 400);
      }
      const roomId = event.event_type.startsWith("call.")
        ? event.payload.call_id
        : event.conversation_id;
      if (typeof roomId !== "string" || roomId.length < 1 || roomId.length > 128) {
        return json({ error: "invalid_publish_room" }, 400);
      }
      const dedupeKey = "event:" + event.event_id;
      if (await this.state.storage.get(dedupeKey)) return json({ accepted: true, duplicate: true }, 200);
      await this.state.storage.put(dedupeKey, Date.now(), { expirationTtl: 86400 });
      if (event.event_type === "call.ended") {
        await this.state.storage.put("ended", true);
        for (const socket of this.state.getWebSockets()) {
          try { socket.close(4000, "call_ended"); } catch { /* already closed */ }
        }
        return json({ accepted: true, ended: true }, 200);
      }
      const message = JSON.stringify({
        type: "event",
        event_id: event.event_id,
        event_type: event.event_type,
        occurred_at: event.occurred_at ?? null,
        payload: event.payload,
      });
      for (const socket of this.state.getWebSockets()) {
        try { socket.send(message); } catch { /* stale sockets are removed by the runtime */ }
      }
      return json({ accepted: true }, 200);
    }
    return json({ error: "not_found" }, 404);
  }

  webSocketMessage(socket, message) {
    const attachment = socket.deserializeAttachment();
    if (!attachment || attachment.expires_at <= Math.floor(Date.now() / 1000)) {
      try { socket.close(4003, "ticket_expired"); } catch { /* already closed */ }
      return;
    }
    const now = Date.now();
    if (now - attachment.window_started_at > 10_000) {
      attachment.window_started_at = now;
      attachment.window_message_count = 0;
    }
    attachment.window_message_count += 1;
    if (attachment.window_message_count > 100) {
      socket.serializeAttachment(attachment);
      try { socket.close(4008, "signal_rate_limited"); } catch { /* already closed */ }
      return;
    }
    socket.serializeAttachment(attachment);

    if (attachment.scope === "conversation:read") {
      const rawPing = typeof message === "string" ? message :
        message instanceof ArrayBuffer ? decoder.decode(message) : "";
      if (encoder.encode(rawPing).byteLength <= 64 && rawPing === JSON.stringify({ type: "ping" })) {
        try { socket.send(JSON.stringify({ type: "pong" })); } catch { /* socket closed */ }
        return;
      }
      try { socket.close(4002, "conversation_stream_is_read_only"); } catch { /* already closed */ }
      return;
    }

    let raw;
    if (typeof message === "string") raw = message;
    else if (message instanceof ArrayBuffer) raw = decoder.decode(message);
    else {
      try { socket.close(4002, "unsupported_signal_frame"); } catch { /* already closed */ }
      return;
    }
    let normalized;
    try { normalized = normalizeSignalMessage(raw); } catch {
      try { socket.close(4002, "invalid_signal_message"); } catch { /* already closed */ }
      return;
    }
    if (normalized === JSON.stringify({ type: "pong" })) {
      try { socket.send(normalized); } catch { /* socket closed */ }
      return;
    }
    for (const peer of this.state.getWebSockets()) {
      if (peer === socket) continue;
      const peerAttachment = peer.deserializeAttachment();
      if (peerAttachment?.subject === attachment.subject) continue;
      try { peer.send(normalized); } catch { /* stale sockets are removed by the runtime */ }
    }
  }

  webSocketClose(socket) {
    const attachment = socket.deserializeAttachment();
    try { socket.close(); } catch { /* already closed */ }
    if (attachment?.scope === "media:signal") broadcastPresence(this.state.getWebSockets());
  }

  webSocketError(socket) {
    const attachment = socket.deserializeAttachment();
    try { socket.close(1011, "realtime_transport_error"); } catch { /* already closed */ }
    if (attachment?.scope === "media:signal") broadcastPresence(this.state.getWebSockets());
  }
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.pathname === "/internal/v1/realtime/publish") {
      if (request.method !== "POST") return json({ error: "method_not_allowed" }, 405);
      let body;
      try {
        body = await readBoundedBody(request, MAX_PUBLISH_BYTES);
      } catch {
        return json({ error: "publish_body_too_large" }, 413);
      }
      if (body.byteLength < 1) return json({ error: "publish_body_empty" }, 400);
      const signature = request.headers.get("x-testagram-signature") || "";
      if (!await verifyPublishSignature(env.REALTIME_PUBLISH_SECRET, body, signature)) {
        return json({ error: "publish_signature_invalid" }, 401);
      }
      let event;
      try { event = JSON.parse(decodeUtf8(body)); } catch { return json({ error: "publish_json_invalid" }, 400); }
      if (!event || typeof event.event_id !== "string" || event.event_id.length < 1 || event.event_id.length > 256 ||
          typeof event.event_type !== "string" || !EVENT_TYPES.has(event.event_type) ||
          !event.payload || typeof event.payload !== "object" || Array.isArray(event.payload)) {
        return json({ error: "publish_event_invalid" }, 400);
      }
      const roomId = event.event_type.startsWith("call.") ? event.payload.call_id : event.conversation_id;
      if (typeof roomId !== "string" || roomId.length < 1 || roomId.length > 128) {
        return json({ error: "publish_room_invalid" }, 400);
      }
      const id = env.REALTIME_ROOMS.idFromName(roomId);
      const stub = env.REALTIME_ROOMS.get(id);
      return stub.fetch("https://realtime-room/publish", {
        method: "POST",
        headers: { "content-type": "application/json" },
        body: JSON.stringify(event),
      });
    }

    const callMatch = url.pathname.match(/^\/v1\/realtime\/rooms\/([0-9a-f-]{36})$/i);
    const conversationMatch = url.pathname.match(/^\/v1\/realtime\/conversations\/([0-9a-f-]{36})$/i);
    if ((!callMatch && !conversationMatch) || request.method !== "GET" ||
        request.headers.get("upgrade")?.toLowerCase() !== "websocket") {
      return json({ error: "not_found" }, 404);
    }
    const roomId = (callMatch || conversationMatch)[1];
    const expectedScope = callMatch ? "media:signal" : "conversation:read";
    if (!ROOM_ID_PATTERN.test(roomId)) return json({ error: "invalid_room_id" }, 400);
    if (!isAllowedWebSocketOrigin(request.headers.get("origin"), env.REALTIME_ALLOWED_ORIGINS)) {
      return json({ error: "websocket_origin_not_allowed" }, 403);
    }

    const protocols = (request.headers.get("sec-websocket-protocol") || "")
      .split(",").map((value) => value.trim()).filter(Boolean);
    const protocol = protocols.find((value) => value === "testagram.realtime.v1");
    const ticketProtocol = protocols.find((value) => value.startsWith("ticket."));
    if (!protocol || !ticketProtocol) return json({ error: "realtime_ticket_required" }, 401);

    let claims;
    try {
      claims = await verifyRealtimeTicket(
        ticketProtocol.slice("ticket.".length),
        roomId,
        expectedScope,
        env.REALTIME_TICKET_SECRET,
      );
    } catch {
      return json({ error: "realtime_ticket_invalid" }, 401);
    }
    const id = env.REALTIME_ROOMS.idFromName(roomId);
    const stub = env.REALTIME_ROOMS.get(id);
    // Preserve the original WebSocket upgrade and selected application
    // protocol. The verified claims cross only the trusted Worker-to-DO hop.
    const connectHeaders = new Headers(request.headers);
    connectHeaders.set("x-testagram-realtime-claims", JSON.stringify({
      subject: claims.sub,
      room_id: roomId,
      expires_at: claims.exp,
      scope: claims.scope,
    }));
    const connectRequest = new Request(request);
    for (const [name, value] of connectHeaders) connectRequest.headers.set(name, value);
    return stub.fetch(connectRequest);
  },
};
