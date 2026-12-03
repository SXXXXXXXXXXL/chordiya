package chordpro

import (
	"fmt"
	"html"
	"regexp"
	"strings"
)

var (
	htmlCommentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
	dangerousBlockRes = []*regexp.Regexp{
		regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script\s*>`),
		regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style\s*>`),
		regexp.MustCompile(`(?is)<iframe\b[^>]*>.*?</iframe\s*>`),
		regexp.MustCompile(`(?is)<noscript\b[^>]*>.*?</noscript\s*>`),
		regexp.MustCompile(`(?is)<object\b[^>]*>.*?</object\s*>`),
		regexp.MustCompile(`(?is)<embed\b[^>]*>.*?</embed\s*>`),
		regexp.MustCompile(`(?is)<svg\b[^>]*>.*?</svg\s*>`),
	}
	htmlTagRe = regexp.MustCompile(`(?s)<[^>]+>`)
)

// easySubstitutions defines deterministic beginner chord simplifications.
var easySubstitutions = map[string]string{
	"F":   "FMaj7",
	"Bm":  "Bm7",
	"B":   "B7",
	"F#m": "F#m7",
	"Fm":  "Fm7",
}

// comfortChords is the open-chord comfort set used by Auto-Capo scoring.
var comfortChords = map[string]bool{
	"C":     true,
	"G":     true,
	"Am":    true,
	"Em":    true,
	"D":     true,
	"Dm":    true,
	"A":     true,
	"E":     true,
	"FMaj7": true,
}

// openNonBarreChords are non-barre open/7th voicings that still avoid barre strain.
var openNonBarreChords = map[string]bool{
	"C":     true,
	"G":     true,
	"Am":    true,
	"Em":    true,
	"D":     true,
	"Dm":    true,
	"A":     true,
	"E":     true,
	"FMaj7": true,
	"Bm7":   true,
	"B7":    true,
	"F#m7":  true,
	"Fm7":   true,
	"Cadd9": true,
	"Em7":   true,
	"Am7":   true,
	"D7":    true,
	"Dsus4": true,
	"G7":    true,
	"A7":    true,
	"E7":    true,
	"CMaj7": true,
	"GMaj7": true,
	"DMaj7": true,
	"AMaj7": true,
}

var noteIndexMap = map[string]int{
	"C":  0,
	"B#": 0,
	"C#": 1,
	"Db": 1,
	"D":  2,
	"D#": 3,
	"Eb": 3,
	"E":  4,
	"Fb": 4,
	"E#": 5,
	"F":  5,
	"F#": 6,
	"Gb": 6,
	"G":  7,
	"G#": 8,
	"Ab": 8,
	"A":  9,
	"A#": 10,
	"Bb": 10,
	"B":  11,
	"Cb": 11,
}

