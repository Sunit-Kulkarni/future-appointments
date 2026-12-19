#!/usr/bin/env bash
# Smoke-tests a fresh app instance through the edge gateway with encore check.
# Needs seeded data and this machine's signing key (see docs/security.md).
set -euo pipefail

cd "$(dirname "$0")/.."

token="$(encore exec go run ./edge/cmd/mint-token --user 1 --ttl 5m 2>/dev/null | tail -n 1)"
if [[ "$token" != *.*.* ]]; then
  echo "Could not mint a token. Run: go run ./edge/cmd/dev-keys" >&2
  exit 1
fi

out="$(encore check 2>/dev/null <<SPEC
curl /health
curl /trainers/1/appointments --no-fail -s -o /dev/null -w "without token: %{http_code}\n"
curl /trainers/1/appointments -s -o /dev/null -w "with token: %{http_code}\n" -H "Authorization: Bearer $token"
curl "/trainers/1/slots?starts_at=2030-01-07T16:00:00Z&ends_at=2030-01-07T17:00:00Z" -s -o /dev/null -w "slots with token: %{http_code}\n" -H "Authorization: Bearer $token"
SPEC
)" || { echo "$out"; exit 1; }

echo "$out" | grep -E '^(without token|with token|slots with token):'
if ! grep -q '^without token: 401$' <<<"$out"; then
  echo "expected 401 without a token" >&2
  exit 1
fi
echo "smoke test passed"
