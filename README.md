# Future Appointments

A Go service for booking 30-minute sessions with personal trainers. It lists a trainer's free slots, books them and lists bookings, checking each trainer's working hours in their own timezone. It runs on the [Encore](https://encore.dev) v2 SDK behind an authenticating gateway.

Built as a Staff Backend take-home for [Future](https://future.co/).

## Quickstart

Requires [Go](https://go.dev/dl/) 1.27.5+ and the [Encore CLI](https://encore.dev/docs/install) 2.0.6+. Docker is not needed.

```bash
go run ./edge/cmd/dev-keys     # once per machine: a local signing key
encore run                     # leave running; use a second terminal below
```

```bash
encore exec go run ./appointments/cmd/seed
TOKEN=$(encore exec go run ./edge/cmd/mint-token --user 1)
curl -H "Authorization: Bearer $TOKEN" \
  "http://edge.localhost:4000/trainers/1/slots?starts_at=2030-01-07T16:00:00Z&ends_at=2030-01-07T17:00:00Z"
```

## Documentation

| Page | Covers |
| --- | --- |
| [Getting started](docs/getting-started.md) | Prerequisites, run, seed, sign in, test |
| [API](docs/api.md) | Endpoints, auth header, examples, errors |
| [Architecture](docs/architecture.md) | Services, time handling, slot algorithm, concurrency, changes from v1 |
| [Database](docs/database.md) | Tables and how to change the schema |
| [Security](docs/security.md) | Auth model, data policies, the stub |
| [Development](docs/development.md) | Tests, fixtures, CI checks |
| [Deployment](docs/deployment.md) | Self-hosted container images |
| [Limitations](docs/limitations.md) | What isn't built or deployed |

[Contributing](CONTRIBUTING.md) · [Security policy](SECURITY.md) · [Changelog](CHANGELOG.md)

## License

[MIT](LICENSE). The Encore v1 version is tagged [`v1-final`](https://github.com/Sunit-Kulkarni/future-appointments/tree/v1-final).
