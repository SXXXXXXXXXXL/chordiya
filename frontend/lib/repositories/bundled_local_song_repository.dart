import '../models/models.dart';
import 'local_song_repository.dart';

class _StoredSong {
  _StoredSong({
    required this.summary,
    required this.chordproBody,
  });

  SongSummary summary;
  final String chordproBody;
}

/// Zero-delay synchronous local-first repository backed by bundled starter data.
class BundledLocalSongRepository implements LocalSongRepository {
  BundledLocalSongRepository() {
    _seedInitialData();
  }

  /// Creates an unseeded in-memory repository for hydration from SQLite.
  BundledLocalSongRepository.empty();

  final Map<String, _StoredSong> _songs = <String, _StoredSong>{};
  final Map<String, ChordVoicing> _chords = <String, ChordVoicing>{};
  bool _easyMode = true;
  double _fontScale = 1.0;

  static const Map<String, String> _easySubstitutions = <String, String>{
    'F': 'FMaj7',
    'Bm': 'Bm7',
    'B': 'B7',
    'F#m': 'F#m7',
    'Fm': 'Fm7',
  };

  static const Map<String, String> _standardBySimplified = <String, String>{
    'FMaj7': 'F',
    'Bm7': 'Bm',
    'B7': 'B',
    'F#m7': 'F#m',
    'Fm7': 'Fm',
  };

  static const List<String> _easySwapOrder = <String>[
    'FMaj7',
    'F',
    'Bm7',
    'Bm',
    'B7',
    'B',
    'F#m7',
    'F#m',
    'Fm7',
    'Fm',
  ];

  static const List<String> _chromaticScale = <String>[
    'C',
    'C#',
    'D',
    'D#',
    'E',
    'F',
    'F#',
    'G',
    'G#',
    'A',
    'A#',
    'B',
  ];

  static const Map<String, int> _pitchIndex = <String, int>{
    'C': 0,
    'C#': 1,
    'Db': 1,
    'D': 2,
    'D#': 3,
    'Eb': 3,
    'E': 4,
    'F': 5,
    'F#': 6,
    'Gb': 6,
    'G': 7,
    'G#': 8,
    'Ab': 8,
    'A': 9,
    'A#': 10,
    'Bb': 10,
    'B': 11,
  };

  @override
  bool getEasyMode() => _easyMode;

  @override
  void setEasyMode(bool enabled) {
    _easyMode = enabled;
  }

  @override
  double getFontScale() => _fontScale;

  @override
  void setFontScale(double scale) {
    if (!scale.isFinite) {
      return;
    }
    _fontScale = scale.clamp(0.5, 2.0);
  }

  @override
  List<SongSummary> listSongs({
    String filter = 'all',
    String? artist,
    String? query,
  }) {
    final String normalizedFilter = filter.trim().toLowerCase();
    final String? normalizedArtist = artist?.trim().toLowerCase();
    final String normalizedQuery = query?.trim().toLowerCase() ?? '';

    final List<SongSummary> results = <SongSummary>[];
    for (final _StoredSong entry in _songs.values) {
      final SongSummary song = entry.summary;

      if (normalizedFilter == 'saved' && !song.isFavorite && song.isCurated) {
        continue;
      }
      if (normalizedFilter == 'slow' &&
          song.tempoLabel.toLowerCase() != 'slow') {
        continue;
      }
      if (normalizedArtist != null &&
          normalizedArtist.isNotEmpty &&
          song.artist.toLowerCase() != normalizedArtist) {
        continue;
      }
      if (normalizedQuery.isNotEmpty) {
        final bool titleMatch =
            song.title.toLowerCase().contains(normalizedQuery);
        final bool artistMatch =
            song.artist.toLowerCase().contains(normalizedQuery);
        final bool chordMatch = song.uniqueChords.any(
          (String c) => c.toLowerCase().contains(normalizedQuery),
        );
        if (!titleMatch && !artistMatch && !chordMatch) {
          continue;
        }
      }
      results.add(song);
    }

    return List<SongSummary>.unmodifiable(results);
  }

  @override
  SongSummary? getLastPlayedSong() {
    SongSummary? latest;
    for (final _StoredSong entry in _songs.values) {
      final int? playedAt = entry.summary.lastPlayedAt;
      if (playedAt == null) {
        continue;
      }
      if (latest == null || playedAt > (latest.lastPlayedAt ?? -1)) {
        latest = entry.summary;
      }
    }
    return latest;
  }

