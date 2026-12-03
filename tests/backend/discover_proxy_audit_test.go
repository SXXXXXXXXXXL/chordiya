package backend_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"he-ketiyama/backend/local"
	"he-ketiyama/backend/local/chordpro"
	"he-ketiyama/backend/proxy"
)

type mockUpstreamProvider struct {
	mu          sync.Mutex
	searchCalls atomic.Int32
	fetchCalls  atomic.Int32
	searchFn    func(ctx context.Context, query string) ([]proxy.RawUpstreamSearchItem, error)
	fetchFn     func(ctx context.Context, externalID string) (*proxy.RawUpstreamSong, error)
}

func (m *mockUpstreamProvider) Search(ctx context.Context, query string) ([]proxy.RawUpstreamSearchItem, error) {
	m.searchCalls.Add(1)
	return m.searchFn(ctx, query)
}

func (m *mockUpstreamProvider) FetchSong(ctx context.Context, externalID string) (*proxy.RawUpstreamSong, error) {
	m.fetchCalls.Add(1)
	return m.fetchFn(ctx, externalID)
}

func assertStrictJSONHeaders(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json; charset=utf-8")
	}
	if nosniff := rec.Header().Get("X-Content-Type-Options"); nosniff != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want %q", nosniff, "nosniff")
	}
}

func assertStrictErrorEnvelope(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, wantStatus, rec.Body.String())
	}
	assertStrictJSONHeaders(t, rec)

	var rawMap map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &rawMap); err != nil {
		t.Fatalf("invalid JSON error body: %v (%s)", err, rec.Body.String())
	}
	errObj, ok := rawMap["error"].(map[string]any)
	if !ok {
		t.Fatalf("error envelope missing 'error' object: %s", rec.Body.String())
	}
	if len(rawMap) != 1 {
		t.Errorf("error envelope has unexpected top-level keys: %v", rawMap)
	}
	code, _ := errObj["code"].(string)
	msg, _ := errObj["message"].(string)
	if code != wantCode {
		t.Errorf("error.code = %q, want %q (message=%q)", code, wantCode, msg)
	}
	if strings.TrimSpace(msg) == "" {
		t.Errorf("error.message must be non-empty")
	}
}

func assertJSONHasExactKeys(t *testing.T, body []byte, required []string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("unmarshal JSON object: %v (body=%s)", err, string(body))
	}
	for _, k := range required {
		if _, ok := m[k]; !ok {
			t.Errorf("JSON missing required field %q (body=%s)", k, string(body))
		}
	}
	return m
}

func assertNoHTMLOrAdResidue(t *testing.T, label, payload string) {
	t.Helper()
	forbidden := []string{
		"<script", "</script", "<iframe", "</iframe", "<img", "<svg", "<object", "<embed", "<noscript",
		"<!--", "-->", "&lt;script", "&lt;iframe", "onerror=", "onload=", "onclick=",
		"javascript:", "data:text/html", "http://", "https://",
		"subscribe to pro", "upgrade to pro", "advertisement", "powered by", "ultimate-guitar", "chordify",
	}
	low := strings.ToLower(payload)
	for _, bad := range forbidden {
		if strings.Contains(low, bad) {
			t.Errorf("%s contains forbidden residue %q in payload:\n%s", label, bad, payload)
		}
	}
}

