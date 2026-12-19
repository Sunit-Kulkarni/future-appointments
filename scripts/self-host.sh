#!/usr/bin/env bash
# Builds the Encore images and runs them against local Postgres with Docker Compose.
# Usage: scripts/self-host.sh [up|check|down]   (see docs/deployment.md)
set -euo pipefail

cd "$(dirname "$0")/.."
out=.self-host
# One stack per checkout; .env stays authoritative over exported variables.
project="appointments-$(basename "$PWD" | tr '[:upper:]' '[:lower:]' | tr -cs 'a-z0-9' '-' | sed 's/-*$//')"
project="$project-$(printf '%s' "$PWD" | cksum | cut -c1-6)"
compose=(env -u DB_PASSWORD -u SERVICE_AUTH_KEY
  docker compose -p "$project" -f deploy/compose.yaml --env-file "$out/.env")
base=http://127.0.0.1:8080

up() {
  local jwks
  jwks="$(sed -n "s/^jwks = '\(.*\)'$/\1/p" edge/auth.user.config.toml 2>/dev/null || true)"
  if [[ -z "$jwks" ]]; then
    echo "No local key set. Run: go run ./edge/cmd/dev-keys" >&2
    exit 1
  fi
  if [[ ! -f "$out/.env" ]] && docker volume inspect "${project}_db" >/dev/null 2>&1; then
    echo "Volume ${project}_db exists but $out/.env, which holds its password, is gone." >&2
    echo "Restore $out/.env, or delete the old database with: $0 down" >&2
    exit 1
  fi

  mkdir -p "$out"
  rm -rf "$out/build-meta"
  encore build docker --tag 'appointments-{name}:local' --metadata-out "$out/build-meta"
  encore build infracfg "$out/build-meta" --output "$out/infra.{image}.json" --env-type production

  jq '.sql_servers = [{
        host: "db:5432",
        tls_config: {disabled: true},
        databases: {appointments: {username: "appointments", password: {"$env": "DB_PASSWORD"}}}
      }]' "$out/infra.appointments.json" >"$out/tmp.json"
  mv "$out/tmp.json" "$out/infra.appointments.json"

  jq --arg jwks "$jwks" '(.app_configs[] | select(.name == "auth") | .value.jwks) = $jwks' \
    "$out/infra.edge.json" >"$out/tmp.json"
  mv "$out/tmp.json" "$out/infra.edge.json"

  if [[ ! -f "$out/.env" ]]; then
    local db_password service_key
    db_password="$(openssl rand -hex 24)"
    service_key="$(openssl rand -base64 32)"
    (umask 077 && printf 'DB_PASSWORD=%s\nSERVICE_AUTH_KEY=%s\n' "$db_password" "$service_key" >"$out/.env")
  fi

  "${compose[@]}" up -d --wait --force-recreate edge
  echo "Edge gateway: $base"
}

check() {
  local token code body
  token="$(encore exec go run ./edge/cmd/mint-token --user 1 --ttl 5m 2>/dev/null | tail -n 1)"
  body='{"trainer_id":1,"starts_at":"2030-01-07T16:00:00Z","ends_at":"2030-01-07T16:30:00Z"}'

  expect() {
    local want=$1 label=$2; shift 2
    code="$(curl -s -o /dev/null -w '%{http_code}' "$@")"
    printf '%-14s %s\n' "$label:" "$code"
    [[ "$code" == "$want" ]] || { echo "expected $want" >&2; exit 1; }
  }
  expect 200 healthz "$base/__encore/healthz"
  expect 401 "no token" "$base/trainers/1/appointments"
  expect 200 list -H "Authorization: Bearer $token" "$base/trainers/1/appointments"
  expect 200 slots -H "Authorization: Bearer $token" \
    "$base/trainers/1/slots?starts_at=2030-01-07T16:00:00Z&ends_at=2030-01-07T17:00:00Z"
  code="$(curl -s -o /dev/null -w '%{http_code}' -H "Authorization: Bearer $token" \
    -H 'Content-Type: application/json' -d "$body" "$base/appointments")"
  printf '%-14s %s\n' "book:" "$code"
  [[ "$code" == 200 || "$code" == 409 ]] || { echo "expected 200, or 409 if already booked" >&2; exit 1; }
  echo "self-hosted check passed"
}

down() {
  DB_PASSWORD=unused SERVICE_AUTH_KEY=unused docker compose -p "$project" -f deploy/compose.yaml down -v
}

cmd="${1:-up}"
case "$cmd" in
  up | check | down) "$cmd" ;;
  *) echo "usage: $0 [up|check|down]" >&2; exit 2 ;;
esac
