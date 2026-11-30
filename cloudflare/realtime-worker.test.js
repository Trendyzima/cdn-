import assert from "node:assert/strict";
import { test } from "node:test";
import worker, {
  RealtimeRoom,
  normalizeSignalMessage,
  verifyPublishSignature,
  verifyRealtimeTicket,
  isAllowedWebSocketOrigin,
} from "./realtime-worker.js";

const encoder = new TextEncoder();
const secret = "testagram-realtime-integration-secret-32-bytes-minimum";
const roomId = "11111111-2222-4333-8444-555555555555";
const subject = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa";
const now = 1_800_000_000;

function base64url(bytes) {
  return Buffer.from(bytes).toString("base64url");
}

async function signedTicket(overrides = {}) {
  const claims = {
    iss: "testagram-backend",
    aud: "testagram-realtime",
    sub: subject,
    conversation_id: roomId,
    scope: "media:signal",
    jti: "0123456789abcdef0123456789abcdef",
    iat: now,
    exp: now + 120,
    ...overrides,
  };
  const payload = base64url(encoder.encode(JSON.stringify(claims)));
  const key = await crypto.subtle.importKey(
    "raw",
    encoder.encode(secret),
    { name: "HMAC", hash: "SHA-256" },
    false,
    ["sign"],
  );
  const signature = await crypto.subtle.sign("HMAC", key, encoder.encode(payload));
  return payload + "." + base64url(signature);
}

async function signedPublish(body) {
  const key = await crypto.subtle.importKey(
    "raw",
    encoder.encode(secret),
    { name: "HMAC", hash: "SHA-256" },
    false,
    ["sign"],
  );
  return base64url(await crypto.subtle.sign("HMAC", key, body));
}

test("browser WebSocket origins require an exact configured HTTPS origin", () => {
  const allowed = "https://testagram.site,https://www.testagram.site";
  assert.equal(isAllowedWebSocketOrigin("https://testagram.site", allowed), true);
  assert.equal(isAllowedWebSocketOrigin("https://evil.testagram.site", allowed), false);
  assert.equal(isAllowedWebSocketOrigin("https://testagram.site.attacker.invalid", allowed), false);
  assert.equal(isAllowedWebSocketOrigin("https://testagram.site/path", allowed), false);
  assert.equal(isAllowedWebSocketOrigin("null", allowed), false);
  assert.equal(isAllowedWebSocketOrigin("http://testagram.site", allowed), false);
  assert.equal(isAllowedWebSocketOrigin(null, allowed), true);
  assert.equal(isAllowedWebSocketOrigin("https://testagram.site", undefined), false);
});

test("Backend-issued media signaling ticket verifies only for its exact call room", async () => {
  const ticket = await signedTicket();
  const claims = await verifyRealtimeTicket(ticket, roomId, "media:signal", secret, now + 1);
  assert.equal(claims.sub, subject);
  assert.equal(claims.scope, "media:signal");
  await assert.rejects(() => verifyRealtimeTicket(ticket, "99999999-2222-4333-8444-555555555555", "media:signal", secret, now + 1));
});

test("conversation tickets retain the read-only messaging event stream scope", async () => {
  const ticket = await signedTicket({ scope: "conversation:read" });
  const claims = await verifyRealtimeTicket(ticket, roomId, "conversation:read", secret, now + 1);
  assert.equal(claims.scope, "conversation:read");
});

test("signaling tickets reject expiry, wrong scope and invalid signatures", async () => {
  const expired = await signedTicket({ exp: now });
  const wrongScope = await signedTicket({ scope: "conversation:read" });
  await assert.rejects(() => verifyRealtimeTicket(expired, roomId, "media:signal", secret, now));
  await assert.rejects(() => verifyRealtimeTicket(wrongScope, roomId, "media:signal", secret, now + 1));
  const valid = await signedTicket();
  await assert.rejects(() => verifyRealtimeTicket(valid.slice(0, -1) + (valid.endsWith("A") ? "B" : "A"), roomId, "media:signal", secret, now + 1));
});

test("Backend publish signature verifies exact bytes and rejects tampering", async () => {
  const body = encoder.encode(JSON.stringify({
    event_id: "call:123:created",
    conversation_id: roomId,
    event_type: "call.created",
    payload: { call_id: roomId },
  }));
  const signature = await signedPublish(body);
  assert.equal(await verifyPublishSignature(secret, body, signature), true);
  const tampered = encoder.encode(new TextDecoder().decode(body).replace("call.created", "call.ended"));
  assert.equal(await verifyPublishSignature(secret, tampered, signature), false);
});

