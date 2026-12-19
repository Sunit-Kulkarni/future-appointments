package main

import (
	"errors"
	"net/http"
	"time"

	"framework.encore.dev/v2/errs"
	"sdk.encore.dev/v2/storage/postgres"
	"sdk.encore.dev/v2/storage/postgres/sqlerr"
)

// BookParams is the request body for booking an appointment. The booking is
// for the authenticated user; any user_id in the body is ignored.
type BookParams struct {
	TrainerID int32     `json:"trainer_id"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
}

// Appointment is a booked appointment in the trainer's timezone.
type Appointment struct {
	ID        int64  `json:"id"`
	TrainerID int32  `json:"trainer_id"`
	UserID    int32  `json:"user_id"`
	StartsAt  string `json:"starts_at"`
	EndsAt    string `json:"ends_at"`
	Timezone  string `json:"timezone"`
}

func (s *server) bookAppointment(w http.ResponseWriter, r *http.Request) {
	resp, err := s.book(r)
	if err != nil {
		errs.HTTPError(w, err)
		return
	}
	writeJSON(w, resp)
}

func (s *server) book(r *http.Request) (*Appointment, error) {
	ctx := r.Context()
	eb := errs.B()

	var p BookParams
	if err := decodeJSON(r, &p); err != nil {
		return nil, err
	}

	user, ok := currentUser.Get(ctx)
	if !ok {
		return nil, eb.Code(errs.Unauthenticated).Msg("missing user").Err()
	}
	if p.TrainerID == 0 {
		return nil, eb.Code(errs.InvalidArgument).Msg("trainer_id is required").Err()
	}
	if p.StartsAt.IsZero() || p.EndsAt.IsZero() {
		return nil, eb.Code(errs.InvalidArgument).Msg("starts_at and ends_at are required").Err()
	}

	trainer, loc, err := s.trainer(ctx, p.TrainerID)
	if err != nil {
		return nil, err
	}

	localStart := p.StartsAt.In(loc)
	localEnd := p.EndsAt.In(loc)

	if !p.StartsAt.After(time.Now()) {
		return nil, eb.Code(errs.InvalidArgument).Msg("starts_at must be in the future").Err()
	}
	if d := localEnd.Sub(localStart); d != SlotDuration {
		return nil, eb.Code(errs.InvalidArgument).Msgf("appointment duration must be %s, got %s", SlotDuration, d).Err()
	}
	if localStart.Second() != 0 || localStart.Nanosecond() != 0 || (localStart.Minute() != 0 && localStart.Minute() != 30) {
		return nil, eb.Code(errs.InvalidArgument).Msg("starts_at must align to a :00 or :30 boundary").Err()
	}

	availRows, err := s.q.AvailabilityByTrainerAndWeekday(ctx, p.TrainerID, localStart.Weekday())
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to load availability").Err()
	}
	blocks := blocksFromRows(availRows)
	if len(blocks) == 0 {
		return nil, eb.Code(errs.InvalidArgument).Msgf("trainer is not available on %s", localStart.Weekday()).Err()
	}
	if !withinAvailability(localStart, localEnd, blocks) {
		return nil, eb.Code(errs.InvalidArgument).Msg("requested time is outside trainer availability").Err()
	}

	// No overlap check or transaction: appointments are 30 minutes on :00/:30,
	// so the unique index on (trainer_id, starts_at) rejects every conflict atomically.
	created, err := s.q.InsertAppointment(ctx, p.TrainerID, user.ID, p.StartsAt, p.EndsAt)
	if err != nil {
		if errs.Code(err) == errs.AlreadyExists {
			return nil, eb.Code(errs.AlreadyExists).Msg("slot is already booked").Err()
		}
		if missing, ok := missingReference(err); ok {
			return nil, eb.Code(errs.NotFound).Msg(missing + " not found").Err()
		}
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to insert appointment").Err()
	}

	return &Appointment{
		ID:        created.ID,
		TrainerID: created.TrainerID,
		UserID:    created.UserID,
		StartsAt:  created.StartsAt.In(loc).Format(time.RFC3339),
		EndsAt:    created.EndsAt.In(loc).Format(time.RFC3339),
		Timezone:  trainer.Timezone,
	}, nil
}

// missingReference reports which referenced row a booking insert lacked: the
// user (the token can name any ID) or the trainer (deleted since the lookup).
func missingReference(err error) (string, bool) {
	var pgErr *postgres.Error
	if !errors.As(err, &pgErr) || pgErr.Code != sqlerr.ForeignKeyViolation {
		return "", false
	}
	switch pgErr.ConstraintName {
	case "appointments_user_id_fkey":
		return "user", true
	case "appointments_trainer_id_fkey":
		return "trainer", true
	}
	return "", false
}
