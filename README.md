# Testagram CDN compatibility repository

> **Current Testagram integration status: NON-DEPLOYED COMPATIBILITY / TEST HARNESS ONLY.** This repository is not the canonical media store, not a production Testagram media origin, and not a required video byte proxy. Do not deploy its Go edge service or route `testagram.site` traffic through it as part of the six-repository integration.

Blogger is the canonical binary host for each member's public photos and videos. Main returns verified Blogger-origin references; browsers and native clients request supported media directly from Blogger. The Go transport/cache implementation below is retained for isolated compatibility experiments and regression tests only. Its local caches are disposable test artifacts, never canonical storage. Private media must not be routed through this service or exposed as public Blogger media.

GitHub is the source/build/automation layer; it is never the video transport layer.

## 100k-viewer capacity target

The repository now has the core capacity architecture needed to pursue a 100,000 logical-viewer target without putting video requests through serverless/edge functions:

Viewer -> deterministic edge selection -> regional edge -> hot cache -> shield -> origin

Optional:

Viewer <-> P2P peers
        -> HTTP edge fallback

This is an engineering target, not an unmeasured capacity claim. Actual capacity is constrained by edge NIC bandwidth, upstream bandwidth, concurrent sockets, cache-hit ratio, segment bitrate/duration, CPU, memory and network path quality. The existing one-million logical-viewer test is a single-process cache-coalescing regression test, not a real network throughput test. See [100k-viewer capacity qualification](docs/capacity-qualification.md) for the bandwidth model, N+1 sizing and required multi-region load evidence.

For example, 100,000 viewers at an average 2 Mbps media bitrate represents about 200 Gbit/s of aggregate viewer egress. That cannot be supplied by one ordinary server. The target therefore requires multiple edge nodes/regions and measured bandwidth capacity.

## Capacity work implemented

- high-concurrency Go HTTP transport with configurable idle/host connection pools
- request coalescing so one cache miss does not fan out to the origin
- multi-origin failover
- cache-shield tier via SHIELD_URLS
- fail-closed origin behavior for mutable user media; no stale bytes are served when Backend is unavailable
- deterministic /route?key=... edge selection over configured EDGE_URLS
- graceful shutdown/draining
- bounded rate-limiter state
- atomic cache writes and byte-bounded LRU eviction
- HLS-aware TTL and HTTP cache-control
- opt-in 100,000 logical-viewer fan-out test (CAPACITY_TEST=1)
- Prometheus-style counters for cache, upstream, inflight, stale and rejection behavior
- public `/healthz` exposes only service identity; Prometheus `/metrics` and dependency-aware `/readyz` are served on the Docker-private `INTERNAL_LISTEN_ADDR` (default `:8082`) and are not public endpoints

Live media byte delivery supports short manifest cache lifetimes, range requests and `X-Accel-Buffering: no`. TV catalogue authorization, playback grants, manifest rewriting and segment proxying are not enabled on the production route yet.

Mutable user media is never served stale after expiry or origin failure because Backend may have revoked visibility or deleted the asset while the origin was unavailable. The CDN keeps bounded shared-cache entries and browser clients revalidate; deletion/visibility transitions still require a Backend-driven purge integration.

## Architecture

### Data plane

1. Viewer obtains an edge URL from /route or an external DNS/LB layer.
2. Edge checks its local ephemeral cache.
3. Concurrent misses for the same object are coalesced.
4. Edge asks SHIELD_URLS first when configured.
5. Shield asks its cache/origins.
6. Origin is contacted only after cache/shield misses.
7. On origin failure, the CDN fails closed instead of serving stale mutable user media.

The shield tier is important at large scale: regional edges should not all independently hammer the origin for the same live segment.

### Multi-edge routing

Set EDGE_URLS=https://edge-ke.example,https://edge-eu.example,https://edge-us.example

Then call GET /route?key=<stable-user-or-session-key>.

The response is deterministic for the same key. This keeps the data plane stateless. For production, place this behind authoritative DNS, a load balancer, or an application-level bootstrap endpoint that can remove unhealthy edges. The /route endpoint is a routing primitive, not a substitute for global anycast/DNS health management.

