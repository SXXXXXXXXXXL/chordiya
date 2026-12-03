package proxy

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"he-ketiyama/backend/local/chordpro"
)

// ErrParseFailed indicates an empty or unparseable upstream payload after sanitization.
var ErrParseFailed = errors.New("failed to parse or sanitize upstream payload")

var (
	inlineHandlerRe = regexp.MustCompile(`(?i)\bon[a-z]+\s*=\s*(?:"[^"]*"|'[^']*'|[^\s>\n]+)`)
	javascriptURIRe = regexp.MustCompile(`(?i)javascript\s*:[^\s\n"'<>]*`)
	dataHTMLURIRe   = regexp.MustCompile(`(?i)data\s*:\s*text/html[^\s\n"'<>]*`)
	trackingURLRe   = regexp.MustCompile(`(?i)https?://[^\s\n"'<>\[\]\{\}]+`)
	chordTokenRe    = regexp.MustCompile(`^[A-G](#|b)?(?:maj7|maj9|maj|min7|min|m7|m9|m6|m11|m|dim7|dim|aug|sus4|sus2|sus|add9|add11|add|7|9|11|13|6|5)?(?:/[A-G](#|b)?)?$`)
	inlineChordRe   = regexp.MustCompile(`\[([^\[\]]+)\]`)
	sectionHeaderRe = regexp.MustCompile(`^(?:\[([^\[\]]+)\]|([A-Za-z][A-Za-z0-9\s\-]{1,24}):)$`)
)

// adBoilerplateSubstrings matches commercial tab/promo lines stripped during sanitization.
var adBoilerplateSubstrings = []string{
	"subscribe to pro",
	"upgrade to pro",
	"unlock pro",
	"get unlimited access",
	"official pro tab",
	"advertisement",
	"powered by",
	"sponsored by",
	"sponsored content",
	"click here",
	"download pdf",
	"print this tab",
	"watch video lesson",
	"sign up for free",
	"cookie policy",
	"privacy policy",
	"terms of use",
	"ultimate-guitar",
	"chordify",
}

// nonBarreOpenChords lists open and beginner-friendly voicings that do not require a barre.
var nonBarreOpenChords = map[string]bool{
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
	"Dm7":   true,
	"D7":    true,
	"Dsus4": true,
	"Dsus2": true,
	"G7":    true,
	"A7":    true,
	"Asus2": true,
	"Asus4": true,
	"E7":    true,
	"Esus4": true,
	"CMaj7": true,
	"GMaj7": true,
	"DMaj7": true,
	"AMaj7": true,
}

// TempoLabelForBPM returns the canonical tempo label for a BPM value.
func TempoLabelForBPM(bpm int) string {
	if bpm <= 0 {
		bpm = 75
	}
	if bpm <= 82 {
		return "Slow"
	}
	if bpm <= 98 {
		return "Medium-Slow"
	}
	return "Moderate"
}

// IsBarreChord returns true if the chord symbol requires a barre shape for beginners.
func IsBarreChord(symbol string) bool {
	trimmed := strings.TrimSpace(symbol)
	if trimmed == "" {
		return false
	}
	base, _, _ := strings.Cut(trimmed, "/")
	if nonBarreOpenChords[base] {
		return false
	}
	return true
}

// SanitizeText strips HTML tags, dangerous blocks, double-encoded markup, inline JS handlers,
// tracking URLs, and ad/promo boilerplate lines from untrusted text.
func SanitizeText(raw string) string {
	cleaned := strings.ReplaceAll(raw, "\r\n", "\n")
	cleaned = strings.ReplaceAll(cleaned, "\r", "\n")

	cleaned = chordpro.StripHTMLAndScripts(cleaned)
	cleaned = inlineHandlerRe.ReplaceAllString(cleaned, "")
	cleaned = javascriptURIRe.ReplaceAllString(cleaned, "")
	cleaned = dataHTMLURIRe.ReplaceAllString(cleaned, "")
	cleaned = trackingURLRe.ReplaceAllString(cleaned, "")
	cleaned = chordpro.StripHTMLAndScripts(cleaned)

	lines := strings.Split(cleaned, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		if isAdBoilerplateLine(line) {
			continue
		}
		kept = append(kept, strings.TrimRight(line, " \t"))
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

func isAdBoilerplateLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return false
	}
	low := strings.ToLower(trimmed)
	for _, sub := range adBoilerplateSubstrings {
		if strings.Contains(low, sub) {
			return true
		}
	}
	return false
}

