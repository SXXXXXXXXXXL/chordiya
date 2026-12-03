package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestLoadEnvConfigDefaultsAndParsing(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("CACHE_TTL_SECONDS", "")
	t.Setenv("RATE_LIMIT_RPM", "")
	t.Setenv("ALLOWED_ORIGINS", "")

	def := LoadEnvConfig()
	if def.Addr != ":8080" {
		t.Errorf("default Addr = %q, want :8080", def.Addr)
	}
	if def.CacheTTL != 300*time.Second {
		t.Errorf("default CacheTTL = %v, want 300s", def.CacheTTL)
	}
	if def.RateLimitRPM != 60 {
		t.Errorf("default RateLimitRPM = %d, want 60", def.RateLimitRPM)
	}
	if len(def.AllowedOrigins) != 0 {
		t.Errorf("default AllowedOrigins = %v, want empty", def.AllowedOrigins)
	}

	// Custom valid overrides.
	t.Setenv("PORT", "9091")
	t.Setenv("CACHE_TTL_SECONDS", "120")
	t.Setenv("RATE_LIMIT_RPM", "150")
	t.Setenv("ALLOWED_ORIGINS", " https://app.ketiyama.local/ , http://localhost:3000 , https://app.ketiyama.local ")

	custom := LoadEnvConfig()
	if custom.Addr != ":9091" {
		t.Errorf("custom Addr = %q, want :9091", custom.Addr)
	}
	if custom.CacheTTL != 120*time.Second {
		t.Errorf("custom CacheTTL = %v, want 120s", custom.CacheTTL)
	}
	if custom.RateLimitRPM != 150 {
		t.Errorf("custom RateLimitRPM = %d, want 150", custom.RateLimitRPM)
	}
	wantOrigins := []string{"https://app.ketiyama.local", "http://localhost:3000"}
	if !reflect.DeepEqual(custom.AllowedOrigins, wantOrigins) {
		t.Errorf("custom AllowedOrigins = %v, want %v", custom.AllowedOrigins, wantOrigins)
	}
}

func TestLoadEnvConfigPortNormalizationAndInvalidFallbacks(t *testing.T) {
	cases := []struct {
		name     string
		env      map[string]string
		wantAddr string
		wantTTL  time.Duration
		wantRPM  int
		wantOrig []string
	}{
		{
			name:     "colon port",
			env:      map[string]string{"PORT": ":8181"},
			wantAddr: ":8181",
			wantTTL:  300 * time.Second,
			wantRPM:  60,
		},
		{
			name:     "host and port",
			env:      map[string]string{"PORT": "127.0.0.1:8282"},
			wantAddr: "127.0.0.1:8282",
			wantTTL:  300 * time.Second,
			wantRPM:  60,
		},
		{
			name:     "ipv6 host and port",
			env:      map[string]string{"PORT": "[::1]:8383"},
			wantAddr: "[::1]:8383",
			wantTTL:  300 * time.Second,
			wantRPM:  60,
		},
		{
			name:     "invalid port non numeric",
			env:      map[string]string{"PORT": "not-a-port"},
			wantAddr: ":8080",
			wantTTL:  300 * time.Second,
			wantRPM:  60,
		},
		{
			name:     "invalid port out of range",
			env:      map[string]string{"PORT": "70000"},
			wantAddr: ":8080",
			wantTTL:  300 * time.Second,
			wantRPM:  60,
		},
		{
			name:     "invalid port zero",
			env:      map[string]string{"PORT": "0"},
			wantAddr: ":8080",
			wantTTL:  300 * time.Second,
			wantRPM:  60,
		},
		{
			name:     "invalid host colon port",
			env:      map[string]string{"PORT": ":abc"},
			wantAddr: ":8080",
			wantTTL:  300 * time.Second,
			wantRPM:  60,
		},
		{
			name:     "disable cache and rate limit with zero",
			env:      map[string]string{"CACHE_TTL_SECONDS": "0", "RATE_LIMIT_RPM": "0", "ALLOWED_ORIGINS": "*"},
			wantAddr: ":8080",
			wantTTL:  -1,
			wantRPM:  -1,
			wantOrig: []string{"*"},
		},
		{
			name:     "disable cache and rate limit with negative",
			env:      map[string]string{"CACHE_TTL_SECONDS": "-5", "RATE_LIMIT_RPM": "-10"},
			wantAddr: ":8080",
			wantTTL:  -1,
			wantRPM:  -1,
		},
		{
			name:     "invalid cache and rate limit fall back to defaults",
			env:      map[string]string{"CACHE_TTL_SECONDS": "abc", "RATE_LIMIT_RPM": "xyz"},
			wantAddr: ":8080",
			wantTTL:  300 * time.Second,
			wantRPM:  60,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := LoadEnvConfigFrom(func(key string) string { return tc.env[key] })
			if cfg.Addr != tc.wantAddr {
				t.Errorf("Addr = %q, want %q", cfg.Addr, tc.wantAddr)
			}
			if cfg.CacheTTL != tc.wantTTL {
				t.Errorf("CacheTTL = %v, want %v", cfg.CacheTTL, tc.wantTTL)
			}
			if cfg.RateLimitRPM != tc.wantRPM {
				t.Errorf("RateLimitRPM = %d, want %d", cfg.RateLimitRPM, tc.wantRPM)
			}
			if !reflect.DeepEqual(cfg.AllowedOrigins, tc.wantOrig) {
				t.Errorf("AllowedOrigins = %v, want %v", cfg.AllowedOrigins, tc.wantOrig)
			}
		})
	}

	// Confirm <= 0 actually disables cache & rate limiter when wired into NewServer.
	disabledCfg := LoadEnvConfigFrom(func(key string) string {
		switch key {
		case "CACHE_TTL_SECONDS":
			return "0"
		case "RATE_LIMIT_RPM":
			return "0"
		default:
			return ""
		}
	})
	srv := NewServer(disabledCfg.ServerConfig(nil, nil))
	if srv.Cache() != nil {
		t.Errorf("expected nil cache when CACHE_TTL_SECONDS=0")
	}
	if srv.limiter != nil {
		t.Errorf("expected nil rate limiter when RATE_LIMIT_RPM=0")
	}
}

