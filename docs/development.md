# Development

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
	ctx := encoretest.Begin(t) // this test's seeded database

	rec := book(t, ctx, 1, 1, at(futureWeekday(t), 9, 0))
	got := decode[Appointment](t, rec, http.StatusOK)
	// assert on got
}
```

Helpers in `fixtures_test.go`:

| Helper | Use |
| --- | --- |
| `serve` | Send a request through the service's mux. |
| `book` | Book a 30-minute slot. |
| `decode[T]` | Check the status and decode the JSON body. |
| `wantError` | Check an error's status and code; returns the message. |
| `futureWeekday`, `futureWeekend`, `at` | Build future dates in the trainers' Pacific zone. |

Pass `ctx` from `Begin` to every request. To start from an empty database, use `encoretest.Begin(t, encoretest.WithoutFixture())`.

## Agent setup

The repo ships Encore's [agent setup](https://encore.dev/docs/ai-integration):

| Piece | Where | Action |
| --- | --- | --- |
| Rules | `.claude/CLAUDE.md`, `.cursor/rules/encore.mdc` | None. Regenerate with `encore llm-rules init --llm-rules claudecode --llm-rules cursor --lang go --force`. |
| MCP server | `.mcp.json`, `.cursor/mcp.json` | Approve the `encore` server when prompted. |
| Skills (Claude Code) | `.claude/settings.json` | Run `claude plugin install encore-skills@encore-skills --scope project` once. |
| Skills (other agents) | — | Run `npx -y skills add encoredev/skills`. |
