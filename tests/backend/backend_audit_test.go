package backend_test

import (
	"encoding/json"
	"errors"
	"math"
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

func TestAllStarterSongsTransposeAndEasyModeCharIndexSafety(t *testing.T) {
	repo := openTempRepo(t)
	songs, err := repo.ListSongs("all", "", "")
	if err != nil {
		t.Fatalf("ListSongs: %v", err)
	}
	if len(songs) != 9 {
		t.Fatalf("expected 9 starter songs, got %d", len(songs))
	}

	for _, s := range songs {
		var beforeBody string
		if err := repo.DB().QueryRow(`SELECT chordpro_body FROM songs WHERE id = ?`, s.ID).Scan(&beforeBody); err != nil {
			t.Fatalf("query body for %s: %v", s.ID, err)
		}

		for semitones := -6; semitones <= 6; semitones++ {
			stdDetail, err := repo.GetSongDetail(s.ID, false, semitones)
			if err != nil {
				t.Fatalf("GetSongDetail(%s, false, %d): %v", s.ID, semitones, err)
			}
			easyDetail, err := repo.GetSongDetail(s.ID, true, semitones)
			if err != nil {
				t.Fatalf("GetSongDetail(%s, true, %d): %v", s.ID, semitones, err)
			}
			if len(stdDetail.Sections) != len(easyDetail.Sections) {
				t.Fatalf("%s semitone %d: section count mismatch std=%d easy=%d", s.ID, semitones, len(stdDetail.Sections), len(easyDetail.Sections))
			}

			for si := range stdDetail.Sections {
				stdSec := stdDetail.Sections[si]
				easySec := easyDetail.Sections[si]
				if len(stdSec.Lines) != len(easySec.Lines) {
					t.Fatalf("%s semitone %d section %d: line count mismatch", s.ID, semitones, si)
				}
				for li := range stdSec.Lines {
					stdLine := stdSec.Lines[li]
					easyLine := easySec.Lines[li]
					if stdLine.Lyrics != easyLine.Lyrics {
						t.Fatalf("%s semitone %d: lyrics mutated between easyMode=false (%q) and easyMode=true (%q)", s.ID, semitones, stdLine.Lyrics, easyLine.Lyrics)
					}
					runeLen := len([]rune(stdLine.Lyrics))
					if len(stdLine.Chords) != len(easyLine.Chords) {
						t.Fatalf("%s semitone %d: chord count mismatch on line %d", s.ID, semitones, li)
					}
					for ci := range stdLine.Chords {
						sc := stdLine.Chords[ci]
						ec := easyLine.Chords[ci]
						if sc.CharIndex != ec.CharIndex {
							t.Errorf("%s semitone %d: charIndex drifted std=%d easy=%d", s.ID, semitones, sc.CharIndex, ec.CharIndex)
						}
						if sc.CharIndex < 0 || sc.CharIndex > runeLen {
							t.Errorf("%s semitone %d: charIndex %d out of bounds [0, %d]", s.ID, semitones, sc.CharIndex, runeLen)
						}
						if sc.WasSimplified {
							t.Errorf("%s semitone %d: easyMode=false must not simplify %+v", s.ID, semitones, sc)
						}
						if ec.OriginalSymbol != sc.Symbol {
							t.Errorf("%s semitone %d: easy OriginalSymbol=%q want %q", s.ID, semitones, ec.OriginalSymbol, sc.Symbol)
						}
					}
				}
			}
		}

		var afterBody string
		if err := repo.DB().QueryRow(`SELECT chordpro_body FROM songs WHERE id = ?`, s.ID).Scan(&afterBody); err != nil {
			t.Fatalf("re-query body for %s: %v", s.ID, err)
		}
		if beforeBody != afterBody {
			t.Errorf("stored chordpro_body mutated for %s", s.ID)
		}
	}

	// Deterministic Easy Mode after transposition (E +1 -> F -> FMaj7)
	parsed := chordpro.Parse("[E]Lift [Am]up", true, 1)
	tok := parsed.Sections[0].Lines[0].Chords[0]
	if tok.OriginalSymbol != "F" || tok.Symbol != "FMaj7" || !tok.WasSimplified {
		t.Errorf("transposed E+1 in Easy Mode = %+v, want Symbol=FMaj7 OriginalSymbol=F WasSimplified=true", tok)
	}
}

func TestSeedChordCoverageAcrossAllSongsAndPairs(t *testing.T) {
	repo := openTempRepo(t)
	songs, err := repo.ListSongs("all", "", "")
	if err != nil {
		t.Fatalf("ListSongs: %v", err)
	}

	seenSongChords := make(map[string]bool)
	for _, s := range songs {
		var body string
		if err := repo.DB().QueryRow(`SELECT chordpro_body FROM songs WHERE id = ?`, s.ID).Scan(&body); err != nil {
			t.Fatalf("query chordpro_body for %s: %v", s.ID, err)
		}
		extracted := chordpro.ExtractUniqueChords(body)
		if !reflect.DeepEqual(s.UniqueChords, extracted) {
			t.Errorf("song %s uniqueChords=%v differs from extracted=%v", s.ID, s.UniqueChords, extracted)
		}

		for _, easy := range []bool{false, true} {
			detail, err := repo.GetSongDetail(s.ID, easy, 0)
			if err != nil {
				t.Fatalf("GetSongDetail(%s, %v): %v", s.ID, easy, err)
			}
			for _, sym := range detail.ActiveChords {
				seenSongChords[sym] = true
			}
		}
	}

	// Add all 5 standard/easy pairs
	pairSymbols := []string{"F", "FMaj7", "Bm", "Bm7", "B", "B7", "F#m", "F#m7", "Fm", "Fm7"}
	for _, sym := range pairSymbols {
		seenSongChords[sym] = true
	}

	for sym := range seenSongChords {
		cv, err := repo.GetChordBySymbol(sym)
		if err != nil {
			t.Errorf("missing chord %q in seed chords table: %v", sym, err)
			continue
		}
		if cv.BaseFret < 1 {
			t.Errorf("chord %q invalid baseFret=%d", sym, cv.BaseFret)
		}
		if strings.TrimSpace(cv.BeginnerTip) == "" {
			t.Errorf("chord %q missing plain-English beginnerTip", sym)
		}
		for i := 0; i < 6; i++ {
			if cv.Frets[i] < -1 || cv.Frets[i] > 12 {
				t.Errorf("chord %q frets[%d]=%d out of [-1..12]", sym, i, cv.Frets[i])
			}
			if cv.Fingers[i] < 0 || cv.Fingers[i] > 4 {
				t.Errorf("chord %q fingers[%d]=%d out of [0..4]", sym, i, cv.Fingers[i])
			}
		}
	}
}

func TestAppPreferencesPersistenceAcrossReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "prefs_persist.db")
	repo1, err := local.OpenSQLiteRepository(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLiteRepository 1: %v", err)
	}

	if easy, err := repo1.GetEasyMode(); err != nil || !easy {
		t.Fatalf("default GetEasyMode = (%v, %v), want (true, nil)", easy, err)
	}
	if scale, err := repo1.GetFontScale(); err != nil || scale != 1.0 {
		t.Fatalf("default GetFontScale = (%v, %v), want (1.0, nil)", scale, err)
	}

	// Reject invalid values
	if err := repo1.SetPreference("easy_mode", "invalid"); err == nil {
		t.Errorf("expected SetPreference('easy_mode', 'invalid') to fail")
	}
	for _, badScale := range []float64{0.49, 2.01, math.NaN(), math.Inf(1)} {
		if err := repo1.SetFontScale(badScale); err == nil {
			t.Errorf("expected SetFontScale(%v) to fail", badScale)
		}
	}

	if err := repo1.SetEasyMode(false); err != nil {
		t.Fatalf("SetEasyMode(false): %v", err)
	}
	if err := repo1.SetFontScale(1.37); err != nil {
		t.Fatalf("SetFontScale(1.37): %v", err)
	}
	if err := repo1.SetPreference("theme_mode", "oled_dark"); err != nil {
		t.Fatalf("SetPreference(theme_mode): %v", err)
	}
	if err := repo1.Close(); err != nil {
		t.Fatalf("Close repo1: %v", err)
	}

	repo2, err := local.OpenSQLiteRepository(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLiteRepository 2: %v", err)
	}
	defer func() { _ = repo2.Close() }()

	if easy, err := repo2.GetEasyMode(); err != nil || easy {
		t.Errorf("reopened GetEasyMode = (%v, %v), want (false, nil)", easy, err)
	}
	if scale, err := repo2.GetFontScale(); err != nil || math.Abs(scale-1.37) > 1e-6 {
		t.Errorf("reopened GetFontScale = (%v, %v), want (1.37, nil)", scale, err)
	}
	prefs, err := repo2.GetPreferences()
	if err != nil {
		t.Fatalf("reopened GetPreferences: %v", err)
	}
	if prefs["theme_mode"] != "oled_dark" {
		t.Errorf("reopened theme_mode = %q, want 'oled_dark'", prefs["theme_mode"])
	}
}

