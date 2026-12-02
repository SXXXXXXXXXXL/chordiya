package backend_test

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"he-ketiyama/backend/local"
	"he-ketiyama/backend/local/chordpro"
)

func openTempRepo(t *testing.T) *local.SQLiteRepository {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "he_ketiyama_test.db")
	repo, err := local.OpenSQLiteRepository(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLiteRepository(%s): %v", dbPath, err)
	}
	t.Cleanup(func() {
		_ = repo.Close()
	})
	return repo
}

func TestSQLiteSchemaAndFTS5Latency(t *testing.T) {
	repo := openTempRepo(t)
	db := repo.DB()

	// Verify WAL mode on file-backed SQLite DB
	var journalMode string
	if err := db.QueryRow(`PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		t.Fatalf("PRAGMA journal_mode: %v", err)
	}
	if !strings.EqualFold(journalMode, "wal") {
		t.Fatalf("expected WAL journal_mode, got %q", journalMode)
	}

	// Verify FTS5 virtual table exists
	var ftsSQL string
	if err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='songs_fts'`).Scan(&ftsSQL); err != nil {
		t.Fatalf("songs_fts table missing: %v", err)
	}
	if !strings.Contains(strings.ToLower(ftsSQL), "fts5") {
		t.Fatalf("songs_fts is not an FTS5 table: %s", ftsSQL)
	}

	// Verify app_preferences defaults per contract
	prefs, err := repo.GetPreferences()
	if err != nil {
		t.Fatalf("GetPreferences: %v", err)
	}
	expectedPrefs := map[string]string{
		"easy_mode":  "true",
		"font_scale": "1.0",
		"theme_mode": "paper_light",
	}
	for k, want := range expectedPrefs {
		if got := prefs[k]; got != want {
			t.Errorf("app_preferences[%q] = %q, want %q", k, got, want)
		}
	}

	// Verify all 9 starter songs (4 NIKI + 5 slow Taylor Swift)
	songs, err := repo.ListSongs("all", "", "")
	if err != nil {
		t.Fatalf("ListSongs(all): %v", err)
	}
	if len(songs) < 9 {
		t.Fatalf("expected at least 9 starter songs, got %d", len(songs))
	}

	requiredTitles := []string{
		"Lose",
		"La La Lost You",
		"Did You Like Her in the Morning",
		"Backburner",
		"Lover",
		"Cardigan",
		"Champagne Problems",
		"All Too Well (Acoustic)",
		"Invisible String",
	}
	foundTitles := make(map[string]local.SongSummary)
	for _, s := range songs {
		foundTitles[strings.ToLower(s.Title)] = s
	}
	for _, title := range requiredTitles {
		if _, ok := foundTitles[strings.ToLower(title)]; !ok {
			t.Errorf("missing curated starter song %q", title)
		}
	}

	// Verify starter chords exist
	chords, err := repo.ListChords("all", "")
	if err != nil {
		t.Fatalf("ListChords(all): %v", err)
	}
	chordSet := make(map[string]local.ChordVoicing)
	for _, c := range chords {
		chordSet[c.Symbol] = c
	}
	for _, sym := range []string{"C", "G", "Am", "Em", "D", "Dm", "A", "E", "F", "FMaj7", "Bm", "Bm7", "B", "B7", "F#m", "F#m7", "Fm", "Fm7"} {
		if _, ok := chordSet[sym]; !ok {
			t.Errorf("missing starter chord %q", sym)
		}
	}

	// Verify FTS5 queries complete in < 5ms
	queries := []struct {
		q          string
		minMatches int
	}{
		{"NIKI", 4},
		{"La La", 1},
		{"Backburner", 1},
		{"Lose", 1},
		{"Morning", 1},
		{"Taylor", 5},
		{"Lover", 1},
		{"Cardigan", 1},
		{"Champagne", 1},
		{"Invisible", 1},
	}

	for _, tc := range queries {
		start := time.Now()
		res, err := repo.ListSongs("all", "", tc.q)
		elapsed := time.Since(start)
		if err != nil {
			t.Fatalf("ListSongs query %q failed: %v", tc.q, err)
		}
		if len(res) < tc.minMatches {
			t.Errorf("ListSongs query %q returned %d songs, want >= %d", tc.q, len(res), tc.minMatches)
		}
		if elapsed >= 5*time.Millisecond {
			t.Errorf("FTS5 query %q took %v, exceeds 5ms budget", tc.q, elapsed)
		}
	}
}

