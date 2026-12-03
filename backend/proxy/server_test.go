package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

type stubProvider struct {
	searchFn func(ctx context.Context, query string) ([]RawUpstreamSearchItem, error)
	fetchFn  func(ctx context.Context, externalID string) (*RawUpstreamSong, error)
}

func (s *stubProvider) Search(ctx context.Context, query string) ([]RawUpstreamSearchItem, error) {
	return s.searchFn(ctx, query)
}

func (s *stubProvider) FetchSong(ctx context.Context, externalID string) (*RawUpstreamSong, error) {
	return s.fetchFn(ctx, externalID)
}

func assertJSONSecurityHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("expected Content-Type application/json; charset=utf-8, got %q", ct)
	}
	if nosniff := rec.Header().Get("X-Content-Type-Options"); nosniff != "nosniff" {
		t.Errorf("expected X-Content-Type-Options: nosniff, got %q", nosniff)
	}
}

func assertErrorEnvelope(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("expected status %d, got %d (body=%s)", wantStatus, rec.Code, rec.Body.String())
	}
	assertJSONSecurityHeaders(t, rec)
	var env ErrorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("expected valid JSON error envelope, got err=%v body=%s", err, rec.Body.String())
	}
	if env.Error.Code != wantCode {
		t.Errorf("expected error code %q, got %q (msg=%q)", wantCode, env.Error.Code, env.Error.Message)
	}
	if strings.TrimSpace(env.Error.Message) == "" {
		t.Errorf("expected non-empty error message")
	}
}

func TestCuratedCatalogCoverage(t *testing.T) {
	p := NewCuratedCatalogProvider()
	if len(p.entries) < 10 {
		t.Fatalf("expected >= 10 curated songs, got %d", len(p.entries))
	}

	var slowCount, moderatePlusCount, barreCount, openCount int
	for _, e := range p.entries {
		res, err := SanitizeSearchItem(e.search, false)
		if err != nil {
			t.Fatalf("catalog item %s failed sanitize: %v", e.search.ExternalID, err)
		}
		if _, err := SanitizeSong(e.song, false); err != nil {
			t.Fatalf("catalog song %s failed sanitize: %v", e.song.ExternalID, err)
		}
		if res.Bpm <= 82 {
			slowCount++
		} else {
			moderatePlusCount++
		}
		if res.HasBarreChords {
			barreCount++
		} else {
			openCount++
		}
	}
	if slowCount == 0 || moderatePlusCount == 0 || barreCount == 0 || openCount == 0 {
		t.Fatalf("catalog lacks diversity: slow=%d mod+=%d barre=%d open=%d",
			slowCount, moderatePlusCount, barreCount, openCount)
	}
}

func TestHealthRoutesPrimaryAndAlias(t *testing.T) {
	srv := NewServer(Config{})

	for _, path := range []string{"/api/v1/health", "/v1/health"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d", path, rec.Code)
		}
		assertJSONSecurityHeaders(t, rec)

		var resp HealthResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal health %s: %v", path, err)
		}
		if resp.Status != "ok" || resp.Service != "he-ketiyama-proxy" || resp.Version != "v1" {
			t.Errorf("unexpected health payload for %s: %+v", path, resp)
		}
	}
}

