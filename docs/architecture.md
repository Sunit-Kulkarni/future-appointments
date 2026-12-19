# Architecture

How the service is put together: its services and layout, how it handles time, how it finds free slots, why booking needs no locks, and what changed from v1.

## Services

```text
client ──▶ edge (gateway: verifies the token) ──▶ appointments (handlers) ──▶ Postgres
```

| Service | Role |
| --- | --- |
| `edge` | The only public entry point. Authenticates requests and routes them to `appointments`. See [Security](security.md). |
| `appointments` | Serves the three endpoints on plain `net/http`, and owns the `appointments` database. See [API](api.md). |

## Layout

| Path | Holds |
| --- | --- |
| `appointments/` | Handlers (`book.go`, `slots.go`, `list.go`), slot logic (`scheduling.go`), database declaration (`db.go`) |
| `appointments/store/` | Hand-written SQL queries |
| `appointments/schema.sql`, `migrations/` | Desired schema and the migrations generated from it. See [Database](database.md). |
| `appointments/cmd/seed/` | Local seed data |
| `edge/`, `edge/auth/` | Gateway middleware and token verification |
| `systest/` | End-to-end tests through the gateway |
| `deploy/`, `scripts/` | Self-hosting, smoke and drift checks. See [Deployment](deployment.md). |

## Time handling

Business-hour checks happen in the trainer's timezone; storage is UTC.

1. Appointment times are `TIMESTAMPTZ`, so Postgres stores the instant. Availability hours are wall-clock `TIME`, read in the trainer's zone.
2. Requests keep whatever offset the client sent. Before any hour, minute or weekday check, the time is converted with `t.In(loc)`, where `loc` is the trainer's zone.
3. Zones come from `time.LoadLocation` (IANA), never fixed offsets, which don't know about DST.
4. Slots are built in local time with `time.Date(..., loc)`. Building in UTC and converting gives wrong times on DST change days.
5. `time/tzdata` is embedded, so zones load in minimal container images.
6. The trainer's zone decides business hours. The slots endpoint's optional `timezone` parameter only changes how times are displayed.

## Free slots

Each availability row is one working window on a weekday, stored as wall-clock `TIME` values read in the trainer's zone; `NULL` times mean a day off. A weekday can have several rows, such as either side of a lunch break.

Every appointment is 30 minutes and starts on :00 or :30, so a slot can only clash with a booking that starts at the same instant. [`generateSlots`](../appointments/scheduling.go) uses that:

1. Load the trainer's availability and the bookings in the requested range.
2. Put each booking's start time in a set.
3. Walk each day in the range, emitting 30-minute slots inside each availability block.
4. Keep a slot if it lies within the range, starts in the future, and its start isn't in the set.

That is one pass with an O(1) lookup per slot, instead of checking every slot against every booking.

## Booking and concurrency

A unique index on `(trainer_id, starts_at)` is the conflict check. Booking validates the request, then runs one `INSERT`: no read-then-write, no transaction, no lock. When two requests race for the same slot, Postgres accepts one and rejects the other with a unique violation, which the handler returns as `409 already_exists`.

### If appointment lengths vary

Different lengths break the "same start" rule: a 60-minute booking at 9:00 clashes with a 30-minute one at 9:30. The change would be:

1. Replace the unique index with an exclusion constraint: `EXCLUDE USING gist (trainer_id WITH =, tstzrange(starts_at, ends_at, '[)') WITH &&)`. It needs the `btree_gist` extension (`CREATE EXTENSION btree_gist`), which Atlas manages only when logged in. Postgres then rejects overlapping bookings atomically, reporting `23P01`; handle it like the unique violation.
2. Replace the fixed 30-minute check in `book.go` with the allowed lengths, which is product policy and stays in code.
3. In slot generation, mark every 30-minute cell a booking covers, not just its start.

## What changed from v1

v1 is tagged [`v1-final`](https://github.com/Sunit-Kulkarni/future-appointments/tree/v1-final).

| Area | v1 | v2 |
| --- | --- | --- |
| Framework | Encore v1 (`encore.dev` v1.52.1) API framework | Encore v2 Go SDK (`sdk.encore.dev/v2`) on plain `net/http` |
| Auth | None; the caller sent `user_id` in the body | `edge` gateway verifies JWTs; handlers read the user from Request Context |
| Data access | sqlc-generated code | Hand-written queries in `appointments/store` |
| Schema | Hand-written migrations | `schema.sql` as source of truth, migrations generated with Atlas, drift check |
| Seed | Service `init()` at startup | `cmd/seed`, run on demand; tests use a fixture |
| Errors | Some wrong status codes | Codes fixed and listed in [API](api.md#errors) |
| Data policies | None | Database tagged PHI; three policies checked in CI |
| CI | None | Tests, policy check, smoke check, schema drift, govulncheck |
| Deployment | Not covered | Self-hosted container images ([Deployment](deployment.md)) |
