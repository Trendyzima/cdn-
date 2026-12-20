# Blogger delivery compatibility at scale

This repository remains a compatibility toolkit, not a production media runtime or storage service.

## Scale constraints
- Public video bytes stream directly from verified Blogger CDN URLs to browser/native players with HTTP Range support.
- Opaque Blogger `video.g?token=` player URLs remain in Blogger's native player and are never placed in shared cache keys or public logs.
- Main performs control-plane authorization, owner verification and metadata only; this repository never proxies or re-hosts bytes.
- Cache public immutable references only when visibility and ownership are verified. Never cache member-private URLs, OAuth-bearing URLs or opaque player tokens.
- Compatibility tests cover 206/416 ranges, seek, interrupted streams, content-type mismatch, stale references, redirects, token preservation and cache isolation.
- Private messages and restricted media fail closed until a separate encrypted attachment system has complete recipient authorization and storage acceptance.

## Load testing
Use synthetic Blogger-like origins and deterministic fixtures to test concurrent range requests, slow origin, origin throttling, cache hit/miss and disconnect/retry. Report client throughput and origin request amplification. These tests do not establish Blogger provider quotas or production capacity.
