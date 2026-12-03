package chordpro

import (
	"reflect"
	"testing"
	"unicode/utf8"
)

func TestParseSectionsAndAlignment(t *testing.T) {
	raw := "{start_of_verse: Verse 1}\r\n" +
		"[C]While I'm on Sunset, [F]are you on the subway?\r\n" +
		"{end_of_verse}\r\n" +
		"{soc}\r\n" +
		"[Am]La la lost [G]you\r\n" +
		"{eoc}\r\n" +
		"{sob}\r\n" +
		"[Dm]Hold on [F]tight\r\n" +
		"{eob}\r\n" +
		"{comment: Outro}\r\n" +
		"[C]Fade out [G]\r\n"

	res := Parse(raw, true, 0)

	if len(res.Sections) != 4 {
		t.Fatalf("expected 4 sections, got %d", len(res.Sections))
	}
	if res.Sections[0].Label != "Verse 1" {
		t.Errorf("expected section 0 label 'Verse 1', got %q", res.Sections[0].Label)
	}
	if res.Sections[1].Label != "Chorus" {
		t.Errorf("expected section 1 label 'Chorus', got %q", res.Sections[1].Label)
	}
	if res.Sections[2].Label != "Bridge" {
		t.Errorf("expected section 2 label 'Bridge', got %q", res.Sections[2].Label)
	}
	if res.Sections[3].Label != "Outro" {
		t.Errorf("expected section 3 label 'Outro', got %q", res.Sections[3].Label)
	}

	line0 := res.Sections[0].Lines[0]
	if line0.Lyrics != "While I'm on Sunset, are you on the subway?" {
		t.Errorf("unexpected lyrics: %q", line0.Lyrics)
	}
	wantTokens := []ChordToken{
		{Symbol: "C", OriginalSymbol: "C", CharIndex: 0, WasSimplified: false},
		{Symbol: "FMaj7", OriginalSymbol: "F", CharIndex: 21, WasSimplified: true},
	}
	if !reflect.DeepEqual(line0.Chords, wantTokens) {
		t.Errorf("line0 tokens mismatch:\ngot:  %+v\nwant: %+v", line0.Chords, wantTokens)
	}

	outroLine := res.Sections[3].Lines[0]
	if outroLine.Lyrics != "Fade out " {
		t.Errorf("unexpected outro lyrics: %q", outroLine.Lyrics)
	}
	if outroLine.Chords[1].CharIndex != 9 {
		t.Errorf("expected trailing chord charIndex 9, got %d", outroLine.Chords[1].CharIndex)
	}

	wantActive := []string{"C", "FMaj7", "Am", "G", "Dm"}
	if !reflect.DeepEqual(res.ActiveChords, wantActive) {
		t.Errorf("active chords mismatch:\ngot:  %v\nwant: %v", res.ActiveChords, wantActive)
	}
}

func TestParseUnicodeRuneCharIndex(t *testing.T) {
	raw := "[C]Café nights — [F]underneath the stars"
	res := Parse(raw, true, 0)
	if len(res.Sections) != 1 || len(res.Sections[0].Lines) != 1 {
		t.Fatalf("expected 1 section and 1 line")
	}
	line := res.Sections[0].Lines[0]
	// "Café nights — " is 14 runes (é and — are multi-byte UTF-8)
	if line.Chords[1].CharIndex != 14 {
		t.Errorf("expected rune charIndex 14, got %d (lyrics=%q)", line.Chords[1].CharIndex, line.Lyrics)
	}
}

