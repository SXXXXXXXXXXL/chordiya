package local

import (
	"encoding/json"
	"errors"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"he-ketiyama/backend/local/chordpro"
)

func openTestRepo(t *testing.T) *SQLiteRepository {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "ketiyama_test.db")
	repo, err := OpenSQLiteRepository(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLiteRepository failed: %v", err)
	}
	t.Cleanup(func() {
		_ = repo.Close()
	})
	return repo
}

func TestSchemaWALAndStarterSeed(t *testing.T) {
	repo := openTestRepo(t)

	var journalMode string
	if err := repo.DB().QueryRow(`PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		t.Fatalf("pragma journal_mode: %v", err)
	}
	if journalMode != "wal" {
		t.Errorf("expected journal_mode=wal, got %q", journalMode)
	}

	prefs, err := repo.GetPreferences()
	if err != nil {
		t.Fatalf("GetPreferences: %v", err)
	}
	wantPrefs := map[string]string{
		"easy_mode":  "true",
		"font_scale": "1.0",
		"theme_mode": "paper_light",
	}
	if !reflect.DeepEqual(prefs, wantPrefs) {
		t.Errorf("preferences mismatch: got %+v, want %+v", prefs, wantPrefs)
	}

	songs, err := repo.ListSongs("all", "", "")
	if err != nil {
		t.Fatalf("ListSongs: %v", err)
	}
	if len(songs) != 9 {
		t.Fatalf("expected 9 curated starter songs, got %d", len(songs))
	}

	nikiCount := 0
	taylorCount := 0
	for _, s := range songs {
		if !s.IsCurated {
			t.Errorf("expected starter song %s to have isCurated=true", s.ID)
		}
		if s.Artist == "NIKI" {
			nikiCount++
		}
		if s.Artist == "Taylor Swift" {
			taylorCount++
		}
	}
	if nikiCount != 4 || taylorCount != 5 {
		t.Errorf("expected 4 NIKI and 5 Taylor Swift songs, got NIKI=%d Taylor=%d", nikiCount, taylorCount)
	}

	// Verify every chord used in any seeded song exists in chords table.
	chords, err := repo.ListChords("all", "")
	if err != nil {
		t.Fatalf("ListChords: %v", err)
	}
	chordSet := make(map[string]ChordVoicing, len(chords))
	for _, c := range chords {
		chordSet[c.Symbol] = c
	}
	for _, s := range songs {
		for _, sym := range s.UniqueChords {
			if _, ok := chordSet[sym]; !ok {
				t.Errorf("song %s references chord %q missing from chords table", s.ID, sym)
			}
		}
	}

	for _, req := range []string{"C", "G", "Am", "Em", "D", "Dm", "A", "E", "F", "FMaj7", "Bm", "Bm7", "B", "B7", "F#m", "F#m7", "Fm", "Fm7"} {
		if _, ok := chordSet[req]; !ok {
			t.Errorf("required beginner chord %q missing from chords table", req)
		}
	}
}

func TestFTS5SearchSub5msLatency(t *testing.T) {
	repo := openTestRepo(t)

	queries := []struct {
		q          string
		minResults int
	}{
		{"NIKI", 4},
		{"La La", 1},
		{"Backburner", 1},
		{"Lose", 1},
		{"Morning", 1},
		{"Taylor", 5},
		{"Lover", 1},
		{"Cardigan", 1},
		{"All Too Well", 1},
	}

	// Warm up FTS5 page cache with one read before timing queries.
	if _, err := repo.ListSongs("all", "", "NIKI"); err != nil {
		t.Fatalf("warmup search failed: %v", err)
	}

	for _, tc := range queries {
		start := time.Now()
		res, err := repo.ListSongs("all", "", tc.q)
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("ListSongs(%q) failed: %v", tc.q, err)
		}
		if len(res) < tc.minResults {
			t.Errorf("query %q returned %d songs, want >= %d", tc.q, len(res), tc.minResults)
		}
		if elapsed >= 5*time.Millisecond {
			t.Errorf("FTS5 query %q took %v, exceeds 5ms budget", tc.q, elapsed)
		}
	}
}

func TestGetSongDetailEasyModeTransposeAndNoMutation(t *testing.T) {
	repo := openTestRepo(t)

	lastBefore, err := repo.GetLastPlayedSong()
	if err != nil {
		t.Fatalf("GetLastPlayedSong before play: %v", err)
	}
	if lastBefore != nil {
		t.Errorf("expected nil last played before opening a song, got %+v", lastBefore)
	}

	easyDetail, err := repo.GetSongDetail("niki-la-la-lost-you", true, 0)
	if err != nil {
		t.Fatalf("GetSongDetail(easy=true): %v", err)
	}
	if easyDetail.Title != "La La Lost You" || easyDetail.Artist != "NIKI" {
		t.Errorf("unexpected metadata: %+v", easyDetail)
	}

	hasFMaj7 := false
	for _, c := range easyDetail.ActiveChords {
		if c == "FMaj7" {
			hasFMaj7 = true
		}
		if c == "F" {
			t.Errorf("expected F to be simplified to FMaj7 in activeChords, got %v", easyDetail.ActiveChords)
		}
	}
	if !hasFMaj7 {
		t.Errorf("expected FMaj7 in activeChords, got %v", easyDetail.ActiveChords)
	}

	// Opening again with easyMode=false must still return original F (proving DB chordpro_body was not mutated).
	stdDetail, err := repo.GetSongDetail("niki-la-la-lost-you", false, 0)
	if err != nil {
		t.Fatalf("GetSongDetail(easy=false): %v", err)
	}
	hasF := false
	for _, c := range stdDetail.ActiveChords {
		if c == "F" {
			hasF = true
		}
	}
	if !hasF {
		t.Errorf("expected stored F to remain unmutated when easyMode=false, got %v", stdDetail.ActiveChords)
	}

	// Transposing +2 semitones shifts C->D, F->G, Am->Bm (simplified to Bm7 when easyMode=true), G->A
	transposed, err := repo.GetSongDetail("niki-la-la-lost-you", true, 2)
	if err != nil {
		t.Fatalf("GetSongDetail(transpose=+2): %v", err)
	}
	wantActive := []string{"D", "G", "Bm7", "A"}
	if !reflect.DeepEqual(transposed.ActiveChords, wantActive) {
		t.Errorf("transposed activeChords mismatch: got %v, want %v", transposed.ActiveChords, wantActive)
	}

	lastAfter, err := repo.GetLastPlayedSong()
	if err != nil {
		t.Fatalf("GetLastPlayedSong after play: %v", err)
	}
	if lastAfter == nil || lastAfter.ID != "niki-la-la-lost-you" {
		t.Errorf("expected last played song to be niki-la-la-lost-you, got %+v", lastAfter)
	}
}

func TestSaveToggleFavoriteScrollSpeedAndParseRaw(t *testing.T) {
	repo := openTestRepo(t)

	saved, err := repo.SaveSongOffline(RawSongInput{
		ExternalID:       "src_custom_test_01",
		Title:            "Acoustic Breeze",
		Artist:           "Indie Demo",
		Bpm:              72,
		TempoLabel:       "Slow",
		CapoFret:         1,
		StrummingPattern: "D  D U  U D U",
		OriginalKey:      "C",
		ChordproBody:     "<script>alert(1)</script>{start_of_verse: Verse 1}\n[C]Soft breeze [F]through the pines\n{end_of_verse}",
	})
	if err != nil {
		t.Fatalf("SaveSongOffline failed: %v", err)
	}
	if saved.IsCurated {
		t.Errorf("expected offline-saved song isCurated=false")
	}

	// Verify FTS5 trigger indexed the newly saved song immediately.
	hits, err := repo.ListSongs("saved", "", "Breeze")
	if err != nil {
		t.Fatalf("ListSongs saved+query failed: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != saved.ID {
		t.Errorf("expected FTS5 match for newly saved song, got %+v", hits)
	}

	// Toggle favorite on/off.
	fav1, err := repo.ToggleFavorite("niki-lose")
	if err != nil || !fav1 {
		t.Fatalf("expected ToggleFavorite true, got %v (err=%v)", fav1, err)
	}
	fav2, err := repo.ToggleFavorite("niki-lose")
	if err != nil || fav2 {
		t.Fatalf("expected ToggleFavorite false, got %v (err=%v)", fav2, err)
	}

	// Scroll speed update & clamping.
	if err := repo.UpdateScrollSpeed("niki-lose", 1.25); err != nil {
		t.Fatalf("UpdateScrollSpeed failed: %v", err)
	}
	detail, err := repo.GetSongDetail("niki-lose", true, 0)
	if err != nil {
		t.Fatalf("GetSongDetail failed: %v", err)
	}
	if detail.LastScrollSpeed != 1.25 {
		t.Errorf("expected lastScrollSpeed=1.25, got %v", detail.LastScrollSpeed)
	}

	if err := repo.UpdateScrollSpeed("does-not-exist", 1.0); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for unknown song speed update, got %v", err)
	}

	// Pure CPU ParseRawChordPro.
	preview, err := repo.ParseRawChordPro("Quick Paste", "Local Artist", "{soc}\n[C]Testing [F]preview\n{eoc}", true)
	if err != nil {
		t.Fatalf("ParseRawChordPro failed: %v", err)
	}
	if len(preview.Sections) != 1 || preview.Sections[0].Lines[0].Chords[1].Symbol != "FMaj7" {
		t.Errorf("unexpected ParseRawChordPro result: %+v", preview)
	}
}

func TestListChordsScopesTransitionAndJSONContract(t *testing.T) {
	repo := openTestRepo(t)

	for _, scope := range []string{"in_my_songs", "easy_swaps", "open", "all"} {
		list, err := repo.ListChords(scope, "")
		if err != nil {
			t.Fatalf("ListChords(%q) failed: %v", scope, err)
		}
		if len(list) == 0 {
			t.Errorf("expected non-empty chords for scope %q", scope)
		}
	}

	// Verify FMaj7 usedInSongIds includes the NIKI songs using F.
	fmaj7List, err := repo.ListChords("in_my_songs", "FMaj7")
	if err != nil || len(fmaj7List) == 0 {
		t.Fatalf("expected FMaj7 in in_my_songs, got len=%d err=%v", len(fmaj7List), err)
	}
	var fmaj7 *ChordVoicing
	for i := range fmaj7List {
		if fmaj7List[i].Symbol == "FMaj7" {
			fmaj7 = &fmaj7List[i]
			break
		}
	}
	if fmaj7 == nil || len(fmaj7.UsedInSongIds) < 4 {
		t.Fatalf("expected FMaj7 to be referenced in >= 4 songs, got %+v", fmaj7)
	}

	tr, err := repo.GetChordTransition("C", "FMaj7")
	if err != nil {
		t.Fatalf("GetChordTransition failed: %v", err)
	}
	wantDots := []AnchorDot{{StringIndex: 4, Fret: 1, Finger: 1}}
	if !reflect.DeepEqual(tr.AnchorDots, wantDots) {
		t.Errorf("C -> FMaj7 anchorDots mismatch: got %+v, want %+v", tr.AnchorDots, wantDots)
	}
	if tr.RecommendedBpm != 60 {
		t.Errorf("expected recommendedBpm=60, got %d", tr.RecommendedBpm)
	}

	// Verify camelCase JSON tags match docs/api_local_data_contract.md
	detail, err := repo.GetSongDetail("niki-la-la-lost-you", true, 0)
	if err != nil {
		t.Fatalf("GetSongDetail failed: %v", err)
	}
	rawJSON, err := json.Marshal(detail)
	if err != nil {
		t.Fatalf("json.Marshal(SongDetail): %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(rawJSON, &decoded); err != nil {
		t.Fatalf("json.Unmarshal(SongDetail): %v", err)
	}
	for _, key := range []string{"id", "title", "artist", "bpm", "tempoLabel", "capoFret", "strummingPattern", "originalKey", "isFavorite", "lastScrollSpeed", "activeChords", "sections"} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("SongDetail JSON missing documented key %q", key)
		}
	}

	trJSON, err := json.Marshal(tr)
	if err != nil {
		t.Fatalf("json.Marshal(ChordTransition): %v", err)
	}
	var trDecoded map[string]any
	if err := json.Unmarshal(trJSON, &trDecoded); err != nil {
		t.Fatalf("json.Unmarshal(ChordTransition): %v", err)
	}
	for _, key := range []string{"fromChord", "toChord", "anchorDots", "coachingTip", "recommendedBpm"} {
		if _, ok := trDecoded[key]; !ok {
			t.Errorf("ChordTransition JSON missing documented key %q", key)
		}
	}
}

func TestPreferencesPersistenceAcrossReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "prefs_persist.db")
	repo1, err := OpenSQLiteRepository(dbPath)
	if err != nil {
		t.Fatalf("open repo1: %v", err)
	}

	easyDef, err := repo1.GetEasyMode()
	if err != nil || !easyDef {
		t.Fatalf("expected default easyMode=true, got %v (err=%v)", easyDef, err)
	}
	scaleDef, err := repo1.GetFontScale()
	if err != nil || scaleDef != 1.0 {
		t.Fatalf("expected default fontScale=1.0, got %v (err=%v)", scaleDef, err)
	}

	if err := repo1.SetEasyMode(false); err != nil {
		t.Fatalf("SetEasyMode(false): %v", err)
	}
	if err := repo1.SetFontScale(1.35); err != nil {
		t.Fatalf("SetFontScale(1.35): %v", err)
	}

	// Validate error cases
	if err := repo1.SetPreference("easy_mode", "maybe"); !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for bad easy_mode, got %v", err)
	}
	for _, badScale := range []float64{0.49, 2.01, math.NaN(), math.Inf(1)} {
		if err := repo1.SetFontScale(badScale); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for fontScale=%v, got %v", badScale, err)
		}
	}
	if err := repo1.Close(); err != nil {
		t.Fatalf("close repo1: %v", err)
	}

	// Reopen DB and confirm persisted preferences
	repo2, err := OpenSQLiteRepository(dbPath)
	if err != nil {
		t.Fatalf("reopen repo2: %v", err)
	}
	defer func() { _ = repo2.Close() }()

	easyAfter, err := repo2.GetEasyMode()
	if err != nil || easyAfter {
		t.Errorf("expected persisted easyMode=false after reopen, got %v (err=%v)", easyAfter, err)
	}
	scaleAfter, err := repo2.GetFontScale()
	if err != nil || scaleAfter != 1.35 {
		t.Errorf("expected persisted fontScale=1.35 after reopen, got %v (err=%v)", scaleAfter, err)
	}
}

func TestMonotonicLastPlayedAt(t *testing.T) {
	repo := openTestRepo(t)

	order := []string{
		"niki-lose",
		"niki-la-la-lost-you",
		"taylor-swift-lover",
		"taylor-swift-cardigan",
		"niki-backburner",
	}

	var prevTs int64
	for _, id := range order {
		if _, err := repo.GetSongDetail(id, true, 0); err != nil {
			t.Fatalf("GetSongDetail(%s): %v", id, err)
		}
		last, err := repo.GetLastPlayedSong()
		if err != nil || last == nil {
			t.Fatalf("GetLastPlayedSong after %s: %v (last=%v)", id, err, last)
		}
		if last.ID != id {
			t.Errorf("expected last played %s, got %s", id, last.ID)
		}
		if last.LastPlayedAt == nil || *last.LastPlayedAt <= prevTs {
			t.Errorf("expected strictly increasing lastPlayedAt for %s: prev=%d cur=%v", id, prevTs, last.LastPlayedAt)
		}
		prevTs = *last.LastPlayedAt
	}

	if err := repo.MarkSongPlayed("taylor-swift-invisible-string"); err != nil {
		t.Fatalf("MarkSongPlayed failed: %v", err)
	}
	last, err := repo.GetLastPlayedSong()
	if err != nil || last == nil || last.ID != "taylor-swift-invisible-string" {
		t.Errorf("expected MarkSongPlayed target to be last played, got %+v (err=%v)", last, err)
	}
}

func TestChordLookupAndComparisonPairs(t *testing.T) {
	repo := openTestRepo(t)

	// Case-insensitive + whitespace lookup
	fmaj7, err := repo.GetChordBySymbol("  fmaj7 ")
	if err != nil {
		t.Fatalf("GetChordBySymbol(fmaj7): %v", err)
	}
	if fmaj7.Symbol != "FMaj7" || len(fmaj7.UsedInSongIds) == 0 {
		t.Errorf("expected canonical FMaj7 with UsedInSongIds, got %+v", fmaj7)
	}

	if _, err := repo.GetChordBySymbol("XyzUnknown"); !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound for unknown chord, got %v", err)
	}

	pairs := []struct {
		std  string
		simp string
	}{
		{"F", "FMaj7"},
		{"Bm", "Bm7"},
		{"B", "B7"},
		{"F#m", "F#m7"},
		{"Fm", "Fm7"},
	}

	for _, p := range pairs {
		for _, querySym := range []string{p.std, p.simp} {
			res, err := repo.GetChordComparisonPair(querySym)
			if err != nil {
				t.Fatalf("GetChordComparisonPair(%s): %v", querySym, err)
			}
			if !res.HasComparisonPair || res.RequestedSymbol != querySym {
				t.Errorf("unexpected pair header for %s: %+v", querySym, res)
			}
			if res.Standard == nil || res.Standard.Symbol != p.std {
				t.Errorf("expected standard=%s for %s, got %+v", p.std, querySym, res.Standard)
			}
			if res.Simplified == nil || res.Simplified.Symbol != p.simp {
				t.Errorf("expected simplified=%s for %s, got %+v", p.simp, querySym, res.Simplified)
			}
		}
	}

	// Non-pair chord
	nonPair, err := repo.GetChordComparisonPair("C")
	if err != nil {
		t.Fatalf("GetChordComparisonPair(C): %v", err)
	}
	if nonPair.HasComparisonPair || nonPair.Standard == nil || nonPair.Standard.Symbol != "C" || nonPair.Simplified != nil {
		t.Errorf("unexpected non-pair result for C: %+v", nonPair)
	}

	raw, err := json.Marshal(nonPair)
	if err != nil {
		t.Fatalf("marshal ChordComparisonPair: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal ChordComparisonPair: %v", err)
	}
	for _, k := range []string{"requestedSymbol", "standard", "simplified", "hasComparisonPair"} {
		if _, ok := decoded[k]; !ok {
			t.Errorf("ChordComparisonPair JSON missing key %q", k)
		}
	}
}

func TestSeedChordCoverageAndAllSongsTransposeCharIndexSafety(t *testing.T) {
	repo := openTestRepo(t)

	// Audit chords.json entries and seed songs directly.
	var seedChords []seedChordRecord
	if err := json.Unmarshal(seedChordsJSON, &seedChords); err != nil {
		t.Fatalf("unmarshal seed chords: %v", err)
	}
	chordMap := make(map[string]seedChordRecord, len(seedChords))
	for _, c := range seedChords {
		if c.BaseFret < 1 {
			t.Errorf("chord %s has baseFret %d < 1", c.Symbol, c.BaseFret)
		}
		if strings.TrimSpace(c.BeginnerTip) == "" {
			t.Errorf("chord %s has empty beginnerTip", c.Symbol)
		}
		for idx := 0; idx < 6; idx++ {
			if c.Frets[idx] < -1 || c.Frets[idx] > 12 {
				t.Errorf("chord %s fret[%d]=%d out of [-1,12]", c.Symbol, idx, c.Frets[idx])
			}
			if c.Fingers[idx] < 0 || c.Fingers[idx] > 4 {
				t.Errorf("chord %s finger[%d]=%d out of [0,4]", c.Symbol, idx, c.Fingers[idx])
			}
		}
		chordMap[c.Symbol] = c
	}

	// All 5 pairs must exist in chords.json.
	for _, sym := range []string{"F", "FMaj7", "Bm", "Bm7", "B", "B7", "F#m", "F#m7", "Fm", "Fm7"} {
		if _, ok := chordMap[sym]; !ok {
			t.Errorf("missing pair chord %q in seed/chords.json", sym)
		}
	}

	var seedSongs []seedSongRecord
	if err := json.Unmarshal(seedSongsJSON, &seedSongs); err != nil {
		t.Fatalf("unmarshal seed songs: %v", err)
	}
	if len(seedSongs) != 9 {
		t.Fatalf("expected 9 seed songs, got %d", len(seedSongs))
	}

	for _, s := range seedSongs {
		extracted := chordpro.ExtractUniqueChords(s.ChordproBody)
		if !reflect.DeepEqual(s.UniqueChords, extracted) {
			t.Errorf("song %s uniqueChords %v != extracted %v", s.ID, s.UniqueChords, extracted)
		}

		// Standard + Easy Mode chords must all exist in chords.json.
		for _, easy := range []bool{false, true} {
			detail, err := repo.GetSongDetail(s.ID, easy, 0)
			if err != nil {
				t.Fatalf("GetSongDetail(%s, easy=%v): %v", s.ID, easy, err)
			}
			for _, sym := range detail.ActiveChords {
				if _, ok := chordMap[sym]; !ok {
					t.Errorf("song %s (easy=%v) uses chord %q missing from seed/chords.json", s.ID, easy, sym)
				}
			}
		}

		// Combined transposition -6..+6 + Easy Mode charIndex & lyric invariance.
		base, err := repo.GetSongDetail(s.ID, false, 0)
		if err != nil {
			t.Fatalf("baseline GetSongDetail(%s): %v", s.ID, err)
		}
		for semi := -6; semi <= 6; semi++ {
			for _, easy := range []bool{false, true} {
				cur, err := repo.GetSongDetail(s.ID, easy, semi)
				if err != nil {
					t.Fatalf("GetSongDetail(%s, easy=%v, semi=%d): %v", s.ID, easy, semi, err)
				}
				if len(cur.Sections) != len(base.Sections) {
					t.Fatalf("song %s easy=%v semi=%d section count changed: %d vs %d",
						s.ID, easy, semi, len(cur.Sections), len(base.Sections))
				}
				for si := range base.Sections {
					bSec, cSec := base.Sections[si], cur.Sections[si]
					if len(cSec.Lines) != len(bSec.Lines) {
						t.Fatalf("song %s section %d line count changed", s.ID, si)
					}
					for li := range bSec.Lines {
						bLine, cLine := bSec.Lines[li], cSec.Lines[li]
						if cLine.Lyrics != bLine.Lyrics {
							t.Errorf("song %s easy=%v semi=%d lyric mutated: %q vs %q", s.ID, easy, semi, cLine.Lyrics, bLine.Lyrics)
						}
						runeLen := utf8.RuneCountInString(cLine.Lyrics)
						if len(cLine.Chords) != len(bLine.Chords) {
							t.Errorf("song %s easy=%v semi=%d chord count changed", s.ID, easy, semi)
							continue
						}
						for ci, tok := range cLine.Chords {
							if tok.CharIndex != bLine.Chords[ci].CharIndex {
								t.Errorf("song %s easy=%v semi=%d charIndex shifted: %d vs %d",
									s.ID, easy, semi, tok.CharIndex, bLine.Chords[ci].CharIndex)
							}
							if tok.CharIndex < 0 || tok.CharIndex > runeLen {
								t.Errorf("song %s easy=%v semi=%d charIndex %d out of [0,%d]",
									s.ID, easy, semi, tok.CharIndex, runeLen)
							}
						}
					}
				}
			}
		}

		// Confirm stored chordpro_body in SQLite was never mutated.
		var storedBody string
		if err := repo.DB().QueryRow(`SELECT chordpro_body FROM songs WHERE id = ?`, s.ID).Scan(&storedBody); err != nil {
			t.Fatalf("query stored chordpro_body for %s: %v", s.ID, err)
		}
		if storedBody != s.ChordproBody {
			t.Errorf("stored chordpro_body mutated for %s", s.ID)
		}
	}
}

func TestListChordsTabsFrequencySortAndPrefixSearch(t *testing.T) {
	repo := openTestRepo(t)

	// 1. in_my_songs: strictly used chords sorted by frequency DESC, tie-break is_barre ASC, symbol ASC
	inSongs, err := repo.ListChords("in_my_songs", "")
	if err != nil {
		t.Fatalf("ListChords(in_my_songs): %v", err)
	}
	if len(inSongs) == 0 {
		t.Fatalf("expected non-empty in_my_songs")
	}
	if inSongs[0].Symbol != "C" || len(inSongs[0].UsedInSongIds) != 9 {
		t.Errorf("expected most-frequent chord C (9 songs) first, got %s (%d songs)", inSongs[0].Symbol, len(inSongs[0].UsedInSongIds))
	}

	foundFMaj7 := false
	for i, cv := range inSongs {
		if len(cv.UsedInSongIds) == 0 {
			t.Errorf("chord %s in in_my_songs has 0 UsedInSongIds", cv.Symbol)
		}
		if cv.Symbol == "FMaj7" {
			foundFMaj7 = true
		}
		if i > 0 {
			prev := inSongs[i-1]
			if len(prev.UsedInSongIds) < len(cv.UsedInSongIds) {
				t.Errorf("in_my_songs not sorted DESC by frequency: %s(%d) before %s(%d)",
					prev.Symbol, len(prev.UsedInSongIds), cv.Symbol, len(cv.UsedInSongIds))
			}
			if len(prev.UsedInSongIds) == len(cv.UsedInSongIds) {
				if prev.IsBarre && !cv.IsBarre {
					t.Errorf("tie-break expected non-barre before barre: %s before %s", prev.Symbol, cv.Symbol)
				}
				if prev.IsBarre == cv.IsBarre && prev.Symbol > cv.Symbol {
					t.Errorf("tie-break expected alphabetical symbol order: %s before %s", prev.Symbol, cv.Symbol)
				}
			}
		}
	}
	if !foundFMaj7 {
		t.Errorf("expected Easy Mode alternative FMaj7 to appear in in_my_songs")
	}

	// 2. easy_swaps: exact 5 swap pairs (10 chords) in deterministic pair order
	swaps, err := repo.ListChords("easy_swaps", "")
	if err != nil {
		t.Fatalf("ListChords(easy_swaps): %v", err)
	}
	wantSwaps := []string{"FMaj7", "F", "Bm7", "Bm", "B7", "B", "F#m7", "F#m", "Fm7", "Fm"}
	gotSwaps := make([]string, len(swaps))
	for i, cv := range swaps {
		gotSwaps[i] = cv.Symbol
	}
	if !reflect.DeepEqual(gotSwaps, wantSwaps) {
		t.Errorf("easy_swaps mismatch: got %v, want %v", gotSwaps, wantSwaps)
	}

	// 3. open: strictly !IsBarre && BaseFret == 1
	openChords, err := repo.ListChords("open", "")
	if err != nil {
		t.Fatalf("ListChords(open): %v", err)
	}
	for _, cv := range openChords {
		if cv.IsBarre || cv.BaseFret != 1 {
			t.Errorf("open tab included non-open chord %s (isBarre=%v baseFret=%d)", cv.Symbol, cv.IsBarre, cv.BaseFret)
		}
	}

	// 4. Prefix-prioritized search: "am" matches "Am"/"Am7" (symbol prefix) before "C Major" (displayName substring "am"?)
	// Use "maj" -> substring on displayName "C Major", vs "f" -> symbol prefix "F", "FMaj7", etc. before "B..."/"D..."
	fSearch, err := repo.ListChords("all", "f")
	if err != nil {
		t.Fatalf("ListChords(all, 'f'): %v", err)
	}
	if len(fSearch) == 0 || !strings.HasPrefix(strings.ToLower(fSearch[0].Symbol), "f") {
		t.Errorf("expected symbol prefix match starting with 'F' first, got %+v", fSearch)
	}
	// Verify prefix symbol matches precede any non-prefix substring matches
	seenNonPrefix := false
	for _, cv := range fSearch {
		isPrefix := strings.HasPrefix(strings.ToLower(cv.Symbol), "f") || strings.HasPrefix(strings.ToLower(cv.DisplayName), "f")
		if !isPrefix {
			seenNonPrefix = true
		} else if seenNonPrefix {
			t.Errorf("prefix match %s appeared after non-prefix match in search results", cv.Symbol)
		}
	}
}

func TestEnrichedChordTransitionAndSub5msLatency(t *testing.T) {
	repo := openTestRepo(t)

	// Warm up SQLite page cache
	if _, err := repo.ListChords("in_my_songs", ""); err != nil {
		t.Fatalf("warmup ListChords failed: %v", err)
	}

	// 1. C <-> FMaj7 (case-insensitive toSymbol "fmaj7")
	tr, err := repo.GetChordTransition("C", "fmaj7")
	if err != nil {
		t.Fatalf("GetChordTransition(C, fmaj7): %v", err)
	}
	if tr.FromChord != "C" || tr.ToChord != "FMaj7" {
		t.Errorf("unexpected chord symbols: %s -> %s", tr.FromChord, tr.ToChord)
	}
	if !reflect.DeepEqual(tr.AnchorDots, []AnchorDot{{StringIndex: 4, Fret: 1, Finger: 1}}) {
		t.Errorf("C -> FMaj7 anchors mismatch: %+v", tr.AnchorDots)
	}
	if tr.FromVoicing == nil || tr.FromVoicing.Symbol != "C" || len(tr.FromVoicing.UsedInSongIds) != 9 {
		t.Errorf("expected populated FromVoicing C with 9 songs, got %+v", tr.FromVoicing)
	}
	if tr.ToVoicing == nil || tr.ToVoicing.Symbol != "FMaj7" || len(tr.ToVoicing.UsedInSongIds) < 4 {
		t.Errorf("expected populated ToVoicing FMaj7, got %+v", tr.ToVoicing)
	}
	if len(tr.UsedInSongIds) == 0 || len(tr.UsedInSongIds) != len(tr.UsedInSongTitles) {
		t.Fatalf("expected matching non-empty UsedInSongIds (%d) and UsedInSongTitles (%d)",
			len(tr.UsedInSongIds), len(tr.UsedInSongTitles))
	}

	wantNiki := map[string]string{
		"niki-backburner":                      "Backburner",
		"niki-la-la-lost-you":                  "La La Lost You",
		"niki-lose":                            "Lose",
		"niki-did-you-like-her-in-the-morning": "Did You Like Her in the Morning",
	}
	foundMap := make(map[string]string, len(tr.UsedInSongIds))
	for i, id := range tr.UsedInSongIds {
		foundMap[id] = tr.UsedInSongTitles[i]
	}
	for id, title := range wantNiki {
		if foundMap[id] != title {
			t.Errorf("expected song %s (%q) in C<->FMaj7 shared songs, got %q", id, title, foundMap[id])
		}
	}

	// Verify enriched JSON fields while keeping all 5 original fields intact
	raw, err := json.Marshal(tr)
	if err != nil {
		t.Fatalf("marshal ChordTransition: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal ChordTransition: %v", err)
	}
	for _, k := range []string{
		"fromChord", "toChord", "anchorDots", "coachingTip", "recommendedBpm",
		"fromVoicing", "toVoicing", "usedInSongIds", "usedInSongTitles",
	} {
		if _, ok := decoded[k]; !ok {
			t.Errorf("ChordTransition JSON missing key %q", k)
		}
	}

	// 2. C <-> Am = 2 anchors ({2,2,2} and {4,1,1})
	cam, err := repo.GetChordTransition("C", "Am")
	if err != nil {
		t.Fatalf("GetChordTransition(C, Am): %v", err)
	}
	wantAm := []AnchorDot{
		{StringIndex: 2, Fret: 2, Finger: 2},
		{StringIndex: 4, Fret: 1, Finger: 1},
	}
	if !reflect.DeepEqual(cam.AnchorDots, wantAm) {
		t.Errorf("C -> Am anchorDots mismatch: got %+v, want %+v", cam.AnchorDots, wantAm)
	}

	// 3. Zero-anchor pairs: G <-> D and G <-> C
	for _, pair := range [][2]string{{"G", "D"}, {"G", "C"}} {
		z, err := repo.GetChordTransition(pair[0], pair[1])
		if err != nil {
			t.Fatalf("GetChordTransition(%s, %s): %v", pair[0], pair[1], err)
		}
		if len(z.AnchorDots) != 0 || z.AnchorDots == nil {
			t.Errorf("%s -> %s expected non-nil empty anchorDots, got %+v", pair[0], pair[1], z.AnchorDots)
		}
	}

	// 4. Sub-5ms latency across all 4 tabs and transitions
	for _, scope := range []string{"in_my_songs", "easy_swaps", "open", "all"} {
		start := time.Now()
		if _, err := repo.ListChords(scope, ""); err != nil {
			t.Fatalf("ListChords(%s): %v", scope, err)
		}
		if elapsed := time.Since(start); elapsed >= 5*time.Millisecond {
			t.Errorf("ListChords(%s) took %v, exceeds 5ms budget", scope, elapsed)
		}
	}

	startSearch := time.Now()
	if _, err := repo.ListChords("all", "maj"); err != nil {
		t.Fatalf("ListChords search: %v", err)
	}
	if elapsed := time.Since(startSearch); elapsed >= 5*time.Millisecond {
		t.Errorf("ListChords search took %v, exceeds 5ms budget", elapsed)
	}

	startTr := time.Now()
	if _, err := repo.GetChordTransition("C", "FMaj7"); err != nil {
		t.Fatalf("GetChordTransition timing run: %v", err)
	}
	if elapsed := time.Since(startTr); elapsed >= 5*time.Millisecond {
		t.Errorf("GetChordTransition took %v, exceeds 5ms budget", elapsed)
	}
}

func TestSaveExternalSongIdempotencyFTS5AndChordIndexing(t *testing.T) {
	repo := openTestRepo(t)

	// 1. Reject payload whose body becomes empty after stripping XSS/HTML blocks.
	if _, err := repo.SaveExternalSong(RawSongInput{
		ExternalID:   "src_xss_only",
		Title:        "Bad",
		Artist:       "Bot",
		ChordproBody: `<iframe src="x">bad</iframe>&lt;script&gt;alert(1)&lt;/script&gt;`,
	}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput for script-only body, got %v", err)
	}

	// 2. First save of an external song using Em7 and F (which maps to FMaj7 in Easy Mode).
	first, err := repo.SaveExternalSong(RawSongInput{
		ExternalID:       "src_niki_oceans_01",
		Title:            "Oceans &amp; Engines",
		Artist:           "NIKI<svg onload=alert(1)></svg>",
		Bpm:              76,
		TempoLabel:       "Slow",
		CapoFret:         0,
		StrummingPattern: "D  D U  U D U",
		OriginalKey:      "C",
		ChordproBody:     "<!-- ad -->{start_of_verse: Verse 1}\n[C]Saturday [Em7]sunset [F]glow\n{end_of_verse}",
	})
	if err != nil {
		t.Fatalf("first SaveExternalSong failed: %v", err)
	}
	if first.ID != "src-niki-oceans-01" {
		t.Errorf("expected slug id src-niki-oceans-01, got %q", first.ID)
	}
	if first.Title != "Oceans & Engines" || first.Artist != "NIKI" {
		t.Errorf("expected sanitized metadata, got title=%q artist=%q", first.Title, first.Artist)
	}
	if first.IsCurated {
		t.Errorf("expected external song isCurated=false")
	}

	// Mark favorite and adjust scroll speed; upsert must preserve user state.
	fav, err := repo.ToggleFavorite(first.ID)
	if err != nil || !fav {
		t.Fatalf("ToggleFavorite failed: %v (fav=%v)", err, fav)
	}
	if err := repo.UpdateScrollSpeed(first.ID, 1.15); err != nil {
		t.Fatalf("UpdateScrollSpeed failed: %v", err)
	}

	// Verify FTS5 search (< 5ms) finds the newly saved song.
	if _, err := repo.ListSongs("all", "", "Oceans"); err != nil {
		t.Fatalf("warmup search failed: %v", err)
	}
	startFTS := time.Now()
	hits, err := repo.ListSongs("saved", "", "Oceans")
	elapsedFTS := time.Since(startFTS)
	if err != nil {
		t.Fatalf("FTS5 search failed: %v", err)
	}
	if len(hits) != 1 || hits[0].ID != first.ID {
		t.Fatalf("expected 1 FTS5 hit for Oceans, got %+v", hits)
	}
	if elapsedFTS >= 5*time.Millisecond {
		t.Errorf("FTS5 search after SaveExternalSong took %v, exceeds 5ms budget", elapsedFTS)
	}

	// Verify chord usage indexing includes Em7 -> src-niki-oceans-01.
	em7Chords, err := repo.ListChords("in_my_songs", "Em7")
	if err != nil {
		t.Fatalf("ListChords(in_my_songs, Em7) failed: %v", err)
	}
	foundEm7 := false
	for _, cv := range em7Chords {
		if cv.Symbol == "Em7" {
			for _, id := range cv.UsedInSongIds {
				if id == first.ID {
					foundEm7 = true
				}
			}
		}
	}
	if !foundEm7 {
		t.Errorf("expected Em7 in_my_songs to reference %s, got %+v", first.ID, em7Chords)
	}

	// 3. Upsert same ExternalID with updated title, BPM, and chords (remove Em7, add Dsus4).
	second, err := repo.SaveExternalSong(RawSongInput{
		ExternalID:       "src_niki_oceans_01",
		Title:            "Oceans & Engines (Acoustic)",
		Artist:           "NIKI",
		Bpm:              88,
		TempoLabel:       "Medium-Slow",
		CapoFret:         2,
		StrummingPattern: "D  D  D  U",
		OriginalKey:      "G",
		ChordproBody:     "{start_of_verse: Verse 1}\n[G]Saturday [Dsus4]sunset [D]glow\n{end_of_verse}",
	})
	if err != nil {
		t.Fatalf("second SaveExternalSong failed: %v", err)
	}
	if second.ID != first.ID {
		t.Errorf("expected same ID on upsert: got %q, want %q", second.ID, first.ID)
	}
	if second.Title != "Oceans & Engines (Acoustic)" || second.Bpm != 88 || second.TempoLabel != "Medium-Slow" || second.CapoFret != 2 {
		t.Errorf("expected updated metadata on upsert, got %+v", second)
	}
	if !second.IsFavorite || second.LastScrollSpeed != 1.15 {
		t.Errorf("expected upsert to preserve isFavorite=true and lastScrollSpeed=1.15, got fav=%v speed=%v", second.IsFavorite, second.LastScrollSpeed)
	}
	if !reflect.DeepEqual(second.UniqueChords, []string{"G", "Dsus4", "D"}) {
		t.Errorf("expected updated unique chords [G Dsus4 D], got %v", second.UniqueChords)
	}

	// Verify no duplicate row was created (9 starter + 1 external = 10 total).
	allSongs, err := repo.ListSongs("all", "", "")
	if err != nil {
		t.Fatalf("ListSongs(all) failed: %v", err)
	}
	if len(allSongs) != 10 {
		t.Errorf("expected exactly 10 songs after idempotent upsert, got %d", len(allSongs))
	}

	// Verify FTS5 update trigger indexed the new title.
	acousticHits, err := repo.ListSongs("all", "", "Acoustic")
	if err != nil {
		t.Fatalf("ListSongs(Acoustic) failed: %v", err)
	}
	foundUpdated := false
	for _, s := range acousticHits {
		if s.ID == first.ID {
			foundUpdated = true
		}
	}
	if !foundUpdated {
		t.Errorf("expected FTS5 update trigger to index updated title for %s", first.ID)
	}

	// Verify chord usage index updated (Dsus4 added, Em7 no longer references song).
	dsus4Chords, err := repo.ListChords("in_my_songs", "Dsus4")
	if err != nil {
		t.Fatalf("ListChords(in_my_songs, Dsus4) failed: %v", err)
	}
	foundDsus4 := false
	for _, cv := range dsus4Chords {
		if cv.Symbol == "Dsus4" {
			for _, id := range cv.UsedInSongIds {
				if id == first.ID {
					foundDsus4 = true
				}
			}
		}
	}
	if !foundDsus4 {
		t.Errorf("expected Dsus4 in_my_songs to reference %s after upsert", first.ID)
	}
	em7After, err := repo.ListChords("in_my_songs", "Em7")
	if err != nil {
		t.Fatalf("ListChords(in_my_songs, Em7) after upsert failed: %v", err)
	}
	for _, cv := range em7After {
		if cv.Symbol == "Em7" {
			for _, id := range cv.UsedInSongIds {
				if id == first.ID {
					t.Errorf("expected Em7 to no longer reference %s after upsert", first.ID)
				}
			}
		}
	}
}