test("signaling message normalizer accepts bounded SDP and ICE candidates only", () => {
  assert.equal(normalizeSignalMessage(JSON.stringify({ type: "offer", sdp: "v=0\\r\\n" })), JSON.stringify({ type: "offer", sdp: "v=0\\r\\n" }));
  assert.deepEqual(JSON.parse(normalizeSignalMessage(JSON.stringify({
    type: "candidate",
    candidate: { candidate: "candidate:1 1 UDP 1 192.0.2.1 1234 typ host", sdpMid: "0", sdpMLineIndex: 0 },
  }))), {
    type: "candidate",
    candidate: {
      candidate: "candidate:1 1 UDP 1 192.0.2.1 1234 typ host",
      sdpMid: "0",
      sdpMLineIndex: 0,
      usernameFragment: null,
    },
  });
  assert.throws(() => normalizeSignalMessage(JSON.stringify({ type: "offer", sdp: "x".repeat(49 * 1024) })));
  assert.throws(() => normalizeSignalMessage(JSON.stringify({ type: "join", user_id: subject })));
});

test("signed Backend publish endpoint routes call events to the call room", async () => {
  let selectedRoom = "";
  let forwarded = "";
  const env = {
    REALTIME_PUBLISH_SECRET: secret,
    REALTIME_ROOMS: {
      idFromName(value) { selectedRoom = value; return value; },
      get(value) {
        return {
          async fetch(input, init) {
            forwarded = typeof init?.body === "string" ? init.body : await input.text();
            return new Response(JSON.stringify({ accepted: true }), { status: 200 });
          },
        };
      },
    },
  };
  const body = encoder.encode(JSON.stringify({
    event_id: "call:" + roomId + ":created",
    conversation_id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
    event_type: "call.created",
    occurred_at: "2026-11-30T10:00:00Z",
    payload: { call_id: roomId, kind: "video" },
  }));
  const signature = await signedPublish(body);
  const response = await worker.fetch(new Request("https://realtime.testagram.site/internal/v1/realtime/publish", {
    method: "POST",
    headers: { "x-testagram-signature": signature, "content-type": "application/json" },
    body,
  }), env);
  assert.equal(response.status, 200);
  assert.equal(selectedRoom, roomId);
  assert.equal(JSON.parse(forwarded).payload.call_id, roomId);
});

test("public call WebSocket route verifies ticket, origin and forwards upgrade claims", async () => {
  const issuedAt = Math.floor(Date.now() / 1000);
  const ticket = await signedTicket({ iat: issuedAt, exp: issuedAt + 120 });
  let selectedRoom = "";
  let forwardedHeaders;
  const env = {
    REALTIME_TICKET_SECRET: secret,
    REALTIME_ALLOWED_ORIGINS: "https://testagram.site",
    REALTIME_ROOMS: {
      idFromName(value) { selectedRoom = value; return value; },
      get() {
        return {
          async fetch(request) {
            forwardedHeaders = request.headers;
            return new Response("upgrade forwarded", { status: 200 });
          },
        };
      },
    },
  };
  const request = new Request("https://realtime.testagram.site/v1/realtime/rooms/" + roomId, {
    headers: {
      upgrade: "websocket",
      origin: "https://testagram.site",
      "sec-websocket-protocol": "testagram.realtime.v1, ticket." + ticket,
    },
  });
  const response = await worker.fetch(request, env);
  assert.equal(response.status, 200);
  assert.equal(selectedRoom, roomId);
  assert.equal(forwardedHeaders.get("upgrade"), "websocket");
  assert.equal(forwardedHeaders.get("x-testagram-realtime-claims") != null, true);
  assert.equal(JSON.parse(forwardedHeaders.get("x-testagram-realtime-claims")).scope, "media:signal");

  const denied = await worker.fetch(new Request(request, {
    headers: new Headers({
      upgrade: "websocket",
      origin: "https://attacker.invalid",
      "sec-websocket-protocol": "testagram.realtime.v1, ticket." + ticket,
    }),
  }), env);
  assert.equal(denied.status, 403);
});

test("room Durable Object deduplicates Backend events and closes ended calls", async () => {
  const storageValues = new Map();
  const sockets = [{
    closed: false,
    send() {},
    close() { this.closed = true; },
    deserializeAttachment() { return { subject }; },
  }];
  const state = {
    storage: {
      async get(key) { return storageValues.get(key); },
      async put(key, value) { storageValues.set(key, value); },
    },
    getWebSockets() { return sockets.filter((socket) => !socket.closed); },
  };
  const room = new RealtimeRoom(state, {});
  const event = {
    event_id: "call:" + roomId + ":ended",
    event_type: "call.ended",
    conversation_id: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
    payload: { call_id: roomId },
  };
  const first = await room.fetch(new Request("https://room/publish", {
    method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(event),
  }));
  const duplicate = await room.fetch(new Request("https://room/publish", {
    method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(event),
  }));
  assert.equal(first.status, 200);
  assert.equal(duplicate.status, 200);
  assert.equal((await duplicate.json()).duplicate, true);
  assert.equal(await state.storage.get("ended"), true);
  assert.equal(sockets[0].closed, true);
});
