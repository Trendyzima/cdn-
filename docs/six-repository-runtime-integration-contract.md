> **HISTORICAL / SUPERSEDED — NOT A PRODUCTION DEPLOYMENT CONTRACT.** This document describes an obsolete eight-repository topology. The current owner-approved architecture has ten integrated repositories, including Data Centre as the supporting conformance organ and a bounded optional video-metadata staging role for `Testagram-backend-`. Follow [NINE_REPOSITORY_MEDIA_LIFECYCLE.md](NINE_REPOSITORY_MEDIA_LIFECYCLE.md) instead.

# Eight-repository integration contract — CDN compatibility boundary

**Status:** owner-directed architecture contract. This document is not deployment authorization.

## Repository ownership

| Repository | Sole responsibility |
|---|---|
| `blogger-and-GitHub-` | Sole product/runtime, Cloudflare Worker/D1, identity, authorization, publishing, media lifecycle, feeds and production deployment |
| `testagram-flutter-client-` | Native client UX, local file selection and native playback; Main API consumer |
| `testagram-api` | OpenAPI, versioned schemas, SDKs and compatibility contracts; no runtime |
| `actions-rank` | Immutable repository pins and cross-repository CI; no runtime |
| `federation` | ActivityPub protocol primitives and conformance tests; no production service |
| `cdn-` | Blogger-origin compatibility specifications and tests only; no production data plane |
| `the-algorithm` | Ranking research and deterministic offline components only; no standalone runtime |
| `communitynotes` | Notes/rating/scoring research and offline evaluation; Main owns product records and authorization |

## Canonical request and storage path

1. The member authenticates with Testagram Main and selects media in a Testagram client.
2. Main validates the member, connected Blogger blog, media metadata, idempotency and visibility.
3. Images use the member-authorized Mail2Blogger path. Main reconciles the unique Blogger draft and verifies the hosted image.
4. Videos use a metadata-only Blogger draft. The member completes binary upload through Blogger's native editor. Main synchronizes the exact post and verifies the Blogger player or direct CDN reference.
5. Main stores ownership, lifecycle and verified-reference metadata in D1. Blogger stores the binary.
6. Web and Android consume the same verified asset representation. Direct Blogger CDN URLs are delivered browser-to-Blogger; tokenized Blogger player URLs remain exact and no-store.
7. Federation exports eligible public references and attribution only. It never fetches or copies media bytes.

## Playback compatibility contract

- A direct Blogger CDN URL is eligible for native HTML5/ExoPlayer playback only after Main verifies media signature/MIME and byte-range support.
- A tokenized `https://www.blogger.com/video.g?token=...` URL is opaque provider-owned playback. Do not strip, rewrite, cache or reverse-engineer it.
- This repository may test URL allowlists, Range/206, seek behavior, token preservation, no-store behavior and the absence of byte-proxy routes.
- The Worker and this repository must never relay video bytes or introduce a permanent cache/origin.
- YouTube is not a Testagram upload destination, storage host, native player or fallback. Optional external links are outside the canonical Blogger media feed.

`Testagram-backend-` and `Testagram-data-centre-` are excluded from the eight-repository architecture and must not be production dependencies.\n\n## Explicit non-deployment boundary

The existing Go edge/shield/HLS implementation and its R2/B2/MinIO/Instabox/P2P adapters are legacy/experimental code. They are not part of the eight-repository Testagram request path. Do not deploy them, configure `media.testagram.site`, create origin buckets, attach Cloudflare routes, or provision production credentials from this repository.

## Privacy

Blogger-hosted media is public-origin. Private DMs, encrypted conversations, private communities and followers-only content must not use public Blogger URLs. Such media fails closed until a separately approved private-media architecture exists.

## Acceptance

CI can verify the contract and local compatibility fixtures. Production acceptance requires real member-owned Blogger image/video publication, web playback, Android ExoPlayer playback, seeking/range recovery, deletion/visibility synchronization and production monitoring in Main.