func TestChordProParserCharIndexAndAdversarialInputs(t *testing.T) {
	body := "{start_of_verse: Verse 1}\n[C]I don't wanna [F]lose you\n{end_of_verse}\n{soc}\n[Am]Hold on [G]tight\n{eoc}"
	res := chordpro.Parse(body, true, 0)
	if len(res.Sections) != 2 {
		t.Fatalf("expected 2 sections, got %d", len(res.Sections))
	}
	if res.Sections[0].Label != "Verse 1" {
		t.Errorf("section 0 label = %q, want 'Verse 1'", res.Sections[0].Label)
	}
	if res.Sections[1].Label != "Chorus" {
		t.Errorf("section 1 label = %q, want 'Chorus'", res.Sections[1].Label)
	}
	line0 := res.Sections[0].Lines[0]
	wantLyrics := "I don't wanna lose you"
	if line0.Lyrics != wantLyrics {
		t.Fatalf("line0.Lyrics = %q, want %q", line0.Lyrics, wantLyrics)
	}
	if len(line0.Chords) != 2 {
		t.Fatalf("expected 2 chords on line0, got %d", len(line0.Chords))
	}
	if line0.Chords[0].CharIndex != 0 || line0.Chords[0].Symbol != "C" {
		t.Errorf("chord 0 = %+v, want C at charIndex 0", line0.Chords[0])
	}
	if line0.Chords[1].CharIndex != 14 || line0.Chords[1].Symbol != "FMaj7" || line0.Chords[1].OriginalSymbol != "F" || !line0.Chords[1].WasSimplified {
		t.Errorf("chord 1 = %+v, want FMaj7 (orig F, simplified=true) at charIndex 14", line0.Chords[1])
	}

	// Adversarial malformed inputs must never panic and must maintain valid rune offsets
	adversarial := []struct {
		name string
		raw  string
	}{
		{"empty body", ""},
		{"whitespace only", "   \n\t\r\n  "},
		{"unclosed bracket", "[C hello world"},
		{"empty brackets", "[]hello []world"},
		{"nested brackets", "[[C]]hello [G[Am]there"},
		{"trailing chord", "hello world [G]"},
		{"CRLF line endings", "{sov}\r\n[C]Line one\r\n[G]Line two\r\n{eov}"},
		{"Unicode syllables", "Café [F]música [C]愛してる"},
		{"HTML/script strip", "<script>alert(1)</script><b>[F]Clean</b>"},
	}

	for _, tc := range adversarial {
		t.Run(tc.name, func(t *testing.T) {
			cleaned := chordpro.StripHTMLAndScripts(tc.raw)
			parsed := chordpro.Parse(cleaned, true, 0)
			for _, sec := range parsed.Sections {
				for _, l := range sec.Lines {
					runeLen := len([]rune(l.Lyrics))
					for _, c := range l.Chords {
						if c.CharIndex < 0 || c.CharIndex > runeLen {
							t.Errorf("invalid charIndex %d for lyrics runeLen %d (%q)", c.CharIndex, runeLen, l.Lyrics)
						}
					}
				}
			}
		})
	}

	// Verify exact Unicode rune charIndex ("Café música 愛してる" -> F at rune 5, C at rune 12)
	uniRes := chordpro.Parse("Café [F]música [C]愛してる", true, 0)
	if len(uniRes.Sections) != 1 || len(uniRes.Sections[0].Lines) != 1 {
		t.Fatalf("unexpected unicode parse structure: %+v", uniRes)
	}
	uniLine := uniRes.Sections[0].Lines[0]
	if uniLine.Lyrics != "Café música 愛してる" {
		t.Fatalf("unicode lyrics = %q", uniLine.Lyrics)
	}
	if len(uniLine.Chords) != 2 || uniLine.Chords[0].CharIndex != 5 || uniLine.Chords[1].CharIndex != 12 {
		t.Errorf("unicode charIndex mismatch: %+v (want 5 and 12)", uniLine.Chords)
	}
}