// SanitizeSearchItem validates, sanitizes, and enriches a raw upstream search item.
func SanitizeSearchItem(raw RawUpstreamSearchItem, simplify bool) (DiscoverSearchResult, error) {
	extID := strings.TrimSpace(SanitizeText(raw.ExternalID))
	title := normalizeSingleLine(SanitizeText(raw.Title))
	artist := normalizeSingleLine(SanitizeText(raw.Artist))
	if extID == "" || title == "" || artist == "" {
		return DiscoverSearchResult{}, fmt.Errorf("%w: missing required search item fields", ErrParseFailed)
	}

	origChords := sanitizeChordList(raw.PreviewChords)
	if len(origChords) == 0 && strings.TrimSpace(raw.RawSnippet) != "" {
		if normSnippet, err := NormalizeToChordPro(raw.RawSnippet); err == nil {
			origChords = chordpro.ExtractUniqueChords(normSnippet)
		}
	}

	hasBarre, easyReady := evaluateBarreReadiness(origChords)
	previewChords := formatOutputChords(origChords, simplify)

	bpm := raw.Bpm
	if bpm <= 0 {
		bpm = 75
	}
	capo := clampInt(raw.CapoFret, 0, 12)

	return DiscoverSearchResult{
		ExternalID:     extID,
		Title:          title,
		Artist:         artist,
		Bpm:            bpm,
		TempoLabel:     TempoLabelForBPM(bpm),
		CapoFret:       capo,
		PreviewChords:  previewChords,
		HasBarreChords: hasBarre,
		EasyModeReady:  easyReady,
		VerifiedClean:  true,
	}, nil
}

// SanitizeSong validates, sanitizes, normalizes to ChordPro, and enriches a raw upstream song sheet.
func SanitizeSong(raw RawUpstreamSong, simplify bool) (DiscoverSongResponse, error) {
	extID := strings.TrimSpace(SanitizeText(raw.ExternalID))
	title := normalizeSingleLine(SanitizeText(raw.Title))
	artist := normalizeSingleLine(SanitizeText(raw.Artist))
	if extID == "" || title == "" || artist == "" {
		return DiscoverSongResponse{}, fmt.Errorf("%w: missing required song metadata", ErrParseFailed)
	}

	normalizedBody, err := NormalizeToChordPro(raw.RawBody)
	if err != nil {
		return DiscoverSongResponse{}, err
	}

	origChords := chordpro.ExtractUniqueChords(normalizedBody)
	hasBarre, easyReady := evaluateBarreReadiness(origChords)

	finalBody := normalizedBody
	finalChords := origChords
	if simplify {
		finalBody = SimplifyChordProBody(normalizedBody)
		finalChords = chordpro.ExtractUniqueChords(finalBody)
	}
	if finalChords == nil {
		finalChords = []string{}
	}

	bpm := raw.Bpm
	if bpm <= 0 {
		bpm = 75
	}
	capo := clampInt(raw.CapoFret, 0, 12)

	strumming := normalizeSingleLine(SanitizeText(raw.StrummingPattern))
	if strumming == "" {
		strumming = "D  D U  U D U"
	}
	origKey := normalizeSingleLine(SanitizeText(raw.OriginalKey))
	if origKey == "" {
		if len(origChords) > 0 {
			origKey = origChords[0]
		} else {
			origKey = "C"
		}
	}

	return DiscoverSongResponse{
		ExternalID:       extID,
		Title:            title,
		Artist:           artist,
		Bpm:              bpm,
		TempoLabel:       TempoLabelForBPM(bpm),
		CapoFret:         capo,
		StrummingPattern: strumming,
		OriginalKey:      origKey,
		ChordproBody:     finalBody,
		Chords:           finalChords,
		HasBarreChords:   hasBarre,
		EasyModeReady:    easyReady,
		VerifiedClean:    true,
	}, nil
}

