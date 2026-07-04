package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	HTTPRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_http_requests_total",
		Help: "HTTP requests handled by the gateway.",
	}, []string{"method", "route", "status"})

	HTTPDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gateway_http_request_duration_seconds",
		Help:    "HTTP request latency.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "route"})

	BlipRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gateway_blip_requests_total",
		Help: "Requests sent to the Blip Bucket by outcome.",
	}, []string{"method", "outcome"})

	BlipRateLimited = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gateway_blip_rate_limited_total",
		Help: "Blip Bucket responses with HTTP 429.",
	})

	AppRateLimited = promauto.NewCounter(prometheus.CounterOpts{
		Name: "gateway_app_rate_limited_total",
		Help: "Requests rejected by the gateway rate limiter.",
	})
)

func Handler() http.Handler {
	return promhttp.Handler()
}