  @override
  SongDetail getSongDetail(
    String id, {
    bool easyMode = true,
    int transposeSemitones = 0,
  }) {
    final _StoredSong? stored = _songs[id];
    if (stored == null) {
      throw ArgumentError.value(id, 'id', 'Song not found in local library');
    }
    markSongPlayed(id);

    final SongSummary summary = stored.summary;
    final _ParsedChordPro parsed = _parseChordProBody(
      stored.chordproBody,
      easyMode: easyMode,
      transposeSemitones: transposeSemitones,
    );

    return SongDetail(
      id: summary.id,
      title: summary.title,
      artist: summary.artist,
      bpm: summary.bpm,
      tempoLabel: summary.tempoLabel,
      capoFret: summary.capoFret,
      strummingPattern: summary.strummingPattern,
      originalKey: summary.originalKey,
      isFavorite: summary.isFavorite,
      lastScrollSpeed: summary.lastScrollSpeed,
      activeChords: parsed.activeChords,
      sections: parsed.sections,
    );
  }

  @override
  SongSummary saveSongOffline(RawSongInput song) {
    final String id = song.externalId.trim().isNotEmpty
        ? song.externalId.trim()
        : _slugify('${song.artist}-${song.title}');
    final _ParsedChordPro parsed = _parseChordProBody(
      song.chordproBody,
      easyMode: false,
      transposeSemitones: 0,
    );

    final _StoredSong? existing = _songs[id];
    final SongSummary summary = SongSummary(
      id: id,
      title: song.title,
      artist: song.artist,
      bpm: song.bpm,
      tempoLabel: song.tempoLabel,
      capoFret: song.capoFret,
      strummingPattern: song.strummingPattern,
      originalKey: song.originalKey,
      uniqueChords: parsed.activeChords,
      isCurated: existing?.summary.isCurated ?? false,
      isFavorite: existing?.summary.isFavorite ?? true,
      lastScrollSpeed: existing?.summary.lastScrollSpeed ?? 0.8,
      lastPlayedAt: existing?.summary.lastPlayedAt,
    );

    _songs[id] = _StoredSong(
      summary: summary,
      chordproBody: song.chordproBody,
    );
    return summary;
  }

  @override
  bool toggleFavorite(String id) {
    final _StoredSong? stored = _songs[id];
    if (stored == null) {
      return false;
    }
    final bool updated = !stored.summary.isFavorite;
    stored.summary = stored.summary.copyWith(isFavorite: updated);
    return updated;
  }

  @override
  void updateScrollSpeed(String id, double speed) {
    final _StoredSong? stored = _songs[id];
    if (stored == null) {
      return;
    }
    final double clamped = speed.clamp(0.4, 2.0);
    stored.summary = stored.summary.copyWith(lastScrollSpeed: clamped);
  }

  /// Updates the last-played timestamp monotonically when opening a song.
  void markSongPlayed(String id) {
    final _StoredSong? stored = _songs[id];
    if (stored == null) {
      return;
    }
    int maxExisting = 0;
    for (final _StoredSong entry in _songs.values) {
      final int? ts = entry.summary.lastPlayedAt;
      if (ts != null && ts > maxExisting) {
        maxExisting = ts;
      }
    }
    final int nowMs = DateTime.now().millisecondsSinceEpoch;
    final int nextMs = nowMs <= maxExisting ? maxExisting + 1 : nowMs;
    stored.summary = stored.summary.copyWith(lastPlayedAt: nextMs);
  }

  /// Returns true when [id] exists in the in-memory song store.
  bool hasSong(String id) => _songs.containsKey(id);

  /// Returns the current [SongSummary] for [id], or null if absent.
  SongSummary? getSongSummary(String id) => _songs[id]?.summary;

  /// Returns the raw ChordPro body for [id], or null if absent.
  String? getChordproBody(String id) => _songs[id]?.chordproBody;

  /// Exports all stored songs with their ChordPro bodies in insertion order.
  List<({SongSummary summary, String chordproBody})> exportSongsSnapshot() {
    return _songs.values
        .map(
          (_StoredSong s) =>
              (summary: s.summary, chordproBody: s.chordproBody),
        )
        .toList(growable: false);
  }

  /// Exports all stored chord voicings in insertion order.
  List<ChordVoicing> exportChordsSnapshot() {
    return _chords.values.toList(growable: false);
  }

  /// Hydrates a single song directly into the in-memory read mirror.
  void hydrateSong({
    required SongSummary summary,
    required String chordproBody,
  }) {
    _songs[summary.id] = _StoredSong(
      summary: summary,
      chordproBody: chordproBody,
    );
  }

  /// Hydrates a single chord voicing directly into the in-memory read mirror.
  void hydrateChord(ChordVoicing chord) {
    _chords[chord.symbol] = chord;
  }

