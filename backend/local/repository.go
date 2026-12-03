package local

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"he-ketiyama/backend/local/chordpro"

	_ "modernc.org/sqlite"
)

var (
	// ErrNotFound is returned when a requested song or chord does not exist.
	ErrNotFound = errors.New("record not found")
	// ErrInvalidInput is returned when a caller provides empty or malformed required fields.
	ErrInvalidInput = errors.New("invalid input")
)

type seedChordRecord struct {
	Symbol          string  `json:"symbol"`
	DisplayName     string  `json:"displayName"`
	IsBarre         bool    `json:"isBarre"`
	EasyAlternative *string `json:"easyAlternative"`
	Frets           [6]int  `json:"frets"`
	Fingers         [6]int  `json:"fingers"`
	BaseFret        int     `json:"baseFret"`
	BeginnerTip     string  `json:"beginnerTip"`
}

type seedSongRecord struct {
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
	ChordproBody     string   `json:"chordproBody"`
}

// SQLiteRepository implements LocalRepository backed by SQLite + FTS5.
type SQLiteRepository struct {
	db *sql.DB
}

// OpenSQLiteRepository opens or initializes a SQLite database at dsn, applies schema.sql, and seeds starter data.
func OpenSQLiteRepository(dsn string) (*SQLiteRepository, error) {
	if strings.TrimSpace(dsn) == "" {
		return nil, fmt.Errorf("%w: empty sqlite dsn", ErrInvalidInput)
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Single connection prevents SQLITE_BUSY across concurrent goroutines and keeps :memory: consistent.
	db.SetMaxOpenConns(1)

	if _, err := db.Exec("PRAGMA busy_timeout = 5000;"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("set busy_timeout: %w", err)
	}

	if _, err := db.Exec(schemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	repo := &SQLiteRepository{db: db}
	if err := repo.seedStarterData(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("seed starter data: %w", err)
	}

	return repo, nil
}

// Close closes the underlying SQLite database connection.
func (r *SQLiteRepository) Close() error {
	if r == nil || r.db == nil {
		return nil
	}
	return r.db.Close()
}

// DB exposes the underlying *sql.DB for diagnostics or schema inspection.
func (r *SQLiteRepository) DB() *sql.DB {
	return r.db
}

func (r *SQLiteRepository) seedStarterData() error {
	var chords []seedChordRecord
	if err := json.Unmarshal(seedChordsJSON, &chords); err != nil {
		return fmt.Errorf("unmarshal chords seed: %w", err)
	}

	var songs []seedSongRecord
	if err := json.Unmarshal(seedSongsJSON, &songs); err != nil {
		return fmt.Errorf("unmarshal songs seed: %w", err)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin seed tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	chordStmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO chords (
			symbol, display_name, is_barre, easy_alternative,
			frets_json, fingers_json, base_fret, beginner_tip
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("prepare chord insert: %w", err)
	}
	defer chordStmt.Close()

	for _, c := range chords {
		fretsBytes, err := json.Marshal(c.Frets)
		if err != nil {
			return err
		}
		fingersBytes, err := json.Marshal(c.Fingers)
		if err != nil {
			return err
		}
		baseFret := c.BaseFret
		if baseFret < 1 {
			baseFret = 1
		}
		if _, err := chordStmt.Exec(
			c.Symbol,
			c.DisplayName,
			boolToInt(c.IsBarre),
			c.EasyAlternative,
			string(fretsBytes),
			string(fingersBytes),
			baseFret,
			c.BeginnerTip,
		); err != nil {
			return fmt.Errorf("insert seed chord %s: %w", c.Symbol, err)
		}
	}

	songStmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO songs (
			id, title, artist, bpm, tempo_label, capo_fret,
			strumming_pattern, original_key, chordpro_body, unique_chords_json,
			is_curated, is_favorite, last_scroll_speed, last_played_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NULL, ?)
	`)
	if err != nil {
		return fmt.Errorf("prepare song insert: %w", err)
	}
	defer songStmt.Close()

	baseCreated := time.Now().UnixMilli()
	for idx, s := range songs {
		uniqueChords := s.UniqueChords
		if len(uniqueChords) == 0 {
			uniqueChords = chordpro.ExtractUniqueChords(s.ChordproBody)
		}
		chordsBytes, err := json.Marshal(uniqueChords)
		if err != nil {
			return err
		}
		if _, err := songStmt.Exec(
			s.ID,
			s.Title,
			s.Artist,
			s.Bpm,
			s.TempoLabel,
			s.CapoFret,
			s.StrummingPattern,
			s.OriginalKey,
			s.ChordproBody,
			string(chordsBytes),
			boolToInt(s.IsCurated),
			boolToInt(s.IsFavorite),
			s.LastScrollSpeed,
			baseCreated-int64(idx*1000),
		); err != nil {
			return fmt.Errorf("insert seed song %s: %w", s.ID, err)
		}
	}

	return tx.Commit()
}

// ListSongs queries songs using parameterized SQL and FTS5 when query is provided.
func (r *SQLiteRepository) ListSongs(filter string, artist string, query string) ([]SongSummary, error) {
	normFilter := strings.ToLower(strings.TrimSpace(filter))
	normArtist := strings.TrimSpace(artist)
	normQuery := strings.TrimSpace(query)

	var sb strings.Builder
	args := make([]any, 0, 4)

	sb.WriteString(`
		SELECT s.id, s.title, s.artist, s.bpm, s.tempo_label, s.capo_fret,
		       s.strumming_pattern, s.original_key, s.unique_chords_json,
		       s.is_curated, s.is_favorite, s.last_scroll_speed,
		       s.last_played_at, s.created_at
		FROM songs s
	`)

	where := make([]string, 0, 3)

	if normQuery != "" {
		ftsQuery := buildFTSQuery(normQuery)
		if ftsQuery != "" {
			sb.WriteString(" JOIN songs_fts ON s.rowid = songs_fts.rowid ")
			where = append(where, "songs_fts MATCH ?")
			args = append(args, ftsQuery)
		} else {
			like := "%" + normQuery + "%"
			where = append(where, "(LOWER(s.title) LIKE LOWER(?) OR LOWER(s.artist) LIKE LOWER(?))")
			args = append(args, like, like)
		}
	}

	switch normFilter {
	case "", "all":
		// no filter
	case "saved":
		where = append(where, "(s.is_favorite = 1 OR s.is_curated = 0)")
	case "slow":
		where = append(where, "s.tempo_label = 'Slow'")
	default:
		return nil, fmt.Errorf("%w: unsupported filter %q", ErrInvalidInput, filter)
	}

	if normArtist != "" {
		where = append(where, "LOWER(s.artist) = LOWER(?)")
		args = append(args, normArtist)
	}

	if len(where) > 0 {
		sb.WriteString(" WHERE ")
		sb.WriteString(strings.Join(where, " AND "))
	}

	sb.WriteString(" ORDER BY COALESCE(s.last_played_at, 0) DESC, s.is_curated DESC, s.created_at DESC, s.title ASC ")

	rows, err := r.db.Query(sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("list songs query: %w", err)
	}
	defer rows.Close()

	results := make([]SongSummary, 0)
	for rows.Next() {
		summary, err := scanSongSummary(rows)
		if err != nil {
			return nil, err
		}
		results = append(results, summary)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list songs rows: %w", err)
	}
	return results, nil
}

// GetLastPlayedSong returns the most recently played song, or nil if none has been played yet.
func (r *SQLiteRepository) GetLastPlayedSong() (*SongSummary, error) {
	row := r.db.QueryRow(`
		SELECT id, title, artist, bpm, tempo_label, capo_fret,
		       strumming_pattern, original_key, unique_chords_json,
		       is_curated, is_favorite, last_scroll_speed,
		       last_played_at, created_at
		FROM songs
		WHERE last_played_at IS NOT NULL
		ORDER BY last_played_at DESC
		LIMIT 1
	`)

	summary, err := scanSongSummary(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get last played song: %w", err)
	}
	return &summary, nil
}

// GetSongDetail fetches a song, updates last_played_at, and parses its ChordPro body without mutating stored text.
func (r *SQLiteRepository) GetSongDetail(id string, easyMode bool, transposeSemitones int) (*SongDetail, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return nil, fmt.Errorf("%w: empty song id", ErrInvalidInput)
	}

	semitones := clampInt(transposeSemitones, -6, 6)

	var (
		title, artist, tempoLabel, strummingPattern, originalKey, body string
		bpm, capoFret, isFavInt                                        int
		lastScrollSpeed                                                float64
	)
	err := r.db.QueryRow(`
		SELECT title, artist, bpm, tempo_label, capo_fret,
		       strumming_pattern, original_key, chordpro_body,
		       is_favorite, last_scroll_speed
		FROM songs
		WHERE id = ?
	`, trimmedID).Scan(
		&title, &artist, &bpm, &tempoLabel, &capoFret,
		&strummingPattern, &originalKey, &body,
		&isFavInt, &lastScrollSpeed,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: song %q", ErrNotFound, trimmedID)
	}
	if err != nil {
		return nil, fmt.Errorf("get song detail: %w", err)
	}

	if err := r.MarkSongPlayed(trimmedID); err != nil {
		return nil, err
	}

	parsed := chordpro.Parse(body, easyMode, semitones)
	return &SongDetail{
		ID:               trimmedID,
		Title:            title,
		Artist:           artist,
		Bpm:              bpm,
		TempoLabel:       tempoLabel,
		CapoFret:         capoFret,
		StrummingPattern: strummingPattern,
		OriginalKey:      originalKey,
		IsFavorite:       isFavInt == 1,
		LastScrollSpeed:  lastScrollSpeed,
		ActiveChords:     parsed.ActiveChords,
		Sections:         parsed.Sections,
	}, nil
}

// SaveSongOffline normalizes and stores a Discover or Quick-Paste song into local SQLite.
func (r *SQLiteRepository) SaveSongOffline(song RawSongInput) (*SongSummary, error) {
	return r.saveSongWriteThrough(song)
}

// SaveExternalSong normalizes and persists an external Discover song payload into local SQLite.
func (r *SQLiteRepository) SaveExternalSong(song RawSongInput) (*SongSummary, error) {
	return r.saveSongWriteThrough(song)
}

func (r *SQLiteRepository) saveSongWriteThrough(song RawSongInput) (*SongSummary, error) {
	title := strings.TrimSpace(chordpro.StripHTMLAndScripts(song.Title))
	artist := strings.TrimSpace(chordpro.StripHTMLAndScripts(song.Artist))
	body := strings.TrimSpace(chordpro.StripHTMLAndScripts(song.ChordproBody))

	if title == "" || artist == "" || body == "" {
		return nil, fmt.Errorf("%w: title, artist, and chordproBody are required", ErrInvalidInput)
	}

	id := slugify(song.ExternalID)
	if id == "" {
		id = slugify(artist + "-" + title)
	}
	if id == "" {
		id = fmt.Sprintf("song-%d", time.Now().UnixMilli())
	}

	bpm := song.Bpm
	if bpm <= 0 {
		bpm = 75
	}
	tempoLabel := normalizeTempoLabel(song.TempoLabel, bpm)
	capoFret := clampInt(song.CapoFret, 0, 12)
	strumming := strings.TrimSpace(chordpro.StripHTMLAndScripts(song.StrummingPattern))
	if strumming == "" {
		strumming = "D  D U  U D U"
	}
	origKey := strings.TrimSpace(chordpro.StripHTMLAndScripts(song.OriginalKey))
	if origKey == "" {
		origKey = "C"
	}

	uniqueChords := chordpro.ExtractUniqueChords(body)
	uniqueChordsBytes, err := json.Marshal(uniqueChords)
	if err != nil {
		return nil, fmt.Errorf("marshal unique chords: %w", err)
	}

	nowMs := time.Now().UnixMilli()
	_, err = r.db.Exec(`
		INSERT INTO songs (
			id, title, artist, bpm, tempo_label, capo_fret,
			strumming_pattern, original_key, chordpro_body, unique_chords_json,
			is_curated, is_favorite, last_scroll_speed, last_played_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0, 0.8, NULL, ?)
		ON CONFLICT(id) DO UPDATE SET
			title = excluded.title,
			artist = excluded.artist,
			bpm = excluded.bpm,
			tempo_label = excluded.tempo_label,
			capo_fret = excluded.capo_fret,
			strumming_pattern = excluded.strumming_pattern,
			original_key = excluded.original_key,
			chordpro_body = excluded.chordpro_body,
			unique_chords_json = excluded.unique_chords_json
	`,
		id, title, artist, bpm, tempoLabel, capoFret,
		strumming, origKey, body, string(uniqueChordsBytes), nowMs,
	)
	if err != nil {
		return nil, fmt.Errorf("save song offline: %w", err)
	}

	row := r.db.QueryRow(`
		SELECT id, title, artist, bpm, tempo_label, capo_fret,
		       strumming_pattern, original_key, unique_chords_json,
		       is_curated, is_favorite, last_scroll_speed,
		       last_played_at, created_at
		FROM songs
		WHERE id = ?
	`, id)
	summary, err := scanSongSummary(row)
	if err != nil {
		return nil, fmt.Errorf("reload saved song: %w", err)
	}
	return &summary, nil
}

// ToggleFavorite flips is_favorite for the specified song ID and returns the new state.
func (r *SQLiteRepository) ToggleFavorite(id string) (bool, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return false, fmt.Errorf("%w: empty song id", ErrInvalidInput)
	}

	var newFav int
	err := r.db.QueryRow(`
		UPDATE songs
		SET is_favorite = CASE WHEN is_favorite = 1 THEN 0 ELSE 1 END
		WHERE id = ?
		RETURNING is_favorite
	`, trimmedID).Scan(&newFav)
	if errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("%w: song %q", ErrNotFound, trimmedID)
	}
	if err != nil {
		return false, fmt.Errorf("toggle favorite: %w", err)
	}
	return newFav == 1, nil
}

// UpdateScrollSpeed persists the user's preferred auto-scroll speed (clamped to 0.4..2.0) for a song.
func (r *SQLiteRepository) UpdateScrollSpeed(id string, speed float64) error {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return fmt.Errorf("%w: empty song id", ErrInvalidInput)
	}

	clamped := clampFloat(speed, 0.4, 2.0)
	res, err := r.db.Exec(`UPDATE songs SET last_scroll_speed = ? WHERE id = ?`, clamped, trimmedID)
	if err != nil {
		return fmt.Errorf("update scroll speed: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check scroll speed rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: song %q", ErrNotFound, trimmedID)
	}
	return nil
}

// easySwapOrder defines deterministic pair ordering for the Easy Swaps tab.
var easySwapOrder = map[string]int{
	"FMaj7": 0, "F": 1,
	"Bm7": 2, "Bm": 3,
	"B7": 4, "B": 5,
	"F#m7": 6, "F#m": 7,
	"Fm7": 8, "Fm": 9,
}

func chordQueryRank(cv ChordVoicing, normQuery string) int {
	if normQuery == "" {
		return 0
	}
	lowSym := strings.ToLower(cv.Symbol)
	lowName := strings.ToLower(cv.DisplayName)
	if strings.HasPrefix(lowSym, normQuery) {
		return 0
	}
	if strings.HasPrefix(lowName, normQuery) {
		return 1
	}
	if strings.Contains(lowSym, normQuery) || strings.Contains(lowName, normQuery) {
		return 2
	}
	return -1
}

// ListChords returns chord voicings filtered by scope ('in_my_songs', 'easy_swaps', 'open', 'all') and query.
func (r *SQLiteRepository) ListChords(scope string, query string) ([]ChordVoicing, error) {
	normScope := strings.ToLower(strings.TrimSpace(scope))
	normQuery := strings.ToLower(strings.TrimSpace(query))

	// Load all chords so we know easy_alternative targets and can map song usage cleanly.
	chordRows, err := r.db.Query(`
		SELECT symbol, display_name, is_barre, easy_alternative,
		       frets_json, fingers_json, base_fret, beginner_tip
		FROM chords
		ORDER BY is_barre ASC, base_fret ASC, symbol ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("query chords: %w", err)
	}
	defer chordRows.Close()

	allChords := make([]ChordVoicing, 0)
	easyAltMap := make(map[string]string)
	isEasyTarget := make(map[string]bool)

	for chordRows.Next() {
		cv, err := scanChordVoicing(chordRows)
		if err != nil {
			return nil, err
		}
		if cv.EasyAlternative != nil && *cv.EasyAlternative != "" {
			easyAltMap[cv.Symbol] = *cv.EasyAlternative
			isEasyTarget[*cv.EasyAlternative] = true
		}
		allChords = append(allChords, cv)
	}
	if err := chordRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate chords: %w", err)
	}

	usedByMap, err := r.computeChordUsageMap(easyAltMap)
	if err != nil {
		return nil, err
	}

	type rankedChord struct {
		voicing ChordVoicing
		rank    int
	}
	ranked := make([]rankedChord, 0, len(allChords))

	for _, cv := range allChords {
		if ids, ok := usedByMap[cv.Symbol]; ok && len(ids) > 0 {
			cv.UsedInSongIds = ids
		} else {
			cv.UsedInSongIds = make([]string, 0)
		}

		switch normScope {
		case "", "all":
			// keep all
		case "in_my_songs":
			if len(cv.UsedInSongIds) == 0 {
				continue
			}
		case "easy_swaps":
			hasEasyAlt := cv.EasyAlternative != nil && *cv.EasyAlternative != ""
			if !hasEasyAlt && !isEasyTarget[cv.Symbol] {
				continue
			}
		case "open":
			if cv.IsBarre || cv.BaseFret != 1 {
				continue
			}
		default:
			return nil, fmt.Errorf("%w: unsupported chord scope %q", ErrInvalidInput, scope)
		}

		rank := chordQueryRank(cv, normQuery)
		if rank < 0 {
			continue
		}
		ranked = append(ranked, rankedChord{voicing: cv, rank: rank})
	}

	sort.SliceStable(ranked, func(i, j int) bool {
		a, b := ranked[i], ranked[j]
		if normQuery != "" && a.rank != b.rank {
			return a.rank < b.rank
		}
		switch normScope {
		case "in_my_songs":
			if len(a.voicing.UsedInSongIds) != len(b.voicing.UsedInSongIds) {
				return len(a.voicing.UsedInSongIds) > len(b.voicing.UsedInSongIds)
			}
		case "easy_swaps":
			oa, oka := easySwapOrder[a.voicing.Symbol]
			ob, okb := easySwapOrder[b.voicing.Symbol]
			if oka && okb && oa != ob {
				return oa < ob
			}
		}
		if a.voicing.IsBarre != b.voicing.IsBarre {
			return !a.voicing.IsBarre
		}
		if normScope != "in_my_songs" && a.voicing.BaseFret != b.voicing.BaseFret {
			return a.voicing.BaseFret < b.voicing.BaseFret
		}
		return a.voicing.Symbol < b.voicing.Symbol
	})

	filtered := make([]ChordVoicing, len(ranked))
	for i, item := range ranked {
		filtered[i] = item.voicing
	}
	return filtered, nil
}

// GetChordTransition computes shared anchor-finger coordinates, coaching tip, voicings, and shared song context.
func (r *SQLiteRepository) GetChordTransition(fromSymbol string, toSymbol string) (*ChordTransition, error) {
	fromSym := strings.TrimSpace(fromSymbol)
	toSym := strings.TrimSpace(toSymbol)
	if fromSym == "" || toSym == "" {
		return nil, fmt.Errorf("%w: fromSymbol and toSymbol are required", ErrInvalidInput)
	}

	fromChord, err := r.GetChordBySymbol(fromSym)
	if err != nil {
		return nil, err
	}
	toChord, err := r.GetChordBySymbol(toSym)
	if err != nil {
		return nil, err
	}

	tr := chordpro.ComputeTransition(
		fromChord.Symbol,
		fromChord.Frets,
		fromChord.Fingers,
		toChord.Symbol,
		toChord.Frets,
		toChord.Fingers,
		toChord.IsBarre,
	)

	sharedIDs := intersectSortedStrings(fromChord.UsedInSongIds, toChord.UsedInSongIds)
	sharedTitles, err := r.lookupSongTitles(sharedIDs)
	if err != nil {
		return nil, err
	}

	return &ChordTransition{
		FromChord:        tr.FromChord,
		ToChord:          tr.ToChord,
		AnchorDots:       tr.AnchorDots,
		CoachingTip:      tr.CoachingTip,
		RecommendedBpm:   tr.RecommendedBpm,
		FromVoicing:      fromChord,
		ToVoicing:        toChord,
		UsedInSongIds:    sharedIDs,
		UsedInSongTitles: sharedTitles,
	}, nil
}

// ParseRawChordPro parses pasted raw ChordPro text in memory without writing to SQLite.
func (r *SQLiteRepository) ParseRawChordPro(title string, artist string, rawText string, easyMode bool) (*SongDetail, error) {
	cleanTitle := strings.TrimSpace(chordpro.StripHTMLAndScripts(title))
	cleanArtist := strings.TrimSpace(chordpro.StripHTMLAndScripts(artist))
	cleanBody := chordpro.StripHTMLAndScripts(rawText)

	if cleanTitle == "" {
		cleanTitle = "Untitled Song"
	}
	if cleanArtist == "" {
		cleanArtist = "Unknown Artist"
	}

	id := slugify(cleanArtist + "-" + cleanTitle)
	if id == "" {
		id = "preview-song"
	}

	parsed := chordpro.Parse(cleanBody, easyMode, 0)
	return &SongDetail{
		ID:               id,
		Title:            cleanTitle,
		Artist:           cleanArtist,
		Bpm:              75,
		TempoLabel:       "Slow",
		CapoFret:         0,
		StrummingPattern: "D  D U  U D U",
		OriginalKey:      "C",
		IsFavorite:       false,
		LastScrollSpeed:  0.8,
		ActiveChords:     parsed.ActiveChords,
		Sections:         parsed.Sections,
	}, nil
}

// MarkSongPlayed monotonically updates last_played_at so GetLastPlayedSong stays deterministic within the same ms.
func (r *SQLiteRepository) MarkSongPlayed(id string) error {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return fmt.Errorf("%w: empty song id", ErrInvalidInput)
	}

	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("begin mark song played: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var maxPlayed sql.NullInt64
	if err := tx.QueryRow(`SELECT MAX(last_played_at) FROM songs`).Scan(&maxPlayed); err != nil {
		return fmt.Errorf("query max last_played_at: %w", err)
	}

	nowMs := time.Now().UnixMilli()
	if maxPlayed.Valid && nowMs <= maxPlayed.Int64 {
		nowMs = maxPlayed.Int64 + 1
	}

	res, err := tx.Exec(`UPDATE songs SET last_played_at = ? WHERE id = ?`, nowMs, trimmedID)
	if err != nil {
		return fmt.Errorf("update last_played_at: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check mark song played rows affected: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: song %q", ErrNotFound, trimmedID)
	}
	return tx.Commit()
}

// GetChordBySymbol fetches a chord voicing (exact or case-insensitive) with populated UsedInSongIds.
func (r *SQLiteRepository) GetChordBySymbol(symbol string) (*ChordVoicing, error) {
	trimmed := strings.TrimSpace(symbol)
	if trimmed == "" {
		return nil, fmt.Errorf("%w: empty chord symbol", ErrInvalidInput)
	}

	cv, err := r.getChordBySymbol(trimmed)
	if err != nil {
		return nil, err
	}

	usageMap, err := r.computeChordUsageMap(nil)
	if err != nil {
		return nil, err
	}
	if ids, ok := usageMap[cv.Symbol]; ok && len(ids) > 0 {
		cv.UsedInSongIds = ids
	} else {
		cv.UsedInSongIds = make([]string, 0)
	}
	return cv, nil
}

// comparisonPairs maps canonical chord symbols to their (standard, simplified) pair.
var comparisonPairs = map[string][2]string{
	"F":     {"F", "FMaj7"},
	"FMaj7": {"F", "FMaj7"},
	"Bm":    {"Bm", "Bm7"},
	"Bm7":   {"Bm", "Bm7"},
	"B":     {"B", "B7"},
	"B7":    {"B", "B7"},
	"F#m":   {"F#m", "F#m7"},
	"F#m7":  {"F#m", "F#m7"},
	"Fm":    {"Fm", "Fm7"},
	"Fm7":   {"Fm", "Fm7"},
}

// GetChordComparisonPair returns bidirectional standard-vs-simplified chord pairs (or single chord when none exists).
func (r *SQLiteRepository) GetChordComparisonPair(symbol string) (*ChordComparisonPair, error) {
	requested, err := r.GetChordBySymbol(symbol)
	if err != nil {
		return nil, err
	}

	pair, hasPair := comparisonPairs[requested.Symbol]
	if !hasPair {
		return &ChordComparisonPair{
			RequestedSymbol:   requested.Symbol,
			Standard:          requested,
			Simplified:        nil,
			HasComparisonPair: false,
		}, nil
	}

	stdChord := requested
	if requested.Symbol != pair[0] {
		stdChord, err = r.GetChordBySymbol(pair[0])
		if err != nil {
			return nil, err
		}
	}

	simpChord := requested
	if requested.Symbol != pair[1] {
		simpChord, err = r.GetChordBySymbol(pair[1])
		if err != nil {
			return nil, err
		}
	}

	return &ChordComparisonPair{
		RequestedSymbol:   requested.Symbol,
		Standard:          stdChord,
		Simplified:        simpChord,
		HasComparisonPair: true,
	}, nil
}

// GetPreferences returns the local key-value app preferences from SQLite.
func (r *SQLiteRepository) GetPreferences() (map[string]string, error) {
	rows, err := r.db.Query(`SELECT key, value FROM app_preferences`)
	if err != nil {
		return nil, fmt.Errorf("query preferences: %w", err)
	}
	defer rows.Close()

	prefs := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, fmt.Errorf("scan preference: %w", err)
		}
		prefs[k] = v
	}
	return prefs, rows.Err()
}