func TestEasyModeAndFToFMaj7EdgeCases(t *testing.T) {
	repo := openTempRepo(t)

	// EasyMode=true maps F->FMaj7, Bm->Bm7, B->B7, F#m->F#m7, Fm->Fm7; already-FMaj7 has wasSimplified=false
	raw := "[F]one [FMaj7]two [Bm]three [B]four [F#m]five [Fm]six"
	easyDetail, err := repo.ParseRawChordPro("Edge Case", "Tester", raw, true)
	if err != nil {
		t.Fatalf("ParseRawChordPro(easy=true): %v", err)
	}
	chords := easyDetail.Sections[0].Lines[0].Chords
	want := []struct {
		sym  string
		orig string
		simp bool
	}{
		{"FMaj7", "F", true},
		{"FMaj7", "FMaj7", false},
		{"Bm7", "Bm", true},
		{"B7", "B", true},
		{"F#m7", "F#m", true},
		{"Fm7", "Fm", true},
	}
	if len(chords) != len(want) {
		t.Fatalf("got %d chords, want %d", len(chords), len(want))
	}
	for i, w := range want {
		if chords[i].Symbol != w.sym || chords[i].OriginalSymbol != w.orig || chords[i].WasSimplified != w.simp {
			t.Errorf("chord[%d] = %+v, want symbol=%s orig=%s simplified=%v", i, chords[i], w.sym, w.orig, w.simp)
		}
		if (w.orig == "Fm" || w.orig == "F#m") && chords[i].Symbol == "FMaj7" {
			t.Errorf("%s must NOT become FMaj7", w.orig)
		}
	}

	// Verify stored chordpro_body in SQLite is never mutated when EasyMode=true
	var beforeBody string
	if err := repo.DB().QueryRow(`SELECT chordpro_body FROM songs WHERE id = 'niki-la-la-lost-you'`).Scan(&beforeBody); err != nil {
		t.Fatalf("query stored chordpro_body: %v", err)
	}
	detailEasy, err := repo.GetSongDetail("niki-la-la-lost-you", true, 0)
	if err != nil {
		t.Fatalf("GetSongDetail easy=true: %v", err)
	}
	detailRaw, err := repo.GetSongDetail("niki-la-la-lost-you", false, 0)
	if err != nil {
		t.Fatalf("GetSongDetail easy=false: %v", err)
	}
	var afterBody string
	if err := repo.DB().QueryRow(`SELECT chordpro_body FROM songs WHERE id = 'niki-la-la-lost-you'`).Scan(&afterBody); err != nil {
		t.Fatalf("query stored chordpro_body after GetSongDetail: %v", err)
	}
	if beforeBody != afterBody {
		t.Errorf("stored chordpro_body was mutated by GetSongDetail")
	}

	// Confirm EasyMode=false preserves F with wasSimplified=false while EasyMode=true maps F->FMaj7
	sawRawF := false
	for _, sec := range detailRaw.Sections {
		for _, l := range sec.Lines {
			for _, c := range l.Chords {
				if c.WasSimplified {
					t.Errorf("EasyMode=false should not simplify %+v", c)
				}
				if c.Symbol == "F" {
					sawRawF = true
				}
			}
		}
	}
	if !sawRawF {
		t.Errorf("expected niki-la-la-lost-you to contain raw F chord when EasyMode=false")
	}
	sawEasyFMaj7 := false
	for _, sec := range detailEasy.Sections {
		for _, l := range sec.Lines {
			for _, c := range l.Chords {
				if c.OriginalSymbol == "F" && c.Symbol == "FMaj7" && c.WasSimplified {
					sawEasyFMaj7 = true
				}
			}
		}
	}
	if !sawEasyFMaj7 {
		t.Errorf("expected niki-la-la-lost-you to simplify F -> FMaj7 when EasyMode=true")
	}
}

