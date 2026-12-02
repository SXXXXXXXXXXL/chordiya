# API & Local Data Contract — HE KETIYAMA

**Status:** Locked Single Source of Truth for `@fe`, `@be`, and `@qa`  
**Rule:** Neither `@fe` nor `@be` may alter field names, types, or error codes without updating this file first.

---

## 1. Local SQLite Schema (`backend/local/schema.sql`)

```sql
PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;

CREATE TABLE songs (
  id TEXT PRIMARY KEY,                    -- UUID or slug e.g. 'niki-la-la-lost-you'
  title TEXT NOT NULL,
  artist TEXT NOT NULL,
  bpm INTEGER NOT NULL DEFAULT 75,
  tempo_label TEXT NOT NULL,              -- 'Slow' | 'Medium-Slow' | 'Moderate'
  capo_fret INTEGER NOT NULL DEFAULT 0,   -- 0 to 12
  strumming_pattern TEXT NOT NULL,        -- e.g. 'D  D U  U D U'
  original_key TEXT NOT NULL,             -- e.g. 'C'
  chordpro_body TEXT NOT NULL,            -- Normalized ChordPro text
  unique_chords_json TEXT NOT NULL,       -- JSON array e.g. '["C","FMaj7","Am","G"]'
  is_curated INTEGER NOT NULL DEFAULT 0,  -- 1 = pre-bundled starter pack
  is_favorite INTEGER NOT NULL DEFAULT 0,
  last_scroll_speed REAL NOT NULL DEFAULT 0.8,
  last_played_at INTEGER,                 -- Unix epoch ms
  created_at INTEGER NOT NULL
);

CREATE VIRTUAL TABLE songs_fts USING fts5(
  title,
  artist,
  content='songs',
  content_rowid='rowid'
);

CREATE TABLE chords (
  symbol TEXT PRIMARY KEY,                -- e.g. 'FMaj7', 'C', 'F'
  display_name TEXT NOT NULL,
  is_barre INTEGER NOT NULL DEFAULT 0,
  easy_alternative TEXT,                  -- e.g. 'FMaj7' for 'F'
  frets_json TEXT NOT NULL,               -- 6-element array: -1=mute(X), 0=open(O), 1..12=fret
  fingers_json TEXT NOT NULL,             -- 6-element array: 0=none, 1=index..4=pinky
  base_fret INTEGER NOT NULL DEFAULT 1,
  beginner_tip TEXT NOT NULL
);

CREATE TABLE app_preferences (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
-- Default keys: 'easy_mode'='true', 'font_scale'='1.0', 'theme_mode'='paper_light'
```

---

## 2. Canonical Domain Models (JSON / Typed Structs)

### 2.1 `SongDetail` (Returned by Local Repository to `@fe`)
```json
{
  "id": "niki-la-la-lost-you",
  "title": "La La Lost You",
  "artist": "NIKI",
  "bpm": 78,
  "tempoLabel": "Slow",
  "capoFret": 2,
  "strummingPattern": "D  D U  U D U",
  "originalKey": "C",
  "isFavorite": true,
  "lastScrollSpeed": 0.8,
  "activeChords": ["C", "FMaj7", "Am", "G"],
  "sections": [
    {
      "label": "Verse 1",
      "lines": [
        {
          "lyrics": "While I'm on Sunset, are you on the subway?",
          "chords": [
            { "symbol": "C", "originalSymbol": "C", "charIndex": 0, "wasSimplified": false },
            { "symbol": "FMaj7", "originalSymbol": "F", "charIndex": 22, "wasSimplified": true }
          ]
        }
      ]
    }
  ]
}
```

### 2.2 `ChordVoicing`
```json
{
  "symbol": "FMaj7",
  "displayName": "F Major 7",
  "isBarre": false,
  "easyAlternative": null,
  "frets": [-1, -1, 3, 2, 1, 0],
  "fingers": [0, 0, 3, 2, 1, 0],
  "baseFret": 1,
  "beginnerTip": "Keep your index finger relaxed on the 1st fret — let the bottom string ring open!",
  "usedInSongIds": ["niki-lose", "niki-backburner", "niki-la-la-lost-you"]
}
```
*String index convention:* Index `0` = Low E (6th string, thickest) through Index `5` = High e (1st string, thinnest).

