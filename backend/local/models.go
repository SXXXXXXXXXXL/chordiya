package local

import "he-ketiyama/backend/local/chordpro"

// Re-export ChordPro engine types for unified package access.
type ChordToken = chordpro.ChordToken
type LyricLine = chordpro.LyricLine
type SongSection = chordpro.SongSection
type AnchorDot = chordpro.AnchorDot
type CapoRecommendation = chordpro.CapoRecommendation

// ChordTransition describes the finger-pivot relationship, voicings, and song context between two chords.
type ChordTransition struct {
	FromChord        string        `json:"fromChord"`
	ToChord          string        `json:"toChord"`
	AnchorDots       []AnchorDot   `json:"anchorDots"`
	CoachingTip      string        `json:"coachingTip"`
	RecommendedBpm   int           `json:"recommendedBpm"`
	FromVoicing      *ChordVoicing `json:"fromVoicing"`
	ToVoicing        *ChordVoicing `json:"toVoicing"`
	UsedInSongIds    []string      `json:"usedInSongIds"`
	UsedInSongTitles []string      `json:"usedInSongTitles"`
}

// SongSummary represents a compact song row returned by list and recent-play queries.
type SongSummary struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	Artist           string   `json:"artist"`
	Bpm              int      `json:"bpm"`
	TempoLabel       string   `json:"tempoLabel"`
	CapoFret         int      `json:"capoFret"`
	StrummingPattern string   `json:"strummingPattern"`
	OriginalKey      string   `json:"originalKey"`
	UniqueChords     []string `json:"uniqueChords"`
	IsCurated        bool     `json:"isCurated"`
	IsFavorite       bool     `json:"isFavorite"`
	LastScrollSpeed  float64  `json:"lastScrollSpeed"`
	LastPlayedAt     *int64   `json:"lastPlayedAt"`
	CreatedAt        int64    `json:"createdAt"`
}

// SongDetail represents a full parsed song ready for the Song Player screen.
type SongDetail struct {
	ID               string        `json:"id"`
	Title            string        `json:"title"`
	Artist           string        `json:"artist"`
	Bpm              int           `json:"bpm"`
	TempoLabel       string        `json:"tempoLabel"`
	CapoFret         int           `json:"capoFret"`
	StrummingPattern string        `json:"strummingPattern"`
	OriginalKey      string        `json:"originalKey"`
	IsFavorite       bool          `json:"isFavorite"`
	LastScrollSpeed  float64       `json:"lastScrollSpeed"`
	ActiveChords     []string      `json:"activeChords"`
	Sections         []SongSection `json:"sections"`
}

// RawSongInput represents an incoming song payload from Discover Proxy or Quick Paste.
type RawSongInput struct {
	ExternalID       string `json:"externalId"`
	Title            string `json:"title"`
	Artist           string `json:"artist"`
	Bpm              int    `json:"bpm"`
	TempoLabel       string `json:"tempoLabel"`
	CapoFret         int    `json:"capoFret"`
	StrummingPattern string `json:"strummingPattern"`
	OriginalKey      string `json:"originalKey"`
	ChordproBody     string `json:"chordproBody"`
}

// ChordVoicing represents a procedural 6-string fretboard diagram definition.
type ChordVoicing struct {
	Symbol          string   `json:"symbol"`
	DisplayName     string   `json:"displayName"`
	IsBarre         bool     `json:"isBarre"`
	EasyAlternative *string  `json:"easyAlternative"`
	Frets           [6]int   `json:"frets"`
	Fingers         [6]int   `json:"fingers"`
	BaseFret        int      `json:"baseFret"`
	BeginnerTip     string   `json:"beginnerTip"`
	UsedInSongIds   []string `json:"usedInSongIds"`
}

// ChordComparisonPair pairs a barre/standard chord with its Easy Mode alternative for comparison.
type ChordComparisonPair struct {
	RequestedSymbol   string        `json:"requestedSymbol"`
	Standard          *ChordVoicing `json:"standard"`
	Simplified        *ChordVoicing `json:"simplified"`
	HasComparisonPair bool          `json:"hasComparisonPair"`
}

// LocalRepository defines the 9 local-first operations consumed by the frontend.
type LocalRepository interface {
	ListSongs(filter string, artist string, query string) ([]SongSummary, error)
	GetLastPlayedSong() (*SongSummary, error)
	GetSongDetail(id string, easyMode bool, transposeSemitones int) (*SongDetail, error)
	SaveSongOffline(song RawSongInput) (*SongSummary, error)
	ToggleFavorite(id string) (bool, error)
	UpdateScrollSpeed(id string, speed float64) error
	ListChords(scope string, query string) ([]ChordVoicing, error)
	GetChordTransition(fromSymbol string, toSymbol string) (*ChordTransition, error)
	ParseRawChordPro(title string, artist string, rawText string, easyMode bool) (*SongDetail, error)
}