func TestDiscoverProxyRoutesAndSchemaCompliance(t *testing.T) {
	srv := proxy.NewServer(proxy.Config{})

	// 1. Health endpoints (/api/v1/health and /v1/health)
	for _, path := range []string{"/api/v1/health", "/v1/health"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
		}
		assertStrictJSONHeaders(t, rec)
		m := assertJSONHasExactKeys(t, rec.Body.Bytes(), []string{"status", "service", "version"})
		if m["status"] != "ok" || m["service"] != "he-ketiyama-proxy" || m["version"] != "v1" {
			t.Errorf("GET %s unexpected health payload: %v", path, m)
		}
	}

	// 2. Discover Search primary & alias routes return identical sanitized JSON schema
	var primaryBody, aliasBody string
	for _, path := range []string{"/api/v1/discover/search?q=Taylor", "/v1/discover/search?q=Taylor"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200 (body=%s)", path, rec.Code, rec.Body.String())
		}
		assertStrictJSONHeaders(t, rec)
		m := assertJSONHasExactKeys(t, rec.Body.Bytes(), []string{"results", "cached"})

		var resp proxy.DiscoverSearchResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("decode search response: %v", err)
		}
		if len(resp.Results) == 0 {
			t.Fatalf("GET %s returned 0 results", path)
		}
		rawResults := m["results"].([]any)
		firstObj, _ := json.Marshal(rawResults[0])
		assertJSONHasExactKeys(t, firstObj, []string{
			"externalId", "title", "artist", "bpm", "tempoLabel",
			"capoFret", "previewChords", "hasBarreChords", "easyModeReady", "verifiedClean",
		})
		for _, item := range resp.Results {
			if !item.VerifiedClean {
				t.Errorf("search item %s has verifiedClean=false", item.ExternalID)
			}
			if item.TempoLabel != "Slow" && item.TempoLabel != "Medium-Slow" && item.TempoLabel != "Moderate" {
				t.Errorf("search item %s invalid tempoLabel %q", item.ExternalID, item.TempoLabel)
			}
		}

		// Normalize cached boolean for primary vs alias structural parity check
		if strings.HasPrefix(path, "/api/v1/") {
			primaryBody = strings.Replace(rec.Body.String(), `"cached":true`, `"cached":false`, 1)
		} else {
			aliasBody = strings.Replace(rec.Body.String(), `"cached":true`, `"cached":false`, 1)
		}
	}
	if primaryBody != aliasBody {
		t.Errorf("primary vs alias search payload mismatch:\nprimary=%s\nalias=%s", primaryBody, aliasBody)
	}

	// 3. Discover Song detail primary & alias routes
	var primarySong, aliasSong string
	for _, path := range []string{"/api/v1/discover/songs/src_ts_lover_01", "/v1/discover/songs/src_ts_lover_01"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200 (body=%s)", path, rec.Code, rec.Body.String())
		}
		assertStrictJSONHeaders(t, rec)
		assertJSONHasExactKeys(t, rec.Body.Bytes(), []string{
			"externalId", "title", "artist", "bpm", "tempoLabel", "capoFret",
			"strummingPattern", "originalKey", "chordproBody", "chords",
			"hasBarreChords", "easyModeReady", "verifiedClean",
		})

		var song proxy.DiscoverSongResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &song); err != nil {
			t.Fatalf("decode song response: %v", err)
		}
		if song.ExternalID != "src_ts_lover_01" || song.Title != "Lover" || !song.VerifiedClean {
			t.Errorf("unexpected song response: %+v", song)
		}
		if strings.HasPrefix(path, "/api/v1/") {
			primarySong = rec.Body.String()
		} else {
			aliasSong = rec.Body.String()
		}
	}
	if primarySong != aliasSong {
		t.Errorf("primary vs alias song payload mismatch:\nprimary=%s\nalias=%s", primarySong, aliasSong)
	}
}

