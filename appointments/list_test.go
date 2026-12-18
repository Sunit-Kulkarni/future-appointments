package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"sdk.encore.dev/v2/encoretest"
)

func listAppointments(ctx context.Context, trainerID string) *httptest.ResponseRecorder {
	return serve(ctx, "GET", "/trainers/"+trainerID+"/appointments", "")
}

func TestListAppointments_EmptyTrainerReturnsEmpty(t *testing.T) {
	t.Parallel()
	ctx := encoretest.Begin(t)

	resp := decode[ListAppointmentsResponse](t, listAppointments(ctx, "2"), http.StatusOK)
	if resp.Appointments == nil || len(resp.Appointments) != 0 {
		t.Errorf("want an empty list, got %v", resp.Appointments)
	}
}

func TestListAppointments_JoinAndOrder(t *testing.T) {
	t.Parallel()
	ctx := encoretest.Begin(t)
	mon := futureWeekday(t)

	// Booked out of order; the response must be sorted by starts_at.
	for _, h := range []int{11, 9, 10} {
		decode[Appointment](t, book(t, ctx, 2, 3, at(mon, h, 0)), http.StatusOK)
	}

	resp := decode[ListAppointmentsResponse](t, listAppointments(ctx, "2"), http.StatusOK)
	if len(resp.Appointments) != 3 {
		t.Fatalf("want 3 appointments, got %d", len(resp.Appointments))
	}
	for i, h := range []int{9, 10, 11} {
		if got, want := resp.Appointments[i].StartsAt, at(mon, h, 0).Format(time.RFC3339); got != want {
			t.Errorf("appointment %d starts_at = %q, want %q", i, got, want)
		}
	}

	a := resp.Appointments[0]
	if a.TrainerName != "Bob Smith" || a.UserName != "User 3" {
		t.Errorf("names = %q, %q; want Bob Smith, User 3", a.TrainerName, a.UserName)
	}
	if a.Timezone != "America/Los_Angeles" {
		t.Errorf("timezone = %q, want America/Los_Angeles", a.Timezone)
	}
}

func TestListAppointments_TimesInTrainerLocalZone(t *testing.T) {
	t.Parallel()
	ctx := encoretest.Begin(t)
	start := at(futureWeekday(t), 14, 0)

	decode[Appointment](t, book(t, ctx, 1, 1, start), http.StatusOK)

	resp := decode[ListAppointmentsResponse](t, listAppointments(ctx, "1"), http.StatusOK)
	if len(resp.Appointments) != 1 {
		t.Fatalf("want 1 appointment, got %d", len(resp.Appointments))
	}
	got, err := time.Parse(time.RFC3339, resp.Appointments[0].StartsAt)
	if err != nil {
		t.Fatalf("parse starts_at: %v", err)
	}
	// Pacific: -07:00 (PDT) or -08:00 (PST) depending on the date.
	if _, offset := got.Zone(); offset != -7*3600 && offset != -8*3600 {
		t.Errorf("starts_at offset %ds, want Pacific", offset)
	}
	if !got.Equal(start) {
		t.Errorf("starts_at = %v, want %v", got, start)
	}
}

func TestListAppointments_InvalidTrainerID(t *testing.T) {
	t.Parallel()
	ctx := encoretest.Begin(t)
	wantError(t, listAppointments(ctx, "abc"), http.StatusBadRequest, "invalid_argument")
}
