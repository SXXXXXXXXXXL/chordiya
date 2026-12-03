package proxy

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimiter enforces a thread-safe per-IP sliding-window request limit.
type RateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	nowFn  func() time.Time
	hits   map[string][]time.Time
}

// NewRateLimiter creates a per-IP rate limiter allowing up to limit requests per window.
func NewRateLimiter(limit int, window time.Duration, nowFn func() time.Time) *RateLimiter {
	if window <= 0 {
		window = time.Minute
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	return &RateLimiter{
		limit:  limit,
		window: window,
		nowFn:  nowFn,
		hits:   make(map[string][]time.Time),
	}
}

// Allow checks whether ip may proceed right now, returning retryAfter when rate limited.
func (rl *RateLimiter) Allow(ip string) (bool, time.Duration) {
	if rl == nil || rl.limit <= 0 {
		return true, 0
	}
	if ip == "" {
		ip = "unknown"
	}

	now := rl.nowFn()
	cutoff := now.Add(-rl.window)

	rl.mu.Lock()
	defer rl.mu.Unlock()

	timestamps := rl.hits[ip]
	pruned := timestamps[:0]
	for _, ts := range timestamps {
		if ts.After(cutoff) {
			pruned = append(pruned, ts)
		}
	}

	if len(pruned) >= rl.limit {
		rl.hits[ip] = pruned
		retryAfter := pruned[0].Add(rl.window).Sub(now)
		if retryAfter < time.Second {
			retryAfter = time.Second
		}
		return false, retryAfter
	}

	pruned = append(pruned, now)
	rl.hits[ip] = pruned
	return true, 0
}

// ExtractClientIP extracts the client IP from X-Forwarded-For (first entry) or RemoteAddr.
func ExtractClientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		candidate := strings.TrimSpace(first)
		if host, _, err := net.SplitHostPort(candidate); err == nil && host != "" {
			return host
		}
		if candidate != "" {
			return candidate
		}
	}

	addr := strings.TrimSpace(r.RemoteAddr)
	if host, _, err := net.SplitHostPort(addr); err == nil && host != "" {
		return host
	}
	if addr == "" {
		return "unknown"
	}
	return addr
}
