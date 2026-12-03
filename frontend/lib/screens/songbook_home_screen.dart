import 'package:material_ui/material_ui.dart';

import '../models/models.dart';
import '../repositories/bundled_local_song_repository.dart';
import '../repositories/local_song_repository.dart';
import '../repositories/sqlite_local_song_repository.dart';
import '../theme/warm_paper_theme.dart';
import '../widgets/continue_playing_card.dart';
import '../widgets/filter_pill_row.dart';
import '../widgets/song_list_row.dart';
import 'song_player_screen.dart';

/// Synchronous local-first Songbook Home screen with instant search and filters.
class SongbookHomeScreen extends StatefulWidget {
  const SongbookHomeScreen({
    super.key,
    required this.repository,
    this.isDarkMode = false,
    this.onToggleTheme,
  });

  final LocalSongRepository repository;
  final bool isDarkMode;
  final VoidCallback? onToggleTheme;

  @override
  State<SongbookHomeScreen> createState() => _SongbookHomeScreenState();
}

class _SongbookHomeScreenState extends State<SongbookHomeScreen> {
  final TextEditingController _searchController = TextEditingController();
  SongbookFilterOption _selectedFilter = SongbookFilterOption.all;
  String _searchQuery = '';

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  List<SongSummary> _loadFilteredSongs() {
    final String? trimmedQuery =
        _searchQuery.trim().isEmpty ? null : _searchQuery.trim();

    return switch (_selectedFilter) {
      SongbookFilterOption.all => widget.repository.listSongs(
          filter: 'all',
          query: trimmedQuery,
        ),
      SongbookFilterOption.niki => widget.repository.listSongs(
          filter: 'all',
          artist: 'NIKI',
          query: trimmedQuery,
        ),
      SongbookFilterOption.taylorSwift => widget.repository.listSongs(
          filter: 'all',
          artist: 'Taylor Swift',
          query: trimmedQuery,
        ),
      SongbookFilterOption.slowAndEasy => widget.repository
          .listSongs(
            filter: 'slow',
            query: trimmedQuery,
          )
          .where((SongSummary s) => s.isEasyNoBarre)
          .toList(growable: false),
      SongbookFilterOption.saved => widget.repository.listSongs(
          filter: 'saved',
          query: trimmedQuery,
        ),
    };
  }

  void _openSong(SongSummary song) {
    final LocalSongRepository repo = widget.repository;
    if (repo is BundledLocalSongRepository) {
      repo.markSongPlayed(song.id);
    } else if (repo is SqliteLocalSongRepository) {
      repo.markSongPlayed(song.id);
    }
    Navigator.of(context)
        .push<void>(
          MaterialPageRoute<void>(
            builder: (_) => SongPlayerScreen(
              songId: song.id,
              repository: widget.repository,
            ),
          ),
        )
        .then((_) {
      if (mounted) {
        setState(() {});
      }
    });
  }

  void _toggleFavorite(SongSummary song) {
    widget.repository.toggleFavorite(song.id);
    setState(() {});
  }

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final SongSummary? lastPlayed = widget.repository.getLastPlayedSong();
    final List<SongSummary> songs = _loadFilteredSongs();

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
              child: Row(
                children: <Widget>[
                  Expanded(
                    child: Text(
                      'Songbook',
                      style: WarmPaperTypography.screenTitle(colors),
                    ),
                  ),
                  if (widget.onToggleTheme != null)
                    SizedBox(
                      width: WarmPaperTokens.minTouchTarget,
                      height: WarmPaperTokens.minTouchTarget,
                      child: IconButton(
                        onPressed: widget.onToggleTheme,
                        tooltip: widget.isDarkMode
                            ? 'Switch to Warm Paper Light'
                            : 'Switch to Warm OLED Dark',
                        icon: Icon(
                          widget.isDarkMode
                              ? Icons.light_mode_outlined
                              : Icons.dark_mode_outlined,
                          color: colors.textMuted,
                        ),
                      ),
                    ),
                ],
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
                  style: WarmPaperTypography.meta(colors).copyWith(
                    color: colors.textPrimary,
                    fontSize: 16.0,
                  ),
                  onChanged: (String value) {
                    setState(() {
                      _searchQuery = value;
                    });
                  },
                  decoration: InputDecoration(
                    hintText: 'Search song title, artist, or chord',
                    prefixIcon: Icon(
                      Icons.search_rounded,
                      color: colors.textMuted,
                    ),
                    suffixIcon: _searchQuery.isNotEmpty
                        ? SizedBox(
                            width: WarmPaperTokens.minTouchTarget,
                            height: WarmPaperTokens.minTouchTarget,
                            child: IconButton(
                              onPressed: () {
                                _searchController.clear();
                                setState(() {
                                  _searchQuery = '';
                                });
                              },
                              tooltip: 'Clear search',
                              icon: Icon(
                                Icons.close_rounded,
                                color: colors.textMuted,
                              ),
                            ),
                          )
                        : null,
                  ),
                ),
              ),
            ),
          ),
          const SliverToBoxAdapter(
            child: SizedBox(height: WarmPaperTokens.space12),
          ),
          SliverToBoxAdapter(
            child: FilterPillRow(
              selected: _selectedFilter,
              onSelected: (SongbookFilterOption option) {
                setState(() {
                  _selectedFilter = option;
                });
              },
            ),
          ),
          if (lastPlayed != null && _searchQuery.trim().isEmpty) ...<Widget>[
            const SliverToBoxAdapter(
              child: SizedBox(height: WarmPaperTokens.space16),
            ),
            SliverToBoxAdapter(
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: WarmPaperTokens.screenHorizontalPadding,
                ),
                child: ContinuePlayingCard(
                  song: lastPlayed,
                  onTap: () => _openSong(lastPlayed),
                ),
              ),
            ),
          ],
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(
                WarmPaperTokens.screenHorizontalPadding,
                WarmPaperTokens.space20,
                WarmPaperTokens.screenHorizontalPadding,
                WarmPaperTokens.space8,
              ),
              child: Text(
                'SONGS (${songs.length})',
                style: WarmPaperTypography.sectionTag(colors),
              ),
            ),
          ),
          if (songs.isEmpty)
            SliverToBoxAdapter(
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: WarmPaperTokens.screenHorizontalPadding,
                  vertical: WarmPaperTokens.space24,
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
                    'No songs match this filter yet. Try switching back to All or clearing your search.',
                    style: WarmPaperTypography.meta(colors).copyWith(
                      color: colors.textPrimary,
                    ),
                  ),
                ),
              ),
            )
          else
            SliverPadding(
              padding: const EdgeInsets.fromLTRB(
                WarmPaperTokens.screenHorizontalPadding,
                WarmPaperTokens.space4,
                WarmPaperTokens.screenHorizontalPadding,
                WarmPaperTokens.space24,
              ),
              sliver: SliverList.separated(
                itemCount: songs.length,
                separatorBuilder: (_, __) =>
                    const SizedBox(height: WarmPaperTokens.space12),
                itemBuilder: (BuildContext context, int index) {
                  final SongSummary song = songs[index];
                  return SongListRow(
                    song: song,
                    onTap: () => _openSong(song),
                    onToggleFavorite: () => _toggleFavorite(song),
                  );
                },
              ),
            ),
        ],
      ),
    );
  }
}