// SetPreference validates and upserts an app preference in SQLite.
func (r *SQLiteRepository) SetPreference(key, value string) error {
	cleanKey := strings.TrimSpace(key)
	cleanVal := strings.TrimSpace(value)
	if cleanKey == "" {
		return fmt.Errorf("%w: empty preference key", ErrInvalidInput)
	}

	switch cleanKey {
	case "easy_mode":
		if cleanVal != "true" && cleanVal != "false" {
			return fmt.Errorf("%w: easy_mode must be 'true' or 'false', got %q", ErrInvalidInput, value)
		}
	case "font_scale":
		parsed, err := strconv.ParseFloat(cleanVal, 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed < 0.5 || parsed > 2.0 {
			return fmt.Errorf("%w: font_scale must be a finite float in [0.5, 2.0], got %q", ErrInvalidInput, value)
		}
	}

	_, err := r.db.Exec(`
		INSERT INTO app_preferences (key, value)
		VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, cleanKey, cleanVal)
	if err != nil {
		return fmt.Errorf("set preference %q: %w", cleanKey, err)
	}
	return nil
}

// GetEasyMode returns the persisted easy_mode boolean preference (default true).
func (r *SQLiteRepository) GetEasyMode() (bool, error) {
	var val string
	err := r.db.QueryRow(`SELECT value FROM app_preferences WHERE key = 'easy_mode'`).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("get easy_mode: %w", err)
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(val))
	if err != nil {
		return true, nil
	}
	return parsed, nil
}

// SetEasyMode persists the easy_mode preference in SQLite.
func (r *SQLiteRepository) SetEasyMode(enabled bool) error {
	return r.SetPreference("easy_mode", strconv.FormatBool(enabled))
}

// GetFontScale returns the persisted font_scale preference (default 1.0).
func (r *SQLiteRepository) GetFontScale() (float64, error) {
	var val string
	err := r.db.QueryRow(`SELECT value FROM app_preferences WHERE key = 'font_scale'`).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return 1.0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("get font_scale: %w", err)
	}
	parsed, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 1.0, nil
	}
	return parsed, nil
}

// SetFontScale validates (0.5..2.0) and persists the font_scale preference in SQLite.
func (r *SQLiteRepository) SetFontScale(scale float64) error {
	if math.IsNaN(scale) || math.IsInf(scale, 0) || scale < 0.5 || scale > 2.0 {
		return fmt.Errorf("%w: font_scale must be in [0.5, 2.0], got %v", ErrInvalidInput, scale)
	}
	return r.SetPreference("font_scale", strconv.FormatFloat(scale, 'f', -1, 64))
}

func (r *SQLiteRepository) computeChordUsageMap(easyAltMap map[string]string) (map[string][]string, error) {
	if easyAltMap == nil {
		easyAltMap = make(map[string]string)
		altRows, err := r.db.Query(`SELECT symbol, easy_alternative FROM chords WHERE easy_alternative IS NOT NULL AND easy_alternative != ''`)
		if err != nil {
			return nil, fmt.Errorf("query easy alternatives: %w", err)
		}
		for altRows.Next() {
			var sym, alt string
			if err := altRows.Scan(&sym, &alt); err != nil {
				_ = altRows.Close()
				return nil, fmt.Errorf("scan easy alternative: %w", err)
			}
			easyAltMap[sym] = alt
		}
		if err := altRows.Err(); err != nil {
			_ = altRows.Close()
			return nil, fmt.Errorf("iterate easy alternatives: %w", err)
		}
		_ = altRows.Close()
	}

	usedSet := make(map[string]map[string]bool)
	songRows, err := r.db.Query(`SELECT id, unique_chords_json FROM songs`)
	if err != nil {
		return nil, fmt.Errorf("query song chords: %w", err)
	}
	defer songRows.Close()

	addUsage := func(chordSym, songID string) {
		if usedSet[chordSym] == nil {
			usedSet[chordSym] = make(map[string]bool)
		}
		usedSet[chordSym][songID] = true
	}

	for songRows.Next() {
		var songID, chordsJSON string
		if err := songRows.Scan(&songID, &chordsJSON); err != nil {
			return nil, fmt.Errorf("scan song chords: %w", err)
		}
		var songChords []string
		if err := json.Unmarshal([]byte(chordsJSON), &songChords); err != nil {
			return nil, fmt.Errorf("unmarshal song chords for %s: %w", songID, err)
		}
		for _, sym := range songChords {
			addUsage(sym, songID)
			if alt, ok := easyAltMap[sym]; ok {
				addUsage(alt, songID)
			}
		}
	}
	if err := songRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate song chords: %w", err)
	}

	result := make(map[string][]string, len(usedSet))
	for sym, set := range usedSet {
		ids := make([]string, 0, len(set))
		for id := range set {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		result[sym] = ids
	}
	return result, nil
}

func (r *SQLiteRepository) getChordBySymbol(symbol string) (*ChordVoicing, error) {
	row := r.db.QueryRow(`
		SELECT symbol, display_name, is_barre, easy_alternative,
		       frets_json, fingers_json, base_fret, beginner_tip
		FROM chords
		WHERE symbol = ?
	`, symbol)
	cv, err := scanChordVoicing(row)
	if errors.Is(err, sql.ErrNoRows) {
		row = r.db.QueryRow(`
			SELECT symbol, display_name, is_barre, easy_alternative,
			       frets_json, fingers_json, base_fret, beginner_tip
			FROM chords
			WHERE LOWER(symbol) = LOWER(?)
			LIMIT 1
		`, symbol)
		cv, err = scanChordVoicing(row)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: chord %q", ErrNotFound, symbol)
	}
	if err != nil {
		return nil, fmt.Errorf("get chord %q: %w", symbol, err)
	}
	cv.UsedInSongIds = make([]string, 0)
	return &cv, nil
}

func intersectSortedStrings(a, b []string) []string {
	if len(a) == 0 || len(b) == 0 {
		return []string{}
	}
	setB := make(map[string]bool, len(b))
	for _, s := range b {
		setB[s] = true
	}
	out := make([]string, 0)
	for _, s := range a {
		if setB[s] {
			out = append(out, s)
		}
	}
	return out
}

func (r *SQLiteRepository) lookupSongTitles(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return []string{}, nil
	}
	rows, err := r.db.Query(`SELECT id, title FROM songs`)
	if err != nil {
		return nil, fmt.Errorf("query song titles: %w", err)
	}
	defer rows.Close()

	titleByID := make(map[string]string)
	for rows.Next() {
		var id, title string
		if err := rows.Scan(&id, &title); err != nil {
			return nil, fmt.Errorf("scan song title: %w", err)
		}
		titleByID[id] = title
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate song titles: %w", err)
	}

	titles := make([]string, 0, len(ids))
	for _, id := range ids {
		titles = append(titles, titleByID[id])
	}
	return titles, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSongSummary(scanner rowScanner) (SongSummary, error) {
	var (
		s               SongSummary
		uniqueChordsRaw string
		isCuratedInt    int
		isFavoriteInt   int
		lastPlayedNull  sql.NullInt64
	)

	if err := scanner.Scan(
		&s.ID,
		&s.Title,
		&s.Artist,
		&s.Bpm,
		&s.TempoLabel,
		&s.CapoFret,
		&s.StrummingPattern,
		&s.OriginalKey,
		&uniqueChordsRaw,
		&isCuratedInt,
		&isFavoriteInt,
		&s.LastScrollSpeed,
		&lastPlayedNull,
		&s.CreatedAt,
	); err != nil {
		return SongSummary{}, err
	}

	s.IsCurated = isCuratedInt == 1
	s.IsFavorite = isFavoriteInt == 1
	if lastPlayedNull.Valid {
		v := lastPlayedNull.Int64
		s.LastPlayedAt = &v
	}

	chords := make([]string, 0)
	if err := json.Unmarshal([]byte(uniqueChordsRaw), &chords); err != nil {
		return SongSummary{}, fmt.Errorf("unmarshal unique_chords_json for %s: %w", s.ID, err)
	}
	s.UniqueChords = chords
	return s, nil
}

func scanChordVoicing(scanner rowScanner) (ChordVoicing, error) {
	var (
		cv         ChordVoicing
		isBarreInt int
		easyAlt    sql.NullString
		fretsRaw   string
		fingersRaw string
	)
	if err := scanner.Scan(
		&cv.Symbol,
		&cv.DisplayName,
		&isBarreInt,
		&easyAlt,
		&fretsRaw,
		&fingersRaw,
		&cv.BaseFret,
		&cv.BeginnerTip,
	); err != nil {
		return ChordVoicing{}, err
	}
	cv.IsBarre = isBarreInt == 1
	if easyAlt.Valid {
		v := easyAlt.String
		cv.EasyAlternative = &v
	}
	if err := json.Unmarshal([]byte(fretsRaw), &cv.Frets); err != nil {
		return ChordVoicing{}, fmt.Errorf("unmarshal frets_json for %s: %w", cv.Symbol, err)
	}
	if err := json.Unmarshal([]byte(fingersRaw), &cv.Fingers); err != nil {
		return ChordVoicing{}, fmt.Errorf("unmarshal fingers_json for %s: %w", cv.Symbol, err)
	}
	cv.UsedInSongIds = make([]string, 0)
	return cv, nil
}

// buildFTSQuery tokenizes arbitrary user search input into safe quoted FTS5 prefix terms.
func buildFTSQuery(raw string) string {
	tokens := strings.FieldsFunc(raw, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(tokens) == 0 {
		return ""
	}
	quoted := make([]string, 0, len(tokens))
	for _, tok := range tokens {
		safe := strings.ReplaceAll(tok, `"`, "")
		if safe != "" {
			quoted = append(quoted, `"`+safe+`"*`)
		}
	}
	return strings.Join(quoted, " ")
}

func slugify(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	if lower == "" {
		return ""
	}
	var sb strings.Builder
	lastDash := false
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			sb.WriteRune(r)
			lastDash = false
		} else if !lastDash && sb.Len() > 0 {
			sb.WriteByte('-')
			lastDash = true
		}
	}
	return strings.TrimRight(sb.String(), "-")
}

func normalizeTempoLabel(raw string, bpm int) string {
	switch strings.TrimSpace(raw) {
	case "Slow", "Medium-Slow", "Moderate":
		return strings.TrimSpace(raw)
	}
	if bpm <= 82 {
		return "Slow"
	}
	if bpm <= 98 {
		return "Medium-Slow"
	}
	return "Moderate"
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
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

func clampFloat(v, minVal, maxVal float64) float64 {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}