### Shield

Set SHIELD_URLS=https://shield-1.example,https://shield-2.example.

Edges try shields before origins. A shield is another instance of this same service with a larger cache and direct access to the origin. Do not point a shield back at an edge in a cycle.

### HLS cache policy

The CDN uses a two-tier local cache: a larger disk-backed cache for breadth and a bounded RAM hot tier for the hottest IPTV/HLS objects. RAM is never allowed to grow with traffic; once the hot tier reaches its configured ceiling it evicts least-recently-used objects. This keeps repeated live segment requests off disk while preserving a large persistent edge cache.

Defaults:

- .m3u8: internal TTL 2 seconds
- media segments: internal TTL 30 seconds
- stale-if-error: disabled for canonical user-media delivery
- object limit: 16 MiB
- cache capacity: 64 GiB by default (disk-backed, configurable)
- hot memory cache: 48 GiB by default for hottest live objects, configurable; it is bounded and allocated only as objects are admitted

Manifests are intentionally short-lived because live playlists change frequently. Segments are retained longer because their URLs normally identify immutable media once published. The exact TTL must be tuned to the stream's target duration and playlist window.

### P2P

P2P remains an acceleration layer, never the source of truth. HTTP CDN delivery is authoritative fallback. A production P2P deployment still needs controlled tracker/signalling and must be load-tested separately.

## Environment

| Variable | Default | Purpose |
|---|---:|---|
| LISTEN_ADDR | :8080 | public HTTP listener; only application routes and minimal liveness |
| INTERNAL_LISTEN_ADDR | :8082 | Docker-private readiness and Prometheus metrics listener; never publish through port-agent or public gateway |
| ORIGIN_URL | empty | private Backend API base URL; required for private readiness and delivery |
| ORIGIN_URLS | empty | ordered trusted Backend-origin list; used for public-origin failover |
| SHIELD_URLS | empty | public-cache shield URLs; private viewer-authorized requests bypass shields |
| EDGE_URLS | empty | deterministic edge-routing pool |
| ORIGIN_AUTH_TOKEN | empty | required CDN-to-Backend service credential; must exactly match Backend `CDN_ORIGIN_AUTH_TOKEN` (minimum 32 bytes) |
| PURGE_TOKEN | empty | purge API authorization |
| CACHE_DIR | ./cache | cache directory |
| MAX_CACHE_BYTES | 8 GiB | disk-backed cache capacity |
| HOT_CACHE_BYTES | 512 MiB | bounded RAM hot-cache tier; raise only when node RAM can safely support it |
| SEGMENT_TTL | 120s | segment cache TTL (deployment may lower it) |
| MANIFEST_TTL | 2s | playlist cache TTL |
| STALE_IF_ERROR | 120s | legacy setting; canonical user-media delivery does not serve stale objects |
| MAX_SEGMENT_BYTES | 32 MiB | object size limit |
| ORIGIN_TIMEOUT | 10s | upstream timeout |
| MAX_IDLE_CONNS | 2048 | global upstream idle pool |
| MAX_IDLE_CONNS_PER_HOST | 256 | per-upstream idle pool |
| MAX_CONNS_PER_HOST | 512 | per-upstream connection cap |
| RATE_LIMIT_PER_MIN | 1200 | per-IP rate |
| RATE_LIMIT_BURST | 300 | per-IP burst |
| ALLOWED_ORIGINS | Testagram web origins | CORS allow-list |
| NODE_ID | local | edge identity |
| TV_PREFETCH_SECONDS | 30s | legacy TV prefetch tuning; inactive while `/v1/tv/*` is disabled |
| TV_PREFETCH_CONCURRENCY | 4 | legacy TV prefetch tuning; inactive while `/v1/tv/*` is disabled |
| TV_PREFETCH_TIMEOUT | 8s | legacy TV prefetch tuning; inactive while `/v1/tv/*` is disabled |
| PUBLIC_BASE_URL | empty | canonical public media origin, e.g. https://media.testagram.site |
| MEDIA_URL_PREFIX | /v1 | stable public media path prefix |
| TRUST_CLOUDFLARE | 0 | trust CF-Connecting-IP only when the origin is network-restricted to Cloudflare or a trusted tunnel; never enable on a directly reachable origin |