func TestCORSAllowlistDisallowedAndPreflight(t *testing.T) {
	// 1. Explicit allowlist
	srv := NewServer(Config{
		RateLimitRPM:   -1,
		AllowedOrigins: []string{"https://app.heketiyama.dev", "http://localhost:3000"},
	})

	// Allowed origin GET
	reqAllowed := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	reqAllowed.Header.Set("Origin", "https://app.heketiyama.dev")
	recAllowed := httptest.NewRecorder()
	srv.ServeHTTP(recAllowed, reqAllowed)

	if recAllowed.Code != http.StatusOK {
		t.Fatalf("allowed GET status = %d, want 200", recAllowed.Code)
	}
	if got := recAllowed.Header().Get("Access-Control-Allow-Origin"); got != "https://app.heketiyama.dev" {
		t.Errorf("Access-Control-Allow-Origin = %q, want https://app.heketiyama.dev", got)
	}
	if got := recAllowed.Header().Get("Vary"); got != "Origin" {
		t.Errorf("Vary = %q, want Origin", got)
	}
	if got := recAllowed.Header().Get("Access-Control-Allow-Methods"); got != "GET, OPTIONS" {
		t.Errorf("Access-Control-Allow-Methods = %q, want GET, OPTIONS", got)
	}
	if got := recAllowed.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type, Accept" {
		t.Errorf("Access-Control-Allow-Headers = %q, want Content-Type, Accept", got)
	}

	// Disallowed / untrusted origin GET must NEVER reflect Origin
	reqEvil := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	reqEvil.Header.Set("Origin", "https://evil.attacker.example")
	recEvil := httptest.NewRecorder()
	srv.ServeHTTP(recEvil, reqEvil)

	if recEvil.Code != http.StatusOK {
		t.Fatalf("disallowed GET status = %d, want 200", recEvil.Code)
	}
	if got := recEvil.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("untrusted origin reflected! Access-Control-Allow-Origin = %q", got)
	}
	if got := recEvil.Header().Get("Vary"); got != "Origin" {
		t.Errorf("Vary = %q, want Origin", got)
	}

	// Preflight OPTIONS with allowed origin -> 204 No Content + CORS headers
	reqPreOK := httptest.NewRequest(http.MethodOptions, "/api/v1/discover/search", nil)
	reqPreOK.Header.Set("Origin", "http://localhost:3000")
	reqPreOK.Header.Set("Access-Control-Request-Method", "GET")
	recPreOK := httptest.NewRecorder()
	srv.ServeHTTP(recPreOK, reqPreOK)

	if recPreOK.Code != http.StatusNoContent {
		t.Fatalf("preflight OPTIONS status = %d, want 204", recPreOK.Code)
	}
	if recPreOK.Body.Len() != 0 {
		t.Errorf("expected empty body on 204 preflight, got %q", recPreOK.Body.String())
	}
	if got := recPreOK.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Errorf("preflight Access-Control-Allow-Origin = %q, want http://localhost:3000", got)
	}
	if got := recPreOK.Header().Get("Vary"); got != "Origin" {
		t.Errorf("preflight Vary = %q, want Origin", got)
	}
	if got := recPreOK.Header().Get("Access-Control-Allow-Methods"); got != "GET, OPTIONS" {
		t.Errorf("preflight Access-Control-Allow-Methods = %q, want GET, OPTIONS", got)
	}
	if got := recPreOK.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type, Accept" {
		t.Errorf("preflight Access-Control-Allow-Headers = %q, want Content-Type, Accept", got)
	}

	// Preflight OPTIONS with untrusted origin -> 204 No Content WITHOUT Access-Control-Allow-Origin
	reqPreEvil := httptest.NewRequest(http.MethodOptions, "/api/v1/discover/search", nil)
	reqPreEvil.Header.Set("Origin", "https://evil.attacker.example")
	recPreEvil := httptest.NewRecorder()
	srv.ServeHTTP(recPreEvil, reqPreEvil)

	if recPreEvil.Code != http.StatusNoContent {
		t.Fatalf("disallowed preflight status = %d, want 204", recPreEvil.Code)
	}
	if got := recPreEvil.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("untrusted preflight reflected origin: %q", got)
	}

	// 2. Wildcard "*"
	srvWildcard := NewServer(Config{
		RateLimitRPM:   -1,
		AllowedOrigins: []string{"*"},
	})
	reqWild := httptest.NewRequest(http.MethodGet, "/v1/health", nil)
	reqWild.Header.Set("Origin", "https://any.example")
	recWild := httptest.NewRecorder()
	srvWildcard.ServeHTTP(recWild, reqWild)

	if got := recWild.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("wildcard Access-Control-Allow-Origin = %q, want *", got)
	}
	if got := recWild.Header().Get("Vary"); got != "Origin" {
		t.Errorf("wildcard Vary = %q, want Origin", got)
	}
}

