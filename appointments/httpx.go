package main

import (
	"encoding/json"
	"io"
	"net/http"

	"framework.encore.dev/v2/errs"
)

// decodeJSON reads the request body into v. Errors are InvalidArgument.
func decodeJSON(r *http.Request, v any) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return errs.B().Cause(err).Code(errs.InvalidArgument).Msg("decode request: read body").Err()
	}
	if len(body) == 0 {
		return errs.B().Code(errs.InvalidArgument).
			Msg("decode request: request_body: missing request body: missing request body").Err()
	}
	if err := json.Unmarshal(body, v); err != nil {
		return errs.B().Code(errs.InvalidArgument).Msgf("decode request: %v", err).Err()
	}
	return nil
}

// writeJSON writes v as indented JSON with status 200.
func writeJSON(w http.ResponseWriter, v any) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		errs.HTTPError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(append(data, '\n'))
}
