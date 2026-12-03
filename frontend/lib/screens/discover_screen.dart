import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../models/models.dart';
import '../repositories/local_song_repository.dart';
import '../services/discover_api_client.dart';
import '../theme/warm_paper_theme.dart';
import 'song_player_screen.dart';

/// Clean, ad-free external catalog search with Auto-Simplify Barre Chords,
/// Slow Tempo Only filter, 1-tap Save Offline, and calm offline handling.
class DiscoverScreen extends StatefulWidget {
  const DiscoverScreen({
    super.key,
    required this.repository,
    this.discoverClient,
    this.onSongSavedOffline,
    this.onNavigateToSongbook,
  });

  final LocalSongRepository repository;
  final DiscoverApiClient? discoverClient;
  final VoidCallback? onSongSavedOffline;
  final VoidCallback? onNavigateToSongbook;

  @override
  State<DiscoverScreen> createState() => _DiscoverScreenState();
}

class _DiscoverScreenState extends State<DiscoverScreen> {
  static const List<String> _suggestedQueries = <String>[
    'Taylor Swift',
    'NIKI',
    'Oceans & Engines',
    'Betty',
    'august',
  ];

  final TextEditingController _searchController = TextEditingController();
  late DiscoverApiClient _client;

  Timer? _debounceTimer;
  int _searchGeneration = 0;

  String _query = '';
  String _lastSearchedQuery = '';
  bool _autoSimplifyBarreChords = true;
  bool _slowTempoOnly = false;
  bool _isSearching = false;
  bool _hasSearched = false;
  bool _usingOfflinePreview = false;

  List<DiscoverSearchResult> _results = const <DiscoverSearchResult>[];
  DiscoverApiException? _error;
  String? _actionMessage;

  final Set<String> _savingIds = <String>{};
  final Set<String> _sessionSavedIds = <String>{};
  final Map<String, RawSongInput> _resolvedSongCache =
      <String, RawSongInput>{};

  @override
  void initState() {
    super.initState();
    _client =
        widget.discoverClient ?? DiscoverApiClient(enableLocalFallback: true);
  }

