import 'dart:async';
import 'dart:convert';
import 'dart:io';

import '../models/models.dart';

/// Raw HTTP response payload returned by [DiscoverHttpTransport].
class DiscoverHttpResponse {
  const DiscoverHttpResponse({
    required this.statusCode,
    required this.body,
    this.contentType,
  });

  final int statusCode;
  final String body;
  final String? contentType;
}

/// Injectable HTTP transport callback for deterministic tests.
typedef DiscoverHttpTransport = Future<DiscoverHttpResponse> Function(
  Uri uri,
  Duration timeout,
);

/// Stateless JSON client for the HE KETIYAMA External Discover Proxy API.
///
/// Validates all responses against strict JSON schemas, rejects any raw HTML or
/// script tags, and handles offline/timeout errors cleanly without uncaught
/// exceptions. Supports an optional curated offline-safe fallback catalog.
class DiscoverApiClient {
  DiscoverApiClient({
    String? baseUrl,
    this.timeout = const Duration(seconds: 4),
    this.enableLocalFallback = false,
    this.offlineOnly = false,
    DiscoverHttpTransport? transport,
  })  : baseUrl = _normalizeBaseUrl(baseUrl ?? defaultBaseUrl),
        _transport = transport ?? _defaultHttpTransport;

  /// Creates an offline-only client backed by the curated local fallback catalog.
  const DiscoverApiClient.offlineFallback({
    this.timeout = const Duration(seconds: 4),
  })  : baseUrl = defaultBaseUrl,
        enableLocalFallback = true,
        offlineOnly = true,
        _transport = _defaultHttpTransport;

  static const String defaultBaseUrl = String.fromEnvironment(
    'DISCOVER_API_BASE_URL',
    defaultValue: 'http://localhost:8080/api/v1',
  );

  final String baseUrl;
  final Duration timeout;
  final bool enableLocalFallback;
  final bool offlineOnly;
  final DiscoverHttpTransport _transport;

  static String _normalizeBaseUrl(String raw) {
    final String trimmed = raw.trim();
    if (trimmed.endsWith('/')) {
      return trimmed.substring(0, trimmed.length - 1);
    }
    return trimmed;
  }

  /// Searches the external proxy catalog (or curated local fallback if enabled).
  Future<DiscoverSearchResponse> searchSongs({
    required String query,
    bool slowOnly = false,
    int limit = 15,
  }) async {
    final String trimmed = query.trim();
    if (trimmed.length < 2) {
      throw const DiscoverApiException(
        code: DiscoverErrorCode.invalidQuery,
        message: 'Enter at least 2 characters to search.',
      );
    }
    if (DiscoverSanitizer.containsHtmlOrScript(trimmed)) {
      throw const DiscoverApiException(
        code: DiscoverErrorCode.invalidQuery,
        message: 'Search query contains unsupported characters.',
      );
    }

    final int clampedLimit = limit.clamp(1, 30);

    if (offlineOnly) {
      return _searchLocalCatalog(
        query: trimmed,
        slowOnly: slowOnly,
        limit: clampedLimit,
      );
    }

    final Uri uri = Uri.parse('$baseUrl/discover/search').replace(
      queryParameters: <String, String>{
        'q': trimmed,
        'slowOnly': slowOnly.toString(),
        'limit': clampedLimit.toString(),
      },
    );

    try {
      final DiscoverHttpResponse response = await _transport(uri, timeout);
      _guardHtmlResponse(response);

      if (response.statusCode >= 200 && response.statusCode < 300) {
        final Map<String, dynamic> json = _decodeJsonMap(response.body);
        return DiscoverSearchResponse.fromJson(json);
      }

      throw _parseErrorEnvelope(response.statusCode, response.body);
    } on DiscoverApiException catch (e) {
      if (enableLocalFallback && _isNetworkFailureCode(e.code)) {
        return _searchLocalCatalog(
          query: trimmed,
          slowOnly: slowOnly,
          limit: clampedLimit,
        );
      }
      rethrow;
    } on TimeoutException {
      if (enableLocalFallback) {
        return _searchLocalCatalog(
          query: trimmed,
          slowOnly: slowOnly,
          limit: clampedLimit,
        );
      }
      throw const DiscoverApiException(
        code: DiscoverErrorCode.timeout,
        message: 'Catalog search timed out. Please try again.',
      );
    } on SocketException {
      if (enableLocalFallback) {
        return _searchLocalCatalog(
          query: trimmed,
          slowOnly: slowOnly,
          limit: clampedLimit,
        );
      }
      throw const DiscoverApiException(
        code: DiscoverErrorCode.offline,
        message: "You're offline — your saved Songbook still works with zero delay.",
      );
    } on HandshakeException {
      if (enableLocalFallback) {
        return _searchLocalCatalog(
          query: trimmed,
          slowOnly: slowOnly,
          limit: clampedLimit,
        );
      }
      throw const DiscoverApiException(
        code: DiscoverErrorCode.offline,
        message: "You're offline — your saved Songbook still works with zero delay.",
      );
    } on HttpException {
      if (enableLocalFallback) {
        return _searchLocalCatalog(
          query: trimmed,
          slowOnly: slowOnly,
          limit: clampedLimit,
        );
      }
      throw const DiscoverApiException(
        code: DiscoverErrorCode.offline,
        message: "You're offline — your saved Songbook still works with zero delay.",
      );
    } on FormatException {
      throw const DiscoverApiException(
        code: DiscoverErrorCode.parseFailed,
        message: 'Catalog response could not be validated safely.',
      );
    } catch (_) {
      if (enableLocalFallback) {
        return _searchLocalCatalog(
          query: trimmed,
          slowOnly: slowOnly,
          limit: clampedLimit,
        );
      }
      throw const DiscoverApiException(
        code: DiscoverErrorCode.offline,
        message: "You're offline — your saved Songbook still works with zero delay.",
      );
    }
  }

