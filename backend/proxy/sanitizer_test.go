package proxy

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"he-ketiyama/backend/local/chordpro"
)

func TestSanitizeTextStripsAdversarialMarkupAndAds(t *testing.T) {
	raw := `
<!-- tracking comment <script>alert(1)</script> -->
<script type="text/javascript">alert('xss')</script>
<style>.ad { display: block; }</style>
<iframe src="https://evil.example/embed">fallback</iframe>
<noscript><img src=x onerror=alert(1)></noscript>
<object data="https://evil.example/obj.swf">bad</object>
<embed src="https://evil.example/embed.swf" />
<svg onload="alert(9)"><path d="M0 0"/></svg>
&lt;script&gt;alert('single-encoded')&lt;/script&gt;
&amp;lt;iframe src=&quot;https://double.evil&quot;&amp;gt;double&amp;lt;/iframe&amp;gt;
Subscribe to Pro for unlimited tabs!
Advertisement
Powered by TabCorp
<div onclick="steal()" onmouseover='bad()'>[Verse 1]</div>
[C]We walk in javascript:alert(1) moonlight https://tracker.example/pixel?id=99
`
	cleaned := SanitizeText(raw)
	forbidden := []string{
		"<script", "</script", "<style", "<iframe", "<noscript",
		"<object", "<embed", "<svg", "<!--", "alert(",
		"onclick=", "onmouseover=", "javascript:", "https://",
		"Subscribe to Pro", "Advertisement", "Powered by",
	}
	for _, bad := range forbidden {
		if strings.Contains(strings.ToLower(cleaned), strings.ToLower(bad)) {
			t.Errorf("SanitizeText left forbidden content %q in:\n%s", bad, cleaned)
		}
	}
	if !strings.Contains(cleaned, "[Verse 1]") {
		t.Errorf("expected [Verse 1] to survive sanitization, got:\n%s", cleaned)
	}
	if !strings.Contains(cleaned, "[C]We walk in") {
		t.Errorf("expected ChordPro lyric line to survive sanitization, got:\n%s", cleaned)
	}
}

func TestNormalizeToChordProChordOverLyricsAndSections(t *testing.T) {
	raw := `
[Verse 1]
C        G         Am       F
I don't wanna lose you like this
[Chorus]
Am                 F
A quiet room and a softer light
[Bridge]
F    G    C
`
	norm, err := NormalizeToChordPro(raw)
	if err != nil {
		t.Fatalf("NormalizeToChordPro failed: %v", err)
	}

	wantSubstrings := []string{
		"{start_of_verse: Verse 1}",
		"[C]I don't w[G]anna lose [Am]you like [F]this",
		"{end_of_verse}",
		"{start_of_chorus: Chorus}",
		"[Am]A quiet room and a [F]softer light",
		"{end_of_chorus}",
		"{start_of_bridge: Bridge}",
		"[F] [G] [C]",
		"{end_of_bridge}",
	}
	for _, want := range wantSubstrings {
		if !strings.Contains(norm, want) {
			t.Errorf("normalized ChordPro missing %q\nfull output:\n%s", want, norm)
		}
	}

	parsed := chordpro.Parse(norm, true, 0)
	if len(parsed.Sections) != 3 {
		t.Fatalf("expected 3 parsed sections, got %d", len(parsed.Sections))
	}
	if parsed.Sections[0].Label != "Verse 1" || parsed.Sections[1].Label != "Chorus" || parsed.Sections[2].Label != "Bridge" {
		t.Errorf("unexpected section labels: %+v", parsed.Sections)
	}
	if !reflect.DeepEqual(parsed.ActiveChords, []string{"C", "G", "Am", "FMaj7"}) {
		t.Errorf("unexpected easy-mode active chords: %v", parsed.ActiveChords)
	}
}

