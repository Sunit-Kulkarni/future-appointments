-- reverse: drop index "appointments_trainer_range_idx" from table: "appointments"
CREATE INDEX "appointments_trainer_range_idx" ON "appointments" ("trainer_id", "starts_at", "ends_at");
