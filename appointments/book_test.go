package main

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestBook_HappyPath(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	start := at(futureWeekday(t), 9, 0)

	got := decode[Appointment](t, book(t, ctx, 1, 1, start), http.StatusOK)
	if got.ID == 0 || got.TrainerID != 1 || got.UserID != 1 {
		t.Errorf("unexpected response: %+v", got)
	}
	if got.Timezone != "America/Los_Angeles" {
		t.Errorf("timezone = %q, want America/Los_Angeles", got.Timezone)
	}
	if got.StartsAt != start.Format(time.RFC3339) {
		t.Errorf("starts_at = %q, want %q", got.StartsAt, start.Format(time.RFC3339))
	}
}

func TestBook_DuplicateReturnsAlreadyExists(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	start := at(futureWeekday(t), 10, 0)

	decode[Appointment](t, book(t, ctx, 1, 1, start), http.StatusOK)
	wantError(t, book(t, ctx, 1, 1, start), http.StatusConflict, "already_exists")
}

func TestBook_UnknownTrainerReturnsNotFound(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	wantError(t, book(t, ctx, 9999, 1, at(futureWeekday(t), 9, 0)), http.StatusNotFound, "not_found")
}

func TestBook_UnknownUserReturnsNotFound(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	msg := wantError(t, book(t, ctx, 1, 9999, at(futureWeekday(t), 9, 0)), http.StatusNotFound, "not_found")
	if msg != "user not found" {
		t.Errorf("message = %q, want %q", msg, "user not found")
	}
}

func TestBook_Validation(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	mon := futureWeekday(t)
	sat := futureWeekend(t)
	past := mon.AddDate(-8, 0, 0)

	cases := []struct {
		name    string
		body    string
		wantMsg string // prefix
	}{
		{"weekend Saturday", bookBody(1, at(sat, 9, 0), at(sat, 9, 30)), "trainer is not available on Saturday"},
		{"before business hours", bookBody(1, at(mon, 7, 30), at(mon, 8, 0)), "requested time is outside trainer availability"},
		{"after business hours", bookBody(1, at(mon, 17, 0), at(mon, 17, 30)), "requested time is outside trainer availability"},
		{"duration 45 minutes", bookBody(1, at(mon, 11, 0), at(mon, 11, 45)), "appointment duration must be 30m0s, got 45m0s"},
		{"off-boundary :15", bookBody(1, at(mon, 9, 15), at(mon, 9, 45)), "starts_at must align to a :00 or :30 boundary"},
		{"in the past", bookBody(1, at(past, 9, 0), at(past, 9, 30)), "starts_at must be in the future"},
		{"missing trainer_id", bookBody(0, at(mon, 9, 0), at(mon, 9, 30)), "trainer_id is required"},
		{"zero starts_at", bookBody(1, time.Time{}, at(mon, 9, 30)), "starts_at and ends_at are required"},
		{"empty body", "", "decode request: request_body: missing request body"},
		{"malformed JSON", `{"trainer_id":1,`, "decode request: "},
		{"wrong field type", `{"trainer_id":"one"}`, "decode request: "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			msg := wantError(t, serve(ctx, "POST", "/appointments", c.body), http.StatusBadRequest, "invalid_argument")
			if !strings.HasPrefix(msg, c.wantMsg) {
				t.Errorf("message = %q, want prefix %q", msg, c.wantMsg)
			}
		})
	}
}
