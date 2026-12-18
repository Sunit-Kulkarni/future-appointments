package main

import (
	"net/http"
	"testing"

	"sdk.encore.dev/v2/encoretest"
)

func TestHealth(t *testing.T) {
	t.Parallel()
	ctx := encoretest.Begin(t)
	got := decode[map[string]string](t, serve(ctx, "GET", "/health", ""), http.StatusOK)
	if got["status"] != "ok" {
		t.Errorf("status = %q, want ok", got["status"])
	}
}