  @override
  ChordVoicing? getChordBySymbol(String symbol) {
    final String trimmed = symbol.trim();
    if (trimmed.isEmpty) {
      return null;
    }
    final ChordVoicing? exact = _chords[trimmed];
    if (exact != null) {
      return _withComputedSongUsage(exact);
    }
    final String lower = trimmed.toLowerCase();
    for (final MapEntry<String, ChordVoicing> entry in _chords.entries) {
      if (entry.key.toLowerCase() == lower) {
        return _withComputedSongUsage(entry.value);
      }
    }
    return null;
  }

  @override
  ChordComparisonPair getChordComparisonPair(String symbol) {
    final ChordVoicing? requested = getChordBySymbol(symbol);
    if (requested == null) {
      return ChordComparisonPair(
        requestedSymbol: symbol.trim(),
        hasComparisonPair: false,
      );
    }

    final String canonicalSymbol = requested.symbol;
    final String? simplifiedTarget = _easySubstitutions[canonicalSymbol];
    if (simplifiedTarget != null) {
      final ChordVoicing? simplifiedVoicing = getChordBySymbol(simplifiedTarget);
      return ChordComparisonPair(
        requestedSymbol: canonicalSymbol,
        hasComparisonPair: simplifiedVoicing != null,
        standard: requested,
        simplified: simplifiedVoicing,
      );
    }

    final String? standardTarget = _standardBySimplified[canonicalSymbol];
    if (standardTarget != null) {
      final ChordVoicing? standardVoicing = getChordBySymbol(standardTarget);
      return ChordComparisonPair(
        requestedSymbol: canonicalSymbol,
        hasComparisonPair: standardVoicing != null,
        standard: standardVoicing,
        simplified: requested,
      );
    }

    return ChordComparisonPair(
      requestedSymbol: canonicalSymbol,
      hasComparisonPair: false,
      standard: requested.isBarre ? requested : null,
      simplified: requested.isBarre ? null : requested,
    );
  }

  @override
  List<ChordVoicing> listChords({
    String scope = 'all',
    String? query,
  }) {
    final String normalizedScope = scope.trim().toLowerCase();
    final String normalizedQuery = query?.trim().toLowerCase() ?? '';

    final Set<String> chordsInSongs = <String>{};
    for (final _StoredSong entry in _songs.values) {
      chordsInSongs.addAll(entry.summary.uniqueChords);
      for (final String c in entry.summary.uniqueChords) {
        final String? easy = _easySubstitutions[c];
        if (easy != null) {
          chordsInSongs.add(easy);
        }
      }
    }

    final List<ChordVoicing> results = <ChordVoicing>[];
    for (final ChordVoicing chord in _chords.values) {
      if (normalizedScope == 'in_my_songs' &&
          !chordsInSongs.contains(chord.symbol)) {
        continue;
      }
      if (normalizedScope == 'easy_swaps' &&
          !_easySwapOrder.contains(chord.symbol)) {
        continue;
      }
      if (normalizedScope == 'open' &&
          (chord.isBarre || chord.baseFret != 1)) {
        continue;
      }
      if (normalizedQuery.isNotEmpty) {
        final bool matchSymbol =
            chord.symbol.toLowerCase().contains(normalizedQuery);
        final bool matchName =
            chord.displayName.toLowerCase().contains(normalizedQuery);
        if (!matchSymbol && !matchName) {
          continue;
        }
      }
      results.add(_withComputedSongUsage(chord));
    }

    results.sort((ChordVoicing a, ChordVoicing b) {
      if (normalizedQuery.isNotEmpty) {
        final bool aPrefix =
            a.symbol.toLowerCase().startsWith(normalizedQuery) ||
                a.displayName.toLowerCase().startsWith(normalizedQuery);
        final bool bPrefix =
            b.symbol.toLowerCase().startsWith(normalizedQuery) ||
                b.displayName.toLowerCase().startsWith(normalizedQuery);
        if (aPrefix != bPrefix) {
          return aPrefix ? -1 : 1;
        }
      }
      if (normalizedScope == 'in_my_songs') {
        final int freqCmp =
            b.usedInSongIds.length.compareTo(a.usedInSongIds.length);
        if (freqCmp != 0) {
          return freqCmp;
        }
        final int barreCmp =
            (a.isBarre ? 1 : 0).compareTo(b.isBarre ? 1 : 0);
        if (barreCmp != 0) {
          return barreCmp;
        }
        return a.symbol.compareTo(b.symbol);
      }
      if (normalizedScope == 'easy_swaps') {
        return _easySwapOrder
            .indexOf(a.symbol)
            .compareTo(_easySwapOrder.indexOf(b.symbol));
      }
      return a.symbol.compareTo(b.symbol);
    });

    return List<ChordVoicing>.unmodifiable(results);
  }

