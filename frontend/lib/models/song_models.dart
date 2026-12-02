import 'package:flutter/foundation.dart';

/// Lightweight song metadata item returned for Songbook list and Continue Playing.
@immutable
class SongSummary {
  const SongSummary({
    required this.id,
    required this.title,
    required this.artist,
    required this.bpm,
    required this.tempoLabel,
    required this.capoFret,
    required this.strummingPattern,
    required this.originalKey,
    required this.uniqueChords,
    required this.isCurated,
    required this.isFavorite,
    required this.lastScrollSpeed,
    this.lastPlayedAt,
  });

  final String id;
  final String title;
  final String artist;
  final int bpm;
  final String tempoLabel;
  final int capoFret;
  final String strummingPattern;
  final String originalKey;
  final List<String> uniqueChords;
  final bool isCurated;
  final bool isFavorite;
  final double lastScrollSpeed;
  final int? lastPlayedAt;

  static const Set<String> _openComfortChords = <String>{
    'C',
    'G',
    'Am',
    'Em',
    'D',
    'Dm',
    'A',
    'E',
    'FMaj7',
    'Bm7',
    'B7',
    'F#m7',
    'Fm7',
    'F',
    'Bm',
    'B',
    'F#m',
    'Fm',
  };

  /// Returns true when every chord in the song maps to an easy/no-barre voicing.
  bool get isEasyNoBarre =>
      uniqueChords.every(_openComfortChords.contains);

  SongSummary copyWith({
    String? id,
    String? title,
    String? artist,
    int? bpm,
    String? tempoLabel,
    int? capoFret,
    String? strummingPattern,
    String? originalKey,
    List<String>? uniqueChords,
    bool? isCurated,
    bool? isFavorite,
    double? lastScrollSpeed,
    int? lastPlayedAt,
  }) {
    return SongSummary(
      id: id ?? this.id,
      title: title ?? this.title,
      artist: artist ?? this.artist,
      bpm: bpm ?? this.bpm,
      tempoLabel: tempoLabel ?? this.tempoLabel,
      capoFret: capoFret ?? this.capoFret,
      strummingPattern: strummingPattern ?? this.strummingPattern,
      originalKey: originalKey ?? this.originalKey,
      uniqueChords: uniqueChords ?? this.uniqueChords,
      isCurated: isCurated ?? this.isCurated,
      isFavorite: isFavorite ?? this.isFavorite,
      lastScrollSpeed: lastScrollSpeed ?? this.lastScrollSpeed,
      lastPlayedAt: lastPlayedAt ?? this.lastPlayedAt,
    );
  }

  factory SongSummary.fromJson(Map<String, dynamic> json) {
    return SongSummary(
      id: json['id'] as String,
      title: json['title'] as String,
      artist: json['artist'] as String,
      bpm: (json['bpm'] as num).toInt(),
      tempoLabel: json['tempoLabel'] as String,
      capoFret: (json['capoFret'] as num).toInt(),
      strummingPattern: json['strummingPattern'] as String,
      originalKey: json['originalKey'] as String,
      uniqueChords: (json['uniqueChords'] as List<dynamic>).cast<String>(),
      isCurated: json['isCurated'] as bool? ?? false,
      isFavorite: json['isFavorite'] as bool? ?? false,
      lastScrollSpeed: (json['lastScrollSpeed'] as num?)?.toDouble() ?? 0.8,
      lastPlayedAt: (json['lastPlayedAt'] as num?)?.toInt(),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'id': id,
        'title': title,
        'artist': artist,
        'bpm': bpm,
        'tempoLabel': tempoLabel,
        'capoFret': capoFret,
        'strummingPattern': strummingPattern,
        'originalKey': originalKey,
        'uniqueChords': uniqueChords,
        'isCurated': isCurated,
        'isFavorite': isFavorite,
        'lastScrollSpeed': lastScrollSpeed,
        'lastPlayedAt': lastPlayedAt,
      };
}

/// Positioned chord token aligned by character offset above a lyric line.
@immutable
class ChordToken {
  const ChordToken({
    required this.symbol,
    required this.originalSymbol,
    required this.charIndex,
    required this.wasSimplified,
  });

  final String symbol;
  final String originalSymbol;
  final int charIndex;
  final bool wasSimplified;

  factory ChordToken.fromJson(Map<String, dynamic> json) {
    return ChordToken(
      symbol: json['symbol'] as String,
      originalSymbol: json['originalSymbol'] as String,
      charIndex: (json['charIndex'] as num).toInt(),
      wasSimplified: json['wasSimplified'] as bool? ?? false,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'symbol': symbol,
        'originalSymbol': originalSymbol,
        'charIndex': charIndex,
        'wasSimplified': wasSimplified,
      };
}

/// Single line of lyrics paired with its anchored chord tokens.
@immutable
class LyricLine {
  const LyricLine({
    required this.lyrics,
    required this.chords,
  });