  /// Fetches a normalized [RawSongInput] ready for `saveSongOffline`.
  Future<RawSongInput> fetchSong(
    String externalId, {
    bool simplify = true,
  }) async {
    final String trimmedId = externalId.trim();
    if (trimmedId.isEmpty || DiscoverSanitizer.containsHtmlOrScript(trimmedId)) {
      throw const DiscoverApiException(
        code: DiscoverErrorCode.invalidQuery,
        message: 'Invalid song identifier.',
      );
    }

    if (offlineOnly) {
      return _fetchFromLocalCatalog(trimmedId);
    }

    final String encodedId = Uri.encodeComponent(trimmedId);
    final Uri uri = Uri.parse('$baseUrl/discover/songs/$encodedId').replace(
      queryParameters: <String, String>{
        'simplify': simplify.toString(),
      },
    );

    try {
      final DiscoverHttpResponse response = await _transport(uri, timeout);
      _guardHtmlResponse(response);

      if (response.statusCode >= 200 && response.statusCode < 300) {
        final Map<String, dynamic> json = _decodeJsonMap(response.body);
        return _parseValidatedRawSong(json);
      }

      throw _parseErrorEnvelope(response.statusCode, response.body);
    } on DiscoverApiException catch (e) {
      if (enableLocalFallback && _isNetworkFailureCode(e.code)) {
        return _fetchFromLocalCatalog(trimmedId);
      }
      rethrow;
    } on TimeoutException {
      if (enableLocalFallback) {
        return _fetchFromLocalCatalog(trimmedId);
      }
      throw const DiscoverApiException(
        code: DiscoverErrorCode.timeout,
        message: 'Fetching song timed out. Please try again.',
      );
    } on SocketException {
      if (enableLocalFallback) {
        return _fetchFromLocalCatalog(trimmedId);
      }
      throw const DiscoverApiException(
        code: DiscoverErrorCode.offline,
        message: "You're offline — your saved Songbook still works with zero delay.",
      );
    } on HandshakeException {
      if (enableLocalFallback) {
        return _fetchFromLocalCatalog(trimmedId);
      }
      throw const DiscoverApiException(
        code: DiscoverErrorCode.offline,
        message: "You're offline — your saved Songbook still works with zero delay.",
      );
    } on HttpException {
      if (enableLocalFallback) {
        return _fetchFromLocalCatalog(trimmedId);
      }
      throw const DiscoverApiException(
        code: DiscoverErrorCode.offline,
        message: "You're offline — your saved Songbook still works with zero delay.",
      );
    } on FormatException {
      throw const DiscoverApiException(
        code: DiscoverErrorCode.parseFailed,
        message: 'Song payload could not be validated safely.',
      );
    } catch (_) {
      if (enableLocalFallback) {
        return _fetchFromLocalCatalog(trimmedId);
      }
      throw const DiscoverApiException(
        code: DiscoverErrorCode.offline,
        message: "You're offline — your saved Songbook still works with zero delay.",
      );
    }
  }

