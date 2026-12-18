// Appointments serves trainer availability, slots and bookings.
package main

import (
	"log"
	"net/http"
	"time"
	_ "time/tzdata" // tz data for minimal images

	encore "sdk.encore.dev/v2"
)

// SlotDuration is the length of every appointment.
const SlotDuration = 30 * time.Minute

func main() {
	mux := http.NewServeMux()
	if err := encore.Run(mux); err != nil {
		log.Fatal(err)
	}
}
