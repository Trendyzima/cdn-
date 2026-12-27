# Forensic runtime gap audit — Blogger, federation, webhooks and playback

Audit scope: current CDN main-branch Go edge implementation, the ten-organ verification run, and PR #193 working branch. This is an engineering gap record, not a production approval.

## Ownership invariants

- Blogger remains the canonical binary origin for member-owned Blogger media.
- Main is the sole authority for blog ownership, viewer authorization, publication visibility, moderation, deletion and federation eligibility.
- Federation serializes and validates ActivityPub references; it does not fetch, cache, proxy or re-host media bytes.
- CDN conformance verifies provider and HTTP behavior. It must not become a competing media origin or persistent media store.
- Cloudflare may support control-plane events and routing, but must not be made the durable media origin or absorb unbounded traffic.

## Confirmed CDN runtime behavior requiring reconciliation

The existing `internal/edge/server.go` has two materially different media paths:

1. Requests carrying `X-Testagram-Viewer-Authorization` are forwarded to Main's `/internal/cdn/v1/` route with Range, If-Range and conditional request headers. The response is marked private/no-store and bypasses the edge cache. This is the safer authorization boundary, but it is a Main-origin streaming path, not proof of direct Blogger playback.
2. Requests without viewer authorization can be served from hot/disk cache. A cache miss fetches the Main internal origin, requires `X-Testagram-Visibility: public`, reads the complete object into memory, and stores it in the CDN cache. This can retain media bytes outside Blogger and is inconsistent with the strict Blogger-canonical/no-CDN-media-store rule unless the route is explicitly restricted to non-Blogger static assets.

Therefore, do not connect Blogger-owned video/image references to this generic cache path. Before any production deployment, classify routes by asset ownership and ensure Blogger media never enters the disk/hot cache or an origin byte-copy path. Prefer direct provider playback after Main authorization (or a narrowly scoped, no-store authorization mechanism that preserves provider URLs and native player behavior). Main must still revoke access and never mistake a public URL for authorization.

## Playback and provider compatibility gaps

- The PR's `ValidateBloggerMediaURL` is a URL-shape/host allowlist validator. It does not make a provider request, follow redirects, verify response headers, or prove that a player works.
- Existing Go edge code supports GET/HEAD and Range semantics on its own served objects; that is not evidence that Blogger returns correct 206/Content-Range responses or that native Blogger video seeking works.
- The public cache-miss path fetches an entire object from Main before serving it. This is not a transparent byte-range pass-through to Blogger.
- The private authorized path forwards Range/conditional headers to Main and streams its response without caching; it still needs a Main integration test proving correct authorization, 206/416, Content-Range, ETag and disconnect cancellation.
- Redirect behavior for Blogger media and player URLs remains unverified against actual provider responses. Any future redirect-following client must validate every hop, require HTTPS, reject credentials and private/link-local destinations, bound hop count, and preserve the canonical player URL rather than silently substituting a proxy.
- The Blogger hostname allowlist is deliberately narrow. Do not expand it based on guesswork; collect exact URLs from real member-owned public Blogger fixtures and review each hostname.

## Federation compatibility gaps

The federation repository's integration contract assigns production identity, remote fetching, inbox/outbox, authorization, persistence and delivery to Main. It explicitly keeps the protocol library from fetching or re-hosting media bytes. That is the correct ownership boundary.

Still unproven:
- Actual serialization of the same canonical Blogger media URL and `attributedTo` through Main's live public ActivityPub object.
- Mastodon and Misskey dereferencing and display of image/video attachments, including native Blogger player URLs.
- Remote fetch protections in Main against redirects, DNS rebinding, private IPs, oversized bodies and MIME confusion.
- Update/Delete propagation and visibility downgrade behavior on already-delivered federated objects.

A local protocol unit test is not live Mastodon/Misskey interoperability.

## Webhook and ten-organ verification evidence