func TestLastPlayedAtMonotonicUpdates(t *testing.T) {
	repo := openTempRepo(t)
	ids := []string{
		"niki-lose",
		"niki-backburner",
		"taylor-swift-lover",
		"taylor-swift-cardigan",
		"niki-la-la-lost-you",
	}

	var prevTs int64 = -1
	for i, id := range ids {
		if i%2 == 0 {
			if _, err := repo.GetSongDetail(id, true, 0); err != nil {
				t.Fatalf("GetSongDetail(%s): %v", id, err)
			}
		} else {
			if err := repo.MarkSongPlayed(id); err != nil {
				t.Fatalf("MarkSongPlayed(%s): %v", id, err)
			}
		}

		last, err := repo.GetLastPlayedSong()
		if err != nil {
			t.Fatalf("GetLastPlayedSong after %s: %v", id, err)
		}
		if last == nil || last.ID != id {
			t.Fatalf("after opening %s, GetLastPlayedSong returned %+v", id, last)
		}
		if last.LastPlayedAt == nil || *last.LastPlayedAt <= prevTs {
			t.Fatalf("last_played_at not strictly monotonic for %s: prev=%d curr=%v", id, prevTs, last.LastPlayedAt)
		}
		prevTs = *last.LastPlayedAt
	}
}

