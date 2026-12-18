// Edge is the public gateway. It authenticates API requests and passes the
// caller to services in the "user" Request Context field.
package main

import (
	"context"
	"log"
	"log/slog"
	"strings"

	"sdk.encore.dev/v2/gateway"
	"sdk.encore.dev/v2/reqctx"

	"encore.app/edge/auth"
)

// CurrentUser is the authenticated caller. Services read it with reqctx.Named.
var CurrentUser = reqctx.NewField[auth.User]("user", reqctx.FieldConfig{Trace: true})

// authenticate requires a valid bearer token on every API route. /health is unmatched, so public.
var authenticate = &gateway.Middleware{
	Name: "authenticate",
	Match: gateway.AnyOf(
		gateway.PathPrefix("/trainers/"),
		gateway.Path("/appointments"),
	),
	OnRequest: func(ctx context.Context, req *gateway.Request) error {
		token, ok := strings.CutPrefix(req.Header("Authorization"), "Bearer ")
		if !ok || strings.TrimSpace(token) == "" {
			return gateway.Reject(gateway.Unauthenticated, "missing bearer token")
		}
		user, err := auth.Verify(strings.TrimSpace(token))
		if err != nil {
			slog.InfoContext(ctx, "token rejected", "err", err)
			return gateway.Reject(gateway.Unauthenticated, "invalid token")
		}
		// Services get the user, never the token.
		req.DelHeader("Authorization")
		return gateway.Set(req, CurrentUser, user)
	},
}

func main() {
	if err := gateway.Serve(authenticate); err != nil {
		log.Fatal(err)
	}
}
