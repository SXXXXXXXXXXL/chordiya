package proxy

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	defaultCacheTTL        = 5 * time.Minute
	defaultRateLimitRPM    = 60
	defaultRateLimitWindow = time.Minute
	defaultSearchLimit     = 15
	maxSearchLimit         = 30
)

// Config configures the Discover proxy HTTP server.
type Config struct {
	Provider        UpstreamProvider
	CacheTTL        time.Duration
	RateLimitRPM    int
	RateLimitWindow time.Duration
	Now             func() time.Time
}

// Server exposes the clean JSON Discover proxy HTTP API.
type Server struct {
	provider UpstreamProvider
	cache    *TTLCache
	limiter  *RateLimiter
	handler  http.Handler
}

// NewServer constructs a configured Discover proxy server with all primary (/api/v1) and alias (/v1) routes.
func NewServer(cfg Config) *Server {
	provider := cfg.Provider
	if provider == nil {
		provider = NewCuratedCatalogProvider()
	}

	nowFn := cfg.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	cacheTTL := cfg.CacheTTL
	if cacheTTL == 0 {
		cacheTTL = defaultCacheTTL
	}
	var cache *TTLCache
	if cacheTTL > 0 {
		cache = NewTTLCache(cacheTTL, nowFn)
	}

	rpm := cfg.RateLimitRPM
	if rpm == 0 {
		rpm = defaultRateLimitRPM
	}
	window := cfg.RateLimitWindow
	if window <= 0 {
		window = defaultRateLimitWindow
	}
	var limiter *RateLimiter
	if rpm > 0 {
		limiter = NewRateLimiter(rpm, window, nowFn)
	}

	s := &Server{
		provider: provider,
		cache:    cache,
		limiter:  limiter,
	}

	mux := http.NewServeMux()
	// Mount both /api/v1/... primary and /v1/... alias on identical handlers.
	mux.HandleFunc("/api/v1/health", s.handleHealth)
	mux.HandleFunc("/v1/health", s.handleHealth)

	mux.HandleFunc("/api/v1/discover/search", s.handleSearch)
	mux.HandleFunc("/v1/discover/search", s.handleSearch)

	mux.HandleFunc("/api/v1/discover/songs/{external_id}", s.handleGetSong)
	mux.HandleFunc("/v1/discover/songs/{externalId}", s.handleGetSong)

	mux.HandleFunc("/", s.handleNotFound)

	s.handler = s.withMiddleware(mux)
	return s
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

// Cache returns the server's TTL cache instance (may be nil if caching is disabled).
func (s *Server) Cache() *TTLCache {
	return s.cache
}

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		defer func() {
			if rec := recover(); rec != nil {
				writeError(w, http.StatusInternalServerError, ErrCodeUpstreamUnavailable, "internal server error")
			}
		}()

		if s.limiter != nil {
			ip := ExtractClientIP(r)
			if allowed, retryAfter := s.limiter.Allow(ip); !allowed {
				secs := int(math.Ceil(retryAfter.Seconds()))
				if secs < 1 {
					secs = 1
				}
				w.Header().Set("Retry-After", strconv.Itoa(secs))
				writeError(w, http.StatusTooManyRequests, ErrCodeRateLimited, "too many requests; please wait a moment and try again")
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	writeError(w, http.StatusNotFound, ErrCodeNotFound, "requested endpoint was not found")
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, ErrCodeInvalidQuery, "method not allowed; only GET is supported")
		return
	}
	writeJSON(w, http.StatusOK, HealthResponse{
		Status:  "ok",
		Service: "he-ketiyama-proxy",
		Version: "v1",
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, ErrCodeInvalidQuery, "method not allowed; only GET is supported")
		return
	}

	qValues := r.URL.Query()
	query := strings.TrimSpace(qValues.Get("q"))
	if utf8.RuneCountInString(query) < 2 {
		writeError(w, http.StatusBadRequest, ErrCodeInvalidQuery, "query parameter 'q' is required and must be at least 2 characters")
		return
	}

	easyOnly, err := parseBoolQuery(qValues, "easy_only", "easyOnly", false)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeInvalidQuery, err.Error())
		return
	}

	slowOnly, err := parseBoolQuery(qValues, "slow_only", "slowOnly", false)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeInvalidQuery, err.Error())
		return
	}

	simplify, err := parseBoolQuery(qValues, "simplify", "", true)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeInvalidQuery, err.Error())
		return
	}

	limit := defaultSearchLimit
	if rawLimit := strings.TrimSpace(qValues.Get("limit")); rawLimit != "" {
		parsedLimit, convErr := strconv.Atoi(rawLimit)
		if convErr != nil || parsedLimit < 1 {
			writeError(w, http.StatusBadRequest, ErrCodeInvalidQuery, "query parameter 'limit' must be a positive integer")
			return
		}
		if parsedLimit > maxSearchLimit {
			parsedLimit = maxSearchLimit
		}
		limit = parsedLimit
	}

	cacheKey := fmt.Sprintf("search:q=%s|easy=%t|slow=%t|simp=%t|limit=%d",
		strings.ToLower(query), easyOnly, slowOnly, simplify, limit)

	if s.cache != nil {
		if cachedVal, hit := s.cache.Get(cacheKey); hit {
			if cachedResp, ok := cachedVal.(DiscoverSearchResponse); ok {
				cachedResp.Cached = true
				w.Header().Set("X-Cache", "HIT")
				writeJSON(w, http.StatusOK, cachedResp)
				return
			}
		}
	}

	rawItems, err := s.provider.Search(r.Context(), query)
	if err != nil {
		if errors.Is(err, ErrSongNotFound) {
			writeError(w, http.StatusNotFound, ErrCodeNotFound, "no songs found")
			return
		}
		writeError(w, http.StatusServiceUnavailable, ErrCodeUpstreamUnavailable, "discover catalog is temporarily unavailable")
		return
	}

	results := make([]DiscoverSearchResult, 0, len(rawItems))
	parseFailures := 0
	for _, rawItem := range rawItems {
		cleanItem, sanErr := SanitizeSearchItem(rawItem, simplify)
		if sanErr != nil {
			parseFailures++
			continue
		}
		if easyOnly && cleanItem.HasBarreChords {
			continue
		}
		if slowOnly && cleanItem.Bpm > 82 {
			continue
		}
		results = append(results, cleanItem)
		if len(results) >= limit {
			break
		}
	}

	if len(rawItems) > 0 && len(results) == 0 && parseFailures == len(rawItems) {
		writeError(w, http.StatusBadGateway, ErrCodeParseFailed, "upstream search results could not be safely parsed")
		return
	}

	resp := DiscoverSearchResponse{
		Results: results,
		Cached:  false,
	}
	if s.cache != nil {
		s.cache.Set(cacheKey, resp)
		w.Header().Set("X-Cache", "MISS")
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleGetSong(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, ErrCodeInvalidQuery, "method not allowed; only GET is supported")
		return
	}

	externalID := strings.TrimSpace(r.PathValue("external_id"))
	if externalID == "" {
		externalID = strings.TrimSpace(r.PathValue("externalId"))
	}
	if externalID == "" || strings.ContainsAny(externalID, "<>\"'`") {
		writeError(w, http.StatusBadRequest, ErrCodeInvalidQuery, "invalid song externalId")
		return
	}

	simplify, err := parseBoolQuery(r.URL.Query(), "simplify", "", true)
	if err != nil {
		writeError(w, http.StatusBadRequest, ErrCodeInvalidQuery, err.Error())
		return
	}

	cacheKey := fmt.Sprintf("song:id=%s|simp=%t", externalID, simplify)
	if s.cache != nil {
		if cachedVal, hit := s.cache.Get(cacheKey); hit {
			if cachedSong, ok := cachedVal.(DiscoverSongResponse); ok {
				w.Header().Set("X-Cache", "HIT")
				writeJSON(w, http.StatusOK, cachedSong)
				return
			}
		}
	}

	rawSong, err := s.provider.FetchSong(r.Context(), externalID)
	if err != nil {
		switch {
		case errors.Is(err, ErrSongNotFound):
			writeError(w, http.StatusNotFound, ErrCodeNotFound, "requested song was not found")
		default:
			writeError(w, http.StatusServiceUnavailable, ErrCodeUpstreamUnavailable, "discover catalog is temporarily unavailable")
		}
		return
	}
	if rawSong == nil {
		writeError(w, http.StatusNotFound, ErrCodeNotFound, "requested song was not found")
		return
	}

	cleanSong, err := SanitizeSong(*rawSong, simplify)
	if err != nil {
		if errors.Is(err, ErrParseFailed) {
			writeError(w, http.StatusBadGateway, ErrCodeParseFailed, "upstream song payload could not be parsed into clean ChordPro")
			return
		}
		writeError(w, http.StatusInternalServerError, ErrCodeUpstreamUnavailable, "failed to process song")
		return
	}

	if s.cache != nil {
		s.cache.Set(cacheKey, cleanSong)
		w.Header().Set("X-Cache", "MISS")
	}
	writeJSON(w, http.StatusOK, cleanSong)
}

func parseBoolQuery(values url.Values, primaryKey, aliasKey string, defaultVal bool) (bool, error) {
	if values.Has(primaryKey) {
		raw := strings.TrimSpace(values.Get(primaryKey))
		if raw == "" {
			return defaultVal, nil
		}
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return false, fmt.Errorf("query parameter '%s' must be a boolean", primaryKey)
		}
		return parsed, nil
	}
	if aliasKey != "" && values.Has(aliasKey) {
		raw := strings.TrimSpace(values.Get(aliasKey))
		if raw == "" {
			return defaultVal, nil
		}
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return false, fmt.Errorf("query parameter '%s' must be a boolean", aliasKey)
		}
		return parsed, nil
	}
	return defaultVal, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrorEnvelope{
		Error: ErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}
