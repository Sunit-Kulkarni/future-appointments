# Development

How to run and write tests, the checks CI runs on every pull request, how to cut a release, and the setup for coding agents.

## Tests

```bash
encore test                              # all tests
encore test go test -v -run Book ./...   # with go test flags
```

`encore test` provisions the infrastructure the tests use. Each test gets its own migrated database, so tests run in parallel and need no cleanup.

### Seed fixture

[`fixtures_test.go`](../appointments/fixtures_test.go) defines the `appointments.seeded` fixture. It loads [`cmd/seed/fixtures.sql`](../appointments/cmd/seed/fixtures.sql) (trainers, users and availability, no appointments) once per test run, and every test starts from its own copy.

### Add a test

```go
func TestBook_Example(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t) // this test's seeded database, as user 1

	rec := book(t, ctx, 1, 2, at(futureWeekday(t), 9, 0)) // trainer 1, as user 2
	got := decode[Appointment](t, rec, http.StatusOK)
	// assert on got
}
```

Helpers in `fixtures_test.go`:

| Helper | Use |
| --- | --- |
| `signedIn` | Begin the test as user 1, as if the gateway had verified a token. |
| `asUser` | Switch a context to another user. |
| `serve` | Send a request through the service's mux. |
| `book` | Book a 30-minute slot as the given user. |
| `decode[T]` | Check the status and decode the JSON body. |
| `wantError` | Check an error's status and code; returns the message. |
| `futureWeekday`, `futureWeekend`, `at` | Build future dates in the trainers' Pacific zone. |

Pass the test's `ctx` to every request. A context from plain `encoretest.Begin(t)` has no user, so protected routes return `401`. To start from an empty database, use `encoretest.Begin(t, encoretest.WithoutFixture())`.

Gateway tests live in [`systest/`](../systest), which calls the `edge` gateway end to end.

## CI

[`ci.yml`](../.github/workflows/ci.yml) runs on every pull request and push to `main`, in two parallel jobs.

| Check | Catches | Run locally |
| --- | --- | --- |
| gofmt | Unformatted Go files | `gofmt -l .` |
| go vet | Suspicious Go constructs | `go vet ./...` |
| govulncheck | Known vulnerabilities reachable from our code, including in the Go version | `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` |
| Tests | Broken handlers, queries, migrations and gateway auth | `encore test` |
| Policy check | Code that breaks a policy in `encore.app.json` | `encore policy check` |
| Schema drift | `schema.sql` changes with no migration | `scripts/check-schema-drift.sh` |
| Smoke check | An app that doesn't build or boot, or endpoints that fail through the gateway | `scripts/smoke.sh` (after `dev-keys` and the seed) |

Dependabot updates Go modules and actions. The Encore, Atlas and govulncheck versions are pinned in `ci.yml`'s `env` and are bumped by hand; a new Encore version also needs its `.sha256`.

## Releases

Releases are GitHub Releases cut from `main` with a version tag; their notes come from [`CHANGELOG.md`](../CHANGELOG.md).

1. In a pull request, rename `## [Unreleased]` to `## [X.Y.Z] - <date>`, add a new empty `## [Unreleased]` above it, and update the compare links at the bottom. Merge it.
2. Tag that pull request's merge commit, not the tip of `main`, so a later merge can't ship without notes:

   ```bash
   git switch main && git pull
   git tag -a vX.Y.Z -m vX.Y.Z "$(gh pr view <PR number> --json mergeCommit --jq .mergeCommit.oid)"
   git push origin vX.Y.Z
   ```

[`release.yml`](../.github/workflows/release.yml) then checks the tag is on `main`, reruns CI, and publishes the release with that version's changelog section (`scripts/release-notes.sh X.Y.Z` shows it). Releases are immutable: a published release and its tag can't be changed, so fix mistakes with a new version. Only repository admins can create or delete `v*` tags, and no one can move one.

## Agent setup

The repo ships Encore's [agent setup](https://encore.dev/docs/ai-integration):

| Piece | Where | Action |
| --- | --- | --- |
| Rules | `.claude/CLAUDE.md`, `.cursor/rules/encore.mdc` | None. Regenerate with `encore llm-rules init --llm-rules claudecode --llm-rules cursor --lang go --force`. |
| MCP server | `.mcp.json`, `.cursor/mcp.json` | Approve the `encore` server when prompted. |
| Skills (Claude Code) | `.claude/settings.json` | Run `claude plugin install encore-skills@encore-skills --scope project` once. |
| Skills (other agents) | — | Run `npx -y skills add encoredev/skills`. |
