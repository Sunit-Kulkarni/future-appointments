package main

import (
	"net/http"
	"testing"
	"time"

	"sdk.encore.dev/v2/encoretest"
)

func TestRequireUser_RejectsMissingUser(t *testing.T) {
	t.Parallel()
	ctx := encoretest.Begin(t) // no user: as if the gateway was skipped
	start := at(futureWeekday(t), 9, 0)

	cases := []struct {
		name, method, target, body string
	}{
		{"slots", "GET", "/trainers/1/slots?starts_at=" + start.Format(time.RFC3339) + "&ends_at=" + start.Add(time.Hour).Format(time.RFC3339), ""},
		{"book", "POST", "/appointments", bookBody(1, start, start.Add(SlotDuration))},
		{"list", "GET", "/trainers/1/appointments", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantError(t, serve(ctx, c.method, c.target, c.body), http.StatusUnauthorized, "unauthenticated")
		})
	}
}

func TestBook_UserCannotBookForAnotherUser(t *testing.T) {
	t.Parallel()
	ctx := encoretest.Begin(t)
	start := at(futureWeekday(t), 9, 0)

	// Signed in as user 1, asking to book for user 2.
	body := `{"trainer_id":1,"user_id":2,"starts_at":"` + start.Format(time.RFC3339) +
		`","ends_at":"` + start.Add(SlotDuration).Format(time.RFC3339) + `"}`
	got := decode[Appointment](t, serve(asUser(ctx, 1), "POST", "/appointments", body), http.StatusOK)
	if got.UserID != 1 {
		t.Errorf("booked for user %d, want the caller (1)", got.UserID)
	}

	list := decode[ListAppointmentsResponse](t, serve(asUser(ctx, 1), "GET", "/trainers/1/appointments", ""), http.StatusOK)
	if len(list.Appointments) != 1 || list.Appointments[0].UserID != 1 {
		t.Errorf("appointments = %+v, want one for user 1", list.Appointments)
	}
}
