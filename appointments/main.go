// Appointments serves trainer availability, slots and bookings.
package main

import (
	"log"
	"net/http"
	"time"
	_ "time/tzdata" // tz data for minimal images

	encore "sdk.encore.dev/v2"

	"encore.app/appointments/store"
)

// SlotDuration is the length of every appointment.
const SlotDuration = 30 * time.Minute

type server struct {
	q *store.Queries
}

func main() {
	if err := encore.Run(newMux(store.New(appointmentsDB.Write()))); err != nil {
		log.Fatal(err)
	}
}

func newMux(q *store.Queries) *http.ServeMux {
	s := &server{q: q}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /trainers/{trainerID}/slots", requireUser(s.getSlots))
	mux.HandleFunc("POST /appointments", requireUser(s.bookAppointment))
	mux.HandleFunc("GET /trainers/{trainerID}/appointments", requireUser(s.listAppointments))
	mux.HandleFunc("GET /health", health)
	return mux
}

// health reports that the service is up. It is public and needs no token.
func health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]string{"status": "ok"})
}