func TestTransposeAutoCapoAndAnchorFinger(t *testing.T) {
	// Transpose -6..+6 round-trip consistency
	for s := -6; s <= 6; s++ {
		tr := chordpro.TransposeChord("C", s)
		if tr == "" {
			t.Errorf("TransposeChord(C, %d) returned empty", s)
		}
		back := chordpro.TransposeChord(tr, -s)
		if back != "C" {
			t.Errorf("TransposeChord round-trip for %d: C -> %s -> %s", s, tr, back)
		}
	}
	if got := chordpro.TransposeChord("C", 2); got != "D" {
		t.Errorf("TransposeChord(C, +2) = %q, want D", got)
	}
	if got := chordpro.TransposeChord("Am", -2); got != "Gm" && got != "G#m" {
		// Am (-2 semitones) == Gm
		t.Errorf("TransposeChord(Am, -2) = %q, want Gm", got)
	}

	// Auto-Capo on barre-heavy progressions (0..7)
	rec := chordpro.RecommendCapo([]string{"Bb", "Eb", "F", "Gm"})
	if rec.CapoFret != 3 || rec.RemainingBarres != 0 {
		t.Errorf("expected Capo 3 with 0 barres for [Bb Eb F Gm], got %+v", rec)
	}
	recAb := chordpro.RecommendCapo([]string{"Ab", "Db", "Eb", "Fm"})
	if recAb.CapoFret != 1 || recAb.RemainingBarres != 0 {
		t.Errorf("expected Capo 1 with 0 barres for [Ab Db Eb Fm], got %+v", recAb)
	}
	recOpen := chordpro.RecommendCapo([]string{"C", "G", "Am", "Em", "FMaj7"})
	if recOpen.CapoFret != 0 || recOpen.RemainingBarres != 0 {
		t.Errorf("expected Capo 0 for open comfort chords, got %+v", recOpen)
	}

	// GetSongDetail transpose (-6..+6) combined with EasyMode
	repo := openTempRepo(t)
	trDetail, err := repo.GetSongDetail("niki-lose", true, 2)
	if err != nil {
		t.Fatalf("GetSongDetail transpose +2: %v", err)
	}
	if len(trDetail.Sections) == 0 || len(trDetail.Sections[0].Lines) == 0 || len(trDetail.Sections[0].Lines[0].Chords) == 0 {
		t.Fatalf("expected parsed chords in transposed detail")
	}
	if trDetail.Sections[0].Lines[0].Chords[0].OriginalSymbol != "D" {
		t.Errorf("expected C transposed +2 to D, got %+v", trDetail.Sections[0].Lines[0].Chords[0])
	}

	// C <-> FMaj7 exact anchor dot: {stringIndex: 4, fret: 1, finger: 1}
	trCF, err := repo.GetChordTransition("C", "FMaj7")
	if err != nil {
		t.Fatalf("GetChordTransition(C, FMaj7): %v", err)
	}
	wantDots := []local.AnchorDot{{StringIndex: 4, Fret: 1, Finger: 1}}
	if !reflect.DeepEqual(trCF.AnchorDots, wantDots) {
		t.Errorf("C -> FMaj7 AnchorDots = %+v, want %+v", trCF.AnchorDots, wantDots)
	}
	if trCF.CoachingTip == "" || trCF.RecommendedBpm <= 0 {
		t.Errorf("invalid C -> FMaj7 transition metadata: %+v", trCF)
	}

	trFC, err := repo.GetChordTransition("FMaj7", "C")
	if err != nil {
		t.Fatalf("GetChordTransition(FMaj7, C): %v", err)
	}
	if !reflect.DeepEqual(trFC.AnchorDots, wantDots) {
		t.Errorf("FMaj7 -> C AnchorDots = %+v, want %+v", trFC.AnchorDots, wantDots)
	}
}

