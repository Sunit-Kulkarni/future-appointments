# Getting started

## Prerequisites

| Tool | Version | Install |
| --- | --- | --- |
| Go | 1.27.4 or later | <https://go.dev/dl/> |
| Encore CLI | 2.0.6 or later | `brew install encoredev/tap/encore` (other platforms: <https://encore.dev/docs/install>) |

No Docker needed: the Encore v2 CLI runs Postgres itself.

## Run

```bash
encore run
```

Encore builds the `appointments` service, provisions its Postgres database and applies
[`appointments/migrations`](../appointments/migrations). It prints the app port (usually
<http://localhost:4000>) and the dev dashboard URL; `encore status` shows them again.

## Seed local data

```bash
encore exec go run ./appointments/cmd/seed
```

Loads 3 trainers, 10 users, Mon–Fri 08:00–17:00 availability and the historical
appointments. Safe to run again: existing rows are kept.

## Test and check

```bash
go test ./...   # unit tests
go vet ./...
```

## Inspect the database

```bash
encore postgres shell --database appointments
encore postgres reset --database appointments    # drop local data, then reseed
```