  @override
  void didUpdateWidget(covariant DiscoverScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.discoverClient != widget.discoverClient) {
      _client =
          widget.discoverClient ?? DiscoverApiClient(enableLocalFallback: true);
      _usingOfflinePreview = false;
    }
  }

  @override
  void dispose() {
    _debounceTimer?.cancel();
    _searchController.dispose();
    super.dispose();
  }

  Set<String> _savedRepositoryIds() {
    final Set<String> ids = <String>{..._sessionSavedIds};
    for (final SongSummary song in widget.repository.listSongs(filter: 'all')) {
      ids.add(song.id);
    }
    return ids;
  }

  void _onQueryChanged(String value) {
    _debounceTimer?.cancel();
    final String trimmed = value.trim();
    setState(() {
      _query = value;
      _actionMessage = null;
      if (trimmed.isEmpty) {
        _hasSearched = false;
        _isSearching = false;
        _results = const <DiscoverSearchResult>[];
        _error = null;
        _lastSearchedQuery = '';
      }
    });

    if (trimmed.length >= 2) {
      _debounceTimer = Timer(const Duration(milliseconds: 280), () {
        _executeSearch(trimmed);
      });
    }
  }

  void _onSubmitted(String value) {
    _debounceTimer?.cancel();
    final String trimmed = value.trim();
    if (trimmed.length < 2) {
      setState(() {
        _hasSearched = false;
        _isSearching = false;
        _results = const <DiscoverSearchResult>[];
        _error = trimmed.isEmpty
            ? null
            : const DiscoverApiException(
                code: DiscoverErrorCode.invalidQuery,
                message: 'Enter at least 2 characters to search.',
              );
      });
      return;
    }
    _executeSearch(trimmed);
  }

  void _clearSearch() {
    _debounceTimer?.cancel();
    _searchGeneration++;
    _searchController.clear();
    setState(() {
      _query = '';
      _lastSearchedQuery = '';
      _hasSearched = false;
      _isSearching = false;
      _results = const <DiscoverSearchResult>[];
      _error = null;
      _actionMessage = null;
    });
  }

  void _runSuggestedQuery(String suggestion) {
    _debounceTimer?.cancel();
    _searchController.value = TextEditingValue(
      text: suggestion,
      selection: TextSelection.collapsed(offset: suggestion.length),
    );
    setState(() {
      _query = suggestion;
      _actionMessage = null;
    });
    _executeSearch(suggestion);
  }

  Future<void> _executeSearch(String query) async {
    final int generation = ++_searchGeneration;
    setState(() {
      _isSearching = true;
      _hasSearched = true;
      _lastSearchedQuery = query;
      _error = null;
      _actionMessage = null;
    });

    final DiscoverApiClient activeClient = _usingOfflinePreview
        ? const DiscoverApiClient.offlineFallback()
        : _client;

    try {
      final DiscoverSearchResponse response = await activeClient.searchSongs(
        query: query,
        slowOnly: _slowTempoOnly,
      );
      if (!mounted || generation != _searchGeneration) {
        return;
      }
      setState(() {
        _isSearching = false;
        _results = response.results;
        _error = null;
      });
    } on DiscoverApiException catch (e) {
      if (!mounted || generation != _searchGeneration) {
        return;
      }
      setState(() {
        _isSearching = false;
        _results = const <DiscoverSearchResult>[];
        _error = e;
      });
    } catch (_) {
      if (!mounted || generation != _searchGeneration) {
        return;
      }
      setState(() {
        _isSearching = false;
        _results = const <DiscoverSearchResult>[];
        _error = const DiscoverApiException(
          code: DiscoverErrorCode.offline,
          message:
              "You're offline — your saved Songbook still works with zero delay.",
        );
      });
    }
  }

  Future<RawSongInput?> _resolveRawSong(DiscoverSearchResult result) async {
    final RawSongInput? cached = _resolvedSongCache[result.externalId];
    if (cached != null) {
      return cached;
    }

    final DiscoverApiClient activeClient = _usingOfflinePreview
        ? const DiscoverApiClient.offlineFallback()
        : _client;

    try {
      final RawSongInput fetched = await activeClient.fetchSong(
        result.externalId,
        simplify: _autoSimplifyBarreChords,
      );
      _resolvedSongCache[result.externalId] = fetched;
      return fetched;
    } on DiscoverApiException catch (e) {
      if (!mounted) {
        return null;
      }
      setState(() {
        _actionMessage = e.message;
      });
      return null;
    } catch (_) {
      if (!mounted) {
        return null;
      }
      setState(() {
        _actionMessage =
            "You're offline — your saved Songbook still works with zero delay.";
      });
      return null;
    }
  }

  Future<void> _saveResultOffline(DiscoverSearchResult result) async {
    if (_savingIds.contains(result.externalId)) {
      return;
    }

    setState(() {
      _savingIds.add(result.externalId);
      _actionMessage = null;
    });

    try {
      final RawSongInput? rawSong = await _resolveRawSong(result);
      if (rawSong == null || !mounted) {
        return;
      }
      final SongSummary saved = widget.repository.saveSongOffline(rawSong);
      widget.onSongSavedOffline?.call();
      if (!mounted) {
        return;
      }
      setState(() {
        _sessionSavedIds.add(saved.id);
        _sessionSavedIds.add(result.externalId);
      });
    } finally {
      if (mounted) {
        setState(() {
          _savingIds.remove(result.externalId);
        });
      }
    }
  }

  Future<void> _openResult(DiscoverSearchResult result) async {
    if (_savingIds.contains(result.externalId)) {
      return;
    }

    setState(() {
      _savingIds.add(result.externalId);
      _actionMessage = null;
    });

    late final SongSummary targetSong;
    try {
      final RawSongInput? rawSong = await _resolveRawSong(result);
      if (rawSong == null || !mounted) {
        return;
      }
      targetSong = widget.repository.saveSongOffline(rawSong);
      if (_autoSimplifyBarreChords) {
        widget.repository.setEasyMode(true);
      }
      widget.onSongSavedOffline?.call();
      if (!mounted) {
        return;
      }
      setState(() {
        _sessionSavedIds.add(targetSong.id);
        _sessionSavedIds.add(result.externalId);
      });
    } finally {
      if (mounted) {
        setState(() {
          _savingIds.remove(result.externalId);
        });
      }
    }

    if (!mounted) {
      return;
    }

    await Navigator.of(context).push<void>(
      MaterialPageRoute<void>(
        builder: (_) => SongPlayerScreen(
          songId: targetSong.id,
          repository: widget.repository,
          initialEasyMode: _autoSimplifyBarreChords ? true : null,
        ),
      ),
    );
    if (mounted) {
      setState(() {});
    }
  }

  void _toggleAutoSimplify() {
    setState(() {
      _autoSimplifyBarreChords = !_autoSimplifyBarreChords;
    });
  }

  void _toggleSlowTempoOnly() {
    setState(() {
      _slowTempoOnly = !_slowTempoOnly;
    });
    final String activeQuery = _query.trim();
    if (activeQuery.length >= 2) {
      _debounceTimer?.cancel();
      _executeSearch(activeQuery);
    }
  }

  void _enableOfflinePreview() {
    setState(() {
      _usingOfflinePreview = true;
      _error = null;
    });
    final String activeQuery =
        _query.trim().length >= 2 ? _query.trim() : 'Taylor Swift';
    if (_query.trim().length < 2) {
      _searchController.value = TextEditingValue(
        text: activeQuery,
        selection: TextSelection.collapsed(offset: activeQuery.length),
      );
      _query = activeQuery;
    }
    _executeSearch(activeQuery);
  }

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final Set<String> savedIds = _savedRepositoryIds();

    return SafeArea(
      child: CustomScrollView(
        slivers: <Widget>[
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(
                WarmPaperTokens.screenHorizontalPadding,
                WarmPaperTokens.space20,
                WarmPaperTokens.screenHorizontalPadding,
                WarmPaperTokens.space16,
              ),
              child: Text(
                'Discover',
                style: WarmPaperTypography.screenTitle(colors),
              ),
            ),
          ),
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.symmetric(
                horizontal: WarmPaperTokens.screenHorizontalPadding,
              ),
              child: ConstrainedBox(
                constraints: const BoxConstraints(
                  minHeight: WarmPaperTokens.minTouchTarget,
                ),
                child: TextField(
                  controller: _searchController,
                  textInputAction: TextInputAction.search,
                  style: WarmPaperTypography.meta(colors).copyWith(
                    color: colors.textPrimary,
                    fontSize: 16.0,
                  ),
                  onChanged: _onQueryChanged,
                  onSubmitted: _onSubmitted,
                  decoration: InputDecoration(
                    filled: true,
                    fillColor: colors.bgCard,
                    hintText: 'Search any song or artist...',
                    hintStyle: WarmPaperTypography.meta(colors),
                    contentPadding: const EdgeInsets.symmetric(
                      horizontal: WarmPaperTokens.space16,
                      vertical: WarmPaperTokens.space12,
                    ),
                    prefixIcon: Icon(
                      Icons.search_rounded,
                      color: colors.textPrimary,
                    ),
                    suffixIcon: _query.isNotEmpty
                        ? SizedBox(
                            width: WarmPaperTokens.minTouchTarget,
                            height: WarmPaperTokens.minTouchTarget,
                            child: IconButton(
                              onPressed: _clearSearch,
                              tooltip: 'Clear search',
                              icon: Icon(
                                Icons.close_rounded,
                                color: colors.textMuted,
                              ),
                            ),
                          )
                        : null,
                    border: OutlineInputBorder(
                      borderRadius: BorderRadius.circular(
                        WarmPaperTokens.pillRadius,
                      ),
                      borderSide: BorderSide(
                        color: colors.textPrimary,
                        width: 1.5,
                      ),
                    ),
                    enabledBorder: OutlineInputBorder(
                      borderRadius: BorderRadius.circular(
                        WarmPaperTokens.pillRadius,
                      ),
                      borderSide: BorderSide(
                        color: colors.textPrimary,
                        width: 1.5,
                      ),
                    ),
                    focusedBorder: OutlineInputBorder(
                      borderRadius: BorderRadius.circular(
                        WarmPaperTokens.pillRadius,
                      ),
                      borderSide: BorderSide(
                        color: colors.textPrimary,
                        width: 1.5,
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
          const SliverToBoxAdapter(
            child: SizedBox(height: WarmPaperTokens.space12),
          ),
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.symmetric(
                horizontal: WarmPaperTokens.screenHorizontalPadding,
              ),
              child: Wrap(
                spacing: WarmPaperTokens.space8,
                runSpacing: WarmPaperTokens.space8,
                children: <Widget>[
                  _DiscoverFilterChip(
                    label: 'Auto-Simplify Barre Chords',
                    isActive: _autoSimplifyBarreChords,
                    onTap: _toggleAutoSimplify,
                  ),
                  _DiscoverFilterChip(
                    label: 'Slow Tempo Only',
                    isActive: _slowTempoOnly,
                    onTap: _toggleSlowTempoOnly,
                  ),
                ],
              ),
            ),
          ),
          if (_actionMessage != null)
            SliverToBoxAdapter(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(
                  WarmPaperTokens.screenHorizontalPadding,
                  WarmPaperTokens.space12,
                  WarmPaperTokens.screenHorizontalPadding,
                  0,
                ),
                child: Container(
                  padding: const EdgeInsets.all(WarmPaperTokens.space12),
                  decoration: BoxDecoration(
                    color: colors.terracottaTint,
                    borderRadius: BorderRadius.circular(
                      WarmPaperTokens.tipBoxRadius,
                    ),
                    border: Border.all(
                      color: colors.borderHairline,
                      width: WarmPaperTokens.borderWidth,
                    ),
                  ),
                  child: Text(
                    _actionMessage!,
                    style: WarmPaperTypography.meta(colors).copyWith(
                      color: colors.terracottaDeep,
                    ),
                  ),
                ),
              ),
            ),
          const SliverToBoxAdapter(
            child: SizedBox(height: WarmPaperTokens.space16),
          ),
          if (_isSearching)
            SliverToBoxAdapter(
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: WarmPaperTokens.screenHorizontalPadding,
                ),
                child: Container(
                  padding: const EdgeInsets.all(WarmPaperTokens.space20),
                  decoration: BoxDecoration(
                    color: colors.bgSubtle,
                    borderRadius: BorderRadius.circular(
                      WarmPaperTokens.cardRadius,
                    ),
                    border: Border.all(
                      color: colors.borderHairline,
                      width: WarmPaperTokens.borderWidth,
                    ),
                  ),
                  child: Text(
                    'Searching clean acoustic catalog...',
                    style: WarmPaperTypography.meta(colors).copyWith(
                      color: colors.textPrimary,
                    ),
                  ),
                ),
              ),
            )
          else if (_error != null)
            SliverToBoxAdapter(
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: WarmPaperTokens.screenHorizontalPadding,
                ),
                child: _DiscoverErrorCard(
                  error: _error!,
                  onRetry: _lastSearchedQuery.length >= 2
                      ? () => _executeSearch(_lastSearchedQuery)
                      : null,
                  onNavigateToSongbook: widget.onNavigateToSongbook,
                  onBrowseOfflinePreview: _error!.code == DiscoverErrorCode.offline
                      ? _enableOfflinePreview
                      : null,
                ),
              ),
            )
          else if (!_hasSearched)
            SliverToBoxAdapter(
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: WarmPaperTokens.screenHorizontalPadding,
                ),
                child: _DiscoverInitialPrompt(
                  suggestions: _suggestedQueries,
                  onSelectSuggestion: _runSuggestedQuery,
                ),
              ),
            )
          else if (_results.isEmpty)
            SliverToBoxAdapter(
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: WarmPaperTokens.screenHorizontalPadding,
                ),
                child: _DiscoverEmptyState(
                  query: _lastSearchedQuery,
                  slowTempoOnly: _slowTempoOnly,
                  onClearSearch: _clearSearch,
                ),
              ),
            )
          else ...<Widget>[
            SliverToBoxAdapter(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(
                  WarmPaperTokens.screenHorizontalPadding,
                  0,
                  WarmPaperTokens.screenHorizontalPadding,
                  WarmPaperTokens.space8,
                ),
                child: Text(
                  'RESULTS (${_results.length})',
                  style: WarmPaperTypography.sectionTag(colors),
                ),
              ),
            ),
            SliverPadding(
              padding: const EdgeInsets.fromLTRB(
                WarmPaperTokens.screenHorizontalPadding,
                0,
                WarmPaperTokens.screenHorizontalPadding,
                WarmPaperTokens.space24,
              ),
              sliver: SliverList.separated(
                itemCount: _results.length,
                separatorBuilder: (_, __) => Divider(
                  height: WarmPaperTokens.borderWidth,
                  thickness: WarmPaperTokens.borderWidth,
                  color: colors.borderHairline,
                ),
                itemBuilder: (BuildContext context, int index) {
                  final DiscoverSearchResult item = _results[index];
                  final bool isSaved = savedIds.contains(item.externalId);
                  final bool isSaving = _savingIds.contains(item.externalId);
                  return _DiscoverResultRow(
                    result: item,
                    autoSimplify: _autoSimplifyBarreChords,
                    isSaved: isSaved,
                    isSaving: isSaving,
                    onTap: () => _openResult(item),
                    onSaveOffline: () => _saveResultOffline(item),
                  );
                },
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _DiscoverFilterChip extends StatelessWidget {
  const _DiscoverFilterChip({
    required this.label,
    required this.isActive,
    required this.onTap,
  });

  final String label;
  final bool isActive;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return ConstrainedBox(
      constraints: const BoxConstraints(
        minWidth: WarmPaperTokens.minTouchTarget,
        minHeight: WarmPaperTokens.minTouchTarget,
      ),
      child: Material(
        color: isActive ? colors.accentTerracotta : colors.bgCard,
        elevation: 0,
        shadowColor: Colors.transparent,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
          side: BorderSide(
            color: isActive ? colors.accentTerracotta : colors.borderHairline,
            width: WarmPaperTokens.borderWidth,
          ),
        ),
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
          child: Padding(
            padding: const EdgeInsets.symmetric(
              horizontal: WarmPaperTokens.space12,
              vertical: WarmPaperTokens.space12,
            ),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                if (isActive) ...<Widget>[
                  Icon(
                    Icons.check_rounded,
                    size: 16.0,
                    color: colors.bgPaper,
                  ),
                  const SizedBox(width: WarmPaperTokens.space4),
                ],
                Flexible(
                  child: Text(
                    label,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: WarmPaperTypography.meta(colors).copyWith(
                      fontSize: 12.0,
                      color: isActive ? colors.bgPaper : colors.textPrimary,
                      fontWeight: isActive ? FontWeight.w600 : FontWeight.w500,
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _DiscoverResultRow extends StatelessWidget {
  const _DiscoverResultRow({
    required this.result,
    required this.autoSimplify,
    required this.isSaved,
    required this.isSaving,
    required this.onTap,
    required this.onSaveOffline,
  });

  final DiscoverSearchResult result;
  final bool autoSimplify;
  final bool isSaved;
  final bool isSaving;
  final VoidCallback onTap;
  final VoidCallback onSaveOffline;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final List<String> shownChords =
        result.displayChords(autoSimplify: autoSimplify);
    final String chordText =
        shownChords.isEmpty ? 'Open Chords' : shownChords.join(', ');
    final String verifiedSegment =
        result.verifiedClean ? ' • Verified Clean' : '';
    final String metadataLine =
        'Chords: $chordText • ${result.bpm} BPM$verifiedSegment';

    return ConstrainedBox(
      constraints: const BoxConstraints(
        minHeight: WarmPaperTokens.minSongRowHeight,
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(
          vertical: WarmPaperTokens.space12,
        ),
        child: Row(
          children: <Widget>[
            Expanded(
              child: InkWell(
                onTap: onTap,
                borderRadius: BorderRadius.circular(WarmPaperTokens.tipBoxRadius),
                child: ConstrainedBox(
                  constraints: const BoxConstraints(
                    minHeight: WarmPaperTokens.minTouchTarget,
                  ),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      vertical: WarmPaperTokens.space4,
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: <Widget>[
                        Text(
                          result.title,
                          style: WarmPaperTypography.songTitle(colors),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                        const SizedBox(height: WarmPaperTokens.space4),
                        Text(
                          result.artist,
                          style: WarmPaperTypography.meta(colors).copyWith(
                            color: colors.textPrimary,
                          ),
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                        ),
                        const SizedBox(height: WarmPaperTokens.space4),
                        Text(
                          metadataLine,
                          style: WarmPaperTypography.meta(colors).copyWith(
                            fontFeatures: const <FontFeature>[
                              FontFeature.tabularFigures(),
                            ],
                          ),
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ],
                    ),
                  ),
                ),
              ),
            ),
            const SizedBox(width: WarmPaperTokens.space12),
            Semantics(
              button: true,
              label: isSaved ? 'Saved Offline' : 'Save Offline',
              child: Material(
                color: isSaved ? colors.accentTerracotta : colors.bgCard,
                elevation: 0,
                shadowColor: Colors.transparent,
                shape: CircleBorder(
                  side: BorderSide(
                    color: isSaved
                        ? colors.accentTerracotta
                        : colors.borderHairline,
                    width: WarmPaperTokens.borderWidth,
                  ),
                ),
                child: InkWell(
                  onTap: isSaving ? null : onSaveOffline,
                  customBorder: const CircleBorder(),
                  child: Tooltip(
                    message: isSaved ? 'Saved Offline' : 'Save Offline',
                    child: SizedBox(
                      width: WarmPaperTokens.minTouchTarget,
                      height: WarmPaperTokens.minTouchTarget,
                      child: Icon(
                        isSaved
                            ? Icons.check_rounded
                            : Icons.download_rounded,
                        color: isSaved ? colors.bgPaper : colors.textPrimary,
                        size: 22.0,
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _DiscoverInitialPrompt extends StatelessWidget {
  const _DiscoverInitialPrompt({
    required this.suggestions,
    required this.onSelectSuggestion,
  });

  final List<String> suggestions;
  final ValueChanged<String> onSelectSuggestion;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(WarmPaperTokens.space20),
      decoration: BoxDecoration(
        color: colors.bgCard,
        borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
        border: Border.all(
          color: colors.borderHairline,
          width: WarmPaperTokens.borderWidth,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            'CLEAN CHORD CATALOG',
            style: WarmPaperTypography.sectionTag(colors),
          ),
          const SizedBox(height: WarmPaperTokens.space8),
          Text(
            'Search ad-free acoustic chord sheets. Barre chords simplify automatically, and one tap saves any song for zero-delay offline play.',
            style: WarmPaperTypography.meta(colors).copyWith(
              color: colors.textPrimary,
            ),
          ),
          const SizedBox(height: WarmPaperTokens.space16),
          Wrap(
            spacing: WarmPaperTokens.space8,
            runSpacing: WarmPaperTokens.space8,
            children: <Widget>[
              for (final String suggestion in suggestions)
                ConstrainedBox(
                  constraints: const BoxConstraints(
                    minWidth: WarmPaperTokens.minTouchTarget,
                    minHeight: WarmPaperTokens.minTouchTarget,
                  ),
                  child: Material(
                    color: colors.bgSubtle,
                    elevation: 0,
                    shadowColor: Colors.transparent,
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(
                        WarmPaperTokens.pillRadius,
                      ),
                      side: BorderSide(
                        color: colors.borderHairline,
                        width: WarmPaperTokens.borderWidth,
                      ),
                    ),
                    child: InkWell(
                      onTap: () => onSelectSuggestion(suggestion),
                      borderRadius: BorderRadius.circular(
                        WarmPaperTokens.pillRadius,
                      ),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(
                          horizontal: WarmPaperTokens.space16,
                          vertical: WarmPaperTokens.space12,
                        ),
                        child: Text(
                          suggestion,
                          style: WarmPaperTypography.meta(colors).copyWith(
                            color: colors.textPrimary,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ],
      ),
    );
  }
}

class _DiscoverEmptyState extends StatelessWidget {
  const _DiscoverEmptyState({
    required this.query,
    required this.slowTempoOnly,
    required this.onClearSearch,
  });

  final String query;
  final bool slowTempoOnly;
  final VoidCallback onClearSearch;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(WarmPaperTokens.space20),
      decoration: BoxDecoration(
        color: colors.bgSubtle,
        borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
        border: Border.all(
          color: colors.borderHairline,
          width: WarmPaperTokens.borderWidth,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            'NO MATCHES FOUND',
            style: WarmPaperTypography.sectionTag(colors),
          ),
          const SizedBox(height: WarmPaperTokens.space8),
          Text(
            slowTempoOnly
                ? 'No slow-tempo acoustic sheets matched "$query". Try turning off Slow Tempo Only or searching another title.'
                : 'No clean acoustic sheets matched "$query". Try another song title or artist.',
            style: WarmPaperTypography.meta(colors).copyWith(
              color: colors.textPrimary,
            ),
          ),
          const SizedBox(height: WarmPaperTokens.space16),
          OutlinedButton(
            onPressed: onClearSearch,
            child: const Text('Clear Search'),
          ),
        ],
      ),
    );
  }
}

class _DiscoverErrorCard extends StatelessWidget {
  const _DiscoverErrorCard({
    required this.error,
    this.onRetry,
    this.onNavigateToSongbook,
    this.onBrowseOfflinePreview,
  });

  final DiscoverApiException error;
  final VoidCallback? onRetry;
  final VoidCallback? onNavigateToSongbook;
  final VoidCallback? onBrowseOfflinePreview;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final bool isOffline = error.code == DiscoverErrorCode.offline;
    final String displayMessage = isOffline
        ? "You're offline — your saved Songbook still works with zero delay"
        : error.message;

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(WarmPaperTokens.space20),
      decoration: BoxDecoration(
        color: colors.bgSubtle,
        borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
        border: Border.all(
          color: colors.borderHairline,
          width: WarmPaperTokens.borderWidth,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Text(
            isOffline ? 'OFFLINE MODE' : 'CATALOG NOTICE',
            style: WarmPaperTypography.sectionTag(colors),
          ),
          const SizedBox(height: WarmPaperTokens.space8),
          Text(
            displayMessage,
            style: WarmPaperTypography.meta(colors).copyWith(
              color: colors.textPrimary,
            ),
          ),
          const SizedBox(height: WarmPaperTokens.space16),
          Wrap(
            spacing: WarmPaperTokens.space8,
            runSpacing: WarmPaperTokens.space8,
            children: <Widget>[
              if (onNavigateToSongbook != null)
                ElevatedButton(
                  onPressed: onNavigateToSongbook,
                  child: const Text('Back to Songbook'),
                ),
              if (onRetry != null)
                OutlinedButton(
                  onPressed: onRetry,
                  child: const Text('Retry'),
                ),
              if (onBrowseOfflinePreview != null)
                OutlinedButton(
                  onPressed: onBrowseOfflinePreview,
                  child: const Text('Browse Offline Preview'),
                ),
            ],
          ),
        ],
      ),
    );
  }
}
