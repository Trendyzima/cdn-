#!/usr/bin/env bash
set -euo pipefail

required=(MEDIA_SMOKE_EMAIL MEDIA_SMOKE_PASSWORD MEDIA_SMOKE_OBJECT_KEY)
missing=()

for name in "${required[@]}"; do
  if [[ -z "${!name:-}" ]]; then
    missing+=("$name")
  fi
done

if (("${#missing[@]}" > 0)); then
  message="Private media contract monitor is not armed; missing required configuration: ${missing[*]}."
  if [[ -n "${GITHUB_STEP_SUMMARY:-}" ]]; then
    {
      echo "## Testagram media production contract"
      echo "- Result: NOT ARMED — required configuration is missing"
      echo "- Missing configuration names: ${missing[*]}"
      echo "- No private-object authorization claim was made."
    } >> "$GITHUB_STEP_SUMMARY"
  fi
  echo "::error::$message" >&2
  exit 1
fi

echo "Private media contract monitor configuration is present."
