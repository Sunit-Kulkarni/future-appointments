# Database

The tables, and how to change the schema with Atlas.

One Postgres database, `appointments`, declared in [`db.go`](../appointments/db.go).

| Table | Holds |
| --- | --- |
| `trainers` | Trainers and their IANA timezone. |
| `users` | Users who book appointments. |
| `availability` | Each trainer's working hours per weekday; `NULL` times mean a day off. |
| `appointments` | Bookings. A unique index on `(trainer_id, starts_at)` prevents double booking. |

## Source of truth

[`appointments/schema.sql`](../appointments/schema.sql) is the desired schema. New migrations in `appointments/migrations/` are generated from it with [Atlas](https://atlasgo.io). Encore applies them when the database starts and in tests; `encore postgres version --database appointments` shows the applied version.

Never edit `schema.sql` without generating a migration, and never edit a migration that has been applied.

## Change the schema

Requires the [Atlas CLI](https://atlasgo.io/getting-started#step-1-install-atlas).

```bash
cd appointments
# 1. Edit schema.sql
atlas migrate diff --env local <change_name>   # 2. Generate the migration
cd ..
scripts/check-schema-drift.sh                   # 3. Confirm schema.sql and migrations/ agree
encore test                                     # 4. Tests run every migration on a fresh database
```

Commit `schema.sql` and the new files in `migrations/` together.

| File | Used by |
| --- | --- |
| `<version>_<name>.up.sql` | Encore applies these in version order. |
| `<version>_<name>.down.sql` | Atlas only; Encore ignores it. |
| `atlas.sum` | Atlas's checksum of the directory. After a hand edit to an unapplied migration, run `atlas migrate hash --env local`. |

`atlas.hcl` uses Encore's shadow database (empty, never migrated by Encore) to compute diffs, so no URL is needed.

Atlas works here without logging in. Logged out, it ignores views, functions, triggers and extensions; run `atlas login` before adding any.
