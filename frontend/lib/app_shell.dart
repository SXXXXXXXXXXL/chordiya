import 'package:material_ui/material_ui.dart';

import 'models/models.dart';
import 'repositories/local_song_repository.dart';
import 'screens/songbook_home_screen.dart';
import 'theme/warm_paper_theme.dart';

/// Root mobile shell with flat 3-tab bottom navigation:
/// Songbook, Discover, Chords.
class AppShell extends StatefulWidget {
  const AppShell({
    super.key,
    required this.repository,
    required this.isDarkMode,
    required this.onToggleTheme,
  });

  final LocalSongRepository repository;
  final bool isDarkMode;
  final VoidCallback onToggleTheme;

  @override
  State<AppShell> createState() => _AppShellState();
}

class _AppShellState extends State<AppShell> {
  int _currentIndex = 0;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return Scaffold(
      backgroundColor: colors.bgPaper,
      body: IndexedStack(
        index: _currentIndex,
        children: <Widget>[
          SongbookHomeScreen(
            repository: widget.repository,
            isDarkMode: widget.isDarkMode,
            onToggleTheme: widget.onToggleTheme,
          ),
          const _DiscoverPlaceholderTab(),
          _ChordsPlaceholderTab(repository: widget.repository),
        ],
      ),
      bottomNavigationBar: Container(
        decoration: BoxDecoration(
          color: colors.bgPaper,
          border: Border(
            top: BorderSide(
              color: colors.borderHairline,
              width: WarmPaperTokens.borderWidth,
            ),
          ),
        ),
        child: SafeArea(
          top: false,
          child: SizedBox(
            height: 64.0,
            child: Row(
              children: <Widget>[
                _BottomNavItem(
                  label: 'Songbook',
                  icon: Icons.menu_book_outlined,
                  activeIcon: Icons.menu_book_rounded,
                  isSelected: _currentIndex == 0,
                  onTap: () => setState(() => _currentIndex = 0),
                ),
                _BottomNavItem(
                  label: 'Discover',
                  icon: Icons.travel_explore_outlined,
                  activeIcon: Icons.travel_explore_rounded,
                  isSelected: _currentIndex == 1,
                  onTap: () => setState(() => _currentIndex = 1),
                ),
                _BottomNavItem(
                  label: 'Chords',
                  icon: Icons.grid_view_outlined,
                  activeIcon: Icons.grid_view_rounded,
                  isSelected: _currentIndex == 2,
                  onTap: () => setState(() => _currentIndex = 2),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _BottomNavItem extends StatelessWidget {
  const _BottomNavItem({
    required this.label,
    required this.icon,
    required this.activeIcon,
    required this.isSelected,
    required this.onTap,
  });

  final String label;
  final IconData icon;
  final IconData activeIcon;
  final bool isSelected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final Color foreground =
        isSelected ? colors.accentTerracotta : colors.textMuted;

    return Expanded(
      child: ConstrainedBox(
        constraints: const BoxConstraints(
          minWidth: WarmPaperTokens.minTouchTarget,
          minHeight: WarmPaperTokens.minTouchTarget,
        ),
        child: InkWell(
          onTap: onTap,
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: <Widget>[
              Icon(
                isSelected ? activeIcon : icon,
                color: foreground,
                size: 24.0,
              ),
              const SizedBox(height: WarmPaperTokens.space4),
              Text(
                label,
                style: WarmPaperTypography.meta(colors).copyWith(
                  fontSize: 12.0,
                  height: 1.2,
                  color: foreground,
                  fontWeight: isSelected ? FontWeight.w600 : FontWeight.w500,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _DiscoverPlaceholderTab extends StatelessWidget {
  const _DiscoverPlaceholderTab();

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return SafeArea(
      child: Padding(
        padding: const EdgeInsets.symmetric(
          horizontal: WarmPaperTokens.screenHorizontalPadding,
          vertical: WarmPaperTokens.space20,
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text(
              'Discover',
              style: WarmPaperTypography.screenTitle(colors),
            ),
            const SizedBox(height: WarmPaperTokens.space16),
            Container(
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
                    'OFFLINE-READY SONG IMPORTER',
                    style: WarmPaperTypography.sectionTag(colors),
                  ),
                  const SizedBox(height: WarmPaperTokens.space8),
                  Text(
                    'Clean proxy search and Quick Paste ChordPro import arrive in the next milestone. Your 9 starter songs remain available offline in Songbook.',
                    style: WarmPaperTypography.meta(colors).copyWith(
                      color: colors.textPrimary,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _ChordsPlaceholderTab extends StatelessWidget {
  const _ChordsPlaceholderTab({required this.repository});

  final LocalSongRepository repository;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final List<ChordVoicing> openChords = repository.listChords(scope: 'open');

    return SafeArea(
      child: ListView(
        padding: const EdgeInsets.symmetric(
          horizontal: WarmPaperTokens.screenHorizontalPadding,
          vertical: WarmPaperTokens.space20,
        ),
        children: <Widget>[
          Text(
            'Chords',
            style: WarmPaperTypography.screenTitle(colors),
          ),
          const SizedBox(height: WarmPaperTokens.space16),
          Container(
            padding: const EdgeInsets.all(WarmPaperTokens.space16),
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
                  'STARTER OPEN DECK (${openChords.length} CHORDS)',
                  style: WarmPaperTypography.sectionTag(colors),
                ),
                const SizedBox(height: WarmPaperTokens.space8),
                Text(
                  'Interactive 2-column fretboard diagrams and Smooth Switch Drills (C <-> FMaj7) are queued for the next milestone.',
                  style: WarmPaperTypography.meta(colors).copyWith(
                    color: colors.textPrimary,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