func TestDiscoverProxyAdversarialXSSHTMLAndParseFailed(t *testing.T) {
	adversarial := &mockUpstreamProvider{
		searchFn: func(ctx context.Context, query string) ([]proxy.RawUpstreamSearchItem, error) {
			if query == "allbad" {
				return []proxy.RawUpstreamSearchItem{
					{
						ExternalID:    "<script>alert(1)</script>",
						Title:         `<iframe src="https://evil.example/ad"></iframe>`,
						Artist:        "&lt;script&gt;alert(2)&lt;/script&gt;",
						Bpm:           72,
						PreviewChords: []string{"C", "G"},
					},
				}, nil
			}
			return []proxy.RawUpstreamSearchItem{
				{
					ExternalID:    "src_adv_clean_01",
					Title:         `<script>alert(1)</script>Autumn <b>Acoustic</b> &lt;script&gt;alert(2)&lt;/script&gt;`,
					Artist:        `<img src=x onerror="alert(1)">Indie <iframe src="https://track.example"></iframe>Artist`,
					Bpm:           74,
					CapoFret:      1,
					PreviewChords: []string{"C", "<script>bad</script>", "F", "Am", "G"},
					RawSnippet:    "<!-- comment -->Subscribe to Pro\n[C]Clean [F]line",
				},
			}, nil
		},
		fetchFn: func(ctx context.Context, externalID string) (*proxy.RawUpstreamSong, error) {
			switch externalID {
			case "src_adv_xss_song":
				return &proxy.RawUpstreamSong{
					ExternalID:       "src_adv_xss_song",
					Title:            `<script>alert(1)</script>Clean <img src=x onerror=alert(1)>Ballad`,
					Artist:           `<svg onload=alert(1)>x</svg>Acoustic &lt;script&gt;alert(9)&lt;/script&gt;Artist`,
					Bpm:              76,
					CapoFret:         2,
					StrummingPattern: `D  D U <script>bad()</script> U D U`,
					OriginalKey:      `C<b></b>`,
					RawBody: strings.Join([]string{
						"<!-- hidden tracking comment -->",
						`<script>alert(1)</script>`,
						`<iframe src="https://evil.example/embed"></iframe>`,
						`<img src=x onerror="javascript:alert(1)">`,
						`&lt;script&gt;alert("double")&lt;/script&gt;`,
						`&amp;lt;script&amp;gt;alert("triple")&amp;lt;/script&amp;gt;`,
						`<noscript><img src="https://pixel.example/p.gif"></noscript>`,
						`<object data="https://evil.example/x.swf"></object>`,
						`<embed src="https://evil.example/x.swf">`,
						`<svg onload="alert(1)"><circle r="1"/></svg>`,
						"Subscribe to Pro for official tabs!",
						"Advertisement - Powered by Ultimate-Guitar",
						"https://tracker.example/click?campaign=123",
						"[Verse 1]",
						"C          F               Am    G",
						"Walking through the quiet rain tonight",
						"[Chorus]",
						"[C]Malformed [[G]] brackets [ ] stay [F]safe",
					}, "\n"),
				}, nil
			case "src_adv_empty":
				return &proxy.RawUpstreamSong{
					ExternalID: "src_adv_empty",
					Title:      "Empty Song",
					Artist:     "Tester",
					Bpm:        70,
					RawBody:    "   \n\t\n  ",
				}, nil
			case "src_adv_only_html":
				return &proxy.RawUpstreamSong{
					ExternalID: "src_adv_only_html",
					Title:      "Only HTML",
					Artist:     "Tester",
					Bpm:        70,
					RawBody:    `<script>alert(1)</script><iframe src="https://evil.example"></iframe>&lt;script&gt;x&lt;/script&gt;Subscribe to Pro`,
				}, nil
			default:
				return nil, proxy.ErrSongNotFound
			}
		},
	}

	srv := proxy.NewServer(proxy.Config{Provider: adversarial})

	// 1. Search sanitization strips XSS/HTML/double-encoded tags cleanly
	req := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=autumn", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("search status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	assertNoHTMLOrAdResidue(t, "search JSON", rec.Body.String())

	var searchResp proxy.DiscoverSearchResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &searchResp); err != nil {
		t.Fatalf("decode search: %v", err)
	}
	if len(searchResp.Results) != 1 || searchResp.Results[0].Title != "Autumn Acoustic" {
		t.Errorf("unexpected sanitized search results: %+v", searchResp.Results)
	}

	// 2. Unparseable search payload returns 502 PARSE_FAILED
	reqBadSearch := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=allbad", nil)
	recBadSearch := httptest.NewRecorder()
	srv.ServeHTTP(recBadSearch, reqBadSearch)
	assertStrictErrorEnvelope(t, recBadSearch, http.StatusBadGateway, proxy.ErrCodeParseFailed)

	// 3. Adversarial song payload stripped completely + chord-over-lyrics + malformed brackets safe
	reqSong := httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/src_adv_xss_song?simplify=true", nil)
	recSong := httptest.NewRecorder()
	srv.ServeHTTP(recSong, reqSong)
	if recSong.Code != http.StatusOK {
		t.Fatalf("song status = %d, want 200 (body=%s)", recSong.Code, recSong.Body.String())
	}
	assertNoHTMLOrAdResidue(t, "song JSON", recSong.Body.String())

	var songResp proxy.DiscoverSongResponse
	if err := json.Unmarshal(recSong.Body.Bytes(), &songResp); err != nil {
		t.Fatalf("decode song: %v", err)
	}
	if !strings.Contains(songResp.ChordproBody, "{start_of_verse: Verse 1}") ||
		!strings.Contains(songResp.ChordproBody, "{start_of_chorus: Chorus}") {
		t.Errorf("expected section headers converted to ChordPro directives, got:\n%s", songResp.ChordproBody)
	}
	if !strings.Contains(songResp.ChordproBody, "[FMaj7]") {
		t.Errorf("expected F simplified to FMaj7 in sanitized chordproBody, got:\n%s", songResp.ChordproBody)
	}

	// Verify local chordpro.Parse handles the sanitized body with safe rune indices
	parsed := chordpro.Parse(songResp.ChordproBody, true, 0)
	if len(parsed.Sections) == 0 {
		t.Fatalf("expected non-empty parsed sections")
	}
	for _, sec := range parsed.Sections {
		for _, line := range sec.Lines {
			runeLen := len([]rune(line.Lyrics))
			for _, c := range line.Chords {
				if c.CharIndex < 0 || c.CharIndex > runeLen {
					t.Errorf("out-of-bounds charIndex %d for lyrics %q", c.CharIndex, line.Lyrics)
				}
			}
		}
	}

	// 4. Empty & all-HTML song bodies return PARSE_FAILED
	for _, badID := range []string{"src_adv_empty", "src_adv_only_html"} {
		reqBad := httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/"+badID, nil)
		recBad := httptest.NewRecorder()
		srv.ServeHTTP(recBad, reqBad)
		assertStrictErrorEnvelope(t, recBad, http.StatusBadGateway, proxy.ErrCodeParseFailed)
	}

	// 5. Direct check of hardened chordpro.StripHTMLAndScripts in backend/local/chordpro
	dirty := `<!-- c --><script>alert(1)</script><iframe src="x"></iframe><noscript>y</noscript><object>z</object><embed src="w"><svg onload="a()">s</svg>&lt;script&gt;dbl()&lt;/script&gt;[C]Clean [F]Chord`
	stripped := chordpro.StripHTMLAndScripts(dirty)
	assertNoHTMLOrAdResidue(t, "chordpro.StripHTMLAndScripts", stripped)
	if stripped != "[C]Clean [F]Chord" {
		t.Errorf("StripHTMLAndScripts = %q, want %q", stripped, "[C]Clean [F]Chord")
	}
}

