# Deployment

How to build the service as container images and run them against your own Postgres, with no Encore Platform involved.

Day-to-day development doesn't need Docker (`encore run` runs Postgres itself). Docker is needed only to run the images.

## Run it locally

Requires Docker with Compose, `jq` and `openssl`, plus this machine's signing key (`go run ./edge/cmd/dev-keys`, once; see [Security](security.md)).

```bash
scripts/self-host.sh          # build, configure and start; the edge listens on http://127.0.0.1:8080
scripts/self-host.sh check    # health, 401 without a token, then list, slots and book with one
scripts/self-host.sh down     # stop and delete the database
```

[`deploy/compose.yaml`](../deploy/compose.yaml) starts, in order: Postgres, the migrations, the seed (`appointments/cmd/seed/fixtures.sql`, on an empty database only), `appointments`, then `edge`. Only `edge` is published. Each checkout gets its own Compose project, `appointments-<directory>-<path hash>`. If `.self-host/.env` is lost, `up` refuses to start until you restore it or run `down`.

## What the script does

| Step | Command | Output in `.self-host/` |
| --- | --- | --- |
| 1. Build one image per service | `encore build docker --tag 'appointments-{name}:local' --metadata-out .self-host/build-meta` | `build-meta/` (incl. `migrations/appointments/`) |
| 2. Generate the infra configs | `encore build infracfg .self-host/build-meta --output '.self-host/infra.{image}.json' --env-type production` | `infra.edge.json`, `infra.appointments.json` |
| 3. Fill them in | Add `sql_servers` to the appointments config; copy `jwks` from `edge/auth.user.config.toml` into the edge config | same files |
| 4. Generate credentials, once | Random `DB_PASSWORD` and `SERVICE_AUTH_KEY` | `.env` |
| 5. Start the stack and wait until healthy | `docker compose -p appointments-<directory>-<path hash> -f deploy/compose.yaml --env-file .self-host/.env up -d --wait edge` | — |

`.self-host/` is gitignored. [`deploy/infra.edge.example.json`](../deploy/infra.edge.example.json) and [`deploy/infra.appointments.example.json`](../deploy/infra.appointments.example.json) show the filled-in configs without credentials.

## How the images are configured

- The images hold no configuration. Each container reads its config from `ENCORE_INFRA_CONFIG_PATH`, plus the variables its `$env` entries name.
- `edge` needs `ENCORE_SERVICE_AUTH_KEY`. `appointments` also needs `DB_PASSWORD`.
- Calls from `edge` to `appointments` are signed with `ENCORE_SERVICE_AUTH_KEY`; `appointments` refuses unsigned calls.
- The images don't run migrations. Apply `build-meta/migrations/appointments/` with [golang-migrate](https://github.com/golang-migrate/migrate) before starting a new image; the `migrate` service does this.
- `GET /__encore/healthz` returns 200 once a container is ready.