func TestSearchFiltersSimplificationLimitAndAlias(t *testing.T) {
	srv := NewServer(Config{})

	// 1. Default simplify=true on Taylor Swift songs; verify both /api/v1 and /v1 return identical results.
	for _, base := range []string{"/api/v1/discover/search", "/v1/discover/search"} {
		req := httptest.NewRequest(http.MethodGet, base+"?q=Taylor", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", base, rec.Code, rec.Body.String())
		}
		assertJSONSecurityHeaders(t, rec)

		var resp DiscoverSearchResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal search: %v", err)
		}
		if len(resp.Results) < 5 {
			t.Fatalf("expected >= 5 Taylor Swift results on %s, got %d", base, len(resp.Results))
		}
		// Verify Cardigan preview chords simplified F -> FMaj7.
		foundCardigan := false
		for _, item := range resp.Results {
			if item.ExternalID == "src_ts_cardigan_01" {
				foundCardigan = true
				if !item.HasBarreChords || !item.EasyModeReady || !item.VerifiedClean {
					t.Errorf("unexpected Cardigan flags: %+v", item)
				}
				if !reflect.DeepEqual(item.PreviewChords, []string{"Am", "FMaj7", "C", "G", "Dm"}) {
					t.Errorf("expected simplified Cardigan previewChords, got %v", item.PreviewChords)
				}
			}
		}
		if !foundCardigan {
			t.Errorf("expected Cardigan in Taylor search results")
		}
	}

	// 2. easy_only=true & easyOnly=true filter out barre-chord songs.
	for _, param := range []string{"easy_only=true", "easyOnly=true"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Taylor&"+param, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		var resp DiscoverSearchResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal easy search: %v", err)
		}
		if len(resp.Results) == 0 {
			t.Fatalf("expected open-chord Taylor Swift matches for %s", param)
		}
		for _, item := range resp.Results {
			if item.HasBarreChords {
				t.Errorf("%s included barre-chord song %s", param, item.Title)
			}
		}
	}

	// 3. slow_only=true & slowOnly=true filter to <= 82 BPM.
	for _, param := range []string{"slow_only=true", "slowOnly=true"} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=NIKI&"+param, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		var resp DiscoverSearchResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal slow search: %v", err)
		}
		if len(resp.Results) == 0 {
			t.Fatalf("expected slow NIKI matches for %s", param)
		}
		for _, item := range resp.Results {
			if item.Bpm > 82 || item.TempoLabel != "Slow" {
				t.Errorf("%s included non-slow song %s (bpm=%d label=%s)", param, item.Title, item.Bpm, item.TempoLabel)
			}
		}
	}

	// 4. simplify=false keeps original F/Bm/F#m chords.
	reqRaw := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Cardigan&simplify=false", nil)
	recRaw := httptest.NewRecorder()
	srv.ServeHTTP(recRaw, reqRaw)
	var respRaw DiscoverSearchResponse
	if err := json.Unmarshal(recRaw.Body.Bytes(), &respRaw); err != nil {
		t.Fatalf("unmarshal raw search: %v", err)
	}
	if len(respRaw.Results) != 1 || !reflect.DeepEqual(respRaw.Results[0].PreviewChords, []string{"Am", "F", "C", "G", "Dm"}) {
		t.Errorf("expected unsimplified Cardigan preview chords, got %+v", respRaw.Results)
	}

	// 5. limit=2 truncates cleanly; empty results serialize [] not null.
	reqLim := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Taylor&limit=2", nil)
	recLim := httptest.NewRecorder()
	srv.ServeHTTP(recLim, reqLim)
	var respLim DiscoverSearchResponse
	_ = json.Unmarshal(recLim.Body.Bytes(), &respLim)
	if len(respLim.Results) != 2 {
		t.Errorf("expected limit=2 results, got %d", len(respLim.Results))
	}

	reqEmpty := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=zzznomatch", nil)
	recEmpty := httptest.NewRecorder()
	srv.ServeHTTP(recEmpty, reqEmpty)
	if recEmpty.Code != http.StatusOK || !strings.Contains(recEmpty.Body.String(), `"results":[]`) {
		t.Errorf("expected empty JSON array for no matches, got status=%d body=%s", recEmpty.Code, recEmpty.Body.String())
	}
}

