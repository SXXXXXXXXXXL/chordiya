PRAGMA foreign_keys = ON;
PRAGMA journal_mode = WAL;

CREATE TABLE IF NOT EXISTS songs (
  id TEXT PRIMARY KEY,
  title TEXT NOT NULL,
  artist TEXT NOT NULL,
  bpm INTEGER NOT NULL DEFAULT 75,
  tempo_label TEXT NOT NULL CHECK (tempo_label IN ('Slow', 'Medium-Slow', 'Moderate')),
  capo_fret INTEGER NOT NULL DEFAULT 0 CHECK (capo_fret >= 0 AND capo_fret <= 12),
  strumming_pattern TEXT NOT NULL,
  original_key TEXT NOT NULL,
  chordpro_body TEXT NOT NULL,
  unique_chords_json TEXT NOT NULL,
  is_curated INTEGER NOT NULL DEFAULT 0,
  is_favorite INTEGER NOT NULL DEFAULT 0,
  last_scroll_speed REAL NOT NULL DEFAULT 0.8,
  last_played_at INTEGER,
  created_at INTEGER NOT NULL
);

CREATE VIRTUAL TABLE IF NOT EXISTS songs_fts USING fts5(
  title,
  artist,
  content='songs',
  content_rowid='rowid'
);

CREATE TRIGGER IF NOT EXISTS songs_ai AFTER INSERT ON songs BEGIN
  INSERT INTO songs_fts(rowid, title, artist)
  VALUES (new.rowid, new.title, new.artist);
END;

CREATE TRIGGER IF NOT EXISTS songs_ad AFTER DELETE ON songs BEGIN
  INSERT INTO songs_fts(songs_fts, rowid, title, artist)
  VALUES ('delete', old.rowid, old.title, old.artist);
END;

CREATE TRIGGER IF NOT EXISTS songs_au AFTER UPDATE ON songs BEGIN
  INSERT INTO songs_fts(songs_fts, rowid, title, artist)
  VALUES ('delete', old.rowid, old.title, old.artist);
  INSERT INTO songs_fts(rowid, title, artist)
  VALUES (new.rowid, new.title, new.artist);
END;

CREATE INDEX IF NOT EXISTS idx_songs_artist ON songs(artist);
CREATE INDEX IF NOT EXISTS idx_songs_tempo_label ON songs(tempo_label);
CREATE INDEX IF NOT EXISTS idx_songs_last_played ON songs(last_played_at DESC);

CREATE TABLE IF NOT EXISTS chords (
  symbol TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  is_barre INTEGER NOT NULL DEFAULT 0,
  easy_alternative TEXT,
  frets_json TEXT NOT NULL,
  fingers_json TEXT NOT NULL,
  base_fret INTEGER NOT NULL DEFAULT 1,
  beginner_tip TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS app_preferences (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

INSERT OR IGNORE INTO app_preferences (key, value) VALUES
  ('easy_mode', 'true'),
  ('font_scale', '1.0'),
  ('theme_mode', 'paper_light');