func TestAllNineRepositoryMethodsAndJSONContract(t *testing.T) {
	repo := openTempRepo(t)

	// 1. GetLastPlayedSong initially nil before any play
	last, err := repo.GetLastPlayedSong()
	if err != nil {
		t.Fatalf("GetLastPlayedSong initial: %v", err)
	}
	if last != nil {
		t.Errorf("expected nil initial GetLastPlayedSong, got %+v", last)
	}

	// 2. GetSongDetail updates last_played_at
	detail, err := repo.GetSongDetail("niki-lose", true, 0)
	if err != nil {
		t.Fatalf("GetSongDetail(niki-lose): %v", err)
	}
	last, err = repo.GetLastPlayedSong()
	if err != nil {
		t.Fatalf("GetLastPlayedSong after play: %v", err)
	}
	if last == nil || last.ID != "niki-lose" {
		t.Errorf("expected last played song 'niki-lose', got %+v", last)
	}

	// 3. ToggleFavorite
	fav1, err := repo.ToggleFavorite("niki-lose")
	if err != nil {
		t.Fatalf("ToggleFavorite 1: %v", err)
	}
	fav2, err := repo.ToggleFavorite("niki-lose")
	if err != nil {
		t.Fatalf("ToggleFavorite 2: %v", err)
	}
	if fav1 == fav2 {
		t.Errorf("ToggleFavorite did not flip state: %v -> %v", fav1, fav2)
	}

	// 4. UpdateScrollSpeed
	if err := repo.UpdateScrollSpeed("niki-lose", 1.25); err != nil {
		t.Fatalf("UpdateScrollSpeed: %v", err)
	}
	updatedDetail, err := repo.GetSongDetail("niki-lose", true, 0)
	if err != nil {
		t.Fatalf("GetSongDetail after speed update: %v", err)
	}
	if updatedDetail.LastScrollSpeed != 1.25 {
		t.Errorf("LastScrollSpeed = %v, want 1.25", updatedDetail.LastScrollSpeed)
	}

	// 5. SaveSongOffline
	saved, err := repo.SaveSongOffline(local.RawSongInput{
		ExternalID:       "src_qa_test_01",
		Title:            "QA Acoustic Ballad",
		Artist:           "Test Artist",
		Bpm:              68,
		TempoLabel:       "Slow",
		CapoFret:         1,
		StrummingPattern: "D D U U D U",
		OriginalKey:      "C",
		ChordproBody:     "{sov}\n[C]Testing [F]offline [G]save\n{eov}",
	})
	if err != nil {
		t.Fatalf("SaveSongOffline: %v", err)
	}
	if saved.ID == "" || saved.Title != "QA Acoustic Ballad" {
		t.Errorf("unexpected SaveSongOffline result: %+v", saved)
	}

	// 6. ListSongs filters ('saved', 'slow', artist)
	savedList, err := repo.ListSongs("saved", "", "")
	if err != nil {
		t.Fatalf("ListSongs(saved): %v", err)
	}
	foundSaved := false
	for _, s := range savedList {
		if s.ID == saved.ID {
			foundSaved = true
		}
	}
	if !foundSaved {
		t.Errorf("newly saved offline song not returned by ListSongs('saved')")
	}

	// 7. ListChords scopes ('in_my_songs', 'easy_swaps', 'open', 'all')
	for _, scope := range []string{"in_my_songs", "easy_swaps", "open", "all"} {
		list, err := repo.ListChords(scope, "")
		if err != nil {
			t.Fatalf("ListChords(%q): %v", scope, err)
		}
		if len(list) == 0 {
			t.Errorf("ListChords(%q) returned 0 chords", scope)
		}
	}

	// 8. ParseRawChordPro
	parsedRaw, err := repo.ParseRawChordPro("Quick", "User", "[F]Test", true)
	if err != nil {
		t.Fatalf("ParseRawChordPro: %v", err)
	}
	if len(parsedRaw.ActiveChords) != 1 || parsedRaw.ActiveChords[0] != "FMaj7" {
		t.Errorf("ParseRawChordPro activeChords = %v, want [FMaj7]", parsedRaw.ActiveChords)
	}

	// 9. Verify JSON field names match docs/api_local_data_contract.md Section 2
	assertJSONKeys := func(name string, v any, requiredKeys []string) {
		t.Helper()
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("json.Marshal(%s): %v", name, err)
		}
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("json.Unmarshal(%s): %v", name, err)
		}
		for _, k := range requiredKeys {
			if _, ok := m[k]; !ok {
				t.Errorf("%s JSON missing contract key %q (got JSON: %s)", name, k, string(b))
			}
		}
	}

	assertJSONKeys("SongDetail", detail, []string{
		"id", "title", "artist", "bpm", "tempoLabel", "capoFret",
		"strummingPattern", "originalKey", "isFavorite", "lastScrollSpeed",
		"activeChords", "sections",
	})
	assertJSONKeys("ChordVoicing", chordsMustFind(t, repo, "FMaj7"), []string{
		"symbol", "displayName", "isBarre", "easyAlternative",
		"frets", "fingers", "baseFret", "beginnerTip", "usedInSongIds",
	})
	trCF, err := repo.GetChordTransition("C", "FMaj7")
	if err != nil {
		t.Fatalf("GetChordTransition(C, FMaj7): %v", err)
	}
	assertJSONKeys("ChordTransition", trCF, []string{
		"fromChord", "toChord", "anchorDots", "coachingTip", "recommendedBpm",
	})
}

func chordsMustFind(t *testing.T, repo *local.SQLiteRepository, sym string) local.ChordVoicing {
	t.Helper()
	list, err := repo.ListChords("all", sym)
	if err != nil {
		t.Fatalf("ListChords(all, %s): %v", sym, err)
	}
	for _, c := range list {
		if c.Symbol == sym {
			return c
		}
	}
	t.Fatalf("chord %q not found", sym)
	return local.ChordVoicing{}
}
