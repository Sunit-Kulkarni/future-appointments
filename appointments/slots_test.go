package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func getSlots(ctx context.Context, trainerID string, start, end time.Time, tz string) *httptest.ResponseRecorder {
	q := url.Values{}
	if !start.IsZero() {
		q.Set("starts_at", start.Format(time.RFC3339))
	}
	if !end.IsZero() {
		q.Set("ends_at", end.Format(time.RFC3339))
	}
	if tz != "" {
		q.Set("timezone", tz)
	}
	return serve(ctx, "GET", "/trainers/"+trainerID+"/slots?"+q.Encode(), "")
}

func TestGetSlots_BusinessHoursMonday(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	mon := futureWeekday(t)

	resp := decode[GetSlotsResponse](t, getSlots(ctx, "1", mon, mon.Add(24*time.Hour), ""), http.StatusOK)
	if len(resp.Slots) != 18 {
		t.Errorf("want 18 slots on a weekday, got %d", len(resp.Slots))
	}
	if resp.Timezone != "America/Los_Angeles" {
		t.Errorf("default response timezone = %q, want trainer's", resp.Timezone)
	}
}

func TestGetSlots_WeekendIsEmpty(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	sat := futureWeekend(t)

	resp := decode[GetSlotsResponse](t, getSlots(ctx, "1", sat, sat.Add(24*time.Hour), ""), http.StatusOK)
	if len(resp.Slots) != 0 {
		t.Errorf("want 0 slots on Saturday, got %d", len(resp.Slots))
	}
}

func TestGetSlots_ExcludesBookedSlot(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	mon := futureWeekday(t)
	end := mon.Add(24 * time.Hour)

	before := decode[GetSlotsResponse](t, getSlots(ctx, "1", mon, end, ""), http.StatusOK)
	booked := at(mon, 9, 0)
	decode[Appointment](t, book(t, ctx, 1, 1, booked), http.StatusOK)
	after := decode[GetSlotsResponse](t, getSlots(ctx, "1", mon, end, ""), http.StatusOK)

	if len(after.Slots) != len(before.Slots)-1 {
		t.Errorf("slot count: before=%d after=%d (want diff -1)", len(before.Slots), len(after.Slots))
	}
	for _, s := range after.Slots {
		if s.StartsAt == booked.Format(time.RFC3339) {
			t.Errorf("booked slot %q leaked through", s.StartsAt)
		}
	}
}

func TestGetSlots_TimezoneOverride(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	mon := futureWeekday(t)
	end := mon.Add(24 * time.Hour)

	pt := decode[GetSlotsResponse](t, getSlots(ctx, "1", mon, end, ""), http.StatusOK)
	et := decode[GetSlotsResponse](t, getSlots(ctx, "1", mon, end, "America/New_York"), http.StatusOK)

	if len(pt.Slots) != len(et.Slots) {
		t.Errorf("slot count differs: PT=%d ET=%d (count must be tz-independent)", len(pt.Slots), len(et.Slots))
	}
	if et.Timezone != "America/New_York" {
		t.Errorf("override timezone = %q, want America/New_York", et.Timezone)
	}
	if len(et.Slots) > 0 && et.Slots[0].StartsAt == pt.Slots[0].StartsAt {
		t.Errorf("starts_at not converted: %q", et.Slots[0].StartsAt)
	}
}

func TestGetSlots_InvalidRequests(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	mon := futureWeekday(t)
	end := mon.Add(24 * time.Hour)

	cases := []struct {
		name       string
		rec        *httptest.ResponseRecorder
		wantStatus int
		wantCode   string
	}{
		{"missing starts_at", getSlots(ctx, "1", time.Time{}, end, ""), http.StatusBadRequest, "invalid_argument"},
		{"missing ends_at", getSlots(ctx, "1", mon, time.Time{}, ""), http.StatusBadRequest, "invalid_argument"},
		{"starts after ends", getSlots(ctx, "1", end, mon, ""), http.StatusBadRequest, "invalid_argument"},
		{"unknown timezone", getSlots(ctx, "1", mon, end, "Mars/Olympus_Mons"), http.StatusBadRequest, "invalid_argument"},
		{"non-numeric trainer ID", getSlots(ctx, "abc", mon, end, ""), http.StatusBadRequest, "invalid_argument"},
		{"malformed starts_at", serve(ctx, "GET", "/trainers/1/slots?starts_at=2027-02-01&ends_at=2027-02-02", ""), http.StatusBadRequest, "invalid_argument"},
		{"unknown trainer", getSlots(ctx, "9999", mon, end, ""), http.StatusNotFound, "not_found"},
		{"range over 31 days", getSlots(ctx, "1", mon, mon.Add(maxSlotRange+time.Second), ""), http.StatusBadRequest, "invalid_argument"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantError(t, c.rec, c.wantStatus, c.wantCode)
		})
	}
}

func TestGetSlots_MaxRange(t *testing.T) {
	t.Parallel()
	ctx := signedIn(t)
	mon := futureWeekday(t)

	decode[GetSlotsResponse](t, getSlots(ctx, "1", mon, mon.Add(maxSlotRange), ""), http.StatusOK)
}

func TestGetSlots_DatabaseErrorReturnsUnavailable(t *testing.T) {
	t.Parallel()
	// An expired deadline stands in for a database timeout.
	ctx, cancel := context.WithDeadline(signedIn(t), time.Now())
	defer cancel()
	mon := futureWeekday(t)

	wantError(t, getSlots(ctx, "1", mon, mon.Add(24*time.Hour), ""), http.StatusServiceUnavailable, "unavailable")
}