  static bool _isNetworkFailureCode(DiscoverErrorCode code) {
    return code == DiscoverErrorCode.offline ||
        code == DiscoverErrorCode.timeout ||
        code == DiscoverErrorCode.upstreamUnavailable;
  }

  static void _guardHtmlResponse(DiscoverHttpResponse response) {
    final String ct = (response.contentType ?? '').toLowerCase();
    if (ct.contains('text/html') || ct.contains('application/xhtml')) {
      throw const DiscoverApiException(
        code: DiscoverErrorCode.parseFailed,
        message: 'Rejected non-JSON HTML response from catalog.',
      );
    }
    final String trimmed = response.body.trimLeft();
    if (trimmed.startsWith('<') ||
        DiscoverSanitizer.containsHtmlOrScript(response.body)) {
      throw const DiscoverApiException(
        code: DiscoverErrorCode.parseFailed,
        message: 'Rejected unsafe HTML or script content from catalog.',
      );
    }
  }

  static Map<String, dynamic> _decodeJsonMap(String body) {
    final dynamic decoded = jsonDecode(body);
    if (decoded is! Map<String, dynamic>) {
      throw const FormatException('Expected top-level JSON object.');
    }
    return decoded;
  }

  static RawSongInput _parseValidatedRawSong(Map<String, dynamic> json) {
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
    if (rawCapo is! num) {
      throw const FormatException('Field capoFret must be a number.');
    }
    final int capoFret = rawCapo.toInt();
    if (capoFret < 0 || capoFret > 12) {
      throw const FormatException('Field capoFret must be between 0 and 12.');
    }

    final String strummingPattern = DiscoverSanitizer.requireCleanString(
      json['strummingPattern'],
      'strummingPattern',
    );
    final String originalKey =
        DiscoverSanitizer.requireCleanString(json['originalKey'], 'originalKey');
    final String chordproBody = DiscoverSanitizer.requireCleanChordPro(
      json['chordproBody'],
      'chordproBody',
    );

    return RawSongInput(
      externalId: externalId,
      title: title,
      artist: artist,
      bpm: bpm,
      tempoLabel: tempoLabel,
      capoFret: capoFret,
      strummingPattern: strummingPattern,
      originalKey: originalKey,
      chordproBody: chordproBody,
    );
  }

  static DiscoverApiException _parseErrorEnvelope(int statusCode, String body) {
    String? apiCode;
    String? apiMessage;

    if (body.trim().isNotEmpty) {
      try {
        final dynamic decoded = jsonDecode(body);
        if (decoded is Map<String, dynamic>) {
          final dynamic err = decoded['error'];
          if (err is Map<String, dynamic>) {
            final dynamic rawCode = err['code'];
            final dynamic rawMsg = err['message'];
            if (rawCode is String) {
              apiCode = rawCode.trim().toUpperCase();
            }
            if (rawMsg is String &&
                !DiscoverSanitizer.containsHtmlOrScript(rawMsg)) {
              apiMessage = rawMsg.trim();
            }
          }
        }
      } catch (_) {
        // Ignore malformed error body and fall back to HTTP status code mapping.
      }
    }

    final DiscoverErrorCode code = switch (apiCode) {
      'NOT_FOUND' => DiscoverErrorCode.notFound,
      'RATE_LIMITED' => DiscoverErrorCode.rateLimited,
      'PARSE_FAILED' => DiscoverErrorCode.parseFailed,
      'INVALID_QUERY' => DiscoverErrorCode.invalidQuery,
      'UPSTREAM_UNAVAILABLE' => DiscoverErrorCode.upstreamUnavailable,
      _ => switch (statusCode) {
          400 => DiscoverErrorCode.invalidQuery,
          404 => DiscoverErrorCode.notFound,
          429 => DiscoverErrorCode.rateLimited,
          502 || 503 || 504 => DiscoverErrorCode.upstreamUnavailable,
          _ => DiscoverErrorCode.upstreamUnavailable,
        },
    };

    final String fallbackMessage = switch (code) {
      DiscoverErrorCode.notFound => 'Song not found in catalog.',
      DiscoverErrorCode.rateLimited =>
        'Too many searches right now. Please pause a moment.',
      DiscoverErrorCode.parseFailed =>
        'Catalog response could not be validated safely.',
      DiscoverErrorCode.invalidQuery =>
        'Enter at least 2 characters to search.',
      DiscoverErrorCode.upstreamUnavailable =>
        'Catalog service is temporarily unavailable.',
      DiscoverErrorCode.timeout => 'Catalog request timed out.',
      DiscoverErrorCode.offline =>
        "You're offline — your saved Songbook still works with zero delay.",
    };

    return DiscoverApiException(
      code: code,
      message: (apiMessage != null && apiMessage.isNotEmpty)
          ? apiMessage
          : fallbackMessage,
    );
  }