func TestStructuredJSONLoggingAndNoSecretLeakage(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	srv := NewServer(Config{
		CacheTTL:     60 * time.Second,
		RateLimitRPM: 2,
		Logger:       logger,
		Now:          func() time.Time { return now },
	})

	// 1. Search MISS with sensitive query param & secret headers
	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=TaylorSecretQuery&slowOnly=true", nil)
	req1.Header.Set("Authorization", "Bearer top-secret-bearer-token")
	req1.Header.Set("Cookie", "session=top-secret-cookie-value")
	req1.Header.Set("X-API-Key", "top-secret-api-key")
	rec1 := httptest.NewRecorder()
	srv.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("req1 status = %d, want 200", rec1.Code)
	}

	// 2. Same search -> Cache HIT
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=TaylorSecretQuery&slowOnly=true", nil)
	rec2 := httptest.NewRecorder()
	srv.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("req2 status = %d, want 200", rec2.Code)
	}

	// 3. 3rd request -> Rate Limited (429)
	req3 := httptest.NewRequest(http.MethodGet, "/api/v1/health?secret=abc", nil)
	rec3 := httptest.NewRecorder()
	srv.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusTooManyRequests {
		t.Fatalf("req3 status = %d, want 429", rec3.Code)
	}

	rawLogs := logBuf.String()
	forbidden := []string{
		"TaylorSecretQuery",
		"q=",
		"slowOnly",
		"secret=abc",
		"Bearer",
		"top-secret-bearer-token",
		"Authorization",
		"top-secret-cookie-value",
		"Cookie",
		"top-secret-api-key",
		"X-API-Key",
	}
	for _, needle := range forbidden {
		if strings.Contains(rawLogs, needle) {
			t.Errorf("log output leaked forbidden string %q in:\n%s", needle, rawLogs)
		}
	}

	lines := strings.Split(strings.TrimSpace(rawLogs), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 JSON log lines, got %d:\n%s", len(lines), rawLogs)
	}

	type logEntry struct {
		Method      string `json:"method"`
		Path        string `json:"path"`
		Status      int    `json:"status"`
		DurationMs  int64  `json:"duration_ms"`
		Cache       string `json:"cache"`
		RateLimited bool   `json:"rate_limited"`
	}

	var entries []logEntry
	for i, line := range lines {
		var e logEntry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("line %d is not valid JSON: %v (line=%s)", i, err, line)
		}
		entries = append(entries, e)
	}

	if entries[0].Method != "GET" || entries[0].Path != "/api/v1/discover/search" || entries[0].Status != 200 || entries[0].Cache != "miss" || entries[0].RateLimited {
		t.Errorf("unexpected log entry[0]: %+v", entries[0])
	}
	if entries[1].Method != "GET" || entries[1].Path != "/api/v1/discover/search" || entries[1].Status != 200 || entries[1].Cache != "hit" || entries[1].RateLimited {
		t.Errorf("unexpected log entry[1]: %+v", entries[1])
	}
	if entries[2].Method != "GET" || entries[2].Path != "/api/v1/health" || entries[2].Status != 429 || entries[2].Cache != "bypass" || !entries[2].RateLimited {
		t.Errorf("unexpected log entry[2]: %+v", entries[2])
	}
}

