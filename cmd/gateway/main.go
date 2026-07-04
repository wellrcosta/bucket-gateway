package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/wellrcosta/bucket-gateway/internal/api"
	"github.com/wellrcosta/bucket-gateway/internal/blip"
	"github.com/wellrcosta/bucket-gateway/internal/config"
	"github.com/wellrcosta/bucket-gateway/internal/redis"
	"github.com/wellrcosta/bucket-gateway/internal/store"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg := config.Load()

	cache := redis.New(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB, cfg.CacheTTL)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := cache.Ping(ctx); err != nil {
		slog.Error("redis unavailable", "error", err)
		os.Exit(1)
	}

	bucket := blip.NewClient(&http.Client{Timeout: cfg.HTTPTimeout}, cfg.BlipMaxRetries, cfg.BlipRetryBackoff)
	svc := store.NewService(bucket, cache, cfg.LockTTL)
	handler := api.NewHandler(svc, cfg)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           api.NewRouter(handler),
		ReadHeaderTimeout: 5 * time.Second,
	}

	slog.Info("bucket-gateway listening", "port", cfg.Port)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
