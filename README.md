# Testagram CDN compatibility toolkit

> **Repository tag: `TESTAGRAM-CDN-COMPAT`** — compatibility specifications and regression fixtures only. This repository is not a deployed Testagram media service, CDN origin, proxy, cache, upload endpoint or storage authority.

## Canonical media architecture

Blogger is the canonical binary host for Testagram-authored public images and videos. Each member publishes through their own connected Blogger blog. The Main repository (`Trendyzima/blogger-and-GitHub-`) owns identity, authorization, upload orchestration, provider verification, media metadata, feeds and production delivery decisions.

The browser connects directly to verified Blogger CDN URLs for byte-range video playback. Web uses HTML5 video; Android uses ExoPlayer. If Blogger exposes only its opaque `video.g?token=...` player URL, clients preserve it and use Blogger's own player. The Main Worker is control-plane only and never relays video bytes.

## Nine-repository boundary

1. Main — sole product/runtime, Cloudflare Worker/Pages/D1 and Blogger media lifecycle authority.
2. Flutter — native client and playback; consumes Main APIs.
3. API — schemas/OpenAPI/SDK contracts only.
4. Actions Rank — GitHub Actions orchestration and offline evaluation only.
5. Federation — ActivityPub protocol primitives; Main owns production federation endpoints and state.
6. This repository — Blogger-origin compatibility fixtures only.
7. `the-algorithm` — ranking research and offline evaluation only.
8. `communitynotes` — contextual notes/evaluation; Main owns product records.
9. `Trendyzima/Testagram-backend-` — source for the optional, tightly bounded VPS Blogger video-feed metadata ingestion worker; historical Go/PostgreSQL/Compose stack is not a second product backend.

`Trendyzima/Testagram-data-centre-` remains supporting/legacy, not a competing runtime. The VPS is not a CDN, media origin, byte proxy, cache, playback server, HLS/DASH packager or federation runtime. It may stage short-lived metadata manifests only (four-hour maximum TTL); Blogger remains the durable binary host and clients play directly from the member's Blogger origin. The platform must continue to serve verified feeds and federation when the VPS is offline.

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
