> **HISTORICAL / SUPERSEDED — NOT AN ACTIVE AUTHORIZATION CONTRACT.** This document describes the retired Go CDN/Data Centre media authorization topology. No private media delivery route or `media.testagram.site` origin is currently approved. Private/encrypted media must fail closed. Follow [NINE_REPOSITORY_MEDIA_LIFECYCLE.md](NINE_REPOSITORY_MEDIA_LIFECYCLE.md) for current ownership and delivery boundaries.

# CDN media authorization contract

## Historical six-repository authority (superseded)

The following legacy authority description is retained only to explain the old
Go CDN/Backend/Data Centre design. It is not the current Testagram architecture.
Today, Main Worker/D1 in `Trendyzima/blogger-and-GitHub-` owns member identity,
authentication, sessions, authorization, media ownership and product visibility.

This repository is compatibility and delivery tooling only. It is not a
production Testagram identity provider, account runtime, session authority,
canonical media origin or independent authorization service. It must not
authenticate members, issue or accept member sessions as a product identity
authority, create/merge accounts, or become a Flutter/API destination.

The detailed Go-CDN/Backend assertion flow below is retained as historical
compatibility documentation for auditing old integrations. It is not an
instruction to restore a competing Backend/Data Centre/CDN runtime or route
current product traffic through those legacy endpoints. Current product
clients use Main's documented public API and Main's media authorization rules.

## Historical compatibility implementation



Backend is the sole authority for identity, media ownership, visibility,
moderation and viewer access. Data Centre owns durable storage operations.
The Go CDN is a byte-delivery service and never decides whether a viewer may
see a post or attachment.

For private media:

1. Flutter obtains a short-lived, object/viewer-bound assertion from the
   authenticated Backend media-download endpoint.
2. Backend checks the canonical asset record, owner, ready/deletion state,
   moderation and the viewer's current post/media visibility.
3. Flutter sends the assertion as `Authorization: Bearer <assertion>` to the
   canonical Go CDN URL.
4. The Go CDN does not cache private bytes. It forwards the assertion in
   `X-Testagram-Viewer-Authorization` and its separate service credential in
   `X-Testagram-Origin-Auth` to the trusted Backend origin route
   `/internal/cdn/v1/{key...}`.
5. The Backend origin validates the service credential, assertion signature,
   issuer/audience, exact object key, viewer, owner and expiry, then resolves
   the canonical object and streams it. A CDN request without a valid viewer
   assertion cannot be upgraded to public access.

The Go CDN preserves origin authorization denials and streams private responses
with `Cache-Control: private, no-store`, `CDN-Cache-Control: no-store` and
cache bypass. It does not put private content in its hot/disk cache.

## Assertion format

The Backend assertion contract is
`v1.<base64url-json>.<base64url-hmac-sha256>`, signed with the dedicated
`CDN_MEDIA_ASSERTION_SECRET`. Claims include:
- `v=v1`, `iss=testagram-backend`, `aud=testagram-cdn`;
- `sub` as the authorized viewer ID;
- `owner` as the canonical media owner ID (legacy owner-only assertions may
  omit it, in which case the subject must equal the owner);
- `key` as the exact canonical object key and `visibility=private`;
- `iat`, `exp` and a random `jti`.

The Go CDN relays this assertion to the trusted Backend origin; the origin is
the cryptographic verifier and authorization decision point. For story media,
the Backend origin rechecks the current story row, expiry, protected-account
state, accepted-follow relationship and both directions of blocks on every
private byte request. A still-unexpired assertion therefore cannot outlive a
story deletion, expiry or audience revocation. The CDN bypasses both hot and
disk caches for private responses. Never confuse the viewer assertion with the
separate Go CDN service credential
(`ORIGIN_AUTH_TOKEN` / Backend `CDN_ORIGIN_AUTH_TOKEN`).

Do not send assertions in query strings, referrers, analytics or logs. Legacy
`?token=` media URLs are rejected. Never reuse user access tokens, storage-provider credentials or
origin-service credentials as the assertion signing secret. The Testagram-native user access JWT and opaque refresh token are also distinct from this viewer assertion: Flutter obtains the short-lived assertion from Backend, and the raw user JWT is never forwarded to the CDN origin.

