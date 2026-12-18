# Atlas project config. Run atlas commands from this directory with --env local.

# Encore's shadow database: empty and never migrated by Encore.
data "external" "shadow_url" {
  program = ["encore", "postgres", "conn-uri", "--database", "appointments", "--shadow"]
}

env "local" {
  src = "file://schema.sql"
  dev = "${trimspace(data.external.shadow_url)}&search_path=public"

  migration {
    dir = "file://migrations?format=golang-migrate"
  }
}
