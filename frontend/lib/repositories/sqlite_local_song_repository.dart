import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:path/path.dart' as p;
import 'package:path_provider/path_provider.dart';
import 'package:sqflite/sqflite.dart';

import '../models/models.dart';
import 'bundled_local_song_repository.dart';
import 'local_song_repository.dart';

/// Synchronous-read, SQLite write-through [LocalSongRepository] implementation.
///
/// Opens the on-device SQLite database (mirroring `backend/local/schema.sql`),
/// seeds the 9 curated starter songs and starter chords on first boot, and
/// hydrates an in-memory read mirror so all synchronous reads execute with zero
/// loading spinners while every mutation persists via parameterized SQL.
class SqliteLocalSongRepository implements LocalSongRepository {
  SqliteLocalSongRepository._({
    required Database db,
    required BundledLocalSongRepository mirror,
  })  : _db = db,
        _mirror = mirror;

  static const String _defaultDbFileName = 'he_ketiyama.db';

  // DDL constants mirroring backend/local/schema.sql (no .sql files in frontend/).
  static const String pragmaForeignKeys = 'PRAGMA foreign_keys = ON;';
  static const String pragmaJournalModeWal = 'PRAGMA journal_mode = WAL;';

  static const String createSongsTableSql = '''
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
);''';

  static const String createSongsFtsTableSql = '''
CREATE VIRTUAL TABLE IF NOT EXISTS songs_fts USING fts5(
  title,
  artist,
  content='songs',
  content_rowid='rowid'
);''';

  static const String createSongsAiTriggerSql = '''
CREATE TRIGGER IF NOT EXISTS songs_ai AFTER INSERT ON songs BEGIN
  INSERT INTO songs_fts(rowid, title, artist)
  VALUES (new.rowid, new.title, new.artist);
END;''';

  static const String createSongsAdTriggerSql = '''
CREATE TRIGGER IF NOT EXISTS songs_ad AFTER DELETE ON songs BEGIN
  INSERT INTO songs_fts(songs_fts, rowid, title, artist)
  VALUES ('delete', old.rowid, old.title, old.artist);
END;''';

  static const String createSongsAuTriggerSql = '''
CREATE TRIGGER IF NOT EXISTS songs_au AFTER UPDATE ON songs BEGIN
  INSERT INTO songs_fts(songs_fts, rowid, title, artist)
  VALUES ('delete', old.rowid, old.title, old.artist);
  INSERT INTO songs_fts(rowid, title, artist)
  VALUES (new.rowid, new.title, new.artist);
END;''';

  static const String createSongsArtistIndexSql =
      'CREATE INDEX IF NOT EXISTS idx_songs_artist ON songs(artist);';
  static const String createSongsTempoLabelIndexSql =
      'CREATE INDEX IF NOT EXISTS idx_songs_tempo_label ON songs(tempo_label);';
  static const String createSongsLastPlayedIndexSql =
      'CREATE INDEX IF NOT EXISTS idx_songs_last_played ON songs(last_played_at DESC);';

  static const String createChordsTableSql = '''
CREATE TABLE IF NOT EXISTS chords (
  symbol TEXT PRIMARY KEY,
  display_name TEXT NOT NULL,
  is_barre INTEGER NOT NULL DEFAULT 0,
  easy_alternative TEXT,
  frets_json TEXT NOT NULL,
  fingers_json TEXT NOT NULL,
  base_fret INTEGER NOT NULL DEFAULT 1,
  beginner_tip TEXT NOT NULL
);''';

  static const String createAppPreferencesTableSql = '''
CREATE TABLE IF NOT EXISTS app_preferences (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);''';

  static const String seedDefaultPreferencesSql = '''
INSERT OR IGNORE INTO app_preferences (key, value) VALUES
  ('easy_mode', 'true'),
  ('font_scale', '1.0'),
  ('theme_mode', 'paper_light');''';

  static const List<String> _schemaStatements = <String>[
    createSongsTableSql,
    createSongsFtsTableSql,
    createSongsAiTriggerSql,
    createSongsAdTriggerSql,
    createSongsAuTriggerSql,
    createSongsArtistIndexSql,
    createSongsTempoLabelIndexSql,
    createSongsLastPlayedIndexSql,
    createChordsTableSql,
    createAppPreferencesTableSql,
    seedDefaultPreferencesSql,
  ];

