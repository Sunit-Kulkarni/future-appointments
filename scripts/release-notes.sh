#!/usr/bin/env bash
# Prints the CHANGELOG.md section for a version, e.g. scripts/release-notes.sh 2.0.0.
# Fails if the section is missing or empty.
set -euo pipefail

cd "$(dirname "$0")/.."
version="${1:?usage: $0 <version>}"

notes="$(awk -v head="## [$version]" '
  index($0, head) == 1 { found = 1; next }
  found && /^## \[/ { exit }
  found && !started && /^[[:space:]]*$/ { next }
  found && !/^\[[^]]+\]: / { started = 1; print }
' CHANGELOG.md)"

# Release pages resolve relative links against /releases/tag/, so make them absolute.
if [[ -n "${GITHUB_REPOSITORY:-}" ]]; then
  notes="$(sed -E "s#\]\(([^)#:/][^)#:]*)([)#])#](https://github.com/$GITHUB_REPOSITORY/blob/v$version/\1\2#g" <<<"$notes")"
fi

if [[ -z "${notes//[[:space:]]/}" ]]; then
  echo "CHANGELOG.md has no notes for $version" >&2
  exit 1
fi
printf '%s\n' "$notes"
