> **HISTORICAL / SUPERSEDED — NOT A STORAGE ORIGIN DEPLOYMENT CONTRACT.** Permanent R2/B2/MinIO/VPS replicas and a separate media origin are not part of the current production architecture. Blogger remains the canonical binary host; Main owns durable metadata. Follow [NINE_REPOSITORY_MEDIA_LIFECYCLE.md](NINE_REPOSITORY_MEDIA_LIFECYCLE.md).

# Testagram canonical media origin contract

## Canonical origin

Blogger is the only canonical binary host for Testagram-authored public images and videos. Each member uses their own connected, writable Blogger blog. The Main Worker owns authentication, authorization, upload orchestration, provider verification, metadata and visibility.

Cloudflare D1 stores media metadata and verified references only. It is not binary storage. This repository is not a media origin, cache, proxy, object store or delivery service.

## Supported ingestion

- Images: member-authorized Gmail API Mail2Blogger, followed by exact Blogger draft reconciliation and hosted-image verification.
- Videos: metadata-only Blogger draft, member completes binary upload in Blogger's native editor, then Main synchronizes the exact post and verifies the player/media reference.
- Testagram-authored YouTube upload sessions are retired. Optional read-only external references are not a media origin or fallback.
- Blogger API `posts.insert` is not an undocumented raw binary upload API.

## Playback and delivery

- Direct Blogger CDN video URLs may be played by HTML5/ExoPlayer only after Main verifies media signature/MIME and HTTP byte-range support.
- Opaque `www.blogger.com/video.g?token=...` URLs remain exact provider-owned player capabilities. They are no-store and must not be rewritten or reverse-engineered into file URLs.
- Browser/device connects directly to Blogger. Main and this repository never relay video bytes.
- This repository may hold compatibility fixtures for host validation, Range/206, seek behavior and token cache isolation. It must not cache the media or player token.

## Not authorized for Testagram production

R2, B2, MinIO, Instabox VPS origins, Data Centre storage, Cloudflare Cache API, HLS/DASH proxying, P2P delivery, Go CDN edge/shield services and `media.testagram.site` are legacy/experimental infrastructure only. They must not be configured with Testagram media, production credentials, DNS routes or Worker bindings as part of this six-repository project.

## Privacy and lifecycle

Blogger public media cannot represent private or encrypted attachments. Main fails closed for private DMs, private communities and followers-only content. Main owns deletion/visibility synchronization and invalidates disposable references. This repository does not own durable replicas or deletion receipts.

A passing compatibility test is not proof of live Blogger upload, Android playback or production deployment.
