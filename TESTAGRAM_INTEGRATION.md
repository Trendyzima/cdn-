# Testagram ten-node fusion integration — CDN compatibility boundary

This repository is one of the nine core repositories in Testagram's ten-node fusion mesh. The tenth node, `Trendyzima/Testagram-data-centre-`, is a supporting data-lifecycle and migration-conformance repository, not a production runtime.

## Ten-node architecture

| Node | Repository | Responsibility | Runtime boundary |
|---|---|---|---|
| Main | `Trendyzima/blogger-and-GitHub-` | Product frontend, Cloudflare Worker/D1, identity, authorization, publishing, feeds, media ownership and release authority | Sole product runtime |
| Flutter | `Trendyzima/testagram-flutter-client-` | Android/mobile client and native playback | Client only; consumes Main APIs |
| API | `Trendyzima/testagram-api` | OpenAPI, schemas, SDKs, route/event registry and compatibility | Contract authority; no runtime |
| Actions Rank | `Trendyzima/actions-rank` | Cross-repository CI, immutable source pins and offline evaluation | GitHub Actions only |
| Federation | `Trendyzima/federation` | ActivityPub/WebFinger protocol primitives and conformance | Library only; Main owns execution |
| CDN compatibility | `Trendyzima/cdn-` | Blogger-origin range, cache, redirect and playback fixtures | Compatibility tests only; no media origin |
| Algorithm | `Trendyzima/the-algorithm` | Ranking research and deterministic offline evaluation | No independent production runtime |
| Community Notes | `Trendyzima/communitynotes` | Notes/scoring research and offline evaluation | Main owns product records and authorization |
| Video staging | `Trendyzima/Testagram-backend-` | Bounded temporary Blogger video-feed metadata ingestion/staging | Optional worker only; no general backend or video-byte storage |
| Data Centre | `Trendyzima/Testagram-data-centre-` | Data lifecycle, migration, retention, deletion, recovery, privacy and resource-boundary conformance | Supporting CI/conformance node only |

## CDN compatibility ownership

Main owns the media lifecycle, member/blog ownership verification, visibility, metadata and public API. Each member's own Blogger blog remains the canonical destination and durable binary origin for Blogger-published public media.

This repository supplies fixtures and tests for redirects, byte ranges, content types, cache isolation, authorization boundaries and provider URL behavior. It must not become a media origin, public bucket, mandatory byte proxy, video-processing service, independent API or VPS runtime. Private/encrypted attachments must never be stored in public Blogger media.

## Integration acceptance

- Main verifies the member-owned Blogger post, canonical media reference, public visibility and byte-range behavior before exposing playback.
- Flutter consumes Main's verified playback classification and preserves opaque Blogger `video.g` player URLs when direct media is unavailable.
- API contracts define the shared media and playback DTOs; Actions Rank verifies pinned cross-repository compatibility.
- CDN tests cover redirect safety, range semantics, cache isolation, content-type handling and provider URL classification.
- A green CDN package CI run is compatibility evidence, not proof of live Blogger account acceptance or production deployment.
