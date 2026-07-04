package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/wellrcosta/bucket-gateway/internal/blip"
	"github.com/wellrcosta/bucket-gateway/internal/store"
)

var (
	errMissingAuth = errors.New("missing authorization header")
	errMissingOrg  = errors.New("missing organization id")
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, statusForError(err), map[string]string{"error": err.Error()})
}

func statusForError(err error) int {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, blip.ErrRateLimited):
		return http.StatusTooManyRequests
	case errors.Is(err, errMissingAuth):
		return http.StatusUnauthorized
	case errors.Is(err, errMissingOrg):
		return http.StatusBadRequest
	default:
		return http.StatusBadGateway
	}
}