## Testagram provider compatibility

This repository is the canonical Go media-delivery plane for Testagram.
`media.testagram.site` routes to the Go CDN, which handles public aliases,
private viewer-authorized streaming, HLS/DASH byte delivery, range requests,
cache, shields and configured trusted origins.

Backblaze B2 is the primary durable object store and Cloudflare R2 is its verified private replica. Cloudflare provides authoritative DNS and the hostname gateway. The
Cloudflare Worker under `cloudflare/` is a hostname gateway only;
it is not a storage or authorization authority. The canonical API and media
hostnames are bound to this gateway, which forwards requests to the independently
verified InstaBox HTTPS port origins. The media origin must identify the
immutable Go CDN release; the gateway preserves its service/version headers,
viewer Authorization, Range requests, cache policy and response body. It does
not read from R2 or mint media assertions.

The `Restore canonical Testagram API and Go CDN host routing` workflow is the
controlled production cutover. Supply the HTTPS URL returned by InstaBox for
Backend port 8080 and Go CDN port 8081. It verifies both origins before
deployment, checks exact Worker route/domain ownership and confirms that
`api.testagram.site` has an existing proxied DNS record. The API hostname is
attached through a Worker Route over that existing record; the media hostname
keeps its existing `testagram-cdn` Custom Domain. No DNS records or unrelated
Worker routes are deleted or replaced. The workflow then checks public service
identity/liveness, hidden readiness and metrics, and private-media denial. Docker healthchecks validate CDN readiness on the private listener. Before deployment it snapshots the active Worker version split; if the post-deploy public smoke fails, it restores that exact prior split through the Cloudflare Deployments API and verifies the rollback.
The Cloudflare token needs Account Workers Scripts Read/Write and Zone Read,
DNS Read, and Workers Routes Read/Write for `testagram.site`.

The former `deploy-private-r2-worker.yml` workflow is validation-only now. It
cannot deploy a Worker without verified API/CDN origins. The canonical host
gateway workflow above is the sole production Worker deployment path.

Backend is the sole authority for Testagram-native identity, sessions, media ownership, visibility and viewer authorization. Private media uses a short-lived, object/viewer-bound assertion issued by Backend and verified at the trusted Backend origin. The CDN never authenticates users against an external identity provider. Data Centre owns storage
placement, replication, repair and deletion. The CDN is not a product API or
authorization authority.


Recommended active flow:

Viewer -> Go Testagram CDN -> public cache or authenticated Backend origin
Backend -> Data Centre -> Backblaze B2 primary + Cloudflare R2 replica (MinIO is local/legacy only)

The Go CDN's private path forwards a Backend-issued viewer assertion and a
separate CDN-to-origin service credential. The Backend origin must explicitly
classify the response as `private`; otherwise the CDN rejects it. Private
responses bypass cache and are always `private, no-store`.

## Legacy media route compatibility

The Go CDN exposes the canonical media delivery contract. Backend owns the
stable URL and object key; the CDN does not mint media URLs from caller-supplied
paths or visibility flags. The legacy `GET /v1/media/url` helper intentionally
returns HTTP 410.

Supported legacy route aliases include `/media/*`, `/users/*`,
`/profiles/*`, `/uploads/*`, `/avatars/*`, `/covers/*`, `/photos/*`,
and `/videos/*`. The canonical API path is `/v1/<object-key>`.

Unauthenticated cache misses are eligible for shared caching only when the
trusted Backend origin explicitly returns `X-Testagram-Visibility: public`
after checking the canonical asset row. A path prefix is not proof of
visibility; Testagram media keys commonly use `users/<owner>/<id>` for both
public and private assets. The canonical Backend `/internal/cdn/v1/*` handler
now implements this per-object public/private classification, and Backend
issue #205 tracks live origin/cache-miss/purge acceptance rather than missing
source code. Direct object-store fallbacks are intentionally absent because
they bypass Backend visibility. Unclassified, private or denied origin
responses are never cached or served stale. A 401/403/404 origin response
invalidates any cached public copy.

