package api

import (
	"log/slog"
	"net/http"

	"github.com/wellrcosta/bucket-gateway/internal/blip"
	"github.com/wellrcosta/bucket-gateway/internal/store"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Organization-Id")
		w.Header().Set("Access-Control-Max-Age", "86400")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.Error("panic recovered", "panic", rec)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) scope(r *http.Request) (store.Scope, error) {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return store.Scope{}, errMissingAuth
	}
	org := r.Header.Get("X-Organization-Id")
	baseURL, err := h.cfg.BlipURL(org)
	if err != nil {
		return store.Scope{}, errMissingOrg
	}
	if org == "" {
		org = h.cfg.BlipDefaultOrg
	}
	return store.Scope{Org: org, Target: blip.Target{BaseURL: baseURL, Auth: auth}}, nil
}
