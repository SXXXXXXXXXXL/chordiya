package chordpro

// ChordToken represents a single chord positioned at a rune offset above a lyric line.
type ChordToken struct {
	Symbol         string `json:"symbol"`
	OriginalSymbol string `json:"originalSymbol"`
	CharIndex      int    `json:"charIndex"`
	WasSimplified  bool   `json:"wasSimplified"`
}

// LyricLine represents one line of lyrics and its aligned chord tokens.
type LyricLine struct {
	Lyrics string       `json:"lyrics"`
	Chords []ChordToken `json:"chords"`
}

// SongSection groups lyric lines under a labeled song section (e.g. Verse 1, Chorus).
type SongSection struct {
	Label string      `json:"label"`
	Lines []LyricLine `json:"lines"`
}

// ParseResult holds the structured sections and deduplicated active chords of a parsed ChordPro body.
type ParseResult struct {
	Sections     []SongSection
	ActiveChords []string
}

// AnchorDot identifies a string/fret/finger coordinate shared between two chords.
type AnchorDot struct {
	StringIndex int `json:"stringIndex"`
	Fret        int `json:"fret"`
	Finger      int `json:"finger"`
}

// ChordTransition describes the finger-pivot relationship between two chords.
type ChordTransition struct {
	FromChord      string      `json:"fromChord"`
	ToChord        string      `json:"toChord"`
	AnchorDots     []AnchorDot `json:"anchorDots"`
	CoachingTip    string      `json:"coachingTip"`
	RecommendedBpm int         `json:"recommendedBpm"`
}

// CapoRecommendation holds the optimal capo fret (0..7) and resulting chord shapes.
type CapoRecommendation struct {
	CapoFret         int      `json:"capoFret"`
	PlayedChords     []string `json:"playedChords"`
	ComfortCount     int      `json:"comfortCount"`
	RemainingBarres  int      `json:"remainingBarres"`
}