## Public media

Unauthenticated requests may use the shared-cache path only when Backend
checks the canonical asset row and explicitly returns
`X-Testagram-Visibility: public` for a ready public object. Testagram object
keys commonly use `users/<owner>/<id>` for both public and private media; the
path prefix is not a visibility signal. Missing or non-public classification
must fail closed.

**Public-origin implementation:** the reviewed Backend mainline includes a service-authenticated public-origin branch. Backend may omit the viewer assertion only when its canonical metadata confirms the object is ready and public; the Go CDN must require the explicit `X-Testagram-Visibility: public` response before shared caching. Private objects still require the exact object/viewer-bound assertion and separate CDN origin credential. Direct provider fallback remains disabled. The deployed public cache-miss, purge and cache-isolation path is not accepted until staging tests pass.

## Cloudflare public-host gateway boundary

The Cloudflare Worker in `cloudflare/worker.js` is the public hostname gateway,
not an R2 media reader. Its Wrangler configuration binds the canonical API,
media, apex and www hostnames. For `media.testagram.site`, it forwards the
request to the separately configured `CDN_ORIGIN`, which must be the canonical
Go CDN. The Worker does not read R2 objects, mint viewer assertions, decide
media visibility or cache private media bytes.

R2 buckets remain storage origins behind the approved media service path.
A legacy R2-serving Worker or R2 public bucket must never own the canonical
`media.testagram.site` hostname. Do not attach a second custom-domain route or
add an R2 fallback to solve a failed Go CDN probe.

A source checkout and Wrangler dry-run do not prove which Worker version is
currently deployed. Production acceptance must verify the live Go CDN identity
headers and version on `/healthz`, and confirm public `/readyz` and
`/metrics` both return 404. A response that identifies `storage=r2`, exposes
public `/readyz`, or lacks the pinned Go CDN identity is deployment drift and
must remain a release blocker. Use the guarded canonical-host routing workflow
only after it proves the exact Backend, Go CDN and Caddy origins and verifies
the current hostname ownership; never weaken the acceptance monitor to accept
a legacy response.

## TV/HLS

The legacy CDN-side `PLAYBACK_SECRET` proxy is not an approved product
authorization path. The public `/v1/tv/*` route is disabled until Backend
catalogue/playback-grant handlers, Data Centre catalogue ingestion, CDN
verification semantics and Flutter manifest/segment/range/expiry tests are
implemented together. The CDN must not mint TV authorization from an arbitrary
`src` URL or caller-controlled channel identifier.


## Edge network boundary

The Go CDN rate limiter normally keys clients from the TCP peer address.
`TRUST_CLOUDFLARE=1` switches that input to `CF-Connecting-IP`. Enable it
only when the origin listener is protected by a firewall/security group or
authenticated tunnel that admits traffic exclusively from Cloudflare's
trusted proxy path. If the Go origin can be reached directly from the
Internet, a caller can forge `CF-Connecting-IP` and evade per-client rate
limits. DNS proxying alone is not an origin access control. Keep this setting
disabled until the network boundary has been proven.

The CDN service credential is sent only to configured trusted origin URLs.
Origin redirects are not followed, preventing that credential and a viewer
assertion from being forwarded to a redirect target. Keep origin URLs private,
use TLS for public-network origin hops, and do not put credentials in URL
user-info, query strings or paths.

## Identity independence of account access

CDN is a byte-delivery organ, not an account, identity-verification or session authority. It must not request, inspect, cache, infer or require government ID, identity-evidence objects, identity-review status or identity-approval state to serve ordinary authorized media. Main Worker-issued viewer/media authorization remains the only product-access decision; this compatibility repository does not own member identity or product access. Private identity-evidence objects are never CDN media and must not be exposed through public, signed-media or cache-fallback paths. A disabled/unavailable identity-evidence service must not affect ordinary account signup, email verification, login, session refresh or delivery of otherwise authorized media.
