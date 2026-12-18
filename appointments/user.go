package main

import (
	"net/http"

	"framework.encore.dev/v2/errs"
	"sdk.encore.dev/v2/reqctx"
)

// caller is the authenticated user, set by the edge gateway after it verifies the token.
type caller struct {
	ID int32 `json:"id"`
}

var currentUser = reqctx.Named[caller]("user")

// requireUser rejects requests that arrive without a user, such as direct
// calls to the service that skipped the gateway.
func requireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := currentUser.Get(r.Context()); !ok {
			errs.HTTPError(w, errs.B().Code(errs.Unauthenticated).Msg("missing user").Err())
			return
		}
		next(w, r)
	}
}
