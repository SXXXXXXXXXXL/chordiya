import 'package:flutter/foundation.dart';

/// Machine-readable error codes returned by [DiscoverApiClient].
enum DiscoverErrorCode {
  offline,
  timeout,
  rateLimited,
  notFound,
  invalidQuery,
  parseFailed,
  upstreamUnavailable,
}

/// Typed, user-safe exception thrown by [DiscoverApiClient].
class DiscoverApiException implements Exception {
  const DiscoverApiException({
    required this.code,
    required this.message,
  });

  final DiscoverErrorCode code;
  final String message;

  @override
  String toString() => 'DiscoverApiException($code): $message';
}

/// Utility guards to reject raw HTML, scripts, and unsafe payloads in Discover data.
abstract final class DiscoverSanitizer {
  static final RegExp _htmlTagPattern = RegExp(r'<\s*/?\s*[a-zA-Z!][^>]*>');
  static final RegExp _scriptPayloadPattern = RegExp(
    r'(?:<\s*script|</\s*script|javascript:|data:text/html|on(?:error|load|click)\s*=)',
    caseSensitive: false,
  );

  static const Map<String, String> easySubstitutions = <String, String>{
    'F': 'FMaj7',
    'Bm': 'Bm7',
    'B': 'B7',
    'F#m': 'F#m7',
    'Fm': 'Fm7',
  };

  static const Set<String> barreChords = <String>{
    'F',
    'Bm',
    'B',
    'F#m',
    'Fm',
    'C#m',
    'G#m',
    'Bb',
  };

  /// Returns true if [value] contains HTML tags or script/XSS payloads.
  static bool containsHtmlOrScript(String value) {
    return _htmlTagPattern.hasMatch(value) ||
        _scriptPayloadPattern.hasMatch(value);
  }

  /// Validates that [value] is a clean non-empty string with no HTML/script tags.
  static String requireCleanString(
    dynamic value,
    String fieldName, {
    bool allowEmpty = false,
  }) {
    if (value is! String) {
      throw FormatException('Expected string for $fieldName.');
    }
    final String trimmed = value.trim();
    if (!allowEmpty && trimmed.isEmpty) {
      throw FormatException('Field $fieldName must not be empty.');
    }
    if (containsHtmlOrScript(value)) {
      throw FormatException(
        'Rejected unsafe HTML or script content in $fieldName.',
      );
    }
    return trimmed;
  }

  /// Validates that [rawBody] is clean ChordPro text free of HTML/script tags.
  static String requireCleanChordPro(dynamic value, String fieldName) {
    if (value is! String) {
      throw FormatException('Expected string for $fieldName.');
    }
    if (value.trim().isEmpty) {
      throw FormatException('Field $fieldName must not be empty.');
    }
    if (containsHtmlOrScript(value)) {
      throw FormatException(
        'Rejected unsafe HTML or script content in $fieldName.',
      );
    }
    return value;
  }

  /// Returns the beginner-friendly simplified chord symbol when available.
  static String simplifyChord(String symbol) {
    return easySubstitutions[symbol] ?? symbol;
  }

  /// Returns true if [symbol] is a barre chord.
  static bool isBarreChord(String symbol) {
    return barreChords.contains(symbol);
  }
}

/// Single search result entry returned by the Discover proxy catalog.
@immutable
class DiscoverSearchResult {
  const DiscoverSearchResult({
    required this.externalId,
    required this.title,
    required this.artist,
    required this.bpm,
    required this.tempoLabel,
    required this.capoFret,
    required this.previewChords,
    required this.hasBarreChords,
    required this.easyModeReady,
    required this.verifiedClean,
  });

  final String externalId;
  final String title;
  final String artist;
  final int bpm;
  final String tempoLabel;
  final int capoFret;
  final List<String> previewChords;
  final bool hasBarreChords;
  final bool easyModeReady;
  final bool verifiedClean;

  /// Returns preview chords with barre chords simplified when [autoSimplify] is true.
  List<String> displayChords({required bool autoSimplify}) {
    if (!autoSimplify) {
      return previewChords;
    }
    final List<String> simplified = <String>[];
    final Set<String> seen = <String>{};
    for (final String chord in previewChords) {
      final String mapped = DiscoverSanitizer.simplifyChord(chord);
      if (seen.add(mapped)) {
        simplified.add(mapped);
      }
    }
    return List<String>.unmodifiable(simplified);
  }

