import '../models/models.dart';

/// Synchronous, zero-delay local-first repository interface.
///
/// Mirrors docs/api_local_data_contract.md Section 3. Implementations must
/// read/write local storage or memory only and never trigger network calls.
abstract interface class LocalSongRepository {
  /// Returns matching song summaries for filter ('all' | 'saved' | 'slow'),
  /// optional artist, and optional search query.
  List<SongSummary> listSongs({
    String filter = 'all',
    String? artist,
    String? query,
  });

  /// Returns the most recently played song summary, or null if none played yet.
  SongSummary? getLastPlayedSong();

  /// Parses and returns the full song detail with Easy Mode and transposition.
  SongDetail getSongDetail(
    String id, {
    bool easyMode = true,
    int transposeSemitones = 0,
  });

  /// Saves an externally discovered or pasted song into local storage.
  SongSummary saveSongOffline(RawSongInput song);

  /// Toggles favorite status for a song and returns the updated flag.
  bool toggleFavorite(String id);

  /// Persists the preferred auto-scroll speed multiplier for a song.
  void updateScrollSpeed(String id, double speed);

  /// Lists chord voicings for scope ('in_my_songs' | 'easy_swaps' | 'open' | 'all').
  List<ChordVoicing> listChords({
    String scope = 'all',
    String? query,
  });

  /// Computes shared anchor fingers and switch coaching between two chords.
  ChordTransition getChordTransition(String fromSymbol, String toSymbol);

  /// Parses raw ChordPro text directly without saving to the song list.
  SongDetail parseRawChordPro({
    required String title,
    required String artist,
    required String rawText,
    bool easyMode = true,
  });
}
