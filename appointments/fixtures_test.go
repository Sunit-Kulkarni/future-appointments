package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sdk.encore.dev/v2/encoretest"

	"encore.app/appointments/store"
)

//go:embed cmd/seed/fixtures.sql
var fixturesSQL string

// seeded has the seed's trainers, users and availability, and no appointments.
var seeded = encoretest.NewFixture("appointments.seeded", func(ctx context.Context) error {
	// The driver runs one statement per Exec.
	for stmt := range strings.SplitSeq(fixturesSQL, ";\n") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := appointmentsDB.Exec(ctx, stmt); err != nil {
			return err
		}
	}
	return nil
})

func init() {
	encoretest.UseFixture(seeded)
}

// serve sends a request through the service's mux.
func serve(ctx context.Context, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(ctx, method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	newMux(store.New(appointmentsDB.Write())).ServeHTTP(rec, req)
	return rec
}

// signedIn begins the test as user 1, as if the edge gateway had verified a token.
func signedIn(t *testing.T) context.Context {
	t.Helper()
	return asUser(encoretest.Begin(t), 1)
}

// asUser returns ctx with the caller set to userID.
func asUser(ctx context.Context, userID int32) context.Context {
	return currentUser.With(ctx, caller{ID: userID})
}

// book posts a 30-minute booking starting at start, as userID.
func book(t *testing.T, ctx context.Context, trainerID, userID int32, start time.Time) *httptest.ResponseRecorder {
	t.Helper()
	return serve(asUser(ctx, userID), "POST", "/appointments", bookBody(trainerID, start, start.Add(SlotDuration)))
}

// bookBody returns a booking request body. A zero time decodes as missing.
func bookBody(trainerID int32, start, end time.Time) string {
	b, _ := json.Marshal(BookParams{TrainerID: trainerID, StartsAt: start, EndsAt: end})
	return string(b)
}

// decode checks the status and decodes the JSON body into a T.
func decode[T any](t *testing.T, rec *httptest.ResponseRecorder, wantStatus int) T {
	t.Helper()
	var v T
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, wantStatus, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode body: %v; body: %s", err, rec.Body)
	}
	return v
}

// wantError checks the status and error code of an error response and returns its message.
func wantError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) string {
	t.Helper()
	got := decode[struct{ Code, Message string }](t, rec, wantStatus)
	if got.Code != wantCode {
		t.Errorf("code = %q, want %q; body: %s", got.Code, wantCode, rec.Body)
	}
	return got.Message
}

// futureWeekday returns midnight Pacific on a weekday about 60 days ahead.
func futureWeekday(t *testing.T) time.Time {
	t.Helper()
	return futureDay(t, func(d time.Weekday) bool { return d != time.Saturday && d != time.Sunday })
}

// futureWeekend returns midnight Pacific on a Saturday about 60 days ahead.
func futureWeekend(t *testing.T) time.Time {
	t.Helper()
	return futureDay(t, func(d time.Weekday) bool { return d == time.Saturday })
}

func futureDay(t *testing.T, ok func(time.Weekday) bool) time.Time {
	t.Helper()
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		t.Fatal(err)
	}
	d := time.Now().In(loc).AddDate(0, 0, 60)
	for !ok(d.Weekday()) {
		d = d.AddDate(0, 0, 1)
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, loc)
}

// at returns hour:minute on day d, in d's location.
func at(d time.Time, hour, minute int) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, d.Location())
}