func TestSongDetailRoutesAndRawSongInputCompatibility(t *testing.T) {
	srv := NewServer(Config{})

	for _, path := range []string{"/api/v1/discover/songs/src_ts_cardigan_01", "/v1/discover/songs/src_ts_cardigan_01"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", path, rec.Code, rec.Body.String())
		}
		assertJSONSecurityHeaders(t, rec)

		var song DiscoverSongResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &song); err != nil {
			t.Fatalf("unmarshal song: %v", err)
		}
		if song.ExternalID != "src_ts_cardigan_01" || song.Title != "Cardigan" || song.Artist != "Taylor Swift" {
			t.Errorf("unexpected song metadata: %+v", song)
		}
		if !strings.Contains(song.ChordproBody, "{start_of_verse: Verse 1}") || !strings.Contains(song.ChordproBody, "[FMaj7]") {
			t.Errorf("expected normalized simplified ChordPro body, got:\n%s", song.ChordproBody)
		}
		if !song.HasBarreChords || !song.EasyModeReady || !song.VerifiedClean {
			t.Errorf("unexpected song flags: %+v", song)
		}

		// Verify all documented RawSongInput keys exist in JSON output.
		var rawMap map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &rawMap)
		for _, k := range []string{
			"externalId", "title", "artist", "bpm", "tempoLabel", "capoFret",
			"strummingPattern", "originalKey", "chordproBody", "chords",
			"hasBarreChords", "easyModeReady", "verifiedClean",
		} {
			if _, ok := rawMap[k]; !ok {
				t.Errorf("song response JSON missing key %q", k)
			}
		}
	}

	// simplify=false returns unsimplified F.
	reqUnsimp := httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/src_ts_cardigan_01?simplify=false", nil)
	recUnsimp := httptest.NewRecorder()
	srv.ServeHTTP(recUnsimp, reqUnsimp)
	var uns DiscoverSongResponse
	_ = json.Unmarshal(recUnsimp.Body.Bytes(), &uns)
	if !reflect.DeepEqual(uns.Chords, []string{"Am", "F", "C", "G", "Dm"}) {
		t.Errorf("expected unsimplified chords for simplify=false, got %v", uns.Chords)
	}
}

