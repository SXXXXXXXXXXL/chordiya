import 'package:flutter/foundation.dart';

/// Finger coordinate on a guitar fretboard (string 0 = Low E, 5 = High e).
@immutable
class AnchorDot {
  const AnchorDot({
    required this.stringIndex,
    required this.fret,
    required this.finger,
  });

  final int stringIndex;
  final int fret;
  final int finger;

  factory AnchorDot.fromJson(Map<String, dynamic> json) {
    return AnchorDot(
      stringIndex: (json['stringIndex'] as num).toInt(),
      fret: (json['fret'] as num).toInt(),
      finger: (json['finger'] as num).toInt(),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'stringIndex': stringIndex,
        'fret': fret,
        'finger': finger,
      };
}

/// Guitar chord voicing coordinates and beginner guidance.
@immutable
class ChordVoicing {
  const ChordVoicing({
    required this.symbol,
    required this.displayName,
    required this.isBarre,
    required this.easyAlternative,
    required this.frets,
    required this.fingers,
    required this.baseFret,
    required this.beginnerTip,
    required this.usedInSongIds,
  });

  final String symbol;
  final String displayName;
  final bool isBarre;
  final String? easyAlternative;
  final List<int> frets;
  final List<int> fingers;
  final int baseFret;
  final String beginnerTip;
  final List<String> usedInSongIds;

  factory ChordVoicing.fromJson(Map<String, dynamic> json) {
    return ChordVoicing(
      symbol: json['symbol'] as String,
      displayName: json['displayName'] as String,
      isBarre: json['isBarre'] as bool? ?? false,
      easyAlternative: json['easyAlternative'] as String?,
      frets: (json['frets'] as List<dynamic>)
          .map((dynamic e) => (e as num).toInt())
          .toList(growable: false),
      fingers: (json['fingers'] as List<dynamic>)
          .map((dynamic e) => (e as num).toInt())
          .toList(growable: false),
      baseFret: (json['baseFret'] as num?)?.toInt() ?? 1,
      beginnerTip: json['beginnerTip'] as String,
      usedInSongIds:
          (json['usedInSongIds'] as List<dynamic>? ?? const <dynamic>[])
              .cast<String>(),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'symbol': symbol,
        'displayName': displayName,
        'isBarre': isBarre,
        'easyAlternative': easyAlternative,
        'frets': frets,
        'fingers': fingers,
        'baseFret': baseFret,
        'beginnerTip': beginnerTip,
        'usedInSongIds': usedInSongIds,
      };
}

/// Bidirectional standard-vs-simplified chord pair for Tap-a-Chord comparison.
@immutable
class ChordComparisonPair {
  const ChordComparisonPair({
    required this.requestedSymbol,
    required this.hasComparisonPair,
    this.standard,
    this.simplified,
  });

  final String requestedSymbol;
  final bool hasComparisonPair;
  final ChordVoicing? standard;
  final ChordVoicing? simplified;

  factory ChordComparisonPair.fromJson(Map<String, dynamic> json) {
    return ChordComparisonPair(
      requestedSymbol: json['requestedSymbol'] as String,
      hasComparisonPair: json['hasComparisonPair'] as bool? ?? false,
      standard: json['standard'] is Map<String, dynamic>
          ? ChordVoicing.fromJson(json['standard'] as Map<String, dynamic>)
          : null,
      simplified: json['simplified'] is Map<String, dynamic>
          ? ChordVoicing.fromJson(json['simplified'] as Map<String, dynamic>)
          : null,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'requestedSymbol': requestedSymbol,
        'hasComparisonPair': hasComparisonPair,
        'standard': standard?.toJson(),
        'simplified': simplified?.toJson(),
      };
}

/// Smooth Switch Drill payload describing shared anchor fingers between two chords.
@immutable
class ChordTransition {
  const ChordTransition({
    required this.fromChord,
    required this.toChord,
    required this.anchorDots,
    required this.coachingTip,
    required this.recommendedBpm,
    this.fromVoicing,
    this.toVoicing,
    this.usedInSongIds = const <String>[],
    this.usedInSongTitles = const <String>[],
  });

  final String fromChord;
  final String toChord;
  final List<AnchorDot> anchorDots;
  final String coachingTip;
  final int recommendedBpm;
  final ChordVoicing? fromVoicing;
  final ChordVoicing? toVoicing;
  final List<String> usedInSongIds;
  final List<String> usedInSongTitles;

  factory ChordTransition.fromJson(Map<String, dynamic> json) {
    final List<dynamic> rawDots =
        json['anchorDots'] as List<dynamic>? ?? const <dynamic>[];
    return ChordTransition(
      fromChord: json['fromChord'] as String,
      toChord: json['toChord'] as String,
      anchorDots: rawDots
          .map((dynamic e) => AnchorDot.fromJson(e as Map<String, dynamic>))
          .toList(growable: false),
      coachingTip: json['coachingTip'] as String,
      recommendedBpm: (json['recommendedBpm'] as num).toInt(),
      fromVoicing: json['fromVoicing'] is Map<String, dynamic>
          ? ChordVoicing.fromJson(json['fromVoicing'] as Map<String, dynamic>)
          : null,
      toVoicing: json['toVoicing'] is Map<String, dynamic>
          ? ChordVoicing.fromJson(json['toVoicing'] as Map<String, dynamic>)
          : null,
      usedInSongIds:
          (json['usedInSongIds'] as List<dynamic>? ?? const <dynamic>[])
              .cast<String>(),
      usedInSongTitles:
          (json['usedInSongTitles'] as List<dynamic>? ?? const <dynamic>[])
              .cast<String>(),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'fromChord': fromChord,
        'toChord': toChord,
        'anchorDots':
            anchorDots.map((AnchorDot d) => d.toJson()).toList(growable: false),
        'coachingTip': coachingTip,
        'recommendedBpm': recommendedBpm,
        'fromVoicing': fromVoicing?.toJson(),
        'toVoicing': toVoicing?.toJson(),
        'usedInSongIds': usedInSongIds,
        'usedInSongTitles': usedInSongTitles,
      };
}