  final Database _db;
  final BundledLocalSongRepository _mirror;
  Future<void> _pendingWrite = Future<void>.value();
  bool _closed = false;

  /// Opens or creates the SQLite database, seeds starter data on first boot,
  /// and hydrates the synchronous in-memory read mirror.
  static Future<SqliteLocalSongRepository> open({
    DatabaseFactory? databaseFactory,
    String? databasePath,
  }) async {
    final String resolvedPath;
    if (databasePath != null && databasePath.trim().isNotEmpty) {
      resolvedPath = databasePath;
    } else {
      final Directory docsDir = await getApplicationDocumentsDirectory();
      resolvedPath = p.join(docsDir.path, _defaultDbFileName);
    }

    Future<void> handleConfigure(Database db) async {
      await db.execute(pragmaForeignKeys);
      await db.rawQuery(pragmaJournalModeWal);
    }

    Future<void> handleCreate(Database db, int version) async {
      for (final String statement in _schemaStatements) {
        await db.execute(statement);
      }
    }

    final Database db;
    if (databaseFactory != null) {
      db = await databaseFactory.openDatabase(
        resolvedPath,
        options: OpenDatabaseOptions(
          version: 1,
          onConfigure: handleConfigure,
          onCreate: handleCreate,
        ),
      );
    } else {
      db = await openDatabase(
        resolvedPath,
        version: 1,
        onConfigure: handleConfigure,
        onCreate: handleCreate,
      );
    }

    try {
      await _seedIfNeeded(db);
      final BundledLocalSongRepository mirror = await _hydrateMirror(db);
      return SqliteLocalSongRepository._(db: db, mirror: mirror);
    } catch (error) {
      await db.close();
      rethrow;
    }
  }

  static Future<void> _seedIfNeeded(Database db) async {
    final int chordCount = Sqflite.firstIntValue(
          await db.rawQuery('SELECT COUNT(*) FROM chords'),
        ) ??
        0;
    final int songCount = Sqflite.firstIntValue(
          await db.rawQuery('SELECT COUNT(*) FROM songs'),
        ) ??
        0;

    if (chordCount > 0 && songCount > 0) {
      return;
    }

    final BundledLocalSongRepository canonicalSeed = BundledLocalSongRepository();
    await db.transaction((Transaction txn) async {
      if (chordCount == 0) {
        for (final ChordVoicing chord in canonicalSeed.exportChordsSnapshot()) {
          await txn.rawInsert(
            '''
            INSERT OR IGNORE INTO chords (
              symbol, display_name, is_barre, easy_alternative,
              frets_json, fingers_json, base_fret, beginner_tip
            ) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
            ''',
            <Object?>[
              chord.symbol,
              chord.displayName,
              chord.isBarre ? 1 : 0,
              chord.easyAlternative,
              jsonEncode(chord.frets),
              jsonEncode(chord.fingers),
              chord.baseFret,
              chord.beginnerTip,
            ],
          );
        }
      }

      if (songCount == 0) {
        final int baseCreatedAt = DateTime.now().millisecondsSinceEpoch;
        final List<({SongSummary summary, String chordproBody})> seedSongs =
            canonicalSeed.exportSongsSnapshot();
        for (int i = 0; i < seedSongs.length; i++) {
          final ({SongSummary summary, String chordproBody}) entry =
              seedSongs[i];
          final SongSummary s = entry.summary;
          await txn.rawInsert(
            '''
            INSERT OR IGNORE INTO songs (
              id, title, artist, bpm, tempo_label, capo_fret,
              strumming_pattern, original_key, chordpro_body, unique_chords_json,
              is_curated, is_favorite, last_scroll_speed, last_played_at, created_at
            ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
            ''',
            <Object?>[
              s.id,
              s.title,
              s.artist,
              s.bpm,
              _normalizeTempoLabel(s.tempoLabel, s.bpm),
              s.capoFret.clamp(0, 12),
              s.strummingPattern,
              s.originalKey,
              entry.chordproBody,
              jsonEncode(s.uniqueChords),
              s.isCurated ? 1 : 0,
              s.isFavorite ? 1 : 0,
              s.lastScrollSpeed,
              s.lastPlayedAt,
              baseCreatedAt + i,
            ],
          );
        }
      }
    });
  }