### 2.3 `ChordTransition` (For Smooth Switch Drill)
```json
{
  "fromChord": "C",
  "toChord": "FMaj7",
  "anchorDots": [
    { "stringIndex": 4, "fret": 1, "finger": 1 }
  ],
  "coachingTip": "Leave Finger 1 resting on the 1st fret. Slide Fingers 2 and 3 down one string together.",
  "recommendedBpm": 60
}
```

---

## 3. Local Repository Interface (`@be` implements, `@fe` consumes)

All methods read/write local SQLite or pure CPU memory. **None may trigger network calls.**

| Method | Parameters | Returns | Max Latency |
| :--- | :--- | :--- | :--- |
| `listSongs` | `filter: 'all' \| 'saved' \| 'slow'`, `artist?: string`, `query?: string` | `List<SongSummary>` | 5ms |
| `getLastPlayedSong` | none | `SongSummary?` | 2ms |
| `getSongDetail` | `id: string`, `easyMode: bool`, `transposeSemitones: int` | `SongDetail` | 5ms |
| `saveSongOffline` | `song: RawSongInput` | `SongSummary` | 10ms |
| `toggleFavorite` | `id: string` | `bool` | 5ms |
| `updateScrollSpeed` | `id: string`, `speed: double` | `void` | 5ms |
| `listChords` | `scope: 'in_my_songs' \| 'easy_swaps' \| 'open' \| 'all'`, `query?: string` | `List<ChordVoicing>` | 5ms |
| `getChordTransition` | `fromSymbol: string`, `toSymbol: string` | `ChordTransition` | 2ms |
| `parseRawChordPro` | `title: string`, `artist: string`, `rawText: string`, `easyMode: bool` | `SongDetail` | 5ms |

---

## 4. External Discover Proxy REST API (`backend/proxy/`)

**Base URL:** Configurable via build-time env `DISCOVER_API_BASE_URL` (default local dev `http://localhost:8080/v1`).  
**Security:** Strict JSON only. Never return HTML, scripts, or third-party tracking URLs.

### 4.1 `GET /v1/discover/search`
**Query Params:**
* `q` (string, required, min 2 chars)
* `slowOnly` (boolean, optional, default `false`)
* `limit` (int, optional, default `15`, max `30`)

**200 OK Response:**
```json
{
  "results": [
    {
      "externalId": "src_ts_lover_01",
      "title": "Lover",
      "artist": "Taylor Swift",
      "bpm": 69,
      "tempoLabel": "Slow",
      "capoFret": 0,
      "previewChords": ["G", "D", "C", "Em"],
      "verifiedClean": true
    }
  ],
  "cached": true
}
```

### 4.2 `GET /v1/discover/songs/{externalId}`
**Query Params:**
* `simplify` (boolean, optional, default `true`)

**200 OK Response:**
Returns a single `RawSongInput` payload ready for `saveSongOffline(...)`:
```json
{
  "externalId": "src_ts_lover_01",
  "title": "Lover",
  "artist": "Taylor Swift",
  "bpm": 69,
  "tempoLabel": "Slow",
  "capoFret": 0,
  "strummingPattern": "D  D  D  U",
  "originalKey": "G",
  "chordproBody": "{start_of_verse}\n[G]We could leave the [D]Christmas lights up 'til [C]January\n{end_of_verse}"
}
```

### 4.3 Standard Error Envelope (All 4xx / 5xx)
```json
{
  "error": {
    "code": "NOT_FOUND | RATE_LIMITED | PARSE_FAILED | UPSTREAM_UNAVAILABLE | INVALID_QUERY",
    "message": "Plain-English user-safe error summary."
  }
}
```