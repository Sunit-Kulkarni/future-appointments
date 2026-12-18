# Getting started

## Prerequisites

| Tool | Version |
| --- | --- |
| [Go](https://go.dev/dl/) | 1.27.4+ |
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