func TestParseMalformedInputsGracefully(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{name: "empty", raw: ""},
		{name: "whitespace", raw: "   \r\n  \n "},
		{name: "unclosed_bracket", raw: "Hello [C world"},
		{name: "empty_brackets", raw: "[]Hold [   ]on [C]tight"},
		{name: "nested_brackets", raw: "[[C]] and [foo[G]bar"},
		{name: "stray_closing", raw: "Just lyrics ] here [Am]end"},
		{name: "only_directives", raw: "{title: Test}\n{start_of_verse}\n{end_of_verse}"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := Parse(tc.raw, true, 0)
			if res.Sections == nil || res.ActiveChords == nil {
				t.Errorf("expected non-nil slices for case %s", tc.name)
			}
		})
	}

	// Verify empty_brackets skips blank tokens and keeps [C]
	res := Parse("[]Hold [   ]on [C]tight", true, 0)
	line := res.Sections[0].Lines[0]
	if line.Lyrics != "Hold on tight" {
		t.Errorf("unexpected lyrics for empty brackets: %q", line.Lyrics)
	}
	if len(line.Chords) != 1 || line.Chords[0].Symbol != "C" || line.Chords[0].CharIndex != 8 {
		t.Errorf("unexpected chords for empty brackets: %+v", line.Chords)
	}
}

func TestEasyModeSubstitutionsAndEdgeCases(t *testing.T) {
	raw := "[F]One [FMaj7]two [Fm]three [F#m]four [Bm]five [B]six [F7]seven [Fm7]eight"
	easy := Parse(raw, true, 0)
	tokens := easy.Sections[0].Lines[0].Chords

	expected := []struct {
		sym  string
		orig string
		simp bool
	}{
		{"FMaj7", "F", true},
		{"FMaj7", "FMaj7", false},
		{"Fm7", "Fm", true},
		{"F#m7", "F#m", true},
		{"Bm7", "Bm", true},
		{"B7", "B", true},
		{"F7", "F7", false},
		{"Fm7", "Fm7", false},
	}

	if len(tokens) != len(expected) {
		t.Fatalf("expected %d tokens, got %d", len(expected), len(tokens))
	}
	for i, exp := range expected {
		if tokens[i].Symbol != exp.sym || tokens[i].OriginalSymbol != exp.orig || tokens[i].WasSimplified != exp.simp {
			t.Errorf("token %d mismatch: got %+v, want symbol=%s orig=%s simplified=%v",
				i, tokens[i], exp.sym, exp.orig, exp.simp)
		}
	}

	// EasyMode=false preserves F
	standard := Parse(raw, false, 0)
	stdTokens := standard.Sections[0].Lines[0].Chords
	if stdTokens[0].Symbol != "F" || stdTokens[0].WasSimplified {
		t.Errorf("expected standard F without simplification, got %+v", stdTokens[0])
	}
}

func TestTransposeAndAutoCapo(t *testing.T) {
	if got := TransposeChord("C", 2); got != "D" {
		t.Errorf("TransposeChord(C, +2) = %s, want D", got)
	}
	if got := TransposeChord("D", -2); got != "C" {
		t.Errorf("TransposeChord(D, -2) = %s, want C", got)
	}
	if got := TransposeChord("Am", -2); got != "Gm" {
		t.Errorf("TransposeChord(Am, -2) = %s, want Gm", got)
	}
	if got := TransposeChord("F/C", 2); got != "G/D" {
		t.Errorf("TransposeChord(F/C, +2) = %s, want G/D", got)
	}
	if got := TransposeChord("G", 5); got != "C" {
		t.Errorf("TransposeChord(G, +5) = %s, want C", got)
	}

	// Song in Bb (Bb, F, Gm, Eb) -> Capo 3 plays G, D, Em, C (all 4 comfort, 0 barres)
	rec := RecommendCapo([]string{"Bb", "F", "Gm", "Eb"})
	if rec.CapoFret != 3 || rec.RemainingBarres != 0 {
		t.Errorf("expected Capo 3 with 0 barres, got %+v", rec)
	}
	wantPlayed := []string{"G", "D", "Em", "C"}
	if !reflect.DeepEqual(rec.PlayedChords, wantPlayed) {
		t.Errorf("expected played chords %v, got %v", wantPlayed, rec.PlayedChords)
	}

	// Song already in open comfort set -> Capo 0
	recOpen := RecommendCapo([]string{"C", "G", "Am", "Em"})
	if recOpen.CapoFret != 0 || recOpen.RemainingBarres != 0 {
		t.Errorf("expected Capo 0 for open comfort chords, got %+v", recOpen)
	}
}

