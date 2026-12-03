import 'package:material_ui/material_ui.dart';

import 'app_shell.dart';
import 'repositories/bundled_local_song_repository.dart';
import 'repositories/local_song_repository.dart';
import 'repositories/sqlite_local_song_repository.dart';
import 'theme/warm_paper_theme.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  LocalSongRepository repository;
  try {
    repository = await SqliteLocalSongRepository.open();
  } catch (_) {
    repository = BundledLocalSongRepository();
  }
  runApp(HeKetiyamaApp(repository: repository));
}

/// Root application widget configured with Warm Paper themes and local repository.
class HeKetiyamaApp extends StatefulWidget {
  const HeKetiyamaApp({
    super.key,
    required this.repository,
  });

  final LocalSongRepository repository;

  @override
  State<HeKetiyamaApp> createState() => _HeKetiyamaAppState();
}

class _HeKetiyamaAppState extends State<HeKetiyamaApp> {
  bool _isDarkMode = false;

  void _toggleTheme() {
    setState(() {
      _isDarkMode = !_isDarkMode;
    });
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'HE KETIYAMA',
      debugShowCheckedModeBanner: false,
      theme: WarmPaperTheme.light(),
      darkTheme: WarmPaperTheme.dark(),
      themeMode: _isDarkMode ? ThemeMode.dark : ThemeMode.light,
      home: AppShell(
        repository: widget.repository,
        isDarkMode: _isDarkMode,
        onToggleTheme: _toggleTheme,
      ),
    );
  }
}