func TestDiscoverProxyErrorEnvelopes(t *testing.T) {
	unavailableProvider := &mockUpstreamProvider{
		searchFn: func(ctx context.Context, query string) ([]proxy.RawUpstreamSearchItem, error) {
			return nil, errors.New("upstream dial timeout")
		},
		fetchFn: func(ctx context.Context, externalID string) (*proxy.RawUpstreamSong, error) {
			return nil, errors.New("upstream dial timeout")
		},
	}

	srv := proxy.NewServer(proxy.Config{})

	cases := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantCode   string
	}{
		{"missing q", http.MethodGet, "/api/v1/discover/search", http.StatusBadRequest, proxy.ErrCodeInvalidQuery},
		{"short q", http.MethodGet, "/v1/discover/search?q=a", http.StatusBadRequest, proxy.ErrCodeInvalidQuery},
		{"bad bool slowOnly", http.MethodGet, "/api/v1/discover/search?q=taylor&slowOnly=nope", http.StatusBadRequest, proxy.ErrCodeInvalidQuery},
		{"bad bool easy_only", http.MethodGet, "/api/v1/discover/search?q=taylor&easy_only=nope", http.StatusBadRequest, proxy.ErrCodeInvalidQuery},
		{"bad limit", http.MethodGet, "/api/v1/discover/search?q=taylor&limit=0", http.StatusBadRequest, proxy.ErrCodeInvalidQuery},
		{"POST search", http.MethodPost, "/api/v1/discover/search?q=taylor", http.StatusMethodNotAllowed, proxy.ErrCodeInvalidQuery},
		{"unknown song", http.MethodGet, "/api/v1/discover/songs/src_missing_999", http.StatusNotFound, proxy.ErrCodeNotFound},
		{"unknown route", http.MethodGet, "/api/v1/does-not-exist", http.StatusNotFound, proxy.ErrCodeNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.target, nil)
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)
			assertStrictErrorEnvelope(t, rec, tc.wantStatus, tc.wantCode)
		})
	}

	// UPSTREAM_UNAVAILABLE envelope check
	srvDown := proxy.NewServer(proxy.Config{Provider: unavailableProvider})
	reqDown := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=taylor", nil)
	recDown := httptest.NewRecorder()
	srvDown.ServeHTTP(recDown, reqDown)
	assertStrictErrorEnvelope(t, recDown, http.StatusServiceUnavailable, proxy.ErrCodeUpstreamUnavailable)
}

