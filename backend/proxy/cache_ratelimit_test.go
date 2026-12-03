package proxy

import (
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestTTLCacheHitMissAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	cache := NewTTLCache(30*time.Second, func() time.Time { return now })

	if _, ok := cache.Get("missing"); ok {
		t.Fatal("expected cache miss on empty cache")
	}
	if cache.Misses() != 1 || cache.Hits() != 0 {
		t.Fatalf("unexpected stats after miss: hits=%d misses=%d", cache.Hits(), cache.Misses())
	}

	cache.Set("k1", "v1")
	if v, ok := cache.Get("k1"); !ok || v != "v1" {
		t.Fatalf("expected cache hit for k1, got ok=%v v=%v", ok, v)
	}
	if cache.Hits() != 1 {
		t.Fatalf("expected 1 hit, got %d", cache.Hits())
	}

	// Advance clock by 29s (still valid).
	now = now.Add(29 * time.Second)
	if _, ok := cache.Get("k1"); !ok {
		t.Fatal("expected cache hit before TTL expiry")
	}

	// Advance clock past 30s TTL -> expired.
	now = now.Add(2 * time.Second)
	if _, ok := cache.Get("k1"); ok {
		t.Fatal("expected cache miss after TTL expiry")
	}
	if cache.Hits() != 2 || cache.Misses() != 2 {
		t.Fatalf("unexpected final stats: hits=%d misses=%d", cache.Hits(), cache.Misses())
	}
}

func TestTTLCacheConcurrency(t *testing.T) {
	cache := NewTTLCache(time.Minute, nil)
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				cache.Set("shared", id+i)
				_, _ = cache.Get("shared")
			}
		}(g)
	}
	wg.Wait()
}

func TestRateLimiterPerIPAndClockExpiry(t *testing.T) {
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	rl := NewRateLimiter(3, time.Minute, func() time.Time { return now })

	for i := 0; i < 3; i++ {
		allowed, retry := rl.Allow("10.0.0.1")
		if !allowed || retry != 0 {
			t.Fatalf("request %d should be allowed, got allowed=%v retry=%v", i+1, allowed, retry)
		}
	}

	// 4th request from same IP within window is rejected.
	allowed, retry := rl.Allow("10.0.0.1")
	if allowed || retry < time.Second {
		t.Fatalf("expected rate limit rejection with retry >= 1s, got allowed=%v retry=%v", allowed, retry)
	}

	// Different IP is unaffected.
	if okOther, _ := rl.Allow("10.0.0.2"); !okOther {
		t.Fatal("expected separate IP to have its own bucket")
	}

	// Advance clock past window -> IP is allowed again.
	now = now.Add(61 * time.Second)
	if okAfter, _ := rl.Allow("10.0.0.1"); !okAfter {
		t.Fatal("expected IP to be allowed after window expiry")
	}
}

func TestExtractClientIP(t *testing.T) {
	r1 := httptest.NewRequest("GET", "/api/v1/health", nil)
	r1.RemoteAddr = "192.168.1.5:43210"
	r1.Header.Set("X-Forwarded-For", "203.0.113.9, 10.0.0.1")
	if got := ExtractClientIP(r1); got != "203.0.113.9" {
		t.Errorf("expected first X-Forwarded-For IP, got %q", got)
	}

	r2 := httptest.NewRequest("GET", "/api/v1/health", nil)
	r2.RemoteAddr = "127.0.0.1:9999"
	if got := ExtractClientIP(r2); got != "127.0.0.1" {
		t.Errorf("expected RemoteAddr host 127.0.0.1, got %q", got)
	}
}
