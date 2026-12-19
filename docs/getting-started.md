# Getting started

How to install the tools, run the service locally, load sample data, sign in and run the tests.

## Prerequisites

| Tool | Version |
| --- | --- |
| [Go](https://go.dev/dl/) | 1.27.5+ |
| [Encore CLI](https://encore.dev/docs/install) | 2.0.6+ (`brew install encoredev/tap/encore`) |

Docker is not required.

## Run

```bash
encore run
```

Provisions Postgres, applies [migrations](../appointments/migrations) and serves the API. `encore status` shows the URLs.

## Seed

```bash
encore exec go run ./appointments/cmd/seed
```

Loads trainers, users, availability and sample appointments. Safe to rerun.

## Sign in

```bash
go run ./edge/cmd/dev-keys                                   # once per machine
TOKEN=$(encore exec go run ./edge/cmd/mint-token --user 1)
```

Creates this machine's signing key and a token for user 1. Send API requests to the `edge` gateway with `Authorization: Bearer $TOKEN`; see [API](api.md) and [Security](security.md).

## Test

```bash
encore test
go vet ./...
```

See [Development](development.md) for the seed fixture and adding tests.

## Database

```bash
encore postgres shell --database appointments
encore postgres reset --database appointments
```

To change the schema, see [Database](database.md).
