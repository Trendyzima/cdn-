# Blogger and Fediverse CDN conformance

This repository is a compatibility test organ, not a media proxy or origin. The platform must preserve the member's canonical Blogger media URL from Main's verified record through browser playback and ActivityPub serialization.

## Required behavior

- Blogger is the canonical binary host for each member's own published media.
- Main alone verifies blog ownership, publication state, public visibility, moderation and whether a media reference may be federated.
- CDN conformance validates URL shape and delivery behavior; it never downloads, rewrites, stores, proxies or republishes media bytes.
- Direct Blogger CDN URLs retain their exact URL, query, path and host. A tokenized `www.blogger.com/video.g` URL is an opaque player reference: preserve it byte-for-byte, do not strip/reorder query values, do not cache it, and do not replace Blogger's player.
- ActivityPub attachments retain source attribution and the exact canonical external URL. Do not invent a second `contentUrl`, proxy URL, thumbnail origin or local media URL.
- Federation exports only Main-authorized public activities. Private, followers-only, encrypted, deleted, moderated or otherwise non-public media must not be made public by CDN or federation helpers.
- Remote ActivityPub media URLs are untrusted input. Federation's Main-owned fetch pipeline must independently apply SSRF, redirect, DNS-rebinding, size and content-type protections; this CDN package does not fetch remote media.

## Test coverage added

The `internal/compat` package validates HTTPS-only Blogger media references, exact approved host boundaries, safe ports, absence of URL credentials/fragments, opaque player-token presence, exact URL preservation, and HTTPS actor attribution. It classifies tokenized Blogger player URLs as non-cacheable.

This is deliberately a narrow allowlist. If Blogger changes its documented media hostnames, add a reviewed fixture and update the allowlist; do not broaden to all `googleusercontent.com` or arbitrary suffix matches.

## Cross-repository acceptance

1. Main resolves a media reference from the connected member's own Blogger blog and verifies ownership/public visibility.
2. CDN conformance accepts only supported Blogger media hosts and preserves the URL exactly.
3. Browser playback uses the canonical Blogger URL; byte-range tests validate the real provider response where available.
4. Federation serializes the same canonical URL and source attribution into the ActivityPub attachment without copying bytes.
5. A remote receiver can dereference public media directly from Blogger. No CDN proxy, VPS URL, Worker byte relay or temporary ingestion URL appears in the ActivityPub object.
6. Revocation/deletion/visibility changes are enforced by Main before future feed/federation publication; cached metadata never overrides authorization.

Local checks: `go test ./...`. These unit tests do not substitute for live Blogger provider playback or Mastodon/Misskey interoperability tests.