  @override
  ChordTransition getChordTransition(String fromSymbol, String toSymbol) {
    final ChordVoicing? fromChord = getChordBySymbol(fromSymbol);
    final ChordVoicing? toChord = getChordBySymbol(toSymbol);

    final String canonicalFrom = fromChord?.symbol ?? fromSymbol.trim();
    final String canonicalTo = toChord?.symbol ?? toSymbol.trim();

    final List<AnchorDot> anchors = <AnchorDot>[];
    if (fromChord != null &&
        toChord != null &&
        fromChord.frets.length == 6 &&
        toChord.frets.length == 6) {
      for (int i = 0; i < 6; i++) {
        final int f1 = fromChord.frets[i];
        final int f2 = toChord.frets[i];
        final int d1 = fromChord.fingers[i];
        final int d2 = toChord.fingers[i];
        if (f1 > 0 && f1 == f2 && d1 > 0 && d1 == d2) {
          anchors.add(AnchorDot(stringIndex: i, fret: f1, finger: d1));
        }
      }
    }

    final Set<String> fromSongIds =
        fromChord?.usedInSongIds.toSet() ?? <String>{};
    final Set<String> toSongIds =
        toChord?.usedInSongIds.toSet() ?? <String>{};
    final List<String> sharedSongIds =
        fromSongIds.intersection(toSongIds).toList()..sort();
    final List<String> sharedSongTitles = <String>[
      for (final String id in sharedSongIds)
        if (_songs[id] != null) _songs[id]!.summary.title,
    ];

    final String tip;
    if (canonicalFrom == 'C' && canonicalTo == 'FMaj7') {
      tip =
          'Leave Finger 1 resting on the 1st fret. Slide Fingers 2 and 3 down one string together.';
    } else if (anchors.isNotEmpty) {
      final AnchorDot first = anchors.first;
      tip =
          'Keep Finger ${first.finger} planted on Fret ${first.fret} while moving your remaining fingers smoothly.';
    } else {
      tip =
          'Move your index finger to its target fret first, then place the remaining fingers calmly.';
    }

    return ChordTransition(
      fromChord: canonicalFrom,
      toChord: canonicalTo,
      anchorDots: List<AnchorDot>.unmodifiable(anchors),
      coachingTip: tip,
      recommendedBpm: 60,
      fromVoicing: fromChord,
      toVoicing: toChord,
      usedInSongIds: List<String>.unmodifiable(sharedSongIds),
      usedInSongTitles: List<String>.unmodifiable(sharedSongTitles),
    );
  }

  @override
  SongDetail parseRawChordPro({
    required String title,
    required String artist,
    required String rawText,
    bool easyMode = true,
  }) {
    final _ParsedChordPro parsed = _parseChordProBody(
      rawText,
      easyMode: easyMode,
      transposeSemitones: 0,
    );
    return SongDetail(
      id: _slugify('$artist-$title'),
      title: title,
      artist: artist,
      bpm: 75,
      tempoLabel: 'Slow',
      capoFret: 0,
      strummingPattern: 'D  D U  U D U',
      originalKey: 'C',
      isFavorite: false,
      lastScrollSpeed: 0.8,
      activeChords: parsed.activeChords,
      sections: parsed.sections,
    );
  }

  ChordVoicing _withComputedSongUsage(ChordVoicing chord) {
    final List<String> songIds = <String>[];
    for (final _StoredSong entry in _songs.values) {
      if (entry.summary.uniqueChords.contains(chord.symbol)) {
        songIds.add(entry.summary.id);
      } else if (_easySubstitutions.containsValue(chord.symbol)) {
        final bool usesOriginal = entry.summary.uniqueChords.any(
          (String c) => _easySubstitutions[c] == chord.symbol,
        );
        if (usesOriginal) {
          songIds.add(entry.summary.id);
        }
      }
    }
    return ChordVoicing(
      symbol: chord.symbol,
      displayName: chord.displayName,
      isBarre: chord.isBarre,
      easyAlternative: chord.easyAlternative,
      frets: chord.frets,
      fingers: chord.fingers,
      baseFret: chord.baseFret,
      beginnerTip: chord.beginnerTip,
      usedInSongIds: List<String>.unmodifiable(songIds),
    );
  }