func TestComputeTransitionAnchorDots(t *testing.T) {
	cFrets := [6]int{-1, 3, 2, 0, 1, 0}
	cFingers := [6]int{0, 3, 2, 0, 1, 0}
	fmaj7Frets := [6]int{-1, -1, 3, 2, 1, 0}
	fmaj7Fingers := [6]int{0, 0, 3, 2, 1, 0}

	tr := ComputeTransition("C", cFrets, cFingers, "FMaj7", fmaj7Frets, fmaj7Fingers, false)
	wantAnchors := []AnchorDot{{StringIndex: 4, Fret: 1, Finger: 1}}
	if !reflect.DeepEqual(tr.AnchorDots, wantAnchors) {
		t.Errorf("C -> FMaj7 anchors mismatch: got %+v, want %+v", tr.AnchorDots, wantAnchors)
	}
	if tr.RecommendedBpm != 60 {
		t.Errorf("expected recommendedBpm 60, got %d", tr.RecommendedBpm)
	}
	if tr.CoachingTip == "" {
		t.Errorf("expected non-empty coachingTip")
	}

	// Reverse transition FMaj7 -> C should also yield exact anchor dot
	rev := ComputeTransition("FMaj7", fmaj7Frets, fmaj7Fingers, "C", cFrets, cFingers, false)
	if !reflect.DeepEqual(rev.AnchorDots, wantAnchors) {
		t.Errorf("FMaj7 -> C anchors mismatch: got %+v, want %+v", rev.AnchorDots, wantAnchors)
	}

	// Open strings (fret 0, finger 0) must NOT count as anchor dots
	gFrets := [6]int{3, 2, 0, 0, 0, 3}
	gFingers := [6]int{2, 1, 0, 0, 0, 3}
	dFrets := [6]int{-1, -1, 0, 2, 3, 2}
	dFingers := [6]int{0, 0, 0, 1, 3, 2}
	gd := ComputeTransition("G", gFrets, gFingers, "D", dFrets, dFingers, false)
	if len(gd.AnchorDots) != 0 {
		t.Errorf("expected 0 anchor dots between G and D, got %+v", gd.AnchorDots)
	}

	// G -> C has 0 anchor dots
	gc := ComputeTransition("G", gFrets, gFingers, "C", cFrets, cFingers, false)
	if len(gc.AnchorDots) != 0 {
		t.Errorf("expected 0 anchor dots between G and C, got %+v", gc.AnchorDots)
	}

	// C -> Am has 2 anchor dots: String 2 Fret 2 Finger 2, and String 4 Fret 1 Finger 1
	amFrets := [6]int{-1, 0, 2, 2, 1, 0}
	amFingers := [6]int{0, 0, 2, 3, 1, 0}
	cam := ComputeTransition("C", cFrets, cFingers, "Am", amFrets, amFingers, false)
	wantAm := []AnchorDot{
		{StringIndex: 2, Fret: 2, Finger: 2},
		{StringIndex: 4, Fret: 1, Finger: 1},
	}
	if !reflect.DeepEqual(cam.AnchorDots, wantAm) {
		t.Errorf("C -> Am anchors mismatch: got %+v, want %+v", cam.AnchorDots, wantAm)
	}
	if cam.RecommendedBpm != 65 {
		t.Errorf("expected recommendedBpm 65 for 2-anchor C -> Am, got %d", cam.RecommendedBpm)
	}
}