The completed Testagram fusion mesh workflow used event ID `76f8b137-7488-4b2c-ab7d-082ac588178b`. All ten repository receiver verification jobs completed successfully in the workflow run. Their logs identify the run as read-only compatibility verification and explicitly state that no member data, media bytes or production mutation occurred.

This is evidence of ten completed verification jobs for one event ID. It is not evidence of ten authenticated production webhook deliveries, receiver-side durable acknowledgments, signature verification, idempotent duplicate suppression, retry exhaustion, or dead-letter replay. Those require separate sender/receiver logs and durable receipt records tied to the same event ID and payload digest.

Production webhook endpoint registration or activation remains out of scope until that evidence exists. Do not overwrite existing webhook configuration or register duplicate endpoints.

## PR #193 code change in this audit

The ActivityPub actor URL validator now accepts only no explicit port or explicit HTTPS default port 443. Non-default and malformed ports are rejected. Regression tests cover ports 8443, 80, malformed port text, and explicit 443. This closes a validation gap; the current new commit still requires CI execution.

## Required next verification sequence

1. Use a real public post from a member-owned Blogger blog as the fixture; record the exact image/video/player URL without recording credentials or private tokens in logs.
2. Verify provider GET, HEAD, Range 206, unsatisfiable Range 416, Content-Range, Accept-Ranges, Content-Type, ETag/If-None-Match, redirects and native player playback directly against Blogger.
3. Prove that Blogger-owned media requests do not write to CDN hot/disk cache and do not pass through a byte-copy route. Verify Main authorization and revocation independently.
4. Serialize the same public attachment through Main, then test with real Mastodon and Misskey receivers; verify attribution, dereferencing, updates, deletion and visibility changes.
5. For webhooks, capture a signed sender request, verify signature/timestamp/body digest at each receiver, persist an idempotency receipt keyed by event ID plus payload digest, then demonstrate retry, duplicate replay, DLQ recovery and ten durable acknowledgments.
6. Run measured concurrent playback tests with cold/warm conditions, origin failure, viewer disconnects and cache isolation. Report p50/p95/p99 time-to-first-byte, seek latency, upstream bytes, cache writes (must be zero for Blogger media), errors and resource use.
7. Re-run CI on the exact PR head, inspect all jobs/artifacts, and only then consider a staged deployment. CI success alone is not production deployment or live provider acceptance.


## Static-only CDN runtime boundary (2026-12-27)

The edge runtime is restricted to public static application assets (CSS, JavaScript modules, fonts and WASM). All member-media extensions and legacy media aliases return HTTP 410 with no-store before any origin request, cache lookup, cache write or byte proxying. Viewer-authorized media requests are also rejected at the CDN boundary. Blogger media must use the member's canonical Blogger provider URL; federated attachments must use their exact originating-instance URL. The CDN may validate conformance and measure compatibility, but it is not in either media delivery path. Existing generic cache code remains only for the static asset allowlist. TV streaming routes are a separate subsystem and are not a fallback for Blogger or Fediverse attachments.

## Runtime conflict correction — static-only edge enforcement

The previously identified public-cache/media-proxy conflict is now corrected in the branch implementation:

- The /v1/ route only accepts an explicit static-asset extension allowlist: CSS, JS/MJS, WOFF/WOFF2, TTF/OTF and WASM.
- The Main origin must explicitly classify the object as public and return a MIME type compatible with the static extension. Missing or media MIME types are rejected before the response body is read or cached.
- All member-media extensions, video/audio/image paths and legacy media aliases return HTTP 410 with Cache-Control: no-store before origin access, cache lookup or cache write.
- Viewer-authorized requests are not proxied by the CDN; the old viewer-media proxy function was removed.
- Static assets retain request coalescing, bounded cache storage, origin visibility checks, conditional requests and fail-closed origin behavior.
- Regression tests cover media 410/no-origin-hit, MIME smuggling rejection, static cache policy, coalescing and origin failure.

This is code-level branch evidence, not a production deployment. The branch's Go test and capacity workflows must pass on the exact current head before merge. The archived Wrangler fixture and production routes remain untouched.
