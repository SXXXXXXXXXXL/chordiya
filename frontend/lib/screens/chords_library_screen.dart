import 'package:material_ui/material_ui.dart';

import '../models/models.dart';
import '../repositories/local_song_repository.dart';
import '../theme/warm_paper_theme.dart';
import '../widgets/guitar_fretboard.dart';
import 'chord_learner_screen.dart';

enum _ChordsFilterOption {
  inMySongs('In My Songs', 'in_my_songs'),
  easySwaps('Easy Swaps', 'easy_swaps'),
  openChords('Open Chords', 'open'),
  all('All', 'all');

  const _ChordsFilterOption(this.label, this.scope);
  final String label;
  final String scope;
}

/// Beginner-first Chords Library tab with 2-column procedural diagrams and
/// featured C <-> FMaj7 Smooth Switch transition drill banner.
class ChordsLibraryScreen extends StatefulWidget {
  const ChordsLibraryScreen({
    super.key,
    required this.repository,
  });

  final LocalSongRepository repository;

  @override
  State<ChordsLibraryScreen> createState() => _ChordsLibraryScreenState();
}

class _ChordsLibraryScreenState extends State<ChordsLibraryScreen> {
  final TextEditingController _searchController = TextEditingController();
  _ChordsFilterOption _selectedFilter = _ChordsFilterOption.inMySongs;
  bool _showSearch = false;
  String _query = '';

  @override
  void dispose() {
    _searchController.dispose();
    super.dispose();
  }

  void _toggleSearch() {
    setState(() {
      _showSearch = !_showSearch;
      if (!_showSearch) {
        _searchController.clear();
        _query = '';
      }
    });
  }

  void _openSingleChord(ChordVoicing voicing) {
    Navigator.of(context).push<void>(
      MaterialPageRoute<void>(
        builder: (_) => ChordLearnerScreen(
          repository: widget.repository,
          initialChordSymbol: voicing.symbol,
          startInSwitchDrill: false,
        ),
      ),
    );
  }

