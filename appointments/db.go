package main

import "sdk.encore.dev/v2/storage/postgres"

var appointmentsDB = postgres.NewDatabase("appointments", postgres.DatabaseConfig{
	Migrations: "./migrations",
	Tags:       map[string]string{"data": "phi", "owner": "appointments"},
})