func TestCombinedTransposeEasyModeCharIndexSafety(t *testing.T) {
	raw := "{start_of_verse: Verse 1}\n" +
		"[E]Sunrise over [Am]café roofs, [A]hold [Em]steady [G]\n" +
		"{end_of_verse}"

	baseline := Parse(raw, false, 0)
	if len(baseline.Sections) != 1 || len(baseline.Sections[0].Lines) != 1 {
		t.Fatalf("unexpected baseline parse: %+v", baseline)
	}
	baseLine := baseline.Sections[0].Lines[0]
	runeLen := utf8.RuneCountInString(baseLine.Lyrics)

	for semi := -6; semi <= 6; semi++ {
		for _, easy := range []bool{false, true} {
			parsed := Parse(raw, easy, semi)
			line := parsed.Sections[0].Lines[0]
			if line.Lyrics != baseLine.Lyrics {
				t.Fatalf("semi=%d easy=%v altered lyrics: got %q, want %q", semi, easy, line.Lyrics, baseLine.Lyrics)
			}
			if len(line.Chords) != len(baseLine.Chords) {
				t.Fatalf("semi=%d easy=%v chord count mismatch: %d vs %d", semi, easy, len(line.Chords), len(baseLine.Chords))
			}
			for i, tok := range line.Chords {
				if tok.CharIndex != baseLine.Chords[i].CharIndex {
					t.Errorf("semi=%d easy=%v token %d charIndex shifted: got %d, want %d",
						semi, easy, i, tok.CharIndex, baseLine.Chords[i].CharIndex)
				}
				if tok.CharIndex < 0 || tok.CharIndex > runeLen {
					t.Errorf("semi=%d easy=%v token %d charIndex %d out of bounds [0, %d]",
						semi, easy, i, tok.CharIndex, runeLen)
				}
			}
		}
	}

	// Verify transposed chords triggering Easy Mode deterministically:
	// E +1 -> F -> FMaj7; Am +2 -> Bm -> Bm7; A +2 -> B -> B7; Em +1 -> Fm -> Fm7; Em +2 -> F#m -> F#m7
	plus1 := Parse("[E]a [Em]b", true, 1).Sections[0].Lines[0].Chords
	if plus1[0].OriginalSymbol != "F" || plus1[0].Symbol != "FMaj7" || !plus1[0].WasSimplified {
		t.Errorf("E+1 easy mode mismatch: %+v", plus1[0])
	}
	if plus1[1].OriginalSymbol != "Fm" || plus1[1].Symbol != "Fm7" || !plus1[1].WasSimplified {
		t.Errorf("Em+1 easy mode mismatch: %+v", plus1[1])
	}

	plus2 := Parse("[Am]a [A]b [Em]c", true, 2).Sections[0].Lines[0].Chords
	if plus2[0].OriginalSymbol != "Bm" || plus2[0].Symbol != "Bm7" || !plus2[0].WasSimplified {
		t.Errorf("Am+2 easy mode mismatch: %+v", plus2[0])
	}
	if plus2[1].OriginalSymbol != "B" || plus2[1].Symbol != "B7" || !plus2[1].WasSimplified {
		t.Errorf("A+2 easy mode mismatch: %+v", plus2[1])
	}
	if plus2[2].OriginalSymbol != "F#m" || plus2[2].Symbol != "F#m7" || !plus2[2].WasSimplified {
		t.Errorf("Em+2 easy mode mismatch: %+v", plus2[2])
	}
}

func TestStripHTMLAndScriptsHardened(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "iframe_noscript_object_embed_svg",
			raw:  `<iframe src="https://evil.test">x</iframe><noscript><img src=x onerror=alert(1)></noscript><object data="a">bad</object><embed src="b" /><svg onload=alert(1)><path/></svg>{start_of_verse: Verse 1}` + "\n[C]Clean [FMaj7]lyrics",
			want: "{start_of_verse: Verse 1}\n[C]Clean [FMaj7]lyrics",
		},
		{
			name: "html_comments_and_nested_scripts",
			raw:  `<!-- secret comment <script>alert(1)</script> --><scr<script>ipt>alert(2)</scr</script>ipt>[G]Oceans &amp; Engines`,
			want: `[G]Oceans & Engines`,
		},
		{
			name: "double_encoded_tags",
			raw:  `&amp;lt;script&amp;gt;alert(1)&amp;lt;/script&amp;gt;&lt;iframe src=&quot;x&quot;&gt;bad&lt;/iframe&gt;[Am]Safe line`,
			want: `[Am]Safe line`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := StripHTMLAndScripts(tc.raw)
			if got != tc.want {
				t.Errorf("StripHTMLAndScripts(%q)\ngot:  %q\nwant: %q", tc.raw, got, tc.want)
			}
		})
	}
}