var majorSpellings = [12]string{"C", "C#", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B"}
var minorSpellings = [12]string{"C", "C#", "D", "Eb", "E", "F", "F#", "G", "G#", "A", "Bb", "B"}

var stringNames = [6]string{"Low E", "A", "D", "G", "B", "high e"}

// StripHTMLAndScripts removes HTML comments, dangerous blocks (script, style, iframe, noscript, object, embed, svg),
// HTML tags, and double-encoded tags while preserving ChordPro directives and chord brackets.
func StripHTMLAndScripts(raw string) string {
	cleaned := raw
	for i := 0; i < 5; i++ {
		prev := cleaned
		cleaned = stripHTMLOnce(cleaned)
		unescaped := html.UnescapeString(cleaned)
		if unescaped == prev {
			break
		}
		cleaned = unescaped
	}
	return stripHTMLOnce(cleaned)
}

func stripHTMLOnce(input string) string {
	cleaned := htmlCommentRe.ReplaceAllString(input, "")
	for _, re := range dangerousBlockRes {
		cleaned = re.ReplaceAllString(cleaned, "")
	}
	cleaned = htmlTagRe.ReplaceAllString(cleaned, "")
	return cleaned
}

// SimplifyChord applies deterministic Easy Mode chord substitution without confusing Fm, F#m, or FMaj7 with F.
func SimplifyChord(symbol string) (string, bool) {
	trimmed := strings.TrimSpace(symbol)
	if trimmed == "" {
		return trimmed, false
	}
	base, bass, hasBass := strings.Cut(trimmed, "/")
	if sub, ok := easySubstitutions[base]; ok {
		if hasBass && bass != "" {
			return sub + "/" + bass, true
		}
		return sub, true
	}
	return trimmed, false
}

// TransposeChord shifts a chord symbol by the given number of semitones (e.g. -6..+6).
func TransposeChord(symbol string, semitones int) string {
	trimmed := strings.TrimSpace(symbol)
	if trimmed == "" || semitones == 0 {
		return trimmed
	}

	base, bass, hasBass := strings.Cut(trimmed, "/")
	transposedBase := transposeSingle(base, semitones)
	if hasBass && bass != "" {
		transposedBass := transposeSingle(bass, semitones)
		return transposedBase + "/" + transposedBass
	}
	return transposedBase
}

func transposeSingle(chord string, semitones int) string {
	if chord == "" {
		return chord
	}
	rootLen := 1
	if len(chord) >= 2 && (chord[1] == '#' || chord[1] == 'b') {
		rootLen = 2
	}
	root := chord[:rootLen]
	// Normalize lowercase root note if provided (e.g. "c" -> "C")
	if len(root) > 0 && root[0] >= 'a' && root[0] <= 'g' {
		root = strings.ToUpper(root[:1]) + root[1:]
	}
	idx, ok := noteIndexMap[root]
	if !ok {
		return chord
	}
	suffix := chord[rootLen:]
	shifted := ((idx+semitones)%12 + 12) % 12

	isMinorQuality := strings.HasPrefix(suffix, "m") && !strings.HasPrefix(suffix, "maj")
	if isMinorQuality {
		return minorSpellings[shifted] + suffix
	}
	return majorSpellings[shifted] + suffix
}

// Parse converts normalized or raw ChordPro text into structured SongSections and deduplicated active chords.
func Parse(rawText string, easyMode bool, transposeSemitones int) ParseResult {
	normalized := strings.ReplaceAll(rawText, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")

	sections := make([]SongSection, 0)
	activeChords := make([]string, 0)
	seenChords := make(map[string]bool)

	if strings.TrimSpace(normalized) == "" {
		return ParseResult{
			Sections:     sections,
			ActiveChords: activeChords,
		}
	}

	var currentSection *SongSection
	verseCount := 0
	chorusCount := 0
	bridgeCount := 0

	flushSection := func() {
		if currentSection != nil && len(currentSection.Lines) > 0 {
			sections = append(sections, *currentSection)
		}
		currentSection = nil
	}

	openSection := func(label string) {
		flushSection()
		currentSection = &SongSection{
			Label: label,
			Lines: make([]LyricLine, 0),
		}
	}

	lines := strings.Split(normalized, "\n")
	for _, rawLine := range lines {
		trimmed := strings.TrimSpace(rawLine)

		// Check if the line is a ChordPro directive `{...}`
		if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") && len(trimmed) >= 2 {
			directiveBody := strings.TrimSpace(trimmed[1 : len(trimmed)-1])
			name, arg, hasArg := strings.Cut(directiveBody, ":")
			name = strings.ToLower(strings.TrimSpace(name))
			arg = strings.TrimSpace(arg)

			switch name {
			case "start_of_verse", "sov":
				verseCount++
				label := arg
				if !hasArg || label == "" {
					label = fmt.Sprintf("Verse %d", verseCount)
				}
				openSection(label)
			case "start_of_chorus", "soc":
				chorusCount++
				label := arg
				if !hasArg || label == "" {
					if chorusCount == 1 {
						label = "Chorus"
					} else {
						label = fmt.Sprintf("Chorus %d", chorusCount)
					}
				}
				openSection(label)
			case "start_of_bridge", "sob":
				bridgeCount++
				label := arg
				if !hasArg || label == "" {
					if bridgeCount == 1 {
						label = "Bridge"
					} else {
						label = fmt.Sprintf("Bridge %d", bridgeCount)
					}
				}
				openSection(label)
			case "comment", "c":
				if arg != "" {
					openSection(arg)
				}
			case "end_of_verse", "eov", "end_of_chorus", "eoc", "end_of_bridge", "eob":
				flushSection()
			default:
				// Ignore metadata directives like {title:...}, {artist:...}, {capo:...}
			}
			continue
		}

		// Skip blank lines outside or between sections without adding empty lyric rows
		if trimmed == "" {
			continue
		}

		if currentSection == nil {
			verseCount++
			openSection(fmt.Sprintf("Verse %d", verseCount))
		}

		parsedLine := parseLyricLine(rawLine, easyMode, transposeSemitones)
		for _, tok := range parsedLine.Chords {
			if !seenChords[tok.Symbol] {
				seenChords[tok.Symbol] = true
				activeChords = append(activeChords, tok.Symbol)
			}
		}
		currentSection.Lines = append(currentSection.Lines, parsedLine)
	}

	flushSection()

	return ParseResult{
		Sections:     sections,
		ActiveChords: activeChords,
	}
}

func parseLyricLine(rawLine string, easyMode bool, transposeSemitones int) LyricLine {
	runes := []rune(rawLine)
	var lyricBuf strings.Builder
	chords := make([]ChordToken, 0)
	runeOffset := 0

	for i := 0; i < len(runes); {
		if runes[i] == '[' {
			closeIdx := -1
			nestedOpen := false
			for j := i + 1; j < len(runes); j++ {
				if runes[j] == '[' {
					nestedOpen = true
					break
				}
				if runes[j] == ']' {
					closeIdx = j
					break
				}
			}

			if nestedOpen || closeIdx == -1 {
				// Malformed bracket (nested or unclosed): keep character literally without panicking.
				lyricBuf.WriteRune(runes[i])
				runeOffset++
				i++
				continue
			}

			rawSymbol := strings.TrimSpace(string(runes[i+1 : closeIdx]))
			if rawSymbol != "" {
				transposed := TransposeChord(rawSymbol, transposeSemitones)
				finalSymbol := transposed
				wasSimplified := false
				if easyMode {
					finalSymbol, wasSimplified = SimplifyChord(transposed)
				}
				chords = append(chords, ChordToken{
					Symbol:         finalSymbol,
					OriginalSymbol: transposed,
					CharIndex:      runeOffset,
					WasSimplified:  wasSimplified,
				})
			}
			i = closeIdx + 1
			continue
		}

		lyricBuf.WriteRune(runes[i])
		runeOffset++
		i++
	}

	return LyricLine{
		Lyrics: lyricBuf.String(),
		Chords: chords,
	}
}

// ExtractUniqueChords parses ChordPro text without simplification/transposition and returns unique chords in appearance order.
func ExtractUniqueChords(rawText string) []string {
	res := Parse(rawText, false, 0)
	return res.ActiveChords
}

// RecommendCapo evaluates capo frets 0..7 and picks the lowest fret minimizing barre chords and maximizing comfort chords.
func RecommendCapo(chords []string) CapoRecommendation {
	unique := make([]string, 0, len(chords))
	seen := make(map[string]bool)
	for _, c := range chords {
		trimmed := strings.TrimSpace(c)
		if trimmed != "" && !seen[trimmed] {
			seen[trimmed] = true
			unique = append(unique, trimmed)
		}
	}

	best := CapoRecommendation{
		CapoFret:     0,
		PlayedChords: make([]string, 0),
	}
	bestInitialized := false

	for fret := 0; fret <= 7; fret++ {
		played := make([]string, 0, len(unique))
		comfort := 0
		barres := 0
		for _, c := range unique {
			shifted := TransposeChord(c, -fret)
			played = append(played, shifted)
			if comfortChords[shifted] {
				comfort++
			}
			if !openNonBarreChords[shifted] {
				barres++
			}
		}

		if !bestInitialized ||
			barres < best.RemainingBarres ||
			(barres == best.RemainingBarres && comfort > best.ComfortCount) {
			best = CapoRecommendation{
				CapoFret:        fret,
				PlayedChords:    played,
				ComfortCount:    comfort,
				RemainingBarres: barres,
			}
			bestInitialized = true
		}
	}

	return best
}

// ComputeTransition calculates exact anchor-finger intersections (fret > 0 && finger > 0) and a coaching tip.
func ComputeTransition(
	fromSymbol string,
	fromFrets [6]int,
	fromFingers [6]int,
	toSymbol string,
	toFrets [6]int,
	toFingers [6]int,
	toIsBarre bool,
) ChordTransition {
	anchors := make([]AnchorDot, 0)
	for i := 0; i < 6; i++ {
		if fromFrets[i] > 0 && fromFingers[i] > 0 &&
			fromFrets[i] == toFrets[i] && fromFingers[i] == toFingers[i] {
			anchors = append(anchors, AnchorDot{
				StringIndex: i,
				Fret:        fromFrets[i],
				Finger:      fromFingers[i],
			})
		}
	}

	tip, bpm := buildCoachingTip(fromSymbol, toSymbol, anchors, toIsBarre)
	return ChordTransition{
		FromChord:      fromSymbol,
		ToChord:        toSymbol,
		AnchorDots:     anchors,
		CoachingTip:    tip,
		RecommendedBpm: bpm,
	}
}

func buildCoachingTip(fromSymbol, toSymbol string, anchors []AnchorDot, toIsBarre bool) (string, int) {
	if (fromSymbol == "C" && toSymbol == "FMaj7") || (fromSymbol == "FMaj7" && toSymbol == "C") {
		if fromSymbol == "C" {
			return "Leave Finger 1 resting on the 1st fret. Slide Fingers 2 and 3 down one string together.", 60
		}
		return "Leave Finger 1 resting on the 1st fret. Lift Fingers 2 and 3 up one string together back to C.", 60
	}

	switch len(anchors) {
	case 0:
		if toIsBarre {
			return fmt.Sprintf("Reset your hand cleanly for %s: set your index finger first, then add the remaining fingers.", toSymbol), 55
		}
		return fmt.Sprintf("No shared anchor finger between %s and %s. Aim for the lowest bass note first and strum slowly.", fromSymbol, toSymbol), 55
	case 1:
		a := anchors[0]
		sName := stringNames[a.StringIndex]
		bpm := 60
		if toIsBarre {
			bpm = 55
		}
		return fmt.Sprintf("Keep Finger %d planted on the %s string at fret %d while moving your other fingers into %s.", a.Finger, sName, a.Fret, toSymbol), bpm
	default:
		first := anchors[0]
		bpm := 65
		if toIsBarre {
			bpm = 55
		}
		return fmt.Sprintf("Hold %d anchor fingers steady (starting with Finger %d on fret %d) and pivot smoothly into %s.", len(anchors), first.Finger, first.Fret, toSymbol), bpm
	}
}