  static Future<BundledLocalSongRepository> _hydrateMirror(Database db) async {
    final BundledLocalSongRepository mirror = BundledLocalSongRepository.empty();

    final List<Map<String, Object?>> chordRows = await db.rawQuery(
      '''
      SELECT symbol, display_name, is_barre, easy_alternative,
             frets_json, fingers_json, base_fret, beginner_tip
      FROM chords
      ORDER BY rowid ASC
      ''',
    );
    for (final Map<String, Object?> row in chordRows) {
      mirror.hydrateChord(_decodeChordVoicing(row));
    }

    final List<Map<String, Object?>> songRows = await db.rawQuery(
      '''
      SELECT id, title, artist, bpm, tempo_label, capo_fret,
             strumming_pattern, original_key, chordpro_body, unique_chords_json,
             is_curated, is_favorite, last_scroll_speed, last_played_at
      FROM songs
      ORDER BY created_at ASC, rowid ASC
      ''',
    );
    for (final Map<String, Object?> row in songRows) {
      final SongSummary summary = _decodeSongSummary(row);
      final String chordproBody = row['chordpro_body'] as String? ?? '';
      mirror.hydrateSong(summary: summary, chordproBody: chordproBody);
    }

    final List<Map<String, Object?>> prefRows = await db.rawQuery(
      'SELECT key, value FROM app_preferences',
    );
    for (final Map<String, Object?> row in prefRows) {
      final String? key = row['key'] as String?;
      final String? value = row['value'] as String?;
      if (key == null || value == null) {
        continue;
      }
      if (key == 'easy_mode') {
        mirror.setEasyMode(value.trim().toLowerCase() != 'false');
      } else if (key == 'font_scale') {
        final double? parsed = double.tryParse(value.trim());
        if (parsed != null && parsed.isFinite) {
          mirror.setFontScale(parsed);
        }
      }
    }

    return mirror;
  }

  static ChordVoicing _decodeChordVoicing(Map<String, Object?> row) {
    final List<dynamic> rawFrets =
        jsonDecode(row['frets_json'] as String) as List<dynamic>;
    final List<dynamic> rawFingers =
        jsonDecode(row['fingers_json'] as String) as List<dynamic>;

    return ChordVoicing(
      symbol: row['symbol'] as String,
      displayName: row['display_name'] as String,
      isBarre: ((row['is_barre'] as num?)?.toInt() ?? 0) != 0,
      easyAlternative: row['easy_alternative'] as String?,
      frets: rawFrets
          .map((dynamic e) => (e as num).toInt())
          .toList(growable: false),
      fingers: rawFingers
          .map((dynamic e) => (e as num).toInt())
          .toList(growable: false),
      baseFret: (row['base_fret'] as num?)?.toInt() ?? 1,
      beginnerTip: row['beginner_tip'] as String? ?? '',
      usedInSongIds: const <String>[],
    );
  }

  static SongSummary _decodeSongSummary(Map<String, Object?> row) {
    final List<dynamic> rawChords =
        jsonDecode(row['unique_chords_json'] as String) as List<dynamic>;
    return SongSummary(
      id: row['id'] as String,
      title: row['title'] as String,
      artist: row['artist'] as String,
      bpm: (row['bpm'] as num).toInt(),
      tempoLabel: row['tempo_label'] as String,
      capoFret: (row['capo_fret'] as num).toInt(),
      strummingPattern: row['strumming_pattern'] as String,
      originalKey: row['original_key'] as String,
      uniqueChords: rawChords.cast<String>(),
      isCurated: ((row['is_curated'] as num?)?.toInt() ?? 0) != 0,
      isFavorite: ((row['is_favorite'] as num?)?.toInt() ?? 0) != 0,
      lastScrollSpeed: (row['last_scroll_speed'] as num?)?.toDouble() ?? 0.8,
      lastPlayedAt: (row['last_played_at'] as num?)?.toInt(),
    );
  }

  static String _normalizeTempoLabel(String raw, int bpm) {
    final String trimmed = raw.trim();
    if (trimmed == 'Slow' ||
        trimmed == 'Medium-Slow' ||
        trimmed == 'Moderate') {
      return trimmed;
    }
    if (bpm <= 82) {
      return 'Slow';
    }
    if (bpm <= 98) {
      return 'Medium-Slow';
    }
    return 'Moderate';
  }

