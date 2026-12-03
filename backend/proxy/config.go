package proxy

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultPort            = "8080"
	defaultAddr            = ":" + defaultPort
	defaultShutdownTimeout = 5 * time.Second
)

// EnvConfig holds validated runtime configuration loaded from environment variables.
type EnvConfig struct {
	Addr           string
	CacheTTL       time.Duration
	RateLimitRPM   int
	AllowedOrigins []string
}

// LoadEnvConfig reads configuration from the process environment using safe defaults.
func LoadEnvConfig() EnvConfig {
	return LoadEnvConfigFrom(os.Getenv)
}

// LoadEnvConfigFrom reads and validates proxy configuration using the provided lookup function.
func LoadEnvConfigFrom(getenv func(string) string) EnvConfig {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}

	addr := normalizeListenAddr(getenv("PORT"))

	cacheTTL := defaultCacheTTL
	if rawTTL := strings.TrimSpace(getenv("CACHE_TTL_SECONDS")); rawTTL != "" {
		if secs, err := strconv.Atoi(rawTTL); err == nil {
			if secs <= 0 {
				cacheTTL = -1
			} else {
				cacheTTL = time.Duration(secs) * time.Second
			}
		}
	}

	rateLimitRPM := defaultRateLimitRPM
	if rawRPM := strings.TrimSpace(getenv("RATE_LIMIT_RPM")); rawRPM != "" {
		if rpm, err := strconv.Atoi(rawRPM); err == nil {
			if rpm <= 0 {
				rateLimitRPM = -1
			} else {
				rateLimitRPM = rpm
			}
		}
	}

	allowedOrigins := parseAllowedOrigins(getenv("ALLOWED_ORIGINS"))

	return EnvConfig{
		Addr:           addr,
		CacheTTL:       cacheTTL,
		RateLimitRPM:   rateLimitRPM,
		AllowedOrigins: allowedOrigins,
	}
}

// ServerConfig converts EnvConfig into a Config suitable for NewServer.
func (e EnvConfig) ServerConfig(provider UpstreamProvider, logger *slog.Logger) Config {
	return Config{
		Provider:       provider,
		CacheTTL:       e.CacheTTL,
		RateLimitRPM:   e.RateLimitRPM,
		AllowedOrigins: append([]string(nil), e.AllowedOrigins...),
		Logger:         logger,
	}
}

func normalizeListenAddr(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return defaultAddr
	}

	if !strings.Contains(trimmed, ":") {
		port, err := strconv.Atoi(trimmed)
		if err != nil || port < 1 || port > 65535 {
			return defaultAddr
		}
		return ":" + strconv.Itoa(port)
	}

	host, portStr, err := net.SplitHostPort(trimmed)
	if err != nil {
		return defaultAddr
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port < 1 || port > 65535 {
		return defaultAddr
	}
	if host == "" {
		return ":" + strconv.Itoa(port)
	}
	return net.JoinHostPort(host, strconv.Itoa(port))
}

func parseAllowedOrigins(raw string) []string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}

	parts := strings.Split(trimmed, ",")
	seen := make(map[string]bool, len(parts))
	origins := make([]string, 0, len(parts))
	for _, p := range parts {
		candidate := normalizeOrigin(p)
		if candidate == "" {
			continue
		}
		if candidate == "*" {
			return []string{"*"}
		}
		key := strings.ToLower(candidate)
		if !seen[key] {
			seen[key] = true
			origins = append(origins, candidate)
		}
	}
	if len(origins) == 0 {
		return nil
	}
	return origins
}

func normalizeOrigin(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "*" {
		return "*"
	}
	return strings.TrimRight(trimmed, "/")
}

// ServeWithGracefulShutdown listens on httpServer.Addr and shuts down cleanly when ctx is canceled.
func ServeWithGracefulShutdown(ctx context.Context, httpServer *http.Server, shutdownTimeout time.Duration, logger *slog.Logger) error {
	if httpServer == nil {
		return errors.New("http server is required")
	}
	addr := strings.TrimSpace(httpServer.Addr)
	if addr == "" {
		addr = defaultAddr
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		if logger != nil {
			logger.Error("proxy failed to bind address", slog.String("addr", addr), slog.String("error", err.Error()))
		}
		return err
	}
	return ServeListenerWithGracefulShutdown(ctx, ln, httpServer, shutdownTimeout, logger)
}

// ServeListenerWithGracefulShutdown serves httpServer on ln until ctx is canceled or Serve fails,
// then waits up to shutdownTimeout for active requests to finish.
func ServeListenerWithGracefulShutdown(ctx context.Context, ln net.Listener, httpServer *http.Server, shutdownTimeout time.Duration, logger *slog.Logger) error {
	if ln == nil {
		return errors.New("listener is required")
	}
	if httpServer == nil {
		_ = ln.Close()
		return errors.New("http server is required")
	}
	if shutdownTimeout <= 0 {
		shutdownTimeout = defaultShutdownTimeout
	}
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(io.Discard, nil))
	}

	errCh := make(chan error, 1)
	go func() {
		err := httpServer.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		if err != nil {
			logger.Error("proxy server error", slog.String("error", err.Error()))
			return err
		}
		return nil
	case <-ctx.Done():
		logger.Info("proxy server shutting down", slog.Int64("timeout_ms", shutdownTimeout.Milliseconds()))
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			logger.Error("proxy graceful shutdown error", slog.String("error", err.Error()))
			return err
		}
		if err := <-errCh; err != nil {
			logger.Error("proxy server stopped with error", slog.String("error", err.Error()))
			return err
		}
		logger.Info("proxy server stopped cleanly")
		return nil
	}
}
