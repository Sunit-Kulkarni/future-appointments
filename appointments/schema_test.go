package main

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"sdk.encore.dev/v2/encoretest"
)

func TestMigrations_LatestApplied(t *testing.T) {
	t.Parallel()
	ctx := encoretest.Begin(t)

	var version int64
	var dirty bool
	if err := appointmentsDB.QueryRow(ctx, `SELECT version, dirty FROM schema_migrations`).Scan(&version, &dirty); err != nil {
		t.Fatal(err)
	}
	if want := latestMigration(t); version != want || dirty {
		t.Errorf("schema_migrations = %d (dirty %v), want %d", version, dirty, want)
	}
}

func TestMigrations_RedundantIndexDropped(t *testing.T) {
	t.Parallel()
	ctx := encoretest.Begin(t)

	var n int
	if err := appointmentsDB.QueryRow(ctx,
		`SELECT count(*) FROM pg_indexes WHERE indexname = 'appointments_trainer_range_idx'`,
	).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Error("appointments_trainer_range_idx still exists")
	}
}

// latestMigration returns the highest version among migrations/*.up.sql.
func latestMigration(t *testing.T) int64 {
	t.Helper()
	entries, err := os.ReadDir("migrations")
	if err != nil {
		t.Fatal(err)
	}
	var latest int64
	for _, e := range entries {
		version, _, ok := strings.Cut(e.Name(), "_")
		if !ok || !strings.HasSuffix(e.Name(), ".up.sql") {
			continue
		}
		v, err := strconv.ParseInt(version, 10, 64)
		if err != nil {
			t.Fatalf("migration %s: %v", e.Name(), err)
		}
		latest = max(latest, v)
	}
	return latest
}