func TestDiscoverProxyFiltersMetadataAndSimplification(t *testing.T) {
	srv := proxy.NewServer(proxy.Config{})

	// 1. easy_only=true excludes barre-chord songs
	reqEasy := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Taylor&easy_only=true", nil)
	recEasy := httptest.NewRecorder()
	srv.ServeHTTP(recEasy, reqEasy)
	if recEasy.Code != http.StatusOK {
		t.Fatalf("easy_only status = %d", recEasy.Code)
	}
	var easyResp proxy.DiscoverSearchResponse
	if err := json.Unmarshal(recEasy.Body.Bytes(), &easyResp); err != nil {
		t.Fatalf("decode easyResp: %v", err)
	}
	if len(easyResp.Results) == 0 {
		t.Fatalf("expected non-empty easy_only results for Taylor")
	}
	for _, r := range easyResp.Results {
		if r.HasBarreChords {
			t.Errorf("easy_only=true returned barre-chord song %s (%v)", r.ExternalID, r.PreviewChords)
		}
	}

	// 2. slow_only=true returns only <= 82 BPM and tempoLabel == "Slow"
	reqSlow := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Taylor&slow_only=true", nil)
	recSlow := httptest.NewRecorder()
	srv.ServeHTTP(recSlow, reqSlow)
	if recSlow.Code != http.StatusOK {
		t.Fatalf("slow_only status = %d", recSlow.Code)
	}
	var slowResp proxy.DiscoverSearchResponse
	if err := json.Unmarshal(recSlow.Body.Bytes(), &slowResp); err != nil {
		t.Fatalf("decode slowResp: %v", err)
	}
	if len(slowResp.Results) == 0 {
		t.Fatalf("expected non-empty slow_only results for Taylor")
	}
	for _, r := range slowResp.Results {
		if r.Bpm > 82 || r.TempoLabel != "Slow" {
			t.Errorf("slow_only=true returned non-slow song %s (bpm=%d, label=%q)", r.ExternalID, r.Bpm, r.TempoLabel)
		}
	}

	// 3. Combined easy_only=true&slow_only=true
	reqBoth := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Taylor&easy_only=true&slow_only=true", nil)
	recBoth := httptest.NewRecorder()
	srv.ServeHTTP(recBoth, reqBoth)
	var bothResp proxy.DiscoverSearchResponse
	if err := json.Unmarshal(recBoth.Body.Bytes(), &bothResp); err != nil {
		t.Fatalf("decode bothResp: %v", err)
	}
	if len(bothResp.Results) == 0 {
		t.Fatalf("expected non-empty combined easy_only+slow_only results")
	}
	for _, r := range bothResp.Results {
		if r.HasBarreChords || r.Bpm > 82 {
			t.Errorf("combined filter violated by %+v", r)
		}
	}

	// 4. Beginner metadata on barre-chord track (Every Summertime: Moderate, hasBarreChords=true, easyModeReady=true)
	reqNiki := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Every%20Summertime&simplify=false", nil)
	recNiki := httptest.NewRecorder()
	srv.ServeHTTP(recNiki, reqNiki)
	var nikiResp proxy.DiscoverSearchResponse
	if err := json.Unmarshal(recNiki.Body.Bytes(), &nikiResp); err != nil {
		t.Fatalf("decode nikiResp: %v", err)
	}
	if len(nikiResp.Results) != 1 {
		t.Fatalf("expected 1 match for Every Summertime, got %d", len(nikiResp.Results))
	}
	es := nikiResp.Results[0]
	if !es.HasBarreChords || !es.EasyModeReady || !es.VerifiedClean || es.TempoLabel != "Moderate" {
		t.Errorf("unexpected metadata on Every Summertime: %+v", es)
	}

	// 5. simplify=true vs simplify=false on song detail
	reqSimp := httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/src_niki_every_summertime_01?simplify=true", nil)
	recSimp := httptest.NewRecorder()
	srv.ServeHTTP(recSimp, reqSimp)
	var songSimp proxy.DiscoverSongResponse
	if err := json.Unmarshal(recSimp.Body.Bytes(), &songSimp); err != nil {
		t.Fatalf("decode songSimp: %v", err)
	}
	if !strings.Contains(songSimp.ChordproBody, "[Bm7]") || !strings.Contains(songSimp.ChordproBody, "[F#m7]") {
		t.Errorf("simplify=true did not simplify Bm/F#m in body:\n%s", songSimp.ChordproBody)
	}

	reqRaw := httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/src_niki_every_summertime_01?simplify=false", nil)
	recRaw := httptest.NewRecorder()
	srv.ServeHTTP(recRaw, reqRaw)
	var songRaw proxy.DiscoverSongResponse
	if err := json.Unmarshal(recRaw.Body.Bytes(), &songRaw); err != nil {
		t.Fatalf("decode songRaw: %v", err)
	}
	if !strings.Contains(songRaw.ChordproBody, "[Bm]") || !strings.Contains(songRaw.ChordproBody, "[F#m]") {
		t.Errorf("simplify=false did not preserve Bm/F#m in body:\n%s", songRaw.ChordproBody)
	}
}

