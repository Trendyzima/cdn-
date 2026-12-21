# Testagram CDN compatibility toolkit

> **Repository tag: `TESTAGRAM-CDN-COMPAT`** — compatibility specifications and regression fixtures only. This repository is not a deployed Testagram media service, CDN origin, proxy, cache, upload endpoint or storage authority.

## Canonical media architecture

Blogger is the canonical binary host for Testagram-authored public images and videos. Each member publishes through their own connected Blogger blog. The Main repository (`Trendyzima/blogger-and-GitHub-`) owns identity, authorization, upload orchestration, provider verification, media metadata, feeds and production delivery decisions.

The browser connects directly to verified Blogger CDN URLs for byte-range video playback. Web uses HTML5 video; Android uses ExoPlayer. If Blogger exposes only its opaque `video.g?token=...` player URL, clients preserve it and use Blogger's own player. The Main Worker is control-plane only and never relays video bytes.

## Nine-repository boundary

1. Main — sole product/runtime and Blogger media lifecycle authority.
2. Flutter — native client and playback; consumes Main's API.
3. API — schemas/OpenAPI/SDK contracts only.
4. Actions Rank — immutable source pins and CI only.
5. Federation — ActivityPub protocol primitives; verified public Blogger references only.
6. This repository — compatibility fixtures for Blogger-origin delivery only.\n7. `the-algorithm` — ranking research and offline evaluation only; no standalone runtime.\n8. `communitynotes` — notes/rating/scoring research; Main owns product records and authorization.\n\n`Trendyzima/Testagram-backend-` is repository nine and a temporary migration source for the owner-reported Instabox workload; it is not a target runtime. `Trendyzima/Testagram-data-centre-` remains supporting/legacy pending reconciliation.

7. `Trendyzima/the-algorithm` — ranking research/offline evaluation only.\n8. `Trendyzima/communitynotes` — community-note research/evaluation; Main owns records.\n9. `Trendyzima/Testagram-backend-` — existing backend migration source; not a target runtime.\n\n## What this repository may validate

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