// NormalizeToChordPro sanitizes raw chord/lyric text and converts section headers and chord-over-lyrics
// lines into valid ChordPro directives and bracketed inline chords.
func NormalizeToChordPro(raw string) (string, error) {
	cleaned := SanitizeText(raw)
	if strings.TrimSpace(cleaned) == "" {
		return "", fmt.Errorf("%w: empty song body after sanitization", ErrParseFailed)
	}

	lines := strings.Split(cleaned, "\n")
	out := make([]string, 0, len(lines)+4)
	openEndDirective := ""

	closeOpenSection := func() {
		if openEndDirective != "" {
			out = append(out, openEndDirective)
			openEndDirective = ""
		}
	}

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}

		// Preserve existing ChordPro directives while tracking open/close blocks.
		if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") && len(trimmed) >= 2 {
			lower := strings.ToLower(trimmed)
			switch {
			case strings.HasPrefix(lower, "{start_of_verse"), strings.HasPrefix(lower, "{sov"):
				closeOpenSection()
				openEndDirective = "{end_of_verse}"
			case strings.HasPrefix(lower, "{start_of_chorus"), strings.HasPrefix(lower, "{soc"):
				closeOpenSection()
				openEndDirective = "{end_of_chorus}"
			case strings.HasPrefix(lower, "{start_of_bridge"), strings.HasPrefix(lower, "{sob"):
				closeOpenSection()
				openEndDirective = "{end_of_bridge}"
			case strings.HasPrefix(lower, "{comment"), strings.HasPrefix(lower, "{c:"):
				closeOpenSection()
			case strings.HasPrefix(lower, "{end_of_verse"), strings.HasPrefix(lower, "{eov"),
				strings.HasPrefix(lower, "{end_of_chorus"), strings.HasPrefix(lower, "{eoc"),
				strings.HasPrefix(lower, "{end_of_bridge"), strings.HasPrefix(lower, "{eob"):
				openEndDirective = ""
			}
			out = append(out, trimmed)
			continue
		}

		// Convert [Verse 1], [Chorus], [Bridge], or "Verse 1:" headers into ChordPro directives.
		if startDir, endDir, isHeader := parseSectionHeader(trimmed); isHeader {
			closeOpenSection()
			out = append(out, startDir)
			openEndDirective = endDir
			continue
		}

		// Convert chord-over-lyrics lines when no inline ChordPro brackets exist on the line.
		if !strings.Contains(line, "[") && !strings.Contains(line, "]") {
			if placements, ok := parseChordOverLyricsLine(line); ok {
				if i+1 < len(lines) && isMergeableLyricLine(lines[i+1]) {
					merged := mergeChordsIntoLyrics(placements, lines[i+1])
					out = append(out, merged)
					i++
					continue
				}
				// Instrumental or standalone chord line.
				tokens := make([]string, 0, len(placements))
				for _, p := range placements {
					tokens = append(tokens, "["+p.symbol+"]")
				}
				out = append(out, strings.Join(tokens, " "))
				continue
			}
		}

		out = append(out, normalizeInlineChordBrackets(trimmed))
	}

	closeOpenSection()

	result := strings.TrimSpace(strings.Join(out, "\n"))
	if result == "" {
		return "", fmt.Errorf("%w: no playable lines remain after normalization", ErrParseFailed)
	}

	parsed := chordpro.Parse(result, false, 0)
	if len(parsed.Sections) == 0 {
		return "", fmt.Errorf("%w: no playable sections parsed", ErrParseFailed)
	}
	hasContent := false
	for _, sec := range parsed.Sections {
		for _, l := range sec.Lines {
			if strings.TrimSpace(l.Lyrics) != "" || len(l.Chords) > 0 {
				hasContent = true
				break
			}
		}
		if hasContent {
			break
		}
	}
	if !hasContent {
		return "", fmt.Errorf("%w: parsed sections contain no lyrics or chords", ErrParseFailed)
	}

	return result, nil
}

// SimplifyChordProBody rewrites inline [chord] tags using Easy Mode substitutions while keeping lyrics unchanged.
func SimplifyChordProBody(body string) string {
	return inlineChordRe.ReplaceAllStringFunc(body, func(match string) string {
		inner := strings.TrimSpace(match[1 : len(match)-1])
		if inner == "" {
			return match
		}
		simp, _ := chordpro.SimplifyChord(inner)
		return "[" + simp + "]"
	})
}

func normalizeInlineChordBrackets(line string) string {
	return inlineChordRe.ReplaceAllStringFunc(line, func(match string) string {
		inner := strings.TrimSpace(match[1 : len(match)-1])
		return "[" + inner + "]"
	})
}

func parseSectionHeader(trimmed string) (startDir string, endDir string, ok bool) {
	m := sectionHeaderRe.FindStringSubmatch(trimmed)
	if len(m) == 0 {
		return "", "", false
	}
	label := strings.TrimSpace(m[1])
	if label == "" {
		label = strings.TrimSpace(m[2])
	}
	if label == "" {
		return "", "", false
	}
	// If bracketed single token is actually a chord symbol (e.g. [C] or [Am] alone on a line), do not treat as section header.
	if m[1] != "" && chordTokenRe.MatchString(label) {
		return "", "", false
	}

	low := strings.ToLower(label)
	switch {
	case strings.HasPrefix(low, "verse"):
		return fmt.Sprintf("{start_of_verse: %s}", label), "{end_of_verse}", true
	case strings.HasPrefix(low, "pre-chorus") || strings.HasPrefix(low, "prechorus"):
		return fmt.Sprintf("{comment: %s}", label), "", true
	case strings.HasPrefix(low, "chorus"):
		return fmt.Sprintf("{start_of_chorus: %s}", label), "{end_of_chorus}", true
	case strings.HasPrefix(low, "bridge"):
		return fmt.Sprintf("{start_of_bridge: %s}", label), "{end_of_bridge}", true
	case strings.HasPrefix(low, "intro") || strings.HasPrefix(low, "outro") ||
		strings.HasPrefix(low, "solo") || strings.HasPrefix(low, "interlude") ||
		strings.HasPrefix(low, "tag") || strings.HasPrefix(low, "refrain"):
		return fmt.Sprintf("{comment: %s}", label), "", true
	default:
		return "", "", false
	}
}