  final String lyrics;
  final List<ChordToken> chords;

  factory LyricLine.fromJson(Map<String, dynamic> json) {
    final List<dynamic> rawChords =
        json['chords'] as List<dynamic>? ?? const <dynamic>[];
    return LyricLine(
      lyrics: json['lyrics'] as String? ?? '',
      chords: rawChords
          .map((dynamic e) => ChordToken.fromJson(e as Map<String, dynamic>))
          .toList(growable: false),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'lyrics': lyrics,
        'chords': chords.map((ChordToken c) => c.toJson()).toList(growable: false),
      };
}

/// Named song section (e.g. Verse 1, Chorus, Bridge).
@immutable
class SongSection {
  const SongSection({
    required this.label,
    required this.lines,
  });

  final String label;
  final List<LyricLine> lines;

  factory SongSection.fromJson(Map<String, dynamic> json) {
    final List<dynamic> rawLines =
        json['lines'] as List<dynamic>? ?? const <dynamic>[];
    return SongSection(
      label: json['label'] as String? ?? '',
      lines: rawLines
          .map((dynamic e) => LyricLine.fromJson(e as Map<String, dynamic>))
          .toList(growable: false),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'label': label,
        'lines': lines.map((LyricLine l) => l.toJson()).toList(growable: false),
      };
}

/// Complete parsed song returned by the local repository for the Song Player.
@immutable
class SongDetail {
  const SongDetail({
    required this.id,
    required this.title,
    required this.artist,
    required this.bpm,
    required this.tempoLabel,
    required this.capoFret,
    required this.strummingPattern,
    required this.originalKey,
    required this.isFavorite,
    required this.lastScrollSpeed,
    required this.activeChords,
    required this.sections,
  });

  final String id;
  final String title;
  final String artist;
  final int bpm;
  final String tempoLabel;
  final int capoFret;
  final String strummingPattern;
  final String originalKey;
  final bool isFavorite;
  final double lastScrollSpeed;
  final List<String> activeChords;
  final List<SongSection> sections;

  factory SongDetail.fromJson(Map<String, dynamic> json) {
    final List<dynamic> rawSections =
        json['sections'] as List<dynamic>? ?? const <dynamic>[];
    return SongDetail(
      id: json['id'] as String,
      title: json['title'] as String,
      artist: json['artist'] as String,
      bpm: (json['bpm'] as num).toInt(),
      tempoLabel: json['tempoLabel'] as String,
      capoFret: (json['capoFret'] as num).toInt(),
      strummingPattern: json['strummingPattern'] as String,
      originalKey: json['originalKey'] as String,
      isFavorite: json['isFavorite'] as bool? ?? false,
      lastScrollSpeed: (json['lastScrollSpeed'] as num?)?.toDouble() ?? 0.8,
      activeChords: (json['activeChords'] as List<dynamic>).cast<String>(),
      sections: rawSections
          .map((dynamic e) => SongSection.fromJson(e as Map<String, dynamic>))
          .toList(growable: false),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'id': id,
        'title': title,
        'artist': artist,
        'bpm': bpm,
        'tempoLabel': tempoLabel,
        'capoFret': capoFret,
        'strummingPattern': strummingPattern,
        'originalKey': originalKey,
        'isFavorite': isFavorite,
        'lastScrollSpeed': lastScrollSpeed,
        'activeChords': activeChords,
        'sections': sections
            .map((SongSection s) => s.toJson())
            .toList(growable: false),
      };
}

/// Normalized ChordPro song payload used when saving songs offline.
@immutable
class RawSongInput {
  const RawSongInput({
    required this.externalId,
    required this.title,
    required this.artist,
    required this.bpm,
    required this.tempoLabel,
    required this.capoFret,
    required this.strummingPattern,
    required this.originalKey,
    required this.chordproBody,
  });

  final String externalId;
  final String title;
  final String artist;
  final int bpm;
  final String tempoLabel;
  final int capoFret;
  final String strummingPattern;
  final String originalKey;
  final String chordproBody;

  factory RawSongInput.fromJson(Map<String, dynamic> json) {
    return RawSongInput(
      externalId: json['externalId'] as String,
      title: json['title'] as String,
      artist: json['artist'] as String,
      bpm: (json['bpm'] as num).toInt(),
      tempoLabel: json['tempoLabel'] as String,
      capoFret: (json['capoFret'] as num).toInt(),
      strummingPattern: json['strummingPattern'] as String,
      originalKey: json['originalKey'] as String,
      chordproBody: json['chordproBody'] as String,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'externalId': externalId,
        'title': title,
        'artist': artist,
        'bpm': bpm,
        'tempoLabel': tempoLabel,
        'capoFret': capoFret,
        'strummingPattern': strummingPattern,
        'originalKey': originalKey,
        'chordproBody': chordproBody,
      };
}
