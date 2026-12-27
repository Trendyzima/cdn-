# Ten-organ CDN and webhook integration contract

**Status:** compatibility/control-plane contract for the ten-repository platform. This document does not authorize a CDN byte-serving runtime, media proxy, new origin, production webhook transport, or production cache-purge endpoint.

## 1. CDN responsibility

`cdn-` is the platform's media-delivery compatibility organ. It validates that the browser and Flutter clients can consume verified, member-owned Blogger media safely and efficiently. It owns no member identity, visibility decision, media bytes, upload path, durable media catalogue, public media hostname, or playback authorization.

- Blogger remains the canonical binary host for each member's public Blogger media.
- Main (`blogger-and-GitHub-`) remains the sole production runtime and authority for ownership, visibility, canonical media references, feed publication and synchronization.
- CDN conformance covers HTTPS origin allowlisting, redirects, MIME/type consistency, GET/HEAD, Range/206 and Content-Range behavior, ETag/conditional requests, seek/retry behavior, cache isolation and opaque Blogger `video.g` URL preservation.
- Token-bearing player URLs and all private/follower-only/encrypted media are never publicly cached or rewritten. Private media fails closed.
- No R2/B2/MinIO/Cloudinary/Redis/Upstash or VPS byte store, proxy, HLS/DASH origin, P2P origin, or new media hostname is introduced by this contract.

## 2. Ten-organ webhook/event flow

The current integration path is a GitHub Actions control plane, not a production request-path webhook service:

1. A repository change is identified by its immutable 40-character source commit.
2. The CDN push workflow calls Main's pinned reusable `blueski-event-orchestrator.yml` with producer `cdn-compat`, exact source commit and contract version.
3. Main validates the event against the canonical API registry/schema and runs the read-only ten-repository compatibility matrix. Actions Rank supplies the pinned verifier and evaluation tooling.
4. The CDN `fusion-mesh-adapter.yml` accepts only the registered repository-dispatch event types and validates the envelope using the canonical registry/schema and immutable verifier.
5. Receiver acknowledgments are repository-local. An accepted receipt is bound to `event_id`, canonical event digest, receiver identity and immutable source/verifier commits. Repeating the same event/digest is idempotent; reusing an event ID with a different digest is a conflict.
6. The existing scheduled ledger poll is a recovery/reconciliation path, not a real-time delivery guarantee.

The canonical ten-node registry currently describes the event transport as CI/control-plane active while production runtime event transport remains disabled. Do not label this path as live production webhook delivery.

## 3. Event envelope and privacy rules

Use the canonical `testagram-api` schema; do not create a CDN-specific competing event format.

Required envelope fields:
- `schema_version`, `event_id`, `event_type`, `producer`
- `source_commit`, `contract_version`, `occurred_at`, `correlation_id`

Registered event types include `repository.changed`, `compatibility.requested`, `compatibility.completed`, `evaluation.requested`, `evaluation.completed`, `contract.released` and `webhook.received`.

Optional `payload_ref` is an opaque `blueski:` metadata reference only. Event payloads must never contain:
- media bytes, media URLs, Blogger tokens or temporary staging URLs;
- OAuth grants, API tokens, signatures, secrets or authorization headers;
- member email, account identifiers, private post content, behavioral histories or private visibility data;
- a command that directly purges, publishes, deletes or changes production media.

The event is a notification to validate/reconcile metadata. Main must independently re-read and authorize any affected media record before changing a feed or cache policy.

## 4. Cache freshness and invalidation boundary

Because this repository is not a deployed cache or proxy, it must not receive production cache-purge credentials or implement an independent purge API.

For future cache-backed delivery, the only acceptable control flow is:

`verified Main media mutation -> metadata-only invalidation intent -> Main-owned authorization -> scoped cache invalidation -> post-invalidation verification`

- Invalidation scope must be derived by Main from its authoritative record, never trusted from a caller-supplied URL or tag.
- Prefer object/version-scoped invalidation over zone-wide purge. Never purge everything as a routine update strategy.
- Public immutable assets may use versioned URLs and long-lived browser caching only when the canonical origin guarantees immutability.
- Mutable metadata/manifests require validators and short freshness windows.
- Opaque token-bearing player URLs, private content and personalized responses are always bypass/no-store.
- A successful purge API response is not proof of eviction; verification must re-request the exact authorized resource and inspect the resulting cache status.
- Cache invalidation must be idempotent, bounded, rate-limited, observable and safe under duplicate/out-of-order events.

No production cache invalidation is enabled by this document.

## 5. Reliability and performance acceptance

The CDN organ should report compatibility evidence for:
- full and partial reads, including valid and invalid byte ranges;
- correct 206/416 status, Content-Range, Content-Length and MIME behavior;
- conditional GET/HEAD and ETag consistency;
- redirects that remain HTTPS and inside the approved Blogger media host allowlist;
- stable opaque `video.g` URL preservation (no token stripping, query rewriting or public caching);
- parallel range reads, repeated seek, retry after transient origin errors and graceful origin-unavailable behavior;
- cache privacy isolation across distinct member/media visibility contexts;
- event duplicate, replay, stale-source-commit, unknown-producer, schema-mismatch and digest-conflict rejection;
- no media bytes or personal data in webhook payloads, CI summaries or acknowledgments.

Performance reports must distinguish CDN compatibility tests from real production edge measurements. Never claim production latency, cache-hit ratio, bandwidth capacity or viewer capacity from local tests alone.

## 6. Ownership across all ten repositories

- Main: authorization, canonical media records, feed decisions, production routes and any future cache-invalidation authority.
- Flutter: client playback, range/seek/retry behavior and safe URL handling.
- API: canonical event/media schemas and compatibility versions.
- Actions Rank: immutable event verification, fan-out orchestration support, receipt reconciliation and offline evaluation.
- Federation: public activity references only; no media-byte copying or proxying.
- CDN: Blogger-origin delivery compatibility fixtures and diagnostics.
- Algorithm: offline ranking only; no media delivery authority.
- Community Notes: attributed context only; no media delivery authority.
- Backend: bounded temporary video metadata discovery/staging only; never a media origin.
- Data Centre: lifecycle, expiry, deletion, recovery, privacy and resource-boundary conformance only.

## 7. Activation gates

Do not enable production webhook transport, create new webhook endpoints, register duplicate endpoints, grant cross-repository write tokens, change production DNS/routes, or provision a CDN data plane as part of CDN compatibility work.

Before any later activation, require:
1. canonical API schema and registry agreement across all ten repositories;
2. signed/authenticated sender verification where an external runtime sender is introduced;
3. durable idempotency, bounded retries/backoff, dead-letter/replay controls and retention policy;
4. ten-of-ten accepted acknowledgments for the same event ID and digest;
5. proof that receiver permissions are least-privilege and no receiver can write another repository;
6. end-to-end tests proving no member data, media bytes or secrets enter the event path;
7. Main-owned production authorization and explicit approval of any cache invalidation or route mutation.


## Static-only CDN runtime boundary (2026-12-27)

The edge runtime is restricted to public static application assets (CSS, JavaScript modules, fonts and WASM). All member-media extensions and legacy media aliases return HTTP 410 with no-store before any origin request, cache lookup, cache write or byte proxying. Viewer-authorized media requests are also rejected at the CDN boundary. Blogger media must use the member's canonical Blogger provider URL; federated attachments must use their exact originating-instance URL. The CDN may validate conformance and measure compatibility, but it is not in either media delivery path. Existing generic cache code remains only for the static asset allowlist. TV streaming routes are a separate subsystem and are not a fallback for Blogger or Fediverse attachments.
