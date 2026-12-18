// The appointments service owns trainer availability, slot generation, and
// bookings. It runs on Encore's v2 Go SDK: main serves a net/http mux through
// encore.Run, which adds tracing and graceful shutdown.
package main

import (
	"log"
	"net/http"
	"time"
	_ "time/tzdata" // embed the IANA tz database so minimal containers can load trainer zones

	encore "sdk.encore.dev/v2"
)

// SlotDuration is the length of every appointment and bookable slot.
const SlotDuration = 30 * time.Minute

func main() {
	mux := http.NewServeMux()
	// Endpoints are registered here as they are ported (SUN-4).

	if err := encore.Run(mux); err != nil {
		log.Fatal(err)
	}
}