type chordPlacement struct {
	runeCol int
	symbol  string
}

func parseChordOverLyricsLine(line string) ([]chordPlacement, bool) {
	runes := []rune(line)
	placements := make([]chordPlacement, 0)
	leadingSpaces := 0
	for leadingSpaces < len(runes) && (runes[leadingSpaces] == ' ' || runes[leadingSpaces] == '\t') {
		leadingSpaces++
	}

	for i := 0; i < len(runes); {
		if runes[i] == ' ' || runes[i] == '\t' {
			i++
			continue
		}
		start := i
		for i < len(runes) && runes[i] != ' ' && runes[i] != '\t' {
			i++
		}
		tok := string(runes[start:i])
		if !chordTokenRe.MatchString(tok) {
			return nil, false
		}
		placements = append(placements, chordPlacement{
			runeCol: start,
			symbol:  tok,
		})
	}

	if len(placements) == 0 {
		return nil, false
	}
	// Guard against mistaking single-word English lines like "A" or "Am" for a chord line
	// unless indented.
	if len(placements) == 1 && (placements[0].symbol == "A" || placements[0].symbol == "Am") && leadingSpaces < 2 {
		return nil, false
	}
	return placements, true
}

func isMergeableLyricLine(nextLine string) bool {
	trimmed := strings.TrimSpace(nextLine)
	if trimmed == "" {
		return false
	}
	if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") {
		return false
	}
	if _, _, isHeader := parseSectionHeader(trimmed); isHeader {
		return false
	}
	if strings.Contains(nextLine, "[") && strings.Contains(nextLine, "]") {
		return false
	}
	if _, isChordLine := parseChordOverLyricsLine(nextLine); isChordLine {
		return false
	}
	return true
}

func mergeChordsIntoLyrics(placements []chordPlacement, lyricLine string) string {
	lyricRunes := []rune(strings.TrimRight(lyricLine, " \t"))
	var sb strings.Builder
	cursor := 0

	for _, p := range placements {
		target := p.runeCol
		if target < cursor {
			target = cursor
		}
		if target <= len(lyricRunes) {
			for cursor < target {
				sb.WriteRune(lyricRunes[cursor])
				cursor++
			}
			sb.WriteByte('[')
			sb.WriteString(p.symbol)
			sb.WriteByte(']')
		} else {
			for cursor < len(lyricRunes) {
				sb.WriteRune(lyricRunes[cursor])
				cursor++
			}
			if sb.Len() > 0 {
				sb.WriteByte(' ')
			}
			sb.WriteByte('[')
			sb.WriteString(p.symbol)
			sb.WriteByte(']')
		}
	}

	for cursor < len(lyricRunes) {
		sb.WriteRune(lyricRunes[cursor])
		cursor++
	}
	return strings.TrimRight(sb.String(), " \t")
}

func sanitizeChordList(rawChords []string) []string {
	seen := make(map[string]bool, len(rawChords))
	out := make([]string, 0, len(rawChords))
	for _, c := range rawChords {
		cleaned := strings.TrimSpace(SanitizeText(c))
		if cleaned == "" || !chordTokenRe.MatchString(cleaned) {
			continue
		}
		if !seen[cleaned] {
			seen[cleaned] = true
			out = append(out, cleaned)
		}
	}
	return out
}

func evaluateBarreReadiness(origChords []string) (hasBarre bool, easyReady bool) {
	easyReady = true
	for _, c := range origChords {
		if IsBarreChord(c) {
			hasBarre = true
		}
		simp, _ := chordpro.SimplifyChord(c)
		if IsBarreChord(simp) {
			easyReady = false
		}
	}
	return hasBarre, easyReady
}

func formatOutputChords(origChords []string, simplify bool) []string {
	out := make([]string, 0, len(origChords))
	seen := make(map[string]bool, len(origChords))
	for _, c := range origChords {
		sym := c
		if simplify {
			sym, _ = chordpro.SimplifyChord(c)
		}
		if !seen[sym] {
			seen[sym] = true
			out = append(out, sym)
		}
	}
	return out
}

func normalizeSingleLine(s string) string {
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}

func clampInt(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

// runeCount is kept local for readability if needed in tests.
func runeCount(s string) int {
	return utf8.RuneCountInString(s)
}
