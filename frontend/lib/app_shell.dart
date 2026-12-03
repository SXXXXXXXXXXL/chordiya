import 'package:material_ui/material_ui.dart';

import 'repositories/local_song_repository.dart';
import 'screens/chords_library_screen.dart';
import 'screens/discover_screen.dart';
import 'screens/songbook_home_screen.dart';
import 'services/discover_api_client.dart';
import 'theme/warm_paper_theme.dart';

/// Root mobile shell with flat 3-tab bottom navigation:
/// Songbook, Discover, Chords.
class AppShell extends StatefulWidget {
  const AppShell({
    super.key,
    required this.repository,
    required this.isDarkMode,
    required this.onToggleTheme,
    this.discoverClient,
  });

  final LocalSongRepository repository;
  final bool isDarkMode;
  final VoidCallback onToggleTheme;
  final DiscoverApiClient? discoverClient;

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
          DiscoverScreen(
            repository: widget.repository,
            discoverClient: widget.discoverClient,
            onSongSavedOffline: () => setState(() {}),
            onNavigateToSongbook: () => setState(() => _currentIndex = 0),
          ),
          ChordsLibraryScreen(repository: widget.repository),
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