func TestChordLookupAndComparisonPairsAndLatency(t *testing.T) {
	repo := openTempRepo(t)

	// Case-insensitive + whitespace lookup + UsedInSongIds
	start := time.Now()
	fmaj7, err := repo.GetChordBySymbol("  fmaj7 ")
	if err != nil {
		t.Fatalf("GetChordBySymbol('  fmaj7 '): %v", err)
	}
	if elapsed := time.Since(start); elapsed >= 5*time.Millisecond {
		t.Errorf("GetChordBySymbol took %v (>= 5ms)", elapsed)
	}
	if fmaj7.Symbol != "FMaj7" || len(fmaj7.UsedInSongIds) == 0 {
		t.Errorf("unexpected FMaj7 lookup: %+v", fmaj7)
	}

	if _, err := repo.GetChordBySymbol("Z#maj9"); !errors.Is(err, local.ErrNotFound) {
		t.Errorf("expected ErrNotFound for unknown chord, got %v", err)
	}

	// Bidirectional comparison pairs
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
		for _, req := range []string{p.std, p.simp} {
			t0 := time.Now()
			cp, err := repo.GetChordComparisonPair(req)
			if err != nil {
				t.Fatalf("GetChordComparisonPair(%s): %v", req, err)
			}
			if d := time.Since(t0); d >= 5*time.Millisecond {
				t.Errorf("GetChordComparisonPair(%s) took %v (>= 5ms)", req, d)
			}
			if !cp.HasComparisonPair || cp.Standard == nil || cp.Simplified == nil {
				t.Fatalf("expected full comparison pair for %s, got %+v", req, cp)
			}
			if cp.Standard.Symbol != p.std || cp.Simplified.Symbol != p.simp {
				t.Errorf("pair for %s = (%s, %s), want (%s, %s)", req, cp.Standard.Symbol, cp.Simplified.Symbol, p.std, p.simp)
			}
		}
	}

	// Non-pair chord
	cPair, err := repo.GetChordComparisonPair("C")
	if err != nil {
		t.Fatalf("GetChordComparisonPair('C'): %v", err)
	}
	if cPair.HasComparisonPair || cPair.Standard == nil || cPair.Standard.Symbol != "C" || cPair.Simplified != nil {
		t.Errorf("unexpected non-pair result for C: %+v", cPair)
	}

	// Verify ChordComparisonPair JSON field names
	raw, err := json.Marshal(cPair)
	if err != nil {
		t.Fatalf("marshal ChordComparisonPair: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal ChordComparisonPair: %v", err)
	}
	for _, k := range []string{"requestedSymbol", "standard", "simplified", "hasComparisonPair"} {
		if _, ok := m[k]; !ok {
			t.Errorf("ChordComparisonPair JSON missing key %q: %s", k, string(raw))
		}
	}
}