  _ParsedChordPro _parseChordProBody(
    String rawBody, {
    required bool easyMode,
    required int transposeSemitones,
  }) {
    final int semitones = transposeSemitones.clamp(-6, 6);
    final List<String> rawLines = rawBody.replaceAll('\r\n', '\n').split('\n');

    final List<SongSection> sections = <SongSection>[];
    final List<String> activeChords = <String>[];
    final Set<String> seenChords = <String>{};

    String currentLabel = 'Verse 1';
    List<LyricLine> currentLines = <LyricLine>[];

    void flushSection() {
      if (currentLines.isNotEmpty) {
        sections.add(
          SongSection(
            label: currentLabel,
            lines: List<LyricLine>.unmodifiable(currentLines),
          ),
        );
        currentLines = <LyricLine>[];
      }
    }

    for (final String rawLine in rawLines) {
      final String trimmed = rawLine.trim();
      if (trimmed.isEmpty) {
        continue;
      }

      if (trimmed.startsWith('{') && trimmed.endsWith('}')) {
        final String directive =
            trimmed.substring(1, trimmed.length - 1).trim();
        final String lower = directive.toLowerCase();

        if (lower == 'start_of_verse' || lower == 'sov') {
          flushSection();
          currentLabel = 'Verse';
          continue;
        }
        if (lower == 'start_of_chorus' || lower == 'soc') {
          flushSection();
          currentLabel = 'Chorus';
          continue;
        }
        if (lower == 'start_of_bridge' || lower == 'sob') {
          flushSection();
          currentLabel = 'Bridge';
          continue;
        }
        if (lower == 'end_of_verse' ||
            lower == 'eov' ||
            lower == 'end_of_chorus' ||
            lower == 'eoc' ||
            lower == 'end_of_bridge' ||
            lower == 'eob') {
          flushSection();
          continue;
        }
        if (lower.startsWith('comment:') || lower.startsWith('c:')) {
          flushSection();
          final int colonIdx = directive.indexOf(':');
          final String commentLabel = directive.substring(colonIdx + 1).trim();
          currentLabel = commentLabel.isNotEmpty ? commentLabel : 'Section';
          continue;
        }
        continue;
      }

      final StringBuffer lyricBuffer = StringBuffer();
      final List<ChordToken> tokens = <ChordToken>[];
      int i = 0;

      while (i < rawLine.length) {
        final int codeUnit = rawLine.codeUnitAt(i);
        if (codeUnit == 91 /* '[' */) {
          final int closeIndex = rawLine.indexOf(']', i + 1);
          if (closeIndex == -1) {
            lyricBuffer.write(rawLine.substring(i));
            break;
          }
          final String rawChord = rawLine.substring(i + 1, closeIndex).trim();
          if (rawChord.isNotEmpty && !rawChord.contains('[')) {
            final String transposed = semitones == 0
                ? rawChord
                : _transposeSymbol(rawChord, semitones);
            final String? simplified =
                easyMode ? _easySubstitutions[transposed] : null;
            final String finalSymbol = simplified ?? transposed;
            final bool wasSimplified =
                simplified != null && simplified != transposed;

            tokens.add(
              ChordToken(
                symbol: finalSymbol,
                originalSymbol: transposed,
                charIndex: lyricBuffer.length,
                wasSimplified: wasSimplified,
              ),
            );
            if (seenChords.add(finalSymbol)) {
              activeChords.add(finalSymbol);
            }
          }
          i = closeIndex + 1;
        } else {
          lyricBuffer.writeCharCode(codeUnit);
          i++;
        }
      }

      currentLines.add(
        LyricLine(
          lyrics: lyricBuffer.toString(),
          chords: List<ChordToken>.unmodifiable(tokens),
        ),
      );
    }

    flushSection();

    return _ParsedChordPro(
      sections: List<SongSection>.unmodifiable(sections),
      activeChords: List<String>.unmodifiable(activeChords),
    );
  }

  String _transposeSymbol(String symbol, int semitones) {
    if (symbol.isEmpty || semitones == 0) {
      return symbol;
    }
    String root;
    String suffix;
    if (symbol.length >= 2 && (symbol[1] == '#' || symbol[1] == 'b')) {
      root = symbol.substring(0, 2);
      suffix = symbol.substring(2);
    } else {
      root = symbol.substring(0, 1);
      suffix = symbol.substring(1);
    }

    final int? idx = _pitchIndex[root];
    if (idx == null) {
      return symbol;
    }
    final int nextIdx = (idx + semitones) % 12;
    final int wrapped = nextIdx < 0 ? nextIdx + 12 : nextIdx;
    return '${_chromaticScale[wrapped]}$suffix';
  }

  String _slugify(String input) {
    final String lower = input.toLowerCase();
    final StringBuffer out = StringBuffer();
    bool lastDash = false;
    for (int i = 0; i < lower.length; i++) {
      final int c = lower.codeUnitAt(i);
      final bool isAlphaNum = (c >= 97 && c <= 122) || (c >= 48 && c <= 57);
      if (isAlphaNum) {
        out.writeCharCode(c);
        lastDash = false;
      } else if (!lastDash && out.isNotEmpty) {
        out.write('-');
        lastDash = true;
      }
    }
    final String slug = out.toString();
    return slug.endsWith('-') ? slug.substring(0, slug.length - 1) : slug;
  }

  void _seedInitialData() {
    _seedChords();
    _seedSongs();
  }

