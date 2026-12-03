package proxy

// Standard error codes returned in ErrorEnvelope responses.
const (
	ErrCodeNotFound            = "NOT_FOUND"
	ErrCodeRateLimited         = "RATE_LIMITED"
	ErrCodeParseFailed         = "PARSE_FAILED"
	ErrCodeUpstreamUnavailable = "UPSTREAM_UNAVAILABLE"
	ErrCodeInvalidQuery        = "INVALID_QUERY"
)

// HealthResponse represents the proxy health check JSON payload.
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
	Version string `json:"version"`
}

// DiscoverSearchResult represents a single sanitized search hit in Discover.
type DiscoverSearchResult struct {
	ExternalID     string   `json:"externalId"`
	Title          string   `json:"title"`
	Artist         string   `json:"artist"`
	Bpm            int      `json:"bpm"`
	TempoLabel     string   `json:"tempoLabel"`
	CapoFret       int      `json:"capoFret"`
	PreviewChords  []string `json:"previewChords"`
	HasBarreChords bool     `json:"hasBarreChords"`
	EasyModeReady  bool     `json:"easyModeReady"`
	VerifiedClean  bool     `json:"verifiedClean"`
}

// DiscoverSearchResponse represents the JSON response for /discover/search.
type DiscoverSearchResponse struct {
	Results []DiscoverSearchResult `json:"results"`
	Cached  bool                   `json:"cached"`
}

// DiscoverSongResponse represents a sanitized, normalized song payload ready for SaveExternalSong / saveSongOffline.
type DiscoverSongResponse struct {
	ExternalID       string   `json:"externalId"`
	Title            string   `json:"title"`
	Artist           string   `json:"artist"`
	Bpm              int      `json:"bpm"`
	TempoLabel       string   `json:"tempoLabel"`
	CapoFret         int      `json:"capoFret"`
	StrummingPattern string   `json:"strummingPattern"`
	OriginalKey      string   `json:"originalKey"`
	ChordproBody     string   `json:"chordproBody"`
	Chords           []string `json:"chords"`
	HasBarreChords   bool     `json:"hasBarreChords"`
	EasyModeReady    bool     `json:"easyModeReady"`
	VerifiedClean    bool     `json:"verifiedClean"`
}

// ErrorDetail carries a machine-readable code and user-safe message.
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// ErrorEnvelope is the standard strict JSON error response for all 4xx/5xx responses.
type ErrorEnvelope struct {
	Error ErrorDetail `json:"error"`
}

// RawUpstreamSearchItem represents raw unverified search metadata from an upstream chord provider.
type RawUpstreamSearchItem struct {
	ExternalID    string   `json:"externalId"`
	Title         string   `json:"title"`
	Artist        string   `json:"artist"`
	Bpm           int      `json:"bpm"`
	CapoFret      int      `json:"capoFret"`
	PreviewChords []string `json:"previewChords"`
	RawSnippet    string   `json:"rawSnippet,omitempty"`
}

// RawUpstreamSong represents a raw unverified song sheet from an upstream chord provider.
type RawUpstreamSong struct {
	ExternalID       string `json:"externalId"`
	Title            string `json:"title"`
	Artist           string `json:"artist"`
	Bpm              int    `json:"bpm"`
	CapoFret         int    `json:"capoFret"`
	StrummingPattern string `json:"strummingPattern"`
	OriginalKey      string `json:"originalKey"`
	RawBody          string `json:"rawBody"`
}
