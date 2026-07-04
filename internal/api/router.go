package api

import (
	"net/http"

	"github.com/wellrcosta/bucket-gateway/internal/metrics"
)

func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.Handle("GET /metrics", metrics.Handler())
	mux.HandleFunc("GET /collections", h.collections)
	mux.HandleFunc("POST /collections/{name}", h.create)
	mux.HandleFunc("GET /collections/{name}", h.list)
	mux.HandleFunc("GET /collections/{name}/{id}", h.get)
	mux.HandleFunc("PUT /collections/{name}/{id}", h.replace)
	mux.HandleFunc("PATCH /collections/{name}/{id}", h.patch)
	mux.HandleFunc("DELETE /collections/{name}/{id}", h.delete)

	limited := rateLimitMiddleware(h.cfg.RateLimitRPS, h.cfg.RateLimitBurst, recoverMiddleware(mux))
	return corsMiddleware(observabilityMiddleware(limited))
}