func TestDiscoverProxyCacheHitMissAndTTLExpiry(t *testing.T) {
	base := proxy.NewCuratedCatalogProvider()
	counted := &mockUpstreamProvider{
		searchFn: base.Search,
		fetchFn:  base.FetchSong,
	}

	now := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	var clockMu sync.Mutex
	nowFn := func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		clockMu.Lock()
		now = now.Add(d)
		clockMu.Unlock()
	}

	srv := proxy.NewServer(proxy.Config{
		Provider: counted,
		CacheTTL: 30 * time.Second,
		Now:      nowFn,
	})

	// Search MISS -> HIT -> TTL expiry -> MISS
	for i, want := range []struct {
		xCache string
		cached bool
		calls  int32
	}{
		{"MISS", false, 1},
		{"HIT", true, 1},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Lover", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("search step %d status = %d", i, rec.Code)
		}
		if got := rec.Header().Get("X-Cache"); got != want.xCache {
			t.Errorf("search step %d X-Cache = %q, want %q", i, got, want.xCache)
		}
		var resp proxy.DiscoverSearchResponse
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		if resp.Cached != want.cached {
			t.Errorf("search step %d cached = %v, want %v", i, resp.Cached, want.cached)
		}
		if got := counted.searchCalls.Load(); got != want.calls {
			t.Errorf("search step %d upstream calls = %d, want %d", i, got, want.calls)
		}
	}

	advance(31 * time.Second)
	reqAfter := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Lover", nil)
	recAfter := httptest.NewRecorder()
	srv.ServeHTTP(recAfter, reqAfter)
	if got := recAfter.Header().Get("X-Cache"); got != "MISS" {
		t.Errorf("after TTL X-Cache = %q, want MISS", got)
	}
	if got := counted.searchCalls.Load(); got != 2 {
		t.Errorf("after TTL upstream search calls = %d, want 2", got)
	}

	// Song detail MISS -> HIT -> TTL expiry -> MISS
	reqSong1 := httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/src_ts_lover_01", nil)
	recSong1 := httptest.NewRecorder()
	srv.ServeHTTP(recSong1, reqSong1)
	if recSong1.Header().Get("X-Cache") != "MISS" || counted.fetchCalls.Load() != 1 {
		t.Errorf("song 1st request: X-Cache=%q calls=%d", recSong1.Header().Get("X-Cache"), counted.fetchCalls.Load())
	}

	reqSong2 := httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/src_ts_lover_01", nil)
	recSong2 := httptest.NewRecorder()
	srv.ServeHTTP(recSong2, reqSong2)
	if recSong2.Header().Get("X-Cache") != "HIT" || counted.fetchCalls.Load() != 1 {
		t.Errorf("song 2nd request: X-Cache=%q calls=%d", recSong2.Header().Get("X-Cache"), counted.fetchCalls.Load())
	}

	advance(31 * time.Second)
	reqSong3 := httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/src_ts_lover_01", nil)
	recSong3 := httptest.NewRecorder()
	srv.ServeHTTP(recSong3, reqSong3)
	if recSong3.Header().Get("X-Cache") != "MISS" || counted.fetchCalls.Load() != 2 {
		t.Errorf("song after TTL: X-Cache=%q calls=%d", recSong3.Header().Get("X-Cache"), counted.fetchCalls.Load())
	}
}

func TestDiscoverProxyPerIPRateLimiting(t *testing.T) {
	now := time.Date(2026, 12, 3, 9, 5, 0, 0, time.UTC)
	var clockMu sync.Mutex
	nowFn := func() time.Time {
		clockMu.Lock()
		defer clockMu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		clockMu.Lock()
		now = now.Add(d)
		clockMu.Unlock()
	}

	srv := proxy.NewServer(proxy.Config{
		RateLimitRPM:    3,
		RateLimitWindow: time.Minute,
		Now:             nowFn,
	})

	// 3 requests from IP A pass
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
		req.RemoteAddr = "203.0.113.10:40001"
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("IP A req %d status = %d, want 200", i+1, rec.Code)
		}
	}

	// 4th request from IP A returns 429 RATE_LIMITED + Retry-After
	reqBlocked := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=Taylor", nil)
	reqBlocked.RemoteAddr = "203.0.113.10:40002"
	recBlocked := httptest.NewRecorder()
	srv.ServeHTTP(recBlocked, reqBlocked)
	assertStrictErrorEnvelope(t, recBlocked, http.StatusTooManyRequests, proxy.ErrCodeRateLimited)
	if recBlocked.Header().Get("Retry-After") == "" {
		t.Errorf("expected non-empty Retry-After header on 429")
	}

	// Separate IP B (via X-Forwarded-For) is unaffected
	reqOther := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	reqOther.RemoteAddr = "10.0.0.1:1234"
	reqOther.Header.Set("X-Forwarded-For", "203.0.113.20, 10.0.0.1")
	recOther := httptest.NewRecorder()
	srv.ServeHTTP(recOther, reqOther)
	if recOther.Code != http.StatusOK {
		t.Fatalf("separate IP B status = %d, want 200", recOther.Code)
	}

	// Advance past window -> IP A resets
	advance(61 * time.Second)
	reqReset := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	reqReset.RemoteAddr = "203.0.113.10:40003"
	recReset := httptest.NewRecorder()
	srv.ServeHTTP(recReset, reqReset)
	if recReset.Code != http.StatusOK {
		t.Fatalf("IP A after window reset status = %d, want 200", recReset.Code)
	}
}

