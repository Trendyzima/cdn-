# Six-repository CDN repository boundary

For the owner-directed six-repository architecture, this repository is compatibility tooling only; it is not a deployed Testagram media service.

Blogger is the canonical binary host for Testagram-authored public images and videos. The Main Worker validates ownership and provider state, stores metadata only, and returns verified Blogger media references. Browsers use Blogger's own CDN/player directly.

This repository may contain parsers, URL validation, browser-delivery fixtures, range/seek compatibility tests and regression tests for Blogger-hosted media. It must not be deployed as a public CDN, origin, proxy, cache, upload endpoint, storage node, HLS transcoder, private-media relay or independent media authority. Do not configure a VPS, object store, Data Centre, storage provider or origin credentials for this six-repository workstream.

Do not rewrite Blogger video URLs, strip opaque Blogger player tokens, proxy video bytes, or cache token-bearing native player responses. Main owns authorization and visibility. Blogger owns the public media bytes. The browser connects directly to Blogger.

Private attachments are not routed through public Blogger media. No public URL is an authorization mechanism. If a future private-media provider is proposed, it requires a separate explicit architecture approval and is outside this canonical public Blogger media pipeline.


## Blogger onboarding boundary

The CDN compatibility tooling is not involved in Testagram signup, Google OAuth, Blogger authorization, account discovery, inbox notifications or synchronization. Those operations remain exclusively in Main. This repository must not add an OAuth callback, token store, account database or Blogger API client.
