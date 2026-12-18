package appointments

import (
	"context"
	"testing"
	"time"

	"encore.app/appointments/db"

	"encore.dev/et"
	"encore.dev/storage/sqldb"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newTestService gives the calling test its own fully-migrated database
// (et.NewTestDatabase), loads the static fixtures (trainers/users/
// availability) into it, and mocks the appointments service to query that
// database. Every handler test calls this first, so tests never share
// appointment state and need no truncation step.
//
// The package init() seed is skipped in test mode (see appointments.go)
// so nothing races against this setup.
func newTestService(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	testDB, err := et.NewTestDatabase(ctx, "appointments")
	if err != nil {
		t.Fatalf("create test database: %v", err)
	}
	if _, err := testDB.Exec(ctx, fixturesSQL); err != nil {
		t.Fatalf("load fixtures into test db: %v", err)
	}
	testQuerier := db.New(sqldb.Driver[*pgxpool.Pool](testDB))
	et.MockService("appointments", &Service{querier: testQuerier})
}

// futureWeekday returns the next future Monday-Friday calendar date in PT
// at midnight. Tests use this to build deterministic, future-dated inputs
// without depending on the wall clock.
func futureWeekday(t *testing.T) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}
	// Anchor 60 days out so even tests that book multiple slots stay future.
	d := time.Now().In(loc).AddDate(0, 0, 60)
	for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		d = d.AddDate(0, 0, 1)
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
}

// futureWeekend returns the next future Saturday in PT at midnight.
func futureWeekend(t *testing.T) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatalf("LoadLocation: %v", err)
	}
	d := time.Now().In(loc).AddDate(0, 0, 60)
	for d.Weekday() != time.Saturday {
		d = d.AddDate(0, 0, 1)
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
}
