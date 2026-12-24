> **CURRENT BOUNDARY CLARIFICATION:** The legacy Go CDN and `media.testagram.site` route remain retired. The current CDN repository role is Blogger delivery compatibility and tests only; temporary VPS ingestion/staging is separately bounded and never becomes a public media origin. See [NINE_REPOSITORY_MEDIA_LIFECYCLE.md](NINE_REPOSITORY_MEDIA_LIFECYCLE.md).

# Testagram media integration — Blogger canonical path

## Canonical data path

1. Flutter/web send media lifecycle requests to the Main Cloudflare Worker.
2. Main validates the authenticated Testagram member and their own connected, writable Blogger blog.
3. Images are sent through the member-authorized Gmail API Mail2Blogger flow. Main reconciles the exact draft marker and verifies the Blogger-hosted image.
4. Videos are prepared as metadata-only Blogger drafts. The member uploads the binary in Blogger's native editor. Main synchronizes the exact post and verifies the native player/direct media reference.
5. Cloudflare D1 stores owner/blog/post IDs, lifecycle state, MIME type, dimensions, fingerprints and verified Blogger references only. It never stores media bytes.
6. Web HTML5 and Android ExoPlayer play direct Blogger CDN URLs only after Main confirms byte-range support. If only a tokenized Blogger player URL exists, clients preserve it and render Blogger's native player.

## Main runtime authority

`blogger-and-GitHub-` is the only production product API and media lifecycle authority. Flutter is a client. `testagram-api` owns contracts only. `actions-rank` owns CI only. `federation` exports public verified references only. This repository is compatibility tests only.

## CDN compatibility tests

This repository may test:
- Blogger CDN host validation and HTTPS-only URLs;
- byte-range/206 responses and seeking;
- content-type and media signature consistency;
- exact preservation of opaque `video.g?token=...` URLs;
- `Cache-Control: no-store` for token-bearing player references;
- absence of Worker/CDN video-byte proxying;
- privacy and visibility denial behavior.

It must not receive, cache, store, proxy, transcode or re-host Testagram media bytes.

## Retired/experimental infrastructure

The Go CDN, `media.testagram.site` route, HLS/DASH byte proxy, shield/origin chain, R2/B2/MinIO/Instabox storage, P2P delivery and TV playback grants are not part of the authorized Testagram product path. Existing source code is retained only as legacy/experimental material; do not deploy or connect it to production.

## Privacy and visibility

Blogger media is public-origin. Do not use it for private messages, encrypted conversations, private communities or followers-only posts. Main must fail closed. Federation must not export restricted media. A hidden URL or a cache key is not access control.