  static Future<DiscoverHttpResponse> _defaultHttpTransport(
    Uri uri,
    Duration timeout,
  ) async {
    final HttpClient client = HttpClient()..connectionTimeout = timeout;
    try {
      final HttpClientRequest request =
          await client.getUrl(uri).timeout(timeout);
      request.headers.set(HttpHeaders.acceptHeader, 'application/json');
      final HttpClientResponse response =
          await request.close().timeout(timeout);
      final String body =
          await utf8.decodeStream(response).timeout(timeout);
      return DiscoverHttpResponse(
        statusCode: response.statusCode,
        body: body,
        contentType: response.headers.contentType?.mimeType,
      );
    } finally {
      client.close(force: true);
    }
  }

  DiscoverSearchResponse _searchLocalCatalog({
    required String query,
    required bool slowOnly,
    required int limit,
  }) {
    final String q = query.toLowerCase();
    final List<DiscoverSearchResult> matches = <DiscoverSearchResult>[];

    for (final _FallbackCatalogEntry entry in _curatedCatalog) {
      if (slowOnly && entry.result.tempoLabel.toLowerCase() != 'slow') {
        continue;
      }
      final bool titleHit = entry.result.title.toLowerCase().contains(q);
      final bool artistHit = entry.result.artist.toLowerCase().contains(q);
      final bool chordHit = entry.result.previewChords.any(
        (String c) => c.toLowerCase() == q,
      );
      if (titleHit || artistHit || chordHit) {
        matches.add(entry.result);
      }
      if (matches.length >= limit) {
        break;
      }
    }

    return DiscoverSearchResponse(
      results: List<DiscoverSearchResult>.unmodifiable(matches),
      cached: true,
    );
  }

  RawSongInput _fetchFromLocalCatalog(String externalId) {
    for (final _FallbackCatalogEntry entry in _curatedCatalog) {
      if (entry.result.externalId == externalId) {
        return entry.rawSong;
      }
    }
    throw const DiscoverApiException(
      code: DiscoverErrorCode.notFound,
      message: 'Song not found in offline preview catalog.',
    );
  }