**Production status:** source-level Backend-to-Go-CDN authorization and
streaming tests are present, but `media.testagram.site` has not yet completed
the guarded Worker-to-Go-CDN cutover. The live hostname still needs the
digest-pinned Go CDN deployment, private-origin authentication, public cache
miss, viewer-bound private access/denial, purge, HEAD/range and HLS acceptance.
See [CDN issue #61](https://github.com/Trendyzima/cdn-/issues/61).

Private media requests carry a Backend-issued assertion in
`Authorization: Bearer <assertion>`. The Go CDN forwards it to the trusted
Backend origin as `X-Testagram-Viewer-Authorization` together with the
separate service credential `X-Testagram-Origin-Auth`. Private bytes bypass
hot/disk caches and are returned with `Cache-Control: private, no-store`.
The Backend origin validates the viewer assertion and canonical asset record.

The Go CDN supports GET/HEAD, single byte ranges, ETags, content types and
HLS/DASH byte streaming. The legacy CDN-side `/v1/tv/*` proxy is deliberately
disabled (HTTP 503) until the Backend TV catalogue/playback-grant contract,
Data Centre ingestion and Flutter manifest/segment integration are complete.
The CDN must not mint playback grants or proxy arbitrary caller-provided
`src` URLs.

## Capacity verification

Normal CI runs the full correctness suite, race detector and vet. The one-million logical-viewer cache-fanout test is run in CI, but it is an in-process correctness stress test, not proof of one million real Internet viewers:

CAPACITY_TEST=1 go test ./internal/edge -run TestCapacity1MLogicalViewers -count=1 -timeout 10m

It verifies that 100,000 concurrent logical viewers can request the same uncached segment through the in-process data plane while the origin sees only one fetch. This is a fan-out correctness test, not proof of 100,000 real Internet viewers.

For real capacity certification, run staged external tests against deployed nodes:

- 1,000 viewers
- 5,000 viewers
- 10,000 viewers
- 25,000 viewers
- 50,000 viewers
- 100,000 viewers

Each stage must record p50/p95/p99 latency, HTTP error rate, rebuffer/stall rate, edge egress, origin egress, origin request rate, cache hit ratio, CPU, memory, open connections and network saturation. Do not promote a stage if any SLO regresses.

## Cost boundary

The software can remain open-source and free. Public bandwidth, compute, IP transit and always-on machines are physical resources and cannot honestly be promised as unlimited/free forever.

GitHub documents that standard GitHub-hosted runners are free for public repositories, but they are temporary CI machines rather than persistent video-serving nodes. GitHub also imposes workflow/job limits, so CI must remain build/test automation rather than the CDN transport layer.

The real target is:

- no mandatory CDN vendor fee
- no per-video-request edge-function dependency
- aggressive cache reuse
- shielded origins
- optional P2P offload
- independently deployable edge nodes

## Production rule

Do not expose the origin directly to public viewers once the CDN is integrated.

Public path:

viewer -> edge -> cache -> shield -> authenticated origin

Never:

viewer -> origin

<!-- CI verification marker: current main is continuously verified by GitHub Actions. -->


## IPTV continuity profile

The default production profile is deliberately light enough for small edge nodes while protecting live playback:

- 8 GiB disk cache and 512 MiB hot RAM cache by default; both are bounded.
- 2,048 global idle upstream connections, 256 idle connections per host and a 512 per-host connection ceiling.
- Live playlists are short-lived so viewers discover new segments quickly.
- Mutable user media is never served stale after expiry or Backend origin failure; the service fails closed rather than risking delivery after a visibility or deletion change.
- The edge coalesces concurrent requests for the same live object.
- Legacy TV prefetch helpers remain in the codebase for future integration but are not active while `/v1/tv/*` is disabled.
- Generic HLS/DASH byte delivery is supported by the Go data plane when it is backed by an approved origin.
- The product TV route `/v1/tv/*` remains disabled until Backend-issued playback grants and Flutter subrequest authorization are complete.

HLS requires segments referenced by a live playlist to remain available long enough to avoid interrupting playback, and clients are expected to load segments ahead of their presentation time. The CDN therefore treats the playlist as control-plane metadata and segments as durable short-lived data-plane objects.


**Security note:** legacy CDN-issued TV playback tokens are not an approved product authorization path; the `/v1/tv/*` route is disabled. Private media uses Backend-issued viewer assertions relayed to the trusted origin. See [docs/media-authorization.md](docs/media-authorization.md).


## Private Backend origin network

The production Compose service joins the externally managed `testagram-platform` Docker network and uses the canonical Backend internal listener. Deploy the Backend self-hosted stack first so it creates this network and publishes the `testagram-backend-api` alias. Set:

`TESTAGRAM_BACKEND_INTERNAL_URL=http://testagram-backend-api:8082`

The CDN remains the public media ingress behind Cloudflare. Joining the private network only enables its authenticated origin request to Backend; it does not change public DNS, Cloudflare routing or media authorization. The explicit Compose project name `testagram-cdn` lets the VPS watchdog start the existing edge stack without creating a duplicate project.


## Seven-repository Testagram integration

This repository is one component of a single Testagram product. The shared ownership map, runtime request flow, security boundaries, hostname ownership and release gates are maintained in the [Testagram API integration control plane](https://github.com/Trendyzima/testagram-api). That repository is build-time contract governance only; it is not a runtime gateway.

| Repository | Responsibility |
|---|---|
| [Flutter Client](https://github.com/Trendyzima/testagram-flutter-client-) | Native Android/web UI and public Backend transport |
| [Backend](https://github.com/Trendyzima/Testagram-backend-) | Canonical identity, sessions, authorization, PostgreSQL and public APIs |
| [Data Centre](https://github.com/Trendyzima/Testagram-data-centre-) | Private infrastructure, storage, processing, backups and restore |
| [CDN](https://github.com/Trendyzima/cdn-) | Authorized media byte delivery, edge cache and streaming transport |
| [Federated Content](https://github.com/Trendyzima/federated-content) | ActivityPub/WebFinger protocol state and remote delivery |
| [The Algorithm](https://github.com/Trendyzima/the-algorithm) | Private ranking of Backend-authorized candidates |
| [Testagram API](https://github.com/Trendyzima/testagram-api) | OpenAPI, private contracts, SDKs, immutable source pins and compatibility CI |

**This repository's boundary:** Public/private media byte delivery, edge routing, cache/shield, ranges and HLS/DASH transport.

**Contract entry points:** [CDN edge integration contract](https://github.com/Trendyzima/testagram-api/blob/main/docs/integration/cdn-edge-contract.md) · [Service registry](https://github.com/Trendyzima/testagram-api/blob/main/contracts/registry/services.json)

**Shared integration references:** [Seven-repository ownership and request flow](https://github.com/Trendyzima/testagram-api/blob/main/docs/architecture/service-ownership.md) · [Locked end-to-end acceptance gates](https://github.com/Trendyzima/testagram-api/blob/main/docs/integration/locked-seven-repository-acceptance.md) · [Machine-readable service registry](https://github.com/Trendyzima/testagram-api/blob/main/contracts/registry/services.json)

Keep the ownership boundaries intact: Flutter calls only the public Backend API and approved media URLs; Backend remains the authority for user identity and product authorization; Data Centre owns storage mechanics; CDN transports bytes but does not authorize access; Federation owns protocol state but not local accounts or canonical posts; Algorithm ranks but does not authorize or hydrate product records. Never place private service credentials, database credentials or storage-provider keys in client code.


## Owner-approved retirement of independent CDN runtime

The previous self-hosted Go CDN / Cloudflare gateway / R2 / origin architecture is not part of the approved six-repository runtime. See [docs/SIX_REPOSITORY_INTEGRATION.md](docs/SIX_REPOSITORY_INTEGRATION.md). This repository is retained for compatibility fixtures and regression tests only. Do not publish new runtime images, deploy a CDN Worker, configure an origin, or route Testagram media through this service. Blogger is the canonical public binary host and browsers use Blogger's own delivery/player directly. Existing production routing is not changed by this documentation commit and must be separately inventoried before retirement.
