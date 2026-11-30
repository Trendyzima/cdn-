#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
helper="$root/scripts/require-media-smoke-config.sh"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

assert_missing_fails() {
  local name="$1"
  shift
  local summary="$tmp/$name.summary"
  local output="$tmp/$name.output"

  if env -i PATH="$PATH" GITHUB_STEP_SUMMARY="$summary" "$@" bash "$helper" >"$output" 2>&1; then
    echo "expected missing smoke configuration to fail: $name" >&2
    exit 1
  fi

  grep -Fq "NOT ARMED" "$summary"
  grep -Fq "No private-object authorization claim was made." "$summary"
  grep -Fq "::error::" "$output"
  if grep -Eiq 'sentinel-(email|password|object)' "$summary" "$output"; then
    echo "smoke configuration values were exposed: $name" >&2
    exit 1
  fi
}

assert_missing_fails all-missing
assert_missing_fails missing-object \
  MEDIA_SMOKE_EMAIL=sentinel-email@example.invalid \
  MEDIA_SMOKE_PASSWORD=sentinel-password

valid_output="$tmp/valid.output"
env -i PATH="$PATH" \
  MEDIA_SMOKE_EMAIL=sentinel-email@example.invalid \
  MEDIA_SMOKE_PASSWORD=sentinel-password \
  MEDIA_SMOKE_OBJECT_KEY=users/smoke-user/0123456789abcdef0123456789abcdef \
  bash "$helper" >"$valid_output" 2>&1
grep -Fq "configuration is present" "$valid_output"
if grep -Eiq 'sentinel-(email|password|object)' "$valid_output"; then
  echo "smoke configuration values were exposed by successful validation" >&2
  exit 1
fi

echo "Private media monitor configuration tests passed."
