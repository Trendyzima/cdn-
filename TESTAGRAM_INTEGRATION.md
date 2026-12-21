# Testagram eight-repository integration

This repository provides media-delivery compatibility tooling only.

The eight-repository product architecture is Main (`blogger-and-GitHub-`), Flutter (`testagram-flutter-client-`), API (`testagram-api`), Actions Rank (`actions-rank`), Federation (`federation`), CDN compatibility (this repository), Algorithm (`the-algorithm`) and Community Notes (`communitynotes`).

Main owns the media lifecycle, member/blog ownership verification, visibility, metadata and public API. Each member's Blogger blog remains the canonical destination for Blogger-published public media. This repository supplies fixtures and tests for redirects, byte ranges, content types, cache isolation, authorization boundaries and provider URL behavior. It must not become a media origin, public bucket, byte proxy requirement, video-processing service, independent API or VPS runtime. Private/encrypted attachments must never be stored in public Blogger media.