  static const List<_FallbackCatalogEntry> _curatedCatalog =
      <_FallbackCatalogEntry>[
    _FallbackCatalogEntry(
      result: DiscoverSearchResult(
        externalId: 'src_ts_lover_01',
        title: 'Lover',
        artist: 'Taylor Swift',
        bpm: 69,
        tempoLabel: 'Slow',
        capoFret: 0,
        previewChords: <String>['G', 'D', 'C', 'Em'],
        hasBarreChords: false,
        easyModeReady: true,
        verifiedClean: true,
      ),
      rawSong: RawSongInput(
        externalId: 'src_ts_lover_01',
        title: 'Lover',
        artist: 'Taylor Swift',
        bpm: 69,
        tempoLabel: 'Slow',
        capoFret: 0,
        strummingPattern: 'D  D  D  U',
        originalKey: 'G',
        chordproBody: '{start_of_verse}\n'
            "[G]We could leave the [D]Christmas lights up 'til [C]January\n"
            '[G]This is our [D]place, we make the [C]rules\n'
            '{end_of_verse}\n'
            '{start_of_chorus}\n'
            '[G]Can I [D]go where you [C]go?\n'
            '[Em]Warm slow waltz in [D]six-eight [C]time\n'
            '{end_of_chorus}',
      ),
    ),
    _FallbackCatalogEntry(
      result: DiscoverSearchResult(
        externalId: 'src_ts_cardigan_01',
        title: 'Cardigan',
        artist: 'Taylor Swift',
        bpm: 65,
        tempoLabel: 'Slow',
        capoFret: 0,
        previewChords: <String>['Dm', 'G', 'C', 'Am', 'F'],
        hasBarreChords: true,
        easyModeReady: true,
        verifiedClean: true,
      ),
      rawSong: RawSongInput(
        externalId: 'src_ts_cardigan_01',
        title: 'Cardigan',
        artist: 'Taylor Swift',
        bpm: 65,
        tempoLabel: 'Slow',
        capoFret: 0,
        strummingPattern: 'D  D U  D U',
        originalKey: 'C',
        chordproBody: '{start_of_verse}\n'
            '[Dm]Vintage wool and [G]quiet rain out[C]side\n'
            '[Am]Unrushed strumming [F]keeps the melody [G]wide\n'
            '{end_of_verse}\n'
            '{start_of_chorus}\n'
            '[C]Open voicings [F]ringing warm and [Am]clear\n'
            '[Dm]Gentle thumb beat [G]holding steady [C]here\n'
            '{end_of_chorus}',
      ),
    ),
    _FallbackCatalogEntry(
      result: DiscoverSearchResult(
        externalId: 'src_ts_all_too_well_01',
        title: 'All Too Well (Acoustic)',
        artist: 'Taylor Swift',
        bpm: 74,
        tempoLabel: 'Slow',
        capoFret: 0,
        previewChords: <String>['C', 'G', 'Am', 'F'],
        hasBarreChords: true,
        easyModeReady: true,
        verifiedClean: true,
      ),
      rawSong: RawSongInput(
        externalId: 'src_ts_all_too_well_01',
        title: 'All Too Well (Acoustic)',
        artist: 'Taylor Swift',
        bpm: 74,
        tempoLabel: 'Slow',
        capoFret: 0,
        strummingPattern: 'D  D U  U D U',
        originalKey: 'C',
        chordproBody: '{start_of_verse}\n'
            '[C]Autumn leaves and [G]open acoustic air\n'
            '[Am]Four familiar [F]chords carry every [C]line\n'
            '{end_of_verse}\n'
            '{start_of_chorus}\n'
            '[C]Keep the wrist [G]loose on every [Am]downstroke\n'
            '[F]Land on the [G]one with an open [C]strum\n'
            '{end_of_chorus}',
      ),
    ),
    _FallbackCatalogEntry(
      result: DiscoverSearchResult(
        externalId: 'src_ts_betty_01',
        title: 'Betty',
        artist: 'Taylor Swift',
        bpm: 96,
        tempoLabel: 'Moderate',
        capoFret: 0,
        previewChords: <String>['C', 'G', 'Am', 'F', 'Dm'],
        hasBarreChords: true,
        easyModeReady: true,
        verifiedClean: true,
      ),
      rawSong: RawSongInput(
        externalId: 'src_ts_betty_01',
        title: 'Betty',
        artist: 'Taylor Swift',
        bpm: 96,
        tempoLabel: 'Moderate',
        capoFret: 0,
        strummingPattern: 'D  D U  U D U',
        originalKey: 'C',
        chordproBody: '{start_of_verse}\n'
            '[C]Betty I would not [G]make assumptions\n'
            '[Am]About why you switched your [F]homeroom\n'
            '{end_of_verse}\n'
            '{start_of_chorus}\n'
            '[C]If I showed up [G]at your party\n'
            '[Am]Would you have me [F]would you want [C]me?\n'
            '{end_of_chorus}',
      ),
    ),
    _FallbackCatalogEntry(
      result: DiscoverSearchResult(
        externalId: 'src_ts_august_01',
        title: 'august',
        artist: 'Taylor Swift',
        bpm: 89,
        tempoLabel: 'Medium-Slow',
        capoFret: 0,
        previewChords: <String>['F', 'C', 'G', 'Am'],
        hasBarreChords: true,
        easyModeReady: true,
        verifiedClean: true,
      ),
      rawSong: RawSongInput(
        externalId: 'src_ts_august_01',
        title: 'august',
        artist: 'Taylor Swift',
        bpm: 89,
        tempoLabel: 'Medium-Slow',
        capoFret: 0,
        strummingPattern: 'D  D U  U D U',
        originalKey: 'C',
        chordproBody: '{start_of_verse}\n'
            '[F]Salt air and the [C]rust on your door\n'
            '[G]I never needed [Am]anything more\n'
            '{end_of_verse}\n'
            '{start_of_chorus}\n'
            '[F]August slipped away [C]into a moment in time\n'
            '[G]Cause it was never [Am]mine\n'
            '{end_of_chorus}',
      ),
    ),
    _FallbackCatalogEntry(
      result: DiscoverSearchResult(
        externalId: 'src_niki_oceans_engines_01',
        title: 'Oceans & Engines',
        artist: 'NIKI',
        bpm: 72,
        tempoLabel: 'Slow',
        capoFret: 2,
        previewChords: <String>['C', 'G', 'Am', 'F'],
        hasBarreChords: true,
        easyModeReady: true,
        verifiedClean: true,
      ),
      rawSong: RawSongInput(
        externalId: 'src_niki_oceans_engines_01',
        title: 'Oceans & Engines',
        artist: 'NIKI',
        bpm: 72,
        tempoLabel: 'Slow',
        capoFret: 2,
        strummingPattern: 'D  D U  U D U',
        originalKey: 'C',
        chordproBody: '{start_of_verse}\n'
            '[C]Saturday sunset we [G]drive by the sea\n'
            '[Am]Quiet reflection in [F]open-string key\n'
            '{end_of_verse}\n'
            '{start_of_chorus}\n'
            '[C]Oceans and engines [G]carry the sound\n'
            '[Am]Easy transitions keep [F]both hands [C]grounded\n'
            '{end_of_chorus}',
      ),
    ),
    _FallbackCatalogEntry(
      result: DiscoverSearchResult(
        externalId: 'src_niki_every_summertime_01',
        title: 'Every Summertime',
        artist: 'NIKI',
        bpm: 88,
        tempoLabel: 'Medium-Slow',
        capoFret: 0,
        previewChords: <String>['C', 'Am', 'F', 'G'],
        hasBarreChords: true,
        easyModeReady: true,
        verifiedClean: true,
      ),
      rawSong: RawSongInput(
        externalId: 'src_niki_every_summertime_01',
        title: 'Every Summertime',
        artist: 'NIKI',
        bpm: 88,
        tempoLabel: 'Medium-Slow',
        capoFret: 0,
        strummingPattern: 'D  D U  U D U',
        originalKey: 'C',
        chordproBody: '{start_of_verse}\n'
            '[C]Eighteen when we drove [Am]into the breeze\n'
            '[F]Warm golden light through the [G]neighborhood trees\n'
            '{end_of_verse}\n'
            '{start_of_chorus}\n'
            '[C]Baby I would give up [Am]everything to see\n'
            '[F]Every summertime [G]ringing [C]clean\n'
            '{end_of_chorus}',
      ),
    ),
    _FallbackCatalogEntry(
      result: DiscoverSearchResult(
        externalId: 'src_niki_la_la_lost_you_01',
        title: 'La La Lost You',
        artist: 'NIKI',
        bpm: 78,
        tempoLabel: 'Slow',
        capoFret: 2,
        previewChords: <String>['C', 'F', 'Am', 'G'],
        hasBarreChords: true,
        easyModeReady: true,
        verifiedClean: true,
      ),
      rawSong: RawSongInput(
        externalId: 'src_niki_la_la_lost_you_01',
        title: 'La La Lost You',
        artist: 'NIKI',
        bpm: 78,
        tempoLabel: 'Slow',
        capoFret: 2,
        strummingPattern: 'D  D U  U D U',
        originalKey: 'C',
        chordproBody: '{comment: Verse 1}\n'
            "[C]While I'm on Sunset, are you [F]on the subway?\n"
            '[Am]Counting every streetlight down the [G]road\n'
            '{start_of_chorus}\n'
            '[C]La la lost you [F]in the evening glow\n'
            '[Am]Anchor Finger 1 before you [G]go\n'
            '{end_of_chorus}',
      ),
    ),
    _FallbackCatalogEntry(
      result: DiscoverSearchResult(
        externalId: 'src_ts_champagne_problems_01',
        title: 'Champagne Problems',
        artist: 'Taylor Swift',
        bpm: 86,
        tempoLabel: 'Medium-Slow',
        capoFret: 0,
        previewChords: <String>['C', 'G', 'Am', 'F'],
        hasBarreChords: true,
        easyModeReady: true,
        verifiedClean: true,
      ),
      rawSong: RawSongInput(
        externalId: 'src_ts_champagne_problems_01',
        title: 'Champagne Problems',
        artist: 'Taylor Swift',
        bpm: 86,
        tempoLabel: 'Medium-Slow',
        capoFret: 0,
        strummingPattern: 'D  D  D U',
        originalKey: 'C',
        chordproBody: '{start_of_verse}\n'
            '[C]Four-chord cycle [G]steady like a clock\n'
            '[Am]Down the staircase [F]slowly on the beat\n'
            '{end_of_verse}\n'
            '{start_of_chorus}\n'
            '[C]C to G to [G]Am to [Am]F\n'
            '[F]Easy Finger 1 stays [C]calm and [G]clean\n'
            '{end_of_chorus}',
      ),
    ),
  ];
}

class _FallbackCatalogEntry {
  const _FallbackCatalogEntry({
    required this.result,
    required this.rawSong,
  });

  final DiscoverSearchResult result;
  final RawSongInput rawSong;
}