func TestCacheHitMissAndTTLExpiryViaServer(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	providerCalls := 0
	base := NewCuratedCatalogProvider()
	counted := &stubProvider{
		searchFn: func(ctx context.Context, query string) ([]RawUpstreamSearchItem, error) {
			providerCalls++
			return base.Search(ctx, query)
		},
		fetchFn: func(ctx context.Context, externalID string) (*RawUpstreamSong, error) {
			providerCalls++
			return base.FetchSong(ctx, externalID)
		},
	}

	srv := NewServer(Config{
		Provider:     counted,
		CacheTTL:     30 * time.Second,
		RateLimitRPM: 100,
		Now:          func() time.Time { return now },
	})

	// 1st search -> MISS, cached=false.
	r1 := httptest.NewRecorder()
	srv.ServeHTTP(r1, httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Lover", nil))
	if r1.Header().Get("X-Cache") != "MISS" {
		t.Fatalf("expected X-Cache: MISS, got %q", r1.Header().Get("X-Cache"))
	}
	var resp1 DiscoverSearchResponse
	_ = json.Unmarshal(r1.Body.Bytes(), &resp1)
	if resp1.Cached {
		t.Errorf("expected cached=false on first request")
	}

	// 2nd search (same params via /v1 alias) -> HIT, cached=true, provider not called again.
	r2 := httptest.NewRecorder()
	srv.ServeHTTP(r2, httptest.NewRequest(http.MethodGet, "/v1/discover/search?q=lover", nil))
	if r2.Header().Get("X-Cache") != "HIT" {
		t.Fatalf("expected X-Cache: HIT, got %q", r2.Header().Get("X-Cache"))
	}
	var resp2 DiscoverSearchResponse
	_ = json.Unmarshal(r2.Body.Bytes(), &resp2)
	if !resp2.Cached {
		t.Errorf("expected cached=true on second request")
	}
	if providerCalls != 1 {
		t.Errorf("expected 1 upstream Search call, got %d", providerCalls)
	}

	// Advance past TTL -> MISS again.
	now = now.Add(31 * time.Second)
	r3 := httptest.NewRecorder()
	srv.ServeHTTP(r3, httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Lover", nil))
	if r3.Header().Get("X-Cache") != "MISS" {
		t.Fatalf("expected X-Cache: MISS after TTL expiry, got %q", r3.Header().Get("X-Cache"))
	}
	if providerCalls != 2 {
		t.Errorf("expected 2 upstream Search calls after expiry, got %d", providerCalls)
	}
}

func TestStrictJSONErrorsAndRateLimit(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	srv := NewServer(Config{
		RateLimitRPM: 3,
		Now:          func() time.Time { return now },
	})

	// 1. 400 INVALID_QUERY (missing/short q)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=a", nil))
	assertErrorEnvelope(t, rec, http.StatusBadRequest, ErrCodeInvalidQuery)

	// 2. 404 NOT_FOUND (unknown song + unknown path)
	rec404Song := httptest.NewRecorder()
	srv.ServeHTTP(rec404Song, httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/does_not_exist", nil))
	assertErrorEnvelope(t, rec404Song, http.StatusNotFound, ErrCodeNotFound)

	rec404Path := httptest.NewRecorder()
	srv.ServeHTTP(rec404Path, httptest.NewRequest(http.MethodGet, "/unknown/path", nil))
	assertErrorEnvelope(t, rec404Path, http.StatusNotFound, ErrCodeNotFound)

	// 3. 429 RATE_LIMITED on 4th request from same IP.
	rec429 := httptest.NewRecorder()
	srv.ServeHTTP(rec429, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	assertErrorEnvelope(t, rec429, http.StatusTooManyRequests, ErrCodeRateLimited)
	if rec429.Header().Get("Retry-After") == "" {
		t.Errorf("expected Retry-After header on 429 response")
	}

	// 4. 405 Method Not Allowed returns strict JSON INVALID_QUERY (use separate IP).
	for _, target := range []string{"/api/v1/health", "/api/v1/discover/search", "/api/v1/discover/songs/src_ts_lover_01"} {
		req := httptest.NewRequest(http.MethodPost, target, nil)
		req.RemoteAddr = "10.9.9.9:1234"
		rec405 := httptest.NewRecorder()
		srv.ServeHTTP(rec405, req)
		assertErrorEnvelope(t, rec405, http.StatusMethodNotAllowed, ErrCodeInvalidQuery)
	}
}

func TestUpstreamParseFailedAndUnavailableEnvelopes(t *testing.T) {
	srv := NewServer(Config{
		RateLimitRPM: -1,
		Provider: &stubProvider{
			searchFn: func(ctx context.Context, query string) ([]RawUpstreamSearchItem, error) {
				if query == "down" {
					return nil, ErrUpstreamUnavailable
				}
				return []RawUpstreamSearchItem{{ExternalID: "bad", Title: "<script>x</script>", Artist: "A"}}, nil
			},
			fetchFn: func(ctx context.Context, externalID string) (*RawUpstreamSong, error) {
				if externalID == "down" {
					return nil, errors.New("connection refused")
				}
				return &RawUpstreamSong{
					ExternalID: externalID,
					Title:      "Test",
					Artist:     "Artist",
					RawBody:    "<script>alert(1)</script>Advertisement",
				}, nil
			},
		},
	})

	// Search parse failure -> 502 PARSE_FAILED
	recSearchBad := httptest.NewRecorder()
	srv.ServeHTTP(recSearchBad, httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=bad", nil))
	assertErrorEnvelope(t, recSearchBad, http.StatusBadGateway, ErrCodeParseFailed)

	// Search upstream unavailable -> 503 UPSTREAM_UNAVAILABLE
	recSearchDown := httptest.NewRecorder()
	srv.ServeHTTP(recSearchDown, httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=down", nil))
	assertErrorEnvelope(t, recSearchDown, http.StatusServiceUnavailable, ErrCodeUpstreamUnavailable)

	// Song parse failure -> 502 PARSE_FAILED
	recSongBad := httptest.NewRecorder()
	srv.ServeHTTP(recSongBad, httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/bad_payload", nil))
	assertErrorEnvelope(t, recSongBad, http.StatusBadGateway, ErrCodeParseFailed)

	// Song upstream unavailable -> 503 UPSTREAM_UNAVAILABLE
	recSongDown := httptest.NewRecorder()
	srv.ServeHTTP(recSongDown, httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/down", nil))
	assertErrorEnvelope(t, recSongDown, http.StatusServiceUnavailable, ErrCodeUpstreamUnavailable)
}
