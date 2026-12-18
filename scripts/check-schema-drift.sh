#!/usr/bin/env bash
# Fails if appointments/schema.sql has changes that no migration covers.
set -euo pipefail

cd "$(dirname "$0")/../appointments"

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
cp -R migrations/. "$tmp"

# Diff into a copy: atlas exits 0 whether or not it writes a migration,
# so a new file is the signal, and the real directory is never touched.
atlas migrate diff --env local --dir "file://$tmp?format=golang-migrate" drift_check >/dev/null

new="$(comm -13 <(ls migrations) <(ls "$tmp") | grep '\.up\.sql$' || true)"
if [[ -n "$new" ]]; then
  echo "schema.sql has changes with no migration. Atlas would generate:" >&2
  cat "$tmp/$new" >&2
  echo "Run: cd appointments && atlas migrate diff --env local <name>" >&2
  exit 1
fi
echo "schema.sql and migrations/ are in sync."