  void _seedChords() {
    const List<ChordVoicing> starterChords = <ChordVoicing>[
      ChordVoicing(
        symbol: 'C',
        displayName: 'C Major',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[-1, 3, 2, 0, 1, 0],
        fingers: <int>[0, 3, 2, 0, 1, 0],
        baseFret: 1,
        beginnerTip:
            'Curve your fingertips so the open G and high e strings ring cleanly.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'G',
        displayName: 'G Major',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[3, 2, 0, 0, 0, 3],
        fingers: <int>[2, 1, 0, 0, 0, 3],
        baseFret: 1,
        beginnerTip:
            'Anchor your ring finger on the high e 3rd fret before reaching for the bass note.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'Am',
        displayName: 'A Minor',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[-1, 0, 2, 2, 1, 0],
        fingers: <int>[0, 0, 2, 3, 1, 0],
        baseFret: 1,
        beginnerTip:
            'Mute the thickest string lightly with your thumb and strum from the A string down.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'Em',
        displayName: 'E Minor',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[0, 2, 2, 0, 0, 0],
        fingers: <int>[0, 2, 3, 0, 0, 0],
        baseFret: 1,
        beginnerTip:
            'Two fingers on the 2nd fret — let all six strings ring out evenly.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'D',
        displayName: 'D Major',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[-1, -1, 0, 2, 3, 2],
        fingers: <int>[0, 0, 0, 1, 3, 2],
        baseFret: 1,
        beginnerTip:
            'Strum only the bottom four strings starting from the open D string.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'Dm',
        displayName: 'D Minor',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[-1, -1, 0, 2, 3, 1],
        fingers: <int>[0, 0, 0, 2, 3, 1],
        baseFret: 1,
        beginnerTip:
            'Place your index finger near the 1st fret wire to avoid buzz on the high e string.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'A',
        displayName: 'A Major',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[-1, 0, 2, 2, 2, 0],
        fingers: <int>[0, 0, 1, 2, 3, 0],
        baseFret: 1,
        beginnerTip:
            'Tuck fingers 1, 2, and 3 closely together on the 2nd fret.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'E',
        displayName: 'E Major',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[0, 2, 2, 1, 0, 0],
        fingers: <int>[0, 2, 3, 1, 0, 0],
        baseFret: 1,
        beginnerTip:
            'Keep the same shape as Am shifted up one string toward the ceiling.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'F',
        displayName: 'F Major (Barre)',
        isBarre: true,
        easyAlternative: 'FMaj7',
        frets: <int>[1, 3, 3, 2, 1, 1],
        fingers: <int>[1, 3, 4, 2, 1, 1],
        baseFret: 1,
        beginnerTip:
            'Full 1st-fret barre chord. Switch to FMaj7 for a relaxed open-string alternative.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'FMaj7',
        displayName: 'F Major 7',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[-1, -1, 3, 2, 1, 0],
        fingers: <int>[0, 0, 3, 2, 1, 0],
        baseFret: 1,
        beginnerTip:
            'Keep your index finger relaxed on the 1st fret — let the bottom string ring open!',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'Bm',
        displayName: 'B Minor (Barre)',
        isBarre: true,
        easyAlternative: 'Bm7',
        frets: <int>[-1, 2, 4, 4, 3, 2],
        fingers: <int>[0, 1, 3, 4, 2, 1],
        baseFret: 1,
        beginnerTip:
            '2nd-fret barre chord. Try Bm7 for a bright, open-string voicing.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'Bm7',
        displayName: 'B Minor 7',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[-1, 2, 0, 2, 0, 2],
        fingers: <int>[0, 1, 0, 2, 0, 3],
        baseFret: 1,
        beginnerTip:
            'Skip the barre — leave the D and B strings completely open.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'B',
        displayName: 'B Major (Barre)',
        isBarre: true,
        easyAlternative: 'B7',
        frets: <int>[-1, 2, 4, 4, 4, 2],
        fingers: <int>[0, 1, 2, 3, 4, 1],
        baseFret: 1,
        beginnerTip:
            '2nd-fret barre chord. B7 replaces the barre with an easy open shape.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'B7',
        displayName: 'B Dominant 7',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[-1, 2, 1, 2, 0, 2],
        fingers: <int>[0, 2, 1, 3, 0, 4],
        baseFret: 1,
        beginnerTip:
            'Let the open B string ring freely while fretting the outer strings.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'F#m',
        displayName: 'F# Minor (Barre)',
        isBarre: true,
        easyAlternative: 'F#m7',
        frets: <int>[2, 4, 4, 2, 2, 2],
        fingers: <int>[1, 3, 4, 1, 1, 1],
        baseFret: 1,
        beginnerTip:
            '2nd-fret full barre. Use F#m7 or raise your Capo to avoid strain.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'F#m7',
        displayName: 'F# Minor 7',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[2, -1, 2, 2, 0, 0],
        fingers: <int>[1, 0, 2, 3, 0, 0],
        baseFret: 1,
        beginnerTip:
            'Lightly mute the A string and let the top two strings ring open.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'Fm',
        displayName: 'F Minor (Barre)',
        isBarre: true,
        easyAlternative: 'Fm7',
        frets: <int>[1, 3, 3, 1, 1, 1],
        fingers: <int>[1, 3, 4, 1, 1, 1],
        baseFret: 1,
        beginnerTip:
            '1st-fret full barre. Use Fm7 or Auto-Capo for comfortable fretting.',
        usedInSongIds: <String>[],
      ),
      ChordVoicing(
        symbol: 'Fm7',
        displayName: 'F Minor 7',
        isBarre: false,
        easyAlternative: null,
        frets: <int>[-1, -1, 1, 1, 1, 1],
        fingers: <int>[0, 0, 1, 1, 1, 1],
        baseFret: 1,
        beginnerTip:
            'Press only the bottom four strings on the 1st fret for a soft minor 7.',
        usedInSongIds: <String>[],
      ),
    ];

    for (final ChordVoicing chord in starterChords) {
      _chords[chord.symbol] = chord;
    }
  }