  void _enqueueWrite(Future<void> Function(Database db) operation) {
    if (_closed) {
      return;
    }
    _pendingWrite = _pendingWrite.then((_) async {
      if (_closed) {
        return;
      }
      await operation(_db);
    }).catchError((Object error) {
      debugPrint('SqliteLocalSongRepository write failed: $error');
    });
  }

  /// Waits for all queued asynchronous SQLite writes to finish committing.
  Future<void> flush() => _pendingWrite;

  /// Flushes pending writes and closes the underlying SQLite database.
  Future<void> close() async {
    await flush();
    if (!_closed) {
      _closed = true;
      await _db.close();
    }
  }

  /// Executes a full-text search against SQLite `songs_fts` using `MATCH ?`.
  Future<List<SongSummary>> searchSongsFts(String query) async {
    await flush();
    if (_closed) {
      return listSongs(filter: 'all', query: query);
    }

    final String trimmed = query.trim();
    if (trimmed.isEmpty) {
      return listSongs(filter: 'all');
    }

    final String ftsQuery = _buildFtsQuery(trimmed);
    if (ftsQuery.isEmpty) {
      return listSongs(filter: 'all', query: trimmed);
    }

    final List<Map<String, Object?>> rows = await _db.rawQuery(
      '''
      SELECT s.id, s.title, s.artist, s.bpm, s.tempo_label, s.capo_fret,
             s.strumming_pattern, s.original_key, s.unique_chords_json,
             s.is_curated, s.is_favorite, s.last_scroll_speed,
             s.last_played_at
      FROM songs s
      JOIN songs_fts ON s.rowid = songs_fts.rowid
      WHERE songs_fts MATCH ?
      ORDER BY COALESCE(s.last_played_at, 0) DESC,
               s.is_curated DESC,
               s.created_at DESC,
               s.title ASC
      ''',
      <Object?>[ftsQuery],
    );

    return List<SongSummary>.unmodifiable(
      rows.map(_decodeSongSummary),
    );
  }

  static String _buildFtsQuery(String raw) {
    final Iterable<Match> matches = RegExp(r'[a-zA-Z0-9]+').allMatches(raw);
    final List<String> terms = <String>[];
    for (final Match match in matches) {
      final String? token = match.group(0);
      if (token != null && token.isNotEmpty) {
        terms.add('"$token"*');
      }
    }
    return terms.join(' ');
  }

  @override
  List<SongSummary> listSongs({
    String filter = 'all',
    String? artist,
    String? query,
  }) {
    return _mirror.listSongs(filter: filter, artist: artist, query: query);
  }

  @override
  SongSummary? getLastPlayedSong() => _mirror.getLastPlayedSong();

  @override
  SongDetail getSongDetail(
    String id, {
    bool easyMode = true,
    int transposeSemitones = 0,
  }) {
    final SongDetail detail = _mirror.getSongDetail(
      id,
      easyMode: easyMode,
      transposeSemitones: transposeSemitones,
    );
    final int? lastPlayedAt = _mirror.getSongSummary(id)?.lastPlayedAt;
    if (lastPlayedAt != null) {
      _enqueueWrite((Database db) async {
        await db.rawUpdate(
          'UPDATE songs SET last_played_at = ? WHERE id = ?',
          <Object?>[lastPlayedAt, id],
        );
      });
    }
    return detail;
  }

  /// Updates `last_played_at` synchronously in cache and persists to SQLite.
  void markSongPlayed(String id) {
    if (!_mirror.hasSong(id)) {
      return;
    }
    _mirror.markSongPlayed(id);
    final int? lastPlayedAt = _mirror.getSongSummary(id)?.lastPlayedAt;
    if (lastPlayedAt != null) {
      _enqueueWrite((Database db) async {
        await db.rawUpdate(
          'UPDATE songs SET last_played_at = ? WHERE id = ?',
          <Object?>[lastPlayedAt, id],
        );
      });
    }
  }

