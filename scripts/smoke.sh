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

# A Monday 16:00Z (08:00 or 09:00 Pacific) some weeks out, so reruns don't collide.
iso() { date -u -d "@$1" +%FT%TZ 2>/dev/null || date -u -r "$1" +%FT%TZ; }
start=$((1925481600 + ($(date +%s) / 60 % 2600) * 604800))
body="{\"trainer_id\":1,\"starts_at\":\"$(iso "$start")\",\"ends_at\":\"$(iso $((start + 1800)))\"}"

out="$(encore check 2>/dev/null <<SPEC
curl /health
curl /trainers/1/appointments --no-fail -s -o /dev/null -w "without token: %{http_code}\n"
curl /trainers/1/appointments -s -o /dev/null -w "with token: %{http_code}\n" -H "Authorization: Bearer $token"
curl "/trainers/1/slots?starts_at=2030-01-07T16:00:00Z&ends_at=2030-01-07T17:00:00Z" -s -o /dev/null -w "slots with token: %{http_code}\n" -H "Authorization: Bearer $token"
curl /appointments -X POST -s -o /dev/null -w "book with token: %{http_code}\n" -H "Authorization: Bearer $token" -H "Content-Type: application/json" -d '$body'
SPEC
)" || { echo "$out"; exit 1; }

echo "$out" | grep -E '^(without token|with token|slots with token|book with token):'
if ! grep -q '^without token: 401$' <<<"$out"; then
  echo "expected 401 without a token" >&2
  exit 1
fi
echo "smoke test passed"
