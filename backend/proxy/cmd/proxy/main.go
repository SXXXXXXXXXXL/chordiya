package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"he-ketiyama/backend/proxy"
)

func main() {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	addr := port
	if !strings.HasPrefix(addr, ":") && !strings.Contains(addr, ":") {
		addr = ":" + addr
	}

	cacheTTL := 5 * time.Minute
	if rawTTL := strings.TrimSpace(os.Getenv("CACHE_TTL_SECONDS")); rawTTL != "" {
		if secs, err := strconv.Atoi(rawTTL); err == nil {
			if secs <= 0 {
				cacheTTL = -1
			} else {
				cacheTTL = time.Duration(secs) * time.Second
			}
		}
	}

	rateLimitRPM := 60
	if rawRPM := strings.TrimSpace(os.Getenv("RATE_LIMIT_RPM")); rawRPM != "" {
		if rpm, err := strconv.Atoi(rawRPM); err == nil {
			if rpm <= 0 {
				rateLimitRPM = -1
			} else {
				rateLimitRPM = rpm
			}
		}
	}

	srv := proxy.NewServer(proxy.Config{
		Provider:     proxy.NewCuratedCatalogProvider(),
		CacheTTL:     cacheTTL,
		RateLimitRPM: rateLimitRPM,
	})

	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("he-ketiyama-proxy listening on %s (cacheTTL=%s, rateLimitRPM=%d)", addr, cacheTTL, rateLimitRPM)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("proxy server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
