package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"he-ketiyama/backend/proxy"
)

const shutdownTimeout = 5 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("proxy exited with error", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	envCfg := proxy.LoadEnvConfig()
	srv := proxy.NewServer(envCfg.ServerConfig(proxy.NewCuratedCatalogProvider(), logger))

	httpServer := &http.Server{
		Addr:              envCfg.Addr,
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cacheTTLSeconds := int64(0)
	if envCfg.CacheTTL > 0 {
		cacheTTLSeconds = int64(envCfg.CacheTTL.Seconds())
	}
	rateLimitRPM := 0
	if envCfg.RateLimitRPM > 0 {
		rateLimitRPM = envCfg.RateLimitRPM
	}

	logger.Info("proxy server starting",
		slog.String("addr", envCfg.Addr),
		slog.Bool("cache_enabled", envCfg.CacheTTL > 0),
		slog.Int64("cache_ttl_seconds", cacheTTLSeconds),
		slog.Bool("rate_limit_enabled", envCfg.RateLimitRPM > 0),
		slog.Int("rate_limit_rpm", rateLimitRPM),
		slog.Int("allowed_origins_count", len(envCfg.AllowedOrigins)),
	)

	return proxy.ServeWithGracefulShutdown(ctx, httpServer, shutdownTimeout, logger)
}
