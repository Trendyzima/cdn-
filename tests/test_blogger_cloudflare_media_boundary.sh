#!/usr/bin/env bash
set -euo pipefail
grep -Fq "Blogger is the only canonical binary host" docs/origin-storage-contract.md
grep -Fq "Cloudflare D1 stores media metadata and verified references only" docs/origin-storage-contract.md
grep -Fq "never relay video bytes" docs/origin-storage-contract.md
grep -Fq "no production byte-serving data plane" docs/NINE_REPOSITORY_MEDIA_LIFECYCLE.md
grep -Fq "Trendyzima/Testagram-data-centre-" docs/NINE_REPOSITORY_MEDIA_LIFECYCLE.md
echo "CDN compatibility repository media authority boundary: PASS"