func TestNormalizeToChordProDoesNotMisclassifySingleWordEnglishA(t *testing.T) {
	raw := "{start_of_verse: Verse 1}\nA\n[C]Morning light\n{end_of_verse}"
	norm, err := NormalizeToChordPro(raw)
	if err != nil {
		t.Fatalf("NormalizeToChordPro failed: %v", err)
	}
	if strings.Contains(norm, "[A]Morning") {
		t.Errorf("single unindented 'A' should not be merged as chord over '[C]Morning light':\n%s", norm)
	}
}

func TestSanitizeSongMetadataAndParseFailed(t *testing.T) {
	cases := []struct {
		bpm  int
		want string
	}{
		{0, "Slow"},
		{69, "Slow"},
		{82, "Slow"},
		{83, "Medium-Slow"},
		{98, "Medium-Slow"},
		{99, "Moderate"},
		{110, "Moderate"},
	}
	for _, tc := range cases {
		if got := TempoLabelForBPM(tc.bpm); got != tc.want {
			t.Errorf("TempoLabelForBPM(%d) = %q, want %q", tc.bpm, got, tc.want)
		}
	}

	// Empty / XSS-only payloads must yield ErrParseFailed.
	badInputs := []RawUpstreamSong{
		{ExternalID: "x1", Title: "Test", Artist: "Art", RawBody: ""},
		{ExternalID: "x2", Title: "Test", Artist: "Art", RawBody: "<script>alert(1)</script><!-- ad -->"},
		{ExternalID: "x3", Title: "Test", Artist: "Art", RawBody: "Subscribe to Pro\nAdvertisement\nPowered by AdNet"},
		{ExternalID: "x4", Title: "<svg onload=alert(1)>", Artist: "Art", RawBody: "[C]Hello"},
	}
	for _, bad := range badInputs {
		if _, err := SanitizeSong(bad, true); !errors.Is(err, ErrParseFailed) {
			t.Errorf("expected ErrParseFailed for %s, got %v", bad.ExternalID, err)
		}
	}

	// Verify simplify=true vs simplify=false preserves barre detection while simplifying chords.
	raw := RawUpstreamSong{
		ExternalID: "src_test_barre",
		Title:      "Barre Song",
		Artist:     "Tester",
		Bpm:        0, // defaults to 75
		CapoFret:   15,
		RawBody:    "[Verse 1]\n[C]Hold [F]steady [Bm]now [F#m]tonight",
	}
	simpSong, err := SanitizeSong(raw, true)
	if err != nil {
		t.Fatalf("SanitizeSong(simplify=true) failed: %v", err)
	}
	if simpSong.Bpm != 75 || simpSong.TempoLabel != "Slow" || simpSong.CapoFret != 12 {
		t.Errorf("unexpected default/clamped metadata: bpm=%d tempo=%s capo=%d", simpSong.Bpm, simpSong.TempoLabel, simpSong.CapoFret)
	}
	if !simpSong.HasBarreChords || !simpSong.EasyModeReady || !simpSong.VerifiedClean {
		t.Errorf("unexpected flags: barre=%v easyReady=%v clean=%v", simpSong.HasBarreChords, simpSong.EasyModeReady, simpSong.VerifiedClean)
	}
	if !reflect.DeepEqual(simpSong.Chords, []string{"C", "FMaj7", "Bm7", "F#m7"}) {
		t.Errorf("expected simplified chords, got %v", simpSong.Chords)
	}
	if !strings.Contains(simpSong.ChordproBody, "[FMaj7]") {
		t.Errorf("expected simplified ChordproBody to contain [FMaj7], got %s", simpSong.ChordproBody)
	}

	origSong, err := SanitizeSong(raw, false)
	if err != nil {
		t.Fatalf("SanitizeSong(simplify=false) failed: %v", err)
	}
	if !reflect.DeepEqual(origSong.Chords, []string{"C", "F", "Bm", "F#m"}) {
		t.Errorf("expected original chords when simplify=false, got %v", origSong.Chords)
	}
}