func TestSaveExternalSongIdempotencyFTS5AndChordIndexing(t *testing.T) {
	srv := proxy.NewServer(proxy.Config{})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/discover/songs/src_niki_every_summertime_01?simplify=false", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("proxy fetch status = %d", rec.Code)
	}

	var rawInput local.RawSongInput
	if err := json.Unmarshal(rec.Body.Bytes(), &rawInput); err != nil {
		t.Fatalf("decode proxy payload into local.RawSongInput: %v", err)
	}

	repo := openTempRepo(t)

	// 1. First SaveExternalSong
	first, err := repo.SaveExternalSong(rawInput)
	if err != nil {
		t.Fatalf("SaveExternalSong #1: %v", err)
	}
	if first.IsCurated {
		t.Errorf("expected SaveExternalSong to store IsCurated=false")
	}

	// 2. Second SaveExternalSong with updated metadata -> idempotent single row
	updatedInput := rawInput
	updatedInput.Title = "Every Summertime (Acoustic Live)"
	updatedInput.Bpm = 78
	updatedInput.TempoLabel = "Slow"
	updatedInput.ChordproBody = "{sov}\n[D]Updated [A]acoustic [Bm]body [F#m]here [G]now\n{eov}"

	second, err := repo.SaveExternalSong(updatedInput)
	if err != nil {
		t.Fatalf("SaveExternalSong #2: %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("expected idempotent ID %q, got %q", first.ID, second.ID)
	}
	if second.Title != "Every Summertime (Acoustic Live)" || second.Bpm != 78 || second.TempoLabel != "Slow" {
		t.Errorf("expected updated metadata after second SaveExternalSong, got %+v", second)
	}

	var rowCount int
	if err := repo.DB().QueryRow(`SELECT COUNT(*) FROM songs WHERE id = ?`, first.ID).Scan(&rowCount); err != nil {
		t.Fatalf("count songs by id: %v", err)
	}
	if rowCount != 1 {
		t.Fatalf("expected 1 row after saving same external song twice, got %d", rowCount)
	}

	// 3. FTS5 searchability in < 5ms
	t0 := time.Now()
	hits, err := repo.ListSongs("all", "", "Summertime")
	elapsed := time.Since(t0)
	if err != nil {
		t.Fatalf("ListSongs FTS5 search: %v", err)
	}
	if elapsed >= 5*time.Millisecond {
		t.Errorf("FTS5 search took %v (>= 5ms budget)", elapsed)
	}
	foundInFTS := false
	for _, s := range hits {
		if s.ID == first.ID {
			foundInFTS = true
		}
	}
	if !foundInFTS {
		t.Errorf("saved external song %q not found in FTS5 search results: %+v", first.ID, hits)
	}

	// 4. Appears in ListSongs("saved")
	savedList, err := repo.ListSongs("saved", "", "")
	if err != nil {
		t.Fatalf("ListSongs('saved'): %v", err)
	}
	foundInSaved := false
	for _, s := range savedList {
		if s.ID == first.ID {
			foundInSaved = true
		}
	}
	if !foundInSaved {
		t.Errorf("saved external song %q missing from ListSongs('saved')", first.ID)
	}

	// 5. Chord indexing in ListChords("in_my_songs", "")
	chords, err := repo.ListChords("in_my_songs", "")
	if err != nil {
		t.Fatalf("ListChords('in_my_songs'): %v", err)
	}
	indexedFSharpM := false
	for _, c := range chords {
		if c.Symbol == "F#m" {
			for _, sid := range c.UsedInSongIds {
				if sid == first.ID {
					indexedFSharpM = true
				}
			}
		}
	}
	if !indexedFSharpM {
		t.Errorf("expected F#m UsedInSongIds in ListChords('in_my_songs') to include %q", first.ID)
	}
}

