# Ten-repository media lifecycle and Blogger-origin compatibility contract

**Status:** current owner-approved architecture contract. This document supersedes the older six-, seven- and eight-repository media/runtime documents in this repository. It is not authorization to deploy a CDN data plane.

## 1. Production authority and ownership

| Repository | Current responsibility |
|---|---|
| `blogger-and-GitHub-` | Sole production webapp and runtime; Cloudflare Worker/D1, identity, authorization, publishing, canonical media metadata, feeds and release gates |
| `testagram-flutter-client-` | Android client, native UX and playback; consumes Main APIs |
| `testagram-api` | OpenAPI, schemas, SDKs and compatibility contracts; no production runtime |
| `actions-rank` | Ranking evaluation, immutable integration pins and GitHub Actions orchestration; no production ingestion or backend |
| `federation` | ActivityPub protocol primitives and conformance; public activity references only |
| `cdn-` | Blogger media-delivery compatibility specifications, tests and diagnostics; no production byte-serving data plane |
| `the-algorithm` | Ranking research and deterministic/offline components; no standalone public ranker service |
| `communitynotes` | Notes/scoring research and offline evaluation; Main owns product records and authorization |
| `Testagram-backend-` | Optional bounded Blogger video-feed metadata ingestion/staging worker; no general backend or media-byte authority |
| `Testagram-data-centre-` | Supporting lifecycle, retention, expiry, deletion, recovery, privacy and resource-boundary conformance only; no runtime or data-plane authority |

Main is the only product runtime and authorization authority. Each member publishes through their own connected Blogger blog. Blogger remains the canonical owner and binary host for that member's published media.

The current production domains are `blueski.top`, `www.blueski.top` and `api.blueski.top`. Do not restore `testagram.site`, `media.testagram.site` or an unapproved media hostname as a production origin.

## 2. Canonical media lifecycle

1. A member authenticates with Main and connects the Blogger account/blog they own. The Blogger Google identity may differ from the Google identity used to sign in to Testagram.
2. Main validates the member, Blogger authorization, selected blog, visibility and idempotency before publishing or synchronizing content.
3. Images and video posts remain member-owned Blogger content. Video binary upload is completed through Blogger's native editor; Main reconciles the exact Blogger post and verifies the canonical player or media reference.
4. Main stores durable ownership, lifecycle, visibility, synchronization and pagination metadata in D1. D1 is not a permanent video-byte store.
5. Web and Flutter consume the same Main-authorized feed and canonical Blogger media references.
6. This repository verifies delivery compatibility: MIME handling, redirects, HTTP Range/206 behavior, seeking, cache isolation, no-store behavior and player URL preservation.
7. Federation may export eligible public activity references and attribution; it must not copy or proxy media bytes.

## 3. Temporary video-feed ingestion and staging boundary

The Backend organ, `Trendyzima/Testagram-backend-`, may run an isolated optional VPS worker only for bounded Blogger video-feed metadata discovery and staging.

- It is temporary support infrastructure, not the product backend, identity provider, social graph, ranking authority, permanent catalogue or media origin.
- Only explicitly connected, eligible Blogger sources may be processed. The current worker's public Atom discovery scope remains bounded to supported public Blogger feeds; custom-domain Blogger synchronization remains on Main's normal path.
- Temporary feed items and staging artifacts have a hard maximum scratch TTL of 14,400 seconds (four hours), bounded byte/file quotas, automatic expiry/reclamation, and cleanup after Main acknowledgment.
- Current bounded spool defaults are 10 MiB and 100 files. These are ceilings, not targets; resource use must remain observable and reclaimable.
- No temporary worker URL, spool path, VPS hostname or staging identifier may enter a public feed, ActivityPub object, canonical media record or client playback URL.
- No media byte proxy, permanent cache, durable object store, HLS/DASH origin or CDN route may be introduced through this worker.
- If the worker is stopped, unavailable or over quota, existing Main-indexed feed entries remain usable; new discovery waits for a later successful bounded run.
- The worker must not receive Testagram user sessions, OAuth refresh tokens, private messages or general-purpose production credentials.

## 4. CDN and player compatibility rules

- A direct Blogger CDN URL is eligible for native playback only when Main has verified the canonical Blogger post, media type and the advertised byte-range behavior.
- A tokenized Blogger `video.g` player URL is opaque provider-owned playback. Preserve it exactly; do not strip tokens, rewrite query parameters, cache it, reverse-engineer it or replace Blogger's player.
- Browser-to-Blogger delivery is preferred for canonical public media. This repository may test Range/206, MIME, redirects, seeking, buffering, retry and no-store behavior.
- This repository does not relay video bytes and does not operate a public CDN, edge/shield, origin, object store or media proxy.
- YouTube is read-only external link/metadata discovery. It is not a Testagram upload destination, canonical media host, embed/player, fallback or storage provider.

## 5. Privacy and authorization

Public Blogger media URLs must never be used for private direct messages, encrypted conversations, private communities or followers-only content. Such media fails closed until a separately approved private-media architecture exists.

The CDN repository must not mint authorization tokens, own media ACLs, decide user visibility, or authorize cross-member media access. Main makes those decisions and exposes only approved references.

## 6. Explicitly retired media topology

The following historical components are not part of the current production request path and must not be re-enabled by documentation drift:

- Go CDN edge/shield/HLS/DASH byte-serving services;
- `media.testagram.site` DNS, Worker routes or origin handoffs;
- R2/B2/MinIO as permanent Testagram media replicas or public origins;
- P2P delivery, TV/HLS proxy grants or durable VPS media replicas;
- Data Centre as a competing backend or permanent media catalogue.

Existing code and documents may remain for audit history, but they are not deployment instructions, production credentials authority or approval to provision infrastructure.

## 7. Acceptance

Repository CI can verify local compatibility fixtures and the ten-organ ownership boundary. System acceptance additionally requires real member-owned Blogger publication, Main ownership/visibility enforcement, web and Android playback, range/seek recovery, synchronization/deletion behavior, bounded staging TTL cleanup, graceful worker-unavailable behavior and production monitoring.

A green CDN repository build alone does not establish production media acceptance.


## Tenth integrated repository

`Trendyzima/Testagram-data-centre-` is the tenth integrated supporting conformance organ. It supplies lifecycle, retention, expiry, deletion, recovery, privacy and resource-boundary checks only; archived service experiments are inert audit material, not product dependencies. Its former B2/R2/MinIO media system is historical and is not a current product dependency. Main remains the sole runtime; Blogger stores creator media binaries; Cloudflare D1 stores metadata and verified references only.
