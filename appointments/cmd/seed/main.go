// Seed loads local development data into the appointments database. Safe to rerun.
//
//	encore exec go run ./appointments/cmd/seed
//
// It lives in the service directory: Encore only allows a service's code to use its database.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"sdk.encore.dev/v2/storage/postgres"
)

var db = postgres.Named("appointments")

//go:embed fixtures.sql
var fixturesSQL string

//go:embed appointments.json
var appointmentsJSON []byte

type seedAppointment struct {
	ID        int64     `json:"id"`
	TrainerID int32     `json:"trainer_id"`
	UserID    int32     `json:"user_id"`
	StartsAt  time.Time `json:"started_at"`
	EndsAt    time.Time `json:"ended_at"`
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := seed(ctx); err != nil {
		slog.Error("seed failed", "err", err)
		os.Exit(1)
	}
}

func seed(ctx context.Context) error {
	// The driver runs one statement per Exec.
	for stmt := range strings.SplitSeq(fixturesSQL, ";\n") {
		if strings.TrimSpace(stmt) == "" {
			continue
		}
		if _, err := db.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("fixtures: %w", err)
		}
	}

	var records []seedAppointment
	if err := json.Unmarshal(appointmentsJSON, &records); err != nil {
		return fmt.Errorf("parse appointments.json: %w", err)
	}
	inserted := 0
	for _, r := range records {
		res, err := db.Exec(ctx, `
			INSERT INTO appointments (trainer_id, user_id, starts_at, ends_at)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (trainer_id, starts_at) DO NOTHING
		`, r.TrainerID, r.UserID, r.StartsAt, r.EndsAt)
		if err != nil {
			return fmt.Errorf("insert appointment %d: %w", r.ID, err)
		}
		inserted += int(res.RowsAffected())
	}
	slog.Info("seed complete", "appointments", len(records), "inserted", inserted)
	return nil
}
