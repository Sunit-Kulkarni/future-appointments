// Package store holds the appointments service's SQL queries, hand-written
// against postgres.Queryable so callers choose the privileges (a read or write
// DatabaseRef) or run them inside a transaction.
package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"sdk.encore.dev/v2/storage/postgres"
)

// Queries runs the service's queries against one handle.
type Queries struct {
	q postgres.Queryable
}

// New returns Queries that run against q.
func New(q postgres.Queryable) *Queries {
	return &Queries{q: q}
}

// Trainer is a row of the trainers table.
type Trainer struct {
	ID       int32
	Name     string
	Email    string
	Timezone string // IANA zone name
}

// Availability is one bookable window for a trainer on a weekday, in the
// trainer's local wall-clock time. StartTime and EndTime are both invalid
// (NULL) on days the trainer does not work.
type Availability struct {
	ID        int32
	TrainerID int32
	Weekday   time.Weekday
	StartTime pgtype.Time
	EndTime   pgtype.Time
}

// Appointment is a row of the appointments table.
type Appointment struct {
	ID        int64
	TrainerID int32
	UserID    int32
	StartsAt  time.Time
	EndsAt    time.Time
	CreatedAt time.Time
}

// TrainerAppointment is an appointment joined with its trainer's and user's
// names, as a trainer's appointment list shows it.
type TrainerAppointment struct {
	ID              int64
	StartsAt        time.Time
	EndsAt          time.Time
	CreatedAt       time.Time
	TrainerID       int32
	TrainerName     string
	TrainerTimezone string
	UserID          int32
	UserName        string
}

// TrainerByID returns the trainer with the given id, or an error matching
// postgres.ErrNoRows if there is none.
func (s *Queries) TrainerByID(ctx context.Context, id int32) (Trainer, error) {
	var t Trainer
	err := s.q.QueryRow(ctx, `
		SELECT id, name, email, timezone
		FROM trainers
		WHERE id = $1
	`, id).Scan(&t.ID, &t.Name, &t.Email, &t.Timezone)
	return t, err
}

// AvailabilityByTrainer returns every availability row for a trainer,
// ordered by weekday and start time.
func (s *Queries) AvailabilityByTrainer(ctx context.Context, trainerID int32) ([]Availability, error) {
	rows, err := s.q.Query(ctx, `
		SELECT id, trainer_id, weekday, start_time, end_time
		FROM availability
		WHERE trainer_id = $1
		ORDER BY weekday, start_time
	`, trainerID)
	return collect(rows, err, scanAvailability)
}

// AvailabilityByTrainerAndWeekday returns a trainer's availability rows for
// one weekday, ordered by start time.
func (s *Queries) AvailabilityByTrainerAndWeekday(ctx context.Context, trainerID int32, weekday time.Weekday) ([]Availability, error) {
	rows, err := s.q.Query(ctx, `
		SELECT id, trainer_id, weekday, start_time, end_time
		FROM availability
		WHERE trainer_id = $1 AND weekday = $2
		ORDER BY start_time
	`, trainerID, int16(weekday))
	return collect(rows, err, scanAvailability)
}

// InsertAppointment books an appointment. A booking that collides with an
// existing one for the same trainer and start time fails with an error for
// which postgres.ErrCode reports sqlerr.UniqueViolation.
func (s *Queries) InsertAppointment(ctx context.Context, trainerID, userID int32, startsAt, endsAt time.Time) (Appointment, error) {
	var a Appointment
	err := s.q.QueryRow(ctx, `
		INSERT INTO appointments (trainer_id, user_id, starts_at, ends_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, trainer_id, user_id, starts_at, ends_at, created_at
	`, trainerID, userID, startsAt, endsAt).Scan(
		&a.ID, &a.TrainerID, &a.UserID, &a.StartsAt, &a.EndsAt, &a.CreatedAt)
	return a, err
}

// AppointmentsByTrainer returns a trainer's appointments with trainer and
// user names, ordered by start time.
func (s *Queries) AppointmentsByTrainer(ctx context.Context, trainerID int32) ([]TrainerAppointment, error) {
	rows, err := s.q.Query(ctx, `
		SELECT a.id, a.starts_at, a.ends_at, a.created_at,
		       t.id, t.name, t.timezone,
		       u.id, u.name
		FROM appointments a
		JOIN trainers t ON t.id = a.trainer_id
		JOIN users    u ON u.id = a.user_id
		WHERE a.trainer_id = $1
		ORDER BY a.starts_at
	`, trainerID)
	return collect(rows, err, func(r *postgres.Rows, a *TrainerAppointment) error {
		return r.Scan(&a.ID, &a.StartsAt, &a.EndsAt, &a.CreatedAt,
			&a.TrainerID, &a.TrainerName, &a.TrainerTimezone,
			&a.UserID, &a.UserName)
	})
}

// AppointmentsByTrainerBetween returns a trainer's appointments that lie
// entirely within [from, to], ordered by start time.
func (s *Queries) AppointmentsByTrainerBetween(ctx context.Context, trainerID int32, from, to time.Time) ([]Appointment, error) {
	rows, err := s.q.Query(ctx, `
		SELECT id, trainer_id, user_id, starts_at, ends_at, created_at
		FROM appointments
		WHERE trainer_id = $1
		  AND starts_at >= $2
		  AND ends_at   <= $3
		ORDER BY starts_at
	`, trainerID, from, to)
	return collect(rows, err, func(r *postgres.Rows, a *Appointment) error {
		return r.Scan(&a.ID, &a.TrainerID, &a.UserID, &a.StartsAt, &a.EndsAt, &a.CreatedAt)
	})
}

func scanAvailability(r *postgres.Rows, a *Availability) error {
	return r.Scan(&a.ID, &a.TrainerID, &a.Weekday, &a.StartTime, &a.EndTime)
}

// collect scans every row of a query into a slice and closes the rows.
func collect[T any](rows *postgres.Rows, err error, scan func(*postgres.Rows, *T) error) ([]T, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []T
	for rows.Next() {
		var v T
		if err := scan(rows, &v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