  void _seedSongs() {
    final List<({RawSongInput input, bool isFavorite, int? lastPlayedAt})>
        starterTracks =
        <({RawSongInput input, bool isFavorite, int? lastPlayedAt})>[
      (
        input: const RawSongInput(
          externalId: 'niki-lose',
          title: 'Lose',
          artist: 'NIKI',
          bpm: 74,
          tempoLabel: 'Slow',
          capoFret: 0,
          strummingPattern: 'D  D U  U D U',
          originalKey: 'C',
          chordproBody:
              '{start_of_verse}\n'
              '[C]Soft piano fades into the [F]night\n'
              '[Am]Holding steady while the tempo [G]slows\n'
              '{end_of_verse}\n'
              '{start_of_chorus}\n'
              '[C]I do not wanna [F]lose this gentle [Am]calm\n'
              '[F]Breathe and let the [G]open chords [C]ring\n'
              '{end_of_chorus}',
        ),
        isFavorite: false,
        lastPlayedAt: null,
      ),
      (
        input: const RawSongInput(
          externalId: 'niki-la-la-lost-you',
          title: 'La La Lost You',
          artist: 'NIKI',
          bpm: 78,
          tempoLabel: 'Slow',
          capoFret: 2,
          strummingPattern: 'D  D U  U D U',
          originalKey: 'C',
          chordproBody:
              '{comment: Verse 1}\n'
              "[C]While I'm on Sunset, are you [F]on the subway?\n"
              '[Am]Counting every streetlight down the [G]road\n'
              '{start_of_chorus}\n'
              '[C]La la lost you [F]in the evening glow\n'
              '[Am]Anchor Finger 1 before you [G]go\n'
              '{end_of_chorus}',
        ),
        isFavorite: true,
        lastPlayedAt: 1733120000000,
      ),
      (
        input: const RawSongInput(
          externalId: 'niki-did-you-like-her-in-the-morning',
          title: 'Did You Like Her in the Morning',
          artist: 'NIKI',
          bpm: 76,
          tempoLabel: 'Slow',
          capoFret: 1,
          strummingPattern: 'D  D U  U D U',
          originalKey: 'C',
          chordproBody:
              '{start_of_verse}\n'
              '[C]Quiet coffee on the window [Em]sill\n'
              '[F]Gentle morning light across the [G]strings\n'
              '{end_of_verse}\n'
              '{start_of_chorus}\n'
              '[Am]Did the quiet [F]linger in the [C]room?\n'
              '[Dm]Take your time between each [G]change\n'
              '{end_of_chorus}',
        ),
        isFavorite: false,
        lastPlayedAt: null,
      ),
      (
        input: const RawSongInput(
          externalId: 'niki-backburner',
          title: 'Backburner',
          artist: 'NIKI',
          bpm: 84,
          tempoLabel: 'Medium-Slow',
          capoFret: 0,
          strummingPattern: 'D  D U  U D U',
          originalKey: 'C',
          chordproBody:
              '{start_of_verse}\n'
              '[C]Late-night messages waiting on the [G]line\n'
              '[Am]Steady pulse keeps the rhythm [F]clean\n'
              '{end_of_verse}\n'
              '{start_of_chorus}\n'
              '[C]Sliding softly from [F]C to FMaj7\n'
              '[Am]Let the open [G]high string [C]shine\n'
              '{end_of_chorus}',
        ),
        isFavorite: false,
        lastPlayedAt: null,
      ),
      (
        input: const RawSongInput(
          externalId: 'taylor-swift-lover',
          title: 'Lover',
          artist: 'Taylor Swift',
          bpm: 69,
          tempoLabel: 'Slow',
          capoFret: 0,
          strummingPattern: 'D  D  D  U',
          originalKey: 'G',
          chordproBody:
              '{start_of_verse}\n'
              "[G]We could leave the [D]Christmas lights up 'til [C]January\n"
              '[G]This is our [D]place, we make the [C]rules\n'
              '{end_of_verse}\n'
              '{start_of_chorus}\n'
              '[G]Can I [D]go where you [C]go?\n'
              '[Em]Warm slow waltz in [D]six-eight [C]time\n'
              '{end_of_chorus}',
        ),
        isFavorite: true,
        lastPlayedAt: null,
      ),
      (
        input: const RawSongInput(
          externalId: 'taylor-swift-cardigan',
          title: 'Cardigan',
          artist: 'Taylor Swift',
          bpm: 65,
          tempoLabel: 'Slow',
          capoFret: 0,
          strummingPattern: 'D  D U  D U',
          originalKey: 'C',
          chordproBody:
              '{start_of_verse}\n'
              '[Dm]Vintage wool and [G]quiet rain out[C]side\n'
              '[Am]Unrushed strumming [F]keeps the melody [G]wide\n'
              '{end_of_verse}\n'
              '{start_of_chorus}\n'
              '[C]Open voicings [F]ringing warm and [Am]clear\n'
              '[Dm]Gentle thumb beat [G]holding steady [C]here\n'
              '{end_of_chorus}',
        ),
        isFavorite: false,
        lastPlayedAt: null,
      ),
      (
        input: const RawSongInput(
          externalId: 'taylor-swift-champagne-problems',
          title: 'Champagne Problems',
          artist: 'Taylor Swift',
          bpm: 86,
          tempoLabel: 'Medium-Slow',
          capoFret: 0,
          strummingPattern: 'D  D  D U',
          originalKey: 'C',
          chordproBody:
              '{start_of_verse}\n'
              '[C]Four-chord cycle [G]steady like a clock\n'
              '[Am]Down the staircase [F]slowly on the beat\n'
              '{end_of_verse}\n'
              '{start_of_chorus}\n'
              '[C]C to G to [G]Am to [Am]F\n'
              '[F]Easy Finger 1 stays [C]calm and [G]clean\n'
              '{end_of_chorus}',
        ),
        isFavorite: false,
        lastPlayedAt: null,
      ),
      (
        input: const RawSongInput(
          externalId: 'taylor-swift-all-too-well-acoustic',
          title: 'All Too Well (Acoustic)',
          artist: 'Taylor Swift',
          bpm: 74,
          tempoLabel: 'Slow',
          capoFret: 0,
          strummingPattern: 'D  D U  U D U',
          originalKey: 'C',
          chordproBody:
              '{start_of_verse}\n'
              '[C]Autumn leaves and [G]open acoustic air\n'
              '[Am]Four familiar [F]chords carry every [C]line\n'
              '{end_of_verse}\n'
              '{start_of_chorus}\n'
              '[C]Keep the wrist [G]loose on every [Am]downstroke\n'
              '[F]Land on the [G]one with an open [C]strum\n'
              '{end_of_chorus}',
        ),
        isFavorite: false,
        lastPlayedAt: null,
      ),
      (
        input: const RawSongInput(
          externalId: 'taylor-swift-invisible-string',
          title: 'Invisible String',
          artist: 'Taylor Swift',
          bpm: 82,
          tempoLabel: 'Slow',
          capoFret: 0,
          strummingPattern: 'D  U D  U',
          originalKey: 'G',
          chordproBody:
              '{start_of_verse}\n'
              '[G]Green was the color of the [D]grass\n'
              '[C]Light fingerpicking [Em]over open [D]strings\n'
              '{end_of_verse}\n'
              '{start_of_chorus}\n'
              '[G]One single thread of [D]gold\n'
              '[C]Tying every [D]chord change [G]home\n'
              '{end_of_chorus}',
        ),
        isFavorite: false,
        lastPlayedAt: null,
      ),
    ];

    for (final ({RawSongInput input, bool isFavorite, int? lastPlayedAt}) track
        in starterTracks) {
      final SongSummary saved = saveSongOffline(track.input);
      _songs[saved.id]!.summary = saved.copyWith(
        isCurated: true,
        isFavorite: track.isFavorite,
        lastPlayedAt: track.lastPlayedAt,
      );
    }
  }
}

class _ParsedChordPro {
  const _ParsedChordPro({
    required this.sections,
    required this.activeChords,
  });

  final List<SongSection> sections;
  final List<String> activeChords;
}