func TestDiscoverProxyHardeningEnvCORSAndStructuredLogNonLeakage(t *testing.T) {
	// 1. Env config defaults & overrides
	defaults := proxy.LoadEnvConfigFrom(func(string) string { return "" })
	if defaults.Addr != ":8080" || defaults.CacheTTL != 300*time.Second || defaults.RateLimitRPM != 60 || len(defaults.AllowedOrigins) != 0 {
		t.Errorf("unexpected env defaults: %+v", defaults)
	}

	custom := proxy.LoadEnvConfigFrom(func(k string) string {
		switch k {
		case "PORT":
			return "9095"
		case "CACHE_TTL_SECONDS":
			return "120"
		case "RATE_LIMIT_RPM":
			return "90"
		case "ALLOWED_ORIGINS":
			return "https://app.heketiyama.local/, http://localhost:3000"
		default:
			return ""
		}
	})
	if custom.Addr != ":9095" || custom.CacheTTL != 120*time.Second || custom.RateLimitRPM != 90 {
		t.Errorf("unexpected custom env config: %+v", custom)
	}
	wantOrigins := []string{"https://app.heketiyama.local", "http://localhost:3000"}
	if !reflect.DeepEqual(custom.AllowedOrigins, wantOrigins) {
		t.Errorf("AllowedOrigins = %v, want %v", custom.AllowedOrigins, wantOrigins)
	}

	invalidPort := proxy.LoadEnvConfigFrom(func(k string) string {
		if k == "PORT" {
			return "not-a-port"
		}
		return ""
	})
	if invalidPort.Addr != ":8080" {
		t.Errorf("invalid PORT fallback = %q, want :8080", invalidPort.Addr)
	}

	// 2. CORS allowlist, OPTIONS preflight, untrusted origin non-reflection, & structured JSON log non-leakage
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, nil))
	srv := proxy.NewServer(custom.ServerConfig(nil, logger))

	// Allowed origin GET
	reqAllowed := httptest.NewRequest(http.MethodGet, "/api/v1/discover/search?q=SensitiveSearchTerm", nil)
	reqAllowed.Header.Set("Origin", "https://app.heketiyama.local")
	reqAllowed.Header.Set("Authorization", "Bearer audit-secret-token")
	reqAllowed.Header.Set("Cookie", "session=audit-secret-cookie")
	reqAllowed.Header.Set("X-API-Key", "audit-secret-apikey")
	recAllowed := httptest.NewRecorder()
	srv.ServeHTTP(recAllowed, reqAllowed)
	if recAllowed.Code != http.StatusOK {
		t.Fatalf("allowed search status = %d, want 200", recAllowed.Code)
	}
	if got := recAllowed.Header().Get("Access-Control-Allow-Origin"); got != "https://app.heketiyama.local" {
		t.Errorf("Access-Control-Allow-Origin = %q, want https://app.heketiyama.local", got)
	}
	if got := recAllowed.Header().Get("Vary"); got != "Origin" {
		t.Errorf("Vary = %q, want Origin", got)
	}

	// Disallowed origin GET must NOT reflect untrusted Origin
	reqEvil := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	reqEvil.Header.Set("Origin", "https://evil.untrusted.example")
	recEvil := httptest.NewRecorder()
	srv.ServeHTTP(recEvil, reqEvil)
	if recEvil.Code != http.StatusOK {
		t.Fatalf("disallowed GET status = %d, want 200", recEvil.Code)
	}
	if got := recEvil.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("untrusted origin reflected: %q", got)
	}

	// Preflight OPTIONS -> 204 No Content
	reqPreflight := httptest.NewRequest(http.MethodOptions, "/api/v1/discover/search", nil)
	reqPreflight.Header.Set("Origin", "http://localhost:3000")
	recPreflight := httptest.NewRecorder()
	srv.ServeHTTP(recPreflight, reqPreflight)
	if recPreflight.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS preflight status = %d, want 204", recPreflight.Code)
	}
	if got := recPreflight.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Errorf("preflight Access-Control-Allow-Origin = %q, want http://localhost:3000", got)
	}

	// Structured JSON log non-leakage check
	rawLogs := logBuf.String()
	for _, secret := range []string{
		"SensitiveSearchTerm",
		"q=",
		"audit-secret-token",
		"audit-secret-cookie",
		"audit-secret-apikey",
		"Authorization",
		"Cookie",
		"X-API-Key",
	} {
		if strings.Contains(rawLogs, secret) {
			t.Errorf("structured log leaked %q:\n%s", secret, rawLogs)
		}
	}

	lines := strings.Split(strings.TrimSpace(rawLogs), "\n")
	if len(lines) < 3 {
		t.Fatalf("expected >= 3 JSON log lines, got %d:\n%s", len(lines), rawLogs)
	}
	for i, line := range lines {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log line %d not valid JSON: %v (%s)", i, err, line)
		}
		for _, field := range []string{"method", "path", "status", "duration_ms", "cache", "rate_limited"} {
			if _, ok := entry[field]; !ok {
				t.Errorf("log line %d missing required field %q: %s", i, field, line)
			}
		}
	}
}