  void _openFeaturedTransition() {
    Navigator.of(context).push<void>(
      MaterialPageRoute<void>(
        builder: (_) => ChordLearnerScreen(
          repository: widget.repository,
          initialChordSymbol: 'C',
          initialTargetSymbol: 'FMaj7',
          startInSwitchDrill: true,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final List<ChordVoicing> chords = widget.repository.listChords(
      scope: _selectedFilter.scope,
      query: _query.trim().isEmpty ? null : _query.trim(),
    );
    final ChordTransition featuredTransition =
        widget.repository.getChordTransition('C', 'FMaj7');
    final String featuredSongName =
        featuredTransition.usedInSongTitles.contains('Backburner')
            ? 'Backburner'
            : featuredTransition.usedInSongTitles.isNotEmpty
                ? featuredTransition.usedInSongTitles.first
                : 'starter songs';

    return SafeArea(
      child: CustomScrollView(
        slivers: <Widget>[
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(
                WarmPaperTokens.screenHorizontalPadding,
                WarmPaperTokens.space20,
                WarmPaperTokens.screenHorizontalPadding,
                WarmPaperTokens.space12,
              ),
              child: Row(
                children: <Widget>[
                  Expanded(
                    child: Text(
                      'Chords',
                      style: WarmPaperTypography.screenTitle(colors),
                    ),
                  ),
                  Container(
                    width: WarmPaperTokens.minTouchTarget,
                    height: WarmPaperTokens.minTouchTarget,
                    decoration: BoxDecoration(
                      color: _showSearch ? colors.textPrimary : colors.bgSubtle,
                      shape: BoxShape.circle,
                      border: Border.all(
                        color: _showSearch
                            ? colors.textPrimary
                            : colors.borderHairline,
                        width: WarmPaperTokens.borderWidth,
                      ),
                    ),
                    child: IconButton(
                      onPressed: _toggleSearch,
                      tooltip: _showSearch ? 'Close search' : 'Search chords',
                      icon: Icon(
                        _showSearch
                            ? Icons.close_rounded
                            : Icons.search_rounded,
                        color:
                            _showSearch ? colors.bgPaper : colors.textPrimary,
                        size: 22.0,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
          if (_showSearch)
            SliverToBoxAdapter(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(
                  WarmPaperTokens.screenHorizontalPadding,
                  0.0,
                  WarmPaperTokens.screenHorizontalPadding,
                  WarmPaperTokens.space12,
                ),
                child: ConstrainedBox(
                  constraints: const BoxConstraints(
                    minHeight: WarmPaperTokens.minTouchTarget,
                  ),
                  child: TextField(
                    controller: _searchController,
                    autofocus: true,
                    style: WarmPaperTypography.meta(colors).copyWith(
                      color: colors.textPrimary,
                      fontSize: 16.0,
                    ),
                    onChanged: (String value) {
                      setState(() {
                        _query = value;
                      });
                    },
                    decoration: InputDecoration(
                      hintText: 'Search chord symbol or name (e.g. FMaj7)',
                      prefixIcon: Icon(
                        Icons.search_rounded,
                        color: colors.textMuted,
                      ),
                    ),
                  ),
                ),
              ),
            ),
          SliverToBoxAdapter(
            child: SizedBox(
              height: WarmPaperTokens.minTouchTarget,
              child: ListView.separated(
                scrollDirection: Axis.horizontal,
                padding: const EdgeInsets.symmetric(
                  horizontal: WarmPaperTokens.screenHorizontalPadding,
                ),
                itemCount: _ChordsFilterOption.values.length,
                separatorBuilder: (_, __) =>
                    const SizedBox(width: WarmPaperTokens.space8),
                itemBuilder: (BuildContext context, int index) {
                  final _ChordsFilterOption option =
                      _ChordsFilterOption.values[index];
                  final bool isSelected = option == _selectedFilter;

                  return ConstrainedBox(
                    constraints: const BoxConstraints(
                      minWidth: WarmPaperTokens.minTouchTarget,
                      minHeight: WarmPaperTokens.minTouchTarget,
                    ),
                    child: Material(
                      color: isSelected ? colors.textPrimary : colors.bgSubtle,
                      elevation: 0,
                      shadowColor: Colors.transparent,
                      shape: RoundedRectangleBorder(
                        borderRadius:
                            BorderRadius.circular(WarmPaperTokens.pillRadius),
                        side: BorderSide(
                          color: isSelected
                              ? colors.textPrimary
                              : colors.borderHairline,
                          width: WarmPaperTokens.borderWidth,
                        ),
                      ),
                      child: InkWell(
                        onTap: () {
                          setState(() {
                            _selectedFilter = option;
                          });
                        },
                        borderRadius:
                            BorderRadius.circular(WarmPaperTokens.pillRadius),
                        child: Padding(
                          padding: const EdgeInsets.symmetric(
                            horizontal: WarmPaperTokens.space16,
                            vertical: WarmPaperTokens.space12,
                          ),
                          child: Center(
                            child: Text(
                              option.label,
                              style: WarmPaperTypography.meta(colors).copyWith(
                                color: isSelected
                                    ? colors.bgPaper
                                    : colors.textPrimary,
                                fontWeight: isSelected
                                    ? FontWeight.w600
                                    : FontWeight.w500,
                              ),
                            ),
                          ),
                        ),
                      ),
                    ),
                  );
                },
              ),
            ),
          ),
          const SliverToBoxAdapter(
            child: SizedBox(height: WarmPaperTokens.space16),
          ),
          SliverToBoxAdapter(
            child: Padding(
              padding: const EdgeInsets.symmetric(
                horizontal: WarmPaperTokens.screenHorizontalPadding,
              ),
              child: Container(
                padding: const EdgeInsets.all(WarmPaperTokens.space16),
                decoration: BoxDecoration(
                  color: colors.bgSubtle,
                  borderRadius:
                      BorderRadius.circular(WarmPaperTokens.cardRadius),
                  border: Border.all(
                    color: colors.borderHairline,
                    width: WarmPaperTokens.borderWidth,
                  ),
                ),
                child: Row(
                  children: <Widget>[
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: <Widget>[
                          Text(
                            'PRACTICE TRANSITIONS',
                            style: WarmPaperTypography.sectionTag(colors),
                          ),
                          const SizedBox(height: WarmPaperTokens.space4),
                          Text(
                            'C ↔ FMaj7',
                            style: WarmPaperTypography.songTitle(colors),
                          ),
                          const SizedBox(height: WarmPaperTokens.space4),
                          Text(
                            'Keep Finger 1 planted • Used in $featuredSongName',
                            style: WarmPaperTypography.meta(colors),
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(width: WarmPaperTokens.space12),
                    ConstrainedBox(
                      constraints: const BoxConstraints(
                        minWidth: WarmPaperTokens.minTouchTarget,
                        minHeight: WarmPaperTokens.minTouchTarget,
                      ),
                      child: ElevatedButton(
                        onPressed: _openFeaturedTransition,
                        style: ElevatedButton.styleFrom(
                          elevation: 0,
                          shadowColor: Colors.transparent,
                          backgroundColor: colors.dockSurface,
                          foregroundColor: colors.dockInk,
                          padding: const EdgeInsets.symmetric(
                            horizontal: WarmPaperTokens.space16,
                          ),
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(
                              WarmPaperTokens.pillRadius,
                            ),
                          ),
                        ),
                        child: Text(
                          'Practice',
                          style: WarmPaperTypography.meta(colors).copyWith(
                            color: colors.dockInk,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
          const SliverToBoxAdapter(
            child: SizedBox(height: WarmPaperTokens.space16),
          ),
          if (chords.isEmpty)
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
                    borderRadius:
                        BorderRadius.circular(WarmPaperTokens.cardRadius),
                    border: Border.all(
                      color: colors.borderHairline,
                      width: WarmPaperTokens.borderWidth,
                    ),
                  ),
                  child: Text(
                    'No chords match this filter yet. Try switching to All or clearing your search.',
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
                0.0,
                WarmPaperTokens.screenHorizontalPadding,
                WarmPaperTokens.space24,
              ),
              sliver: SliverGrid(
                gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
                  crossAxisCount: 2,
                  crossAxisSpacing: WarmPaperTokens.space16,
                  mainAxisSpacing: WarmPaperTokens.space16,
                  childAspectRatio: 0.72,
                ),
                delegate: SliverChildBuilderDelegate(
                  (BuildContext context, int index) {
                    final ChordVoicing voicing = chords[index];
                    return _ChordLibraryCard(
                      voicing: voicing,
                      onTap: () => _openSingleChord(voicing),
                    );
                  },
                  childCount: chords.length,
                ),
              ),
            ),
        ],
      ),
    );
  }
}

class _ChordLibraryCard extends StatelessWidget {
  const _ChordLibraryCard({
    required this.voicing,
    required this.onTap,
  });

  final ChordVoicing voicing;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final int songCount = voicing.usedInSongIds.length;

    return Material(
      color: colors.bgCard,
      elevation: 0,
      shadowColor: Colors.transparent,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
        side: BorderSide(
          color: colors.borderHairline,
          width: WarmPaperTokens.borderWidth,
        ),
      ),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
        child: Padding(
          padding: const EdgeInsets.all(WarmPaperTokens.space12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Row(
                children: <Widget>[
                  Expanded(
                    child: Text(
                      voicing.symbol,
                      style: WarmPaperTypography.songTitle(colors),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 6.0,
                      vertical: 2.0,
                    ),
                    decoration: BoxDecoration(
                      color:
                          voicing.isBarre ? colors.bgSubtle : colors.sageTint,
                      borderRadius:
                          BorderRadius.circular(WarmPaperTokens.pillRadius),
                      border: Border.all(
                        color: voicing.isBarre
                            ? colors.borderHairline
                            : colors.accentSage,
                        width: WarmPaperTokens.borderWidth,
                      ),
                    ),
                    child: Text(
                      voicing.isBarre ? 'Barre' : 'No Barre',
                      style: WarmPaperTypography.meta(colors).copyWith(
                        fontSize: 11.0,
                        height: 1.2,
                        fontWeight: FontWeight.w600,
                        color: voicing.isBarre
                            ? colors.textMuted
                            : colors.sageDeep,
                      ),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: WarmPaperTokens.space4),
              Expanded(
                child: Center(
                  child: GuitarFretboard(
                    voicing: voicing,
                    isCompact: false,
                    showLegend: false,
                    showFingerNumbers: true,
                    width: 122.0,
                    height: 122.0,
                  ),
                ),
              ),
              const SizedBox(height: WarmPaperTokens.space4),
              Text(
                'In $songCount songs',
                style: WarmPaperTypography.meta(colors).copyWith(
                  fontSize: 12.0,
                ),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
            ],
          ),
        ),
      ),
    );
  }
}