func TestMilestone3ListChordsScopesSortingAndSearch(t *testing.T) {
	repo := openTempRepo(t)

	// 1. in_my_songs: frequency-DESC sort, Easy Mode alternatives included, sub-5ms
	t0 := time.Now()
	inSongs, err := repo.ListChords("in_my_songs", "")
	if d := time.Since(t0); d >= 5*time.Millisecond {
		t.Errorf("ListChords('in_my_songs') took %v (>= 5ms)", d)
	}
	if err != nil {
		t.Fatalf("ListChords('in_my_songs'): %v", err)
	}
	if len(inSongs) == 0 {
		t.Fatalf("expected non-empty in_my_songs")
	}
	sawFMaj7 := false
	for i, c := range inSongs {
		if len(c.UsedInSongIds) == 0 {
			t.Errorf("in_my_songs returned unused chord %q", c.Symbol)
		}
		if c.Symbol == "FMaj7" {
			sawFMaj7 = true
		}
		if i > 0 {
			prev := inSongs[i-1]
			if len(prev.UsedInSongIds) < len(c.UsedInSongIds) {
				t.Errorf("in_my_songs not sorted by frequency DESC at %d: %s(%d) before %s(%d)",
					i, prev.Symbol, len(prev.UsedInSongIds), c.Symbol, len(c.UsedInSongIds))
			}
			if len(prev.UsedInSongIds) == len(c.UsedInSongIds) {
				if prev.IsBarre && !c.IsBarre {
					t.Errorf("in_my_songs tie-break failed on is_barre at %d: %s before %s", i, prev.Symbol, c.Symbol)
				} else if prev.IsBarre == c.IsBarre && prev.Symbol > c.Symbol {
					t.Errorf("in_my_songs tie-break failed on symbol at %d: %s before %s", i, prev.Symbol, c.Symbol)
				}
			}
		}
	}
	if !sawFMaj7 {
		t.Errorf("in_my_songs missing Easy Mode alternative FMaj7")
	}

	// 2. easy_swaps: all 5 pairs present in deterministic order
	t0 = time.Now()
	swaps, err := repo.ListChords("easy_swaps", "")
	if d := time.Since(t0); d >= 5*time.Millisecond {
		t.Errorf("ListChords('easy_swaps') took %v (>= 5ms)", d)
	}
	if err != nil {
		t.Fatalf("ListChords('easy_swaps'): %v", err)
	}
	wantSwaps := []string{"FMaj7", "F", "Bm7", "Bm", "B7", "B", "F#m7", "F#m", "Fm7", "Fm"}
	swapSet := make(map[string]bool, len(swaps))
	for _, c := range swaps {
		swapSet[c.Symbol] = true
	}
	for _, sym := range wantSwaps {
		if !swapSet[sym] {
			t.Errorf("easy_swaps missing %q", sym)
		}
	}

	// 3. open: only non-barre chords at baseFret == 1
	t0 = time.Now()
	openChords, err := repo.ListChords("open", "")
	if d := time.Since(t0); d >= 5*time.Millisecond {
		t.Errorf("ListChords('open') took %v (>= 5ms)", d)
	}
	if err != nil {
		t.Fatalf("ListChords('open'): %v", err)
	}
	if len(openChords) == 0 {
		t.Fatalf("expected non-empty open chords")
	}
	for _, c := range openChords {
		if c.IsBarre || c.BaseFret != 1 {
			t.Errorf("open scope returned barre/high-fret chord %+v", c)
		}
	}

	// 4. all + prefix-prioritized search
	t0 = time.Now()
	allChords, err := repo.ListChords("all", "")
	if d := time.Since(t0); d >= 5*time.Millisecond {
		t.Errorf("ListChords('all') took %v (>= 5ms)", d)
	}
	if err != nil {
		t.Fatalf("ListChords('all'): %v", err)
	}
	if len(allChords) < len(openChords) {
		t.Errorf("expected all (%d) >= open (%d)", len(allChords), len(openChords))
	}

	t0 = time.Now()
	fmSearch, err := repo.ListChords("all", "fm")
	if d := time.Since(t0); d >= 5*time.Millisecond {
		t.Errorf("ListChords('all', 'fm') took %v (>= 5ms)", d)
	}
	if err != nil {
		t.Fatalf("ListChords('all', 'fm'): %v", err)
	}
	if len(fmSearch) < 3 {
		t.Fatalf("expected >= 3 matches for 'fm', got %d", len(fmSearch))
	}
	if !strings.HasPrefix(strings.ToLower(fmSearch[0].Symbol), "fm") {
		t.Errorf("expected prefix match first for 'fm', got %q", fmSearch[0].Symbol)
	}

	majSearch, err := repo.ListChords("all", "major 7")
	if err != nil {
		t.Fatalf("ListChords('all', 'major 7'): %v", err)
	}
	if len(majSearch) == 0 {
		t.Errorf("expected displayName substring match for 'major 7'")
	}
}

