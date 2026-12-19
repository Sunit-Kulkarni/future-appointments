// Package systest checks the edge gateway end to end.
package systest

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"sdk.encore.dev/v2/encoretest"
	"sdk.encore.dev/v2/encoretest/system"
)

// send makes a request through the edge gateway.
func send(t *testing.T, method, path, authorization string) (int, []byte) {
	t.Helper()
	ctx := encoretest.Begin(t)
	req, err := http.NewRequestWithContext(ctx, method, system.URL(ctx, "edge")+path, strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header = system.Headers(ctx)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, body
}

func TestGateway_RejectsRequestsWithoutAValidToken(t *testing.T) {
	t.Parallel()
	routes := []struct{ method, path string }{
		{"GET", "/trainers/1/slots"},
		{"POST", "/appointments"},
		{"GET", "/trainers/1/appointments"},
	}
	auths := []struct{ name, header, wantMsg string }{
		{"no token", "", "missing bearer token"},
		{"not bearer", "Basic dXNlcjpwYXNz", "missing bearer token"},
		{"invalid token", "Bearer not-a-token", "invalid token"},
	}
	for _, r := range routes {
		for _, a := range auths {
			t.Run(r.method+" "+r.path+"/"+a.name, func(t *testing.T) {
				t.Parallel()
				status, body := send(t, r.method, r.path, a.header)
				var got struct{ Code, Message string }
				if err := json.Unmarshal(body, &got); err != nil {
					t.Fatalf("decode %q: %v", body, err)
				}
				if status != http.StatusUnauthorized || got.Code != "unauthenticated" || got.Message != a.wantMsg {
					t.Errorf("got %d %s, want 401 unauthenticated %q", status, body, a.wantMsg)
				}
			})
		}
	}
}

func TestGateway_HealthIsPublic(t *testing.T) {
	t.Parallel()
	status, body := send(t, "GET", "/health", "")
	if status != http.StatusOK {
		t.Errorf("got %d %s, want 200", status, body)
	}
}
