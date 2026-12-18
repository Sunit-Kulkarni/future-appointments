package main

import "sdk.encore.dev/v2/storage/postgres"

// appointmentsDB holds trainers, users, availability and appointments. Encore
// provisions it and applies ./migrations before the service starts. Handlers
// pass appointmentsDB.Read() or .Write() to the store package, since a
// *postgres.Database itself cannot be passed around.
var appointmentsDB = postgres.NewDatabase("appointments", postgres.DatabaseConfig{
	Migrations: "./migrations",
})
