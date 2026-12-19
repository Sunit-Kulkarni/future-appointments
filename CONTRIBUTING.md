# Contributing

How to set up, what to check before opening a pull request, and how to write commits.

## Set up

Follow [Getting started](docs/getting-started.md).

## Before a pull request

Run the checks CI runs; the [CI table](docs/development.md#ci) says what each catches.

```bash
gofmt -l .                       # prints nothing
go vet ./...
encore test
encore policy check
scripts/check-schema-drift.sh
scripts/smoke.sh                 # after go run ./edge/cmd/dev-keys and the seed
```

Add or update tests for behaviour you change, update the page in `docs/` that describes it, and add a line under `## [Unreleased]` in [`CHANGELOG.md`](CHANGELOG.md).

To change the schema, edit `appointments/schema.sql` and generate the migration; see [Database](docs/database.md#change-the-schema).

## Commits

- One logical change per commit.
- Subject in the imperative, at most 72 characters: "Reject bookings outside availability".
- Body says why, when it isn't obvious.
- Sign your commits (SSH or GPG); unsigned commits block the merge.

## Pull requests

Keep them small, and say in the description what changed and how you checked it. A pull request is squash-merged once Go checks and Encore checks pass and every review thread is resolved; the PR title becomes the commit subject on `main`.
