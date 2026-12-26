# TESTAGRAM-CDN-COMPAT — media delivery compatibility

## Purpose in the Testagram ecosystem

The Blogger-origin media compatibility and conformance toolkit: HTTP range behavior, MIME and metadata handling, cache semantics, redirects, seeking and playback checks against canonical Blogger media.

**Boundary:** It is not the canonical media store or a public Testagram API. Blogger is the canonical binary origin for member-published public media. This repository never stores, proxies, uploads, or re-hosts media bytes.


## Testagram's current ten-node fusion mesh (nine core repositories plus one supporting Data Centre node)

This current contract supersedes older README references to six, seven or eight repositories and any conflicting historical deployment topology.

**Current media contract:** [Ten-repository media lifecycle and Blogger-origin compatibility](docs/NINE_REPOSITORY_MEDIA_LIFECYCLE.md).

| Repository | Responsibility | Runtime boundary |
|---|---|---|
| blogger-and-GitHub- | Main webapp, sole production API, identity, authorization, D1 video catalogue, feeds, Blogger integration and releases | Sole product runtime |
| testagram-flutter-client- | Android/mobile UX, device media selection, native playback and client state | Client only; consumes Main APIs |
| testagram-api | Versioned API contracts, event schemas, OpenAPI, SDKs and compatibility rules | Contract authority; no runtime |
| actions-rank | Cross-repository CI, immutable metadata-only event ledger and receiver acknowledgments, resource-policy checks and offline evaluation; no production ingestion authority | GitHub Actions control plane only |
| federation | ActivityPub/WebFinger protocol primitives and serialization | Library; Main owns execution and identity |
| cdn- | Media-origin compatibility, HTTP range, cache and playback conformance tests | Compatibility tooling; no canonical media store |
| the-algorithm | Deterministic ranking logic, research and offline evaluation | No independent public ranking runtime |
| communitynotes | Community context/notes methodology, scoring research and offline evaluation | Main owns notes and moderation state |
| Testagram-backend- | Isolated temporary InstaBox video-discovery/validation worker and reusable ingestion logic | Optional bounded worker; not a second product backend |

### Unified video ingestion and delivery

The temporary InstaBox worker scans only public `blogspot.com` Atom feeds; custom-domain Blogger blogs remain supported through Main's normal synchronization path.

1. Main is authoritative for member identity, Google/Blogger grants, connected blog IDs, ownership, public visibility, the durable D1 video catalogue, feed APIs and deployment.
2. Main schedules bounded jobs for the dedicated optional worker in Testagram-backend-. The worker fetches public Blogger post metadata only for explicitly connected member-owned blogs; it does not own users, sessions, social records or the permanent catalogue. Actions Rank performs CI and offline evaluation, not production ingestion.
3. Worker results use a versioned Testagram API contract. Main independently re-fetches the exact post using the member's own Blogger grant and verifies the ownership ledger, connected blog, public visibility, canonical URL, LIVE status, native-video classification and idempotency before durable promotion.
4. Blogger remains the canonical binary host for public Blogger videos. D1 stores durable metadata and stable pagination keys, not video bytes. No temporary worker URL may enter a public feed.
5. The webapp and Flutter consume Main's public video/feed APIs. CDN and Flutter tests verify byte-range playback, seeking, buffering and Blogger's native video.g player.
6. Federation carries eligible public activity references without copying media. Ranking can reorder only Main-authorized candidate IDs. Community Notes adds separately attributed context and never silently edits source posts.
7. When InstaBox is idle or unavailable, previously indexed feed entries remain available. New discovery waits for the next successful run. Playback still depends on the canonical Blogger source being reachable.

### InstaBox resource and lifecycle policy