func TestMilestone3EnrichedTransitionsAndAnchorMath(t *testing.T) {
	repo := openTempRepo(t)

	// 1. C <-> FMaj7: 1 anchor {4,1,1}, voicings + shared NIKI songs populated
	t0 := time.Now()
	trCF, err := repo.GetChordTransition("c", "fmaj7")
	if d := time.Since(t0); d >= 5*time.Millisecond {
		t.Errorf("GetChordTransition('c', 'fmaj7') took %v (>= 5ms)", d)
	}
	if err != nil {
		t.Fatalf("GetChordTransition('c', 'fmaj7'): %v", err)
	}
	wantCF := []local.AnchorDot{{StringIndex: 4, Fret: 1, Finger: 1}}
	if !reflect.DeepEqual(trCF.AnchorDots, wantCF) {
		t.Errorf("C -> FMaj7 anchors = %+v, want %+v", trCF.AnchorDots, wantCF)
	}
	if trCF.FromVoicing == nil || trCF.FromVoicing.Symbol != "C" || trCF.ToVoicing == nil || trCF.ToVoicing.Symbol != "FMaj7" {
		t.Errorf("missing FromVoicing/ToVoicing on C->FMaj7: %+v", trCF)
	}
	if len(trCF.FromVoicing.UsedInSongIds) == 0 || len(trCF.ToVoicing.UsedInSongIds) == 0 {
		t.Errorf("expected UsedInSongIds populated on FromVoicing/ToVoicing")
	}
	if len(trCF.UsedInSongIds) == 0 || len(trCF.UsedInSongIds) != len(trCF.UsedInSongTitles) {
		t.Errorf("invalid UsedInSongIds/UsedInSongTitles: ids=%v titles=%v", trCF.UsedInSongIds, trCF.UsedInSongTitles)
	}
	sharedSet := make(map[string]bool)
	for _, id := range trCF.UsedInSongIds {
		sharedSet[id] = true
	}
	for _, mustInclude := range []string{"niki-backburner", "niki-la-la-lost-you", "niki-lose"} {
		if !sharedSet[mustInclude] {
			t.Errorf("C <-> FMaj7 UsedInSongIds missing %q (got %v)", mustInclude, trCF.UsedInSongIds)
		}
	}

	// Verify enriched JSON keys
	raw, err := json.Marshal(trCF)
	if err != nil {
		t.Fatalf("marshal ChordTransition: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("unmarshal ChordTransition: %v", err)
	}
	for _, k := range []string{
		"fromChord", "toChord", "anchorDots", "coachingTip", "recommendedBpm",
		"fromVoicing", "toVoicing", "usedInSongIds", "usedInSongTitles",
	} {
		if _, ok := m[k]; !ok {
			t.Errorf("ChordTransition JSON missing key %q", k)
		}
	}

	// 2. C <-> Am: 2 anchors {2,2,2} and {4,1,1}
	t0 = time.Now()
	trCAm, err := repo.GetChordTransition("C", "Am")
	if d := time.Since(t0); d >= 5*time.Millisecond {
		t.Errorf("GetChordTransition('C', 'Am') took %v (>= 5ms)", d)
	}
	if err != nil {
		t.Fatalf("GetChordTransition('C', 'Am'): %v", err)
	}
	wantCAm := []local.AnchorDot{
		{StringIndex: 2, Fret: 2, Finger: 2},
		{StringIndex: 4, Fret: 1, Finger: 1},
	}
	if !reflect.DeepEqual(trCAm.AnchorDots, wantCAm) {
		t.Errorf("C -> Am anchors = %+v, want %+v", trCAm.AnchorDots, wantCAm)
	}

	// 3. Zero-anchor pairs: G <-> D and G <-> C
	for _, pair := range [][2]string{{"G", "D"}, {"G", "C"}} {
		t0 = time.Now()
		trZero, err := repo.GetChordTransition(pair[0], pair[1])
		if d := time.Since(t0); d >= 5*time.Millisecond {
			t.Errorf("GetChordTransition(%s, %s) took %v (>= 5ms)", pair[0], pair[1], d)
		}
		if err != nil {
			t.Fatalf("GetChordTransition(%s, %s): %v", pair[0], pair[1], err)
		}
		if len(trZero.AnchorDots) != 0 {
			t.Errorf("%s -> %s expected 0 anchor dots, got %+v", pair[0], pair[1], trZero.AnchorDots)
		}
	}
}