  @override
  SongSummary saveSongOffline(RawSongInput song) {
    final RawSongInput normalized = RawSongInput(
      externalId: song.externalId,
      title: song.title,
      artist: song.artist,
      bpm: song.bpm,
      tempoLabel: _normalizeTempoLabel(song.tempoLabel, song.bpm),
      capoFret: song.capoFret.clamp(0, 12),
      strummingPattern: song.strummingPattern,
      originalKey: song.originalKey,
      chordproBody: song.chordproBody,
    );

    final SongSummary summary = _mirror.saveSongOffline(normalized);
    final String body =
        _mirror.getChordproBody(summary.id) ?? normalized.chordproBody;
    final int createdAt = DateTime.now().millisecondsSinceEpoch;

    _enqueueWrite((Database db) async {
      await db.rawInsert(
        '''
        INSERT INTO songs (
          id, title, artist, bpm, tempo_label, capo_fret,
          strumming_pattern, original_key, chordpro_body, unique_chords_json,
          is_curated, is_favorite, last_scroll_speed, last_played_at, created_at
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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
        ''',
        <Object?>[
          summary.id,
          summary.title,
          summary.artist,
          summary.bpm,
          summary.tempoLabel,
          summary.capoFret,
          summary.strummingPattern,
          summary.originalKey,
          body,
          jsonEncode(summary.uniqueChords),
          summary.isCurated ? 1 : 0,
          summary.isFavorite ? 1 : 0,
          summary.lastScrollSpeed,
          summary.lastPlayedAt,
          createdAt,
        ],
      );
    });

    return summary;
  }

  @override
  bool toggleFavorite(String id) {
    if (!_mirror.hasSong(id)) {
      return false;
    }
    final bool updated = _mirror.toggleFavorite(id);
    _enqueueWrite((Database db) async {
      await db.rawUpdate(
        'UPDATE songs SET is_favorite = ? WHERE id = ?',
        <Object?>[updated ? 1 : 0, id],
      );
    });
    return updated;
  }

  @override
  void updateScrollSpeed(String id, double speed) {
    if (!_mirror.hasSong(id)) {
      return;
    }
    _mirror.updateScrollSpeed(id, speed);
    final double? clamped = _mirror.getSongSummary(id)?.lastScrollSpeed;
    if (clamped != null) {
      _enqueueWrite((Database db) async {
        await db.rawUpdate(
          'UPDATE songs SET last_scroll_speed = ? WHERE id = ?',
          <Object?>[clamped, id],
        );
      });
    }
  }

  @override
  List<ChordVoicing> listChords({
    String scope = 'all',
    String? query,
  }) {
    return _mirror.listChords(scope: scope, query: query);
  }

  @override
  ChordTransition getChordTransition(String fromSymbol, String toSymbol) {
    return _mirror.getChordTransition(fromSymbol, toSymbol);
  }

  @override
  SongDetail parseRawChordPro({
    required String title,
    required String artist,
    required String rawText,
    bool easyMode = true,
  }) {
    return _mirror.parseRawChordPro(
      title: title,
      artist: artist,
      rawText: rawText,
      easyMode: easyMode,
    );
  }

  @override
  bool getEasyMode() => _mirror.getEasyMode();

  @override
  void setEasyMode(bool enabled) {
    _mirror.setEasyMode(enabled);
    _enqueueWrite((Database db) async {
      await db.rawInsert(
        '''
        INSERT INTO app_preferences (key, value)
        VALUES (?, ?)
        ON CONFLICT(key) DO UPDATE SET value = excluded.value
        ''',
        <Object?>['easy_mode', enabled ? 'true' : 'false'],
      );
    });
  }

  @override
  double getFontScale() => _mirror.getFontScale();

  @override
  void setFontScale(double scale) {
    if (!scale.isFinite) {
      return;
    }
    _mirror.setFontScale(scale);
    final double clamped = _mirror.getFontScale();
    _enqueueWrite((Database db) async {
      await db.rawInsert(
        '''
        INSERT INTO app_preferences (key, value)
        VALUES (?, ?)
        ON CONFLICT(key) DO UPDATE SET value = excluded.value
        ''',
        <Object?>['font_scale', clamped.toString()],
      );
    });
  }

  @override
  ChordVoicing? getChordBySymbol(String symbol) =>
      _mirror.getChordBySymbol(symbol);

  @override
  ChordComparisonPair getChordComparisonPair(String symbol) =>
      _mirror.getChordComparisonPair(symbol);
}