- Run only a dedicated video-ingestion workload, not the retired general-purpose Go API/PostgreSQL/MinIO stack.
- Wake only for real bounded jobs; no artificial keepalive probes or endless resume loops.
- Enforce job deadlines, concurrency limits, download byte caps, CPU/memory limits, disk watermarks, per-job scratch directories, log rotation and cleanup on success, failure, timeout and restart.
- Persist checkpoints and accepted metadata outside the worker before deleting scratch data. Never delete persistent databases, volumes or user media during cleanup.
- Allow provider auto-pause after each bounded batch. Main's durable admission is capped at six jobs per rolling hour and a 30-minute per-blog cooldown. The D1 candidate queue is capped at 500 pending metadata rows with a four-hour TTL; verification is limited to ten candidates, concurrency five and five-second requests. The worker has a separate ceiling of 12 jobs/hour and a 15-minute per-blog cooldown. Provider idle pauses are respected; no keep-alive traffic or wake loops are used. Disposable-machine deletion is allowed only after proving no durable state is stored on that machine.
- Keep secrets in approved GitHub Actions/Worker secret stores. Never put InstaBox credentials, Google grants or service tokens in client code, logs or committed files.
- Existing authentication, member-owned Blogger ownership and canonical production domains remain unchanged.

### Integration acceptance

Prove duplicate-safe discovery; Main-side ownership and visibility enforcement; durable feed availability while InstaBox is stopped; stable pagination; transient-fetch recovery; cleanup after success and crash; resource-limit enforcement; Blogger-native playback and HTTP range behavior; and no authentication regression. A green repository build alone is not system acceptance.

**This repository owns:** conformance tests and compatibility tooling for canonical Blogger-origin media delivery, HTTP range responses, cache isolation, MIME handling, redirects, seeking and playback error behavior. It does not own public media bytes, a permanent object store or a required byte-proxy runtime.

**Video integration:** test that temporary worker URLs are never published; Main returns only verified canonical Blogger references; direct media supports range requests where advertised; opaque Blogger video.g URLs remain with Blogger's player; and private/encrypted media fails closed. No InstaBox scratch path becomes a public CDN origin.

---

# Testagram CDN compatibility toolkit

> **Repository tag: `TESTAGRAM-CDN-COMPAT`** — compatibility specifications and regression fixtures only. This repository is not a deployed Testagram media service, CDN origin, proxy, cache, upload endpoint or storage authority.

## Canonical media architecture

Blogger is the canonical binary host for Testagram-authored public images and videos. Each member publishes through their own connected Blogger blog. The Main repository (`Trendyzima/blogger-and-GitHub-`) owns identity, authorization, upload orchestration, provider verification, media metadata, feeds and production delivery decisions.

The browser connects directly to verified Blogger CDN URLs for byte-range video playback. Web uses HTML5 video; Android uses ExoPlayer. If Blogger exposes only its opaque `video.g?token=...` player URL, clients preserve it and use Blogger's own player. The Main Worker is control-plane only and never relays video bytes.

## Historical six-repository baseline (superseded by the ten-node fusion mesh)

1. Main — sole product/runtime and Blogger media lifecycle authority.
2. Flutter — native client and playback; consumes Main's API.
3. API — schemas/OpenAPI/SDK contracts only.
4. Actions Rank — immutable source pins and CI only.
5. Federation — ActivityPub protocol primitives; verified public Blogger references only.
6. This repository — compatibility fixtures for Blogger-origin delivery only.

## What this repository may validate

- Allowlisted direct Blogger CDN hostnames and HTTPS-only media references.
- HTTP Range/206 behavior, seek semantics and content-type consistency.
- Exact token preservation and `no-store` behavior for Blogger's native player URLs.
- No video-byte relay through Main Worker or this repository.
- No public cache of opaque token-bearing player URLs.
- Privacy/visibility failure cases and cache-isolation regression fixtures.

## Explicitly outside the Testagram request path

The Go edge/shield/HLS service, R2/B2/MinIO/Instabox adapters, P2P routing, object-store credentials, media origins, TV/HLS proxying and 100k-viewer data-plane deployment are legacy/experimental code in this repository. They are not authorized for Testagram production, must not receive Testagram media bytes, and must not be wired to DNS, Worker routes or production secrets.

Blogger media is public-origin. Private messages, encrypted conversations, private communities and followers-only attachments must fail closed; this repository does not provide private-media storage.

## Local validation

```bash
go test ./...
```

A green Go test proves compatibility logic only. It does not prove live Blogger upload, Android playback or production deployment. Those require real provider/device acceptance through Main.

GitHub Actions builds the legacy container locally for compatibility testing only. It does not publish a GHCR runtime image or deploy this repository as a Worker or media service.
