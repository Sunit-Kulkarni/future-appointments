package main

import (
	"net/http"
	"time"

	"framework.encore.dev/v2/errs"
)

// AppointmentDetail is an appointment with trainer and user names, in the trainer's timezone.
type AppointmentDetail struct {
	ID          int64  `json:"id"`
	TrainerID   int32  `json:"trainer_id"`
	TrainerName string `json:"trainer_name"`
	UserID      int32  `json:"user_id"`
	UserName    string `json:"user_name"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	Timezone    string `json:"timezone"`
}

// ListAppointmentsResponse lists a trainer's appointments by start time.
type ListAppointmentsResponse struct {
	Appointments []AppointmentDetail `json:"appointments"`
}

func (s *server) listAppointments(w http.ResponseWriter, r *http.Request) {
	resp, err := s.list(r)
	if err != nil {
		errs.HTTPError(w, err)
		return
	}
	writeJSON(w, resp)
}

func (s *server) list(r *http.Request) (*ListAppointmentsResponse, error) {
	eb := errs.B()

	trainerID, err := trainerIDParam(r)
	if err != nil {
		return nil, err
	}

	rows, err := s.q.AppointmentsByTrainer(r.Context(), trainerID)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to load appointments").Err()
	}

	out := make([]AppointmentDetail, 0, len(rows))
	locs := make(map[string]*time.Location)
	for _, row := range rows {
		loc, ok := locs[row.TrainerTimezone]
		if !ok {
			loc, err = time.LoadLocation(row.TrainerTimezone)
			if err != nil {
				return nil, eb.Cause(err).Code(errs.Internal).Msgf("invalid trainer timezone %q", row.TrainerTimezone).Err()
			}
			locs[row.TrainerTimezone] = loc
		}
		out = append(out, AppointmentDetail{
			ID:          row.ID,
			TrainerID:   row.TrainerID,
			TrainerName: row.TrainerName,
			UserID:      row.UserID,
			UserName:    row.UserName,
			StartsAt:    row.StartsAt.In(loc).Format(time.RFC3339),
			EndsAt:      row.EndsAt.In(loc).Format(time.RFC3339),
			Timezone:    row.TrainerTimezone,
		})
	}
	return &ListAppointmentsResponse{Appointments: out}, nil
}