type pipeAddr struct{}

func (pipeAddr) Network() string { return "pipe" }
func (pipeAddr) String() string  { return "pipe:0" }

type pipeListener struct {
	connCh chan net.Conn
	done   chan struct{}
	once   sync.Once
}

func newPipeListener() *pipeListener {
	return &pipeListener{
		connCh: make(chan net.Conn),
		done:   make(chan struct{}),
	}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.connCh:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	l.once.Do(func() { close(l.done) })
	return nil
}

func (l *pipeListener) Addr() net.Addr {
	return pipeAddr{}
}

func (l *pipeListener) DialContext(ctx context.Context, _, _ string) (net.Conn, error) {
	serverConn, clientConn := net.Pipe()
	select {
	case l.connCh <- serverConn:
		return clientConn, nil
	case <-l.done:
		_ = serverConn.Close()
		_ = clientConn.Close()
		return nil, net.ErrClosed
	case <-ctx.Done():
		_ = serverConn.Close()
		_ = clientConn.Close()
		return nil, ctx.Err()
	}
}

func TestGracefulShutdownHelper(t *testing.T) {
	ln := newPipeListener()
	client := &http.Client{
		Transport: &http.Transport{
			DialContext:       ln.DialContext,
			DisableKeepAlives: true,
		},
	}

	inFlightStarted := make(chan struct{})
	releaseInFlight := make(chan struct{})

	mux := http.NewServeMux()
	mux.Handle("/api/v1/health", NewServer(Config{RateLimitRPM: -1}))
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		close(inFlightStarted)
		<-releaseInFlight
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	httpServer := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 2 * time.Second,
	}

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- ServeListenerWithGracefulShutdown(ctx, ln, httpServer, 2*time.Second, logger)
	}()

	// Verify health check works while running.
	resp, err := client.Get("http://pipe.local/api/v1/health")
	if err != nil {
		t.Fatalf("health GET failed: %v", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d, want 200", resp.StatusCode)
	}

	// Start an in-flight request, then trigger shutdown and confirm it completes cleanly.
	inFlightResp := make(chan int, 1)
	inFlightErr := make(chan error, 1)
	go func() {
		r, reqErr := client.Get("http://pipe.local/slow")
		if reqErr != nil {
			inFlightErr <- reqErr
			return
		}
		_, _ = io.ReadAll(r.Body)
		_ = r.Body.Close()
		inFlightResp <- r.StatusCode
	}()

	<-inFlightStarted
	cancel()

	// Give Shutdown a moment to begin waiting, then release the in-flight handler.
	time.Sleep(30 * time.Millisecond)
	close(releaseInFlight)

	select {
	case reqErr := <-inFlightErr:
		t.Fatalf("in-flight request failed during graceful shutdown: %v", reqErr)
	case status := <-inFlightResp:
		if status != http.StatusOK {
			t.Fatalf("in-flight request status = %d, want 200", status)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for in-flight request")
	}

	select {
	case srvErr := <-serveDone:
		if srvErr != nil {
			t.Fatalf("ServeListenerWithGracefulShutdown returned error: %v", srvErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for server shutdown")
	}

	logs := logBuf.String()
	if !strings.Contains(logs, "proxy server shutting down") || !strings.Contains(logs, "proxy server stopped cleanly") {
		t.Errorf("expected structured shutdown logs, got:\n%s", logs)
	}
}
