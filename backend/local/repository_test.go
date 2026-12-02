package local

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"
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
