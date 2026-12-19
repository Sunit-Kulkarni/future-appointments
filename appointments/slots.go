package main

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"framework.encore.dev/v2/errs"
	"sdk.encore.dev/v2/storage/postgres"

	"encore.app/appointments/store"
)

// maxSlotRange bounds GET /slots, whose work grows with the range.
const maxSlotRange = 31 * 24 * time.Hour

// Slot is a bookable 30-minute slot.
type Slot struct {
	StartsAt string `json:"starts_at"`
	EndsAt   string `json:"ends_at"`
}

// GetSlotsResponse lists a trainer's free slots in the response timezone.
type GetSlotsResponse struct {
	TrainerID int32  `json:"trainer_id"`
	Timezone  string `json:"timezone"`
	Slots     []Slot `json:"slots"`
}

func (s *server) getSlots(w http.ResponseWriter, r *http.Request) {
	resp, err := s.slots(r)
	if err != nil {
		errs.HTTPError(w, err)
		return
	}
	writeJSON(w, resp)
}

func (s *server) slots(r *http.Request) (*GetSlotsResponse, error) {
	ctx := r.Context()
	eb := errs.B()

	trainerID, err := trainerIDParam(r)
	if err != nil {
		return nil, err
	}
	query := r.URL.Query()
	startsAt, err := timeParam(query, "starts_at")
	if err != nil {
		return nil, err
	}
	endsAt, err := timeParam(query, "ends_at")
	if err != nil {
		return nil, err
	}

	if startsAt.IsZero() || endsAt.IsZero() {
		return nil, eb.Code(errs.InvalidArgument).Msg("starts_at and ends_at are required").Err()
	}
	if !startsAt.Before(endsAt) {
		return nil, eb.Code(errs.InvalidArgument).Msg("starts_at must be before ends_at").Err()
	}
	if endsAt.Sub(startsAt) > maxSlotRange {
		return nil, eb.Code(errs.InvalidArgument).Msg("range must be at most 31 days").Err()
	}

	_, trainerLoc, err := s.trainer(ctx, trainerID)
	if err != nil {
		return nil, err
	}

	respLoc := trainerLoc
	if tz := query.Get("timezone"); tz != "" {
		respLoc, err = time.LoadLocation(tz)
		if err != nil {
			return nil, eb.Code(errs.InvalidArgument).Msgf("invalid timezone: %v", err).Err()
		}
	}

	availRows, err := s.q.AvailabilityByTrainer(ctx, trainerID)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to load availability").Err()
	}
	byWeekday := make(map[time.Weekday][]availabilityBlock)
	for _, row := range availRows {
		if block, ok := blockFromRow(row); ok {
			byWeekday[row.Weekday] = append(byWeekday[row.Weekday], block)
		}
	}

	bookedRows, err := s.q.AppointmentsByTrainerBetween(ctx, trainerID, startsAt, endsAt)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to load appointments").Err()
	}
	booked := make(map[int64]struct{}, len(bookedRows))
	for _, b := range bookedRows {
		booked[b.StartsAt.Unix()] = struct{}{}
	}

	slots := generateSlots(byWeekday, slotRequest{
		RangeStart: startsAt,
		RangeEnd:   endsAt,
		TrainerLoc: trainerLoc,
		Booked:     booked,
		Now:        time.Now(),
	})

	out := make([]Slot, 0, len(slots))
	for _, sl := range slots {
		out = append(out, Slot{
			StartsAt: sl.Start.In(respLoc).Format(time.RFC3339),
			EndsAt:   sl.End.In(respLoc).Format(time.RFC3339),
		})
	}
	return &GetSlotsResponse{TrainerID: trainerID, Timezone: respLoc.String(), Slots: out}, nil
}

// trainer loads a trainer and its timezone.
func (s *server) trainer(ctx context.Context, id int32) (store.Trainer, *time.Location, error) {
	t, err := s.q.TrainerByID(ctx, id)
	if errors.Is(err, postgres.ErrNoRows) {
		// v1's message included pgx's error text.
		return t, nil, errs.B().Cause(err).Code(errs.NotFound).Msg("trainer not found: no rows in result set").Err()
	}
	if err != nil {
		return t, nil, errs.B().Cause(err).Code(errs.Unavailable).Msg("failed to load trainer").Err()
	}
	loc, err := time.LoadLocation(t.Timezone)
	if err != nil {
		return t, nil, errs.B().Cause(err).Code(errs.Internal).Msg("invalid trainer timezone").Err()
	}
	return t, loc, nil
}

func trainerIDParam(r *http.Request) (int32, error) {
	id, err := strconv.ParseInt(r.PathValue("trainerID"), 10, 32)
	if err != nil {
		return 0, invalidParam("trainerID", err)
	}
	return int32(id), nil
}

// timeParam parses an RFC 3339 query parameter. A missing parameter is the zero time.
func timeParam(query url.Values, name string) (time.Time, error) {
	v := query.Get(name)
	if v == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return time.Time{}, invalidParam(name, err)
	}
	return t, nil
}

func invalidParam(name string, err error) error {
	return errs.B().Code(errs.InvalidArgument).Msgf("decode request: %s: invalid parameter: %v", name, err).Err()
}