  factory DiscoverSearchResult.fromJson(Map<String, dynamic> json) {
    final String externalId =
        DiscoverSanitizer.requireCleanString(json['externalId'], 'externalId');
    final String title =
        DiscoverSanitizer.requireCleanString(json['title'], 'title');
    final String artist =
        DiscoverSanitizer.requireCleanString(json['artist'], 'artist');

    final dynamic rawBpm = json['bpm'];
    if (rawBpm is! num || rawBpm.toInt() <= 0) {
      throw const FormatException('Field bpm must be a positive number.');
    }
    final int bpm = rawBpm.toInt();

    final String tempoLabel =
        DiscoverSanitizer.requireCleanString(json['tempoLabel'], 'tempoLabel');

    final dynamic rawCapo = json['capoFret'];
    int capoFret = 0;
    if (rawCapo != null) {
      if (rawCapo is! num) {
        throw const FormatException('Field capoFret must be a number.');
      }
      capoFret = rawCapo.toInt();
      if (capoFret < 0 || capoFret > 12) {
        throw const FormatException('Field capoFret must be between 0 and 12.');
      }
    }

    final dynamic rawChords = json['previewChords'];
    if (rawChords is! List<dynamic>) {
      throw const FormatException('Field previewChords must be a list.');
    }
    final List<String> previewChords = <String>[];
    for (final dynamic item in rawChords) {
      previewChords.add(
        DiscoverSanitizer.requireCleanString(item, 'previewChords[]'),
      );
    }

    final dynamic rawHasBarre = json['hasBarreChords'];
    if (rawHasBarre != null && rawHasBarre is! bool) {
      throw const FormatException('Field hasBarreChords must be a boolean.');
    }
    final bool hasBarreChords = rawHasBarre as bool? ??
        previewChords.any(DiscoverSanitizer.isBarreChord);

    final dynamic rawEasyReady = json['easyModeReady'];
    if (rawEasyReady != null && rawEasyReady is! bool) {
      throw const FormatException('Field easyModeReady must be a boolean.');
    }
    final bool easyModeReady = rawEasyReady as bool? ?? true;

    final dynamic rawVerified = json['verifiedClean'];
    if (rawVerified != null && rawVerified is! bool) {
      throw const FormatException('Field verifiedClean must be a boolean.');
    }
    final bool verifiedClean = rawVerified as bool? ?? true;

    return DiscoverSearchResult(
      externalId: externalId,
      title: title,
      artist: artist,
      bpm: bpm,
      tempoLabel: tempoLabel,
      capoFret: capoFret,
      previewChords: List<String>.unmodifiable(previewChords),
      hasBarreChords: hasBarreChords,
      easyModeReady: easyModeReady,
      verifiedClean: verifiedClean,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'externalId': externalId,
        'title': title,
        'artist': artist,
        'bpm': bpm,
        'tempoLabel': tempoLabel,
        'capoFret': capoFret,
        'previewChords': previewChords,
        'hasBarreChords': hasBarreChords,
        'easyModeReady': easyModeReady,
        'verifiedClean': verifiedClean,
      };
}

/// Response envelope returned by `/discover/search`.
@immutable
class DiscoverSearchResponse {
  const DiscoverSearchResponse({
    required this.results,
    required this.cached,
  });

  final List<DiscoverSearchResult> results;
  final bool cached;

  factory DiscoverSearchResponse.fromJson(Map<String, dynamic> json) {
    final dynamic rawResults = json['results'];
    if (rawResults is! List<dynamic>) {
      throw const FormatException('Field results must be a list.');
    }

    final List<DiscoverSearchResult> parsedResults = <DiscoverSearchResult>[];
    for (final dynamic item in rawResults) {
      if (item is! Map<String, dynamic>) {
        throw const FormatException('Each search result must be a JSON object.');
      }
      parsedResults.add(DiscoverSearchResult.fromJson(item));
    }

    final dynamic rawCached = json['cached'];
    if (rawCached != null && rawCached is! bool) {
      throw const FormatException('Field cached must be a boolean.');
    }

    return DiscoverSearchResponse(
      results: List<DiscoverSearchResult>.unmodifiable(parsedResults),
      cached: rawCached as bool? ?? false,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'results': results
            .map((DiscoverSearchResult r) => r.toJson())
            .toList(growable: false),
        'cached': cached,
      };
}
