import 'package:flutter_test/flutter_test.dart';
import 'package:he_ketiyama/app_shell.dart';
import 'package:he_ketiyama/repositories/bundled_local_song_repository.dart';
import 'package:he_ketiyama/services/discover_api_client.dart';
import 'package:he_ketiyama/theme/warm_paper_theme.dart';
import 'package:he_ketiyama/widgets/filter_pill_row.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  Widget buildTestApp(BundledLocalSongRepository repository) {
    return MaterialApp(
      theme: WarmPaperTheme.light(),
      home: AppShell(
        repository: repository,
        isDarkMode: false,
        onToggleTheme: () {},
        discoverClient: const DiscoverApiClient.offlineFallback(),
      ),
    );
  }

  testWidgets(
    'end-to-end runtime user flow: Songbook -> Player -> Easy F -> Tap-a-Chord -> Chords Switch Drill -> Discover Save Offline',
    (WidgetTester tester) async {
      // Use a realistic phone viewport so bottom nav, chord strip, and rows render cleanly.
      tester.view.physicalSize = const Size(412, 915);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      final BundledLocalSongRepository repo = BundledLocalSongRepository();
      await tester.pumpWidget(buildTestApp(repo));
      await tester.pumpAndSettle();

      // 1. Cold start lands directly on Songbook Home with zero loading spinners and starter songs visible.
      expect(find.text('Songbook'), findsWidgets);
      expect(find.byType(CircularProgressIndicator), findsNothing);
      expect(find.byType(LinearProgressIndicator), findsNothing);
      expect(find.text('Lose'), findsOneWidget);
      expect(find.text('La La Lost You'), findsWidgets);
      expect(find.text('Lover'), findsOneWidget);

      // 2. Tap "La La Lost You" -> Song Player opens with Easy F: ON and FMaj7 shown.
      await tester.tap(find.text('La La Lost You').last);
      await tester.pumpAndSettle();

      expect(find.text('Easy F: ON'), findsOneWidget);
      expect(find.text('FMaj7'), findsWidgets);
      expect(find.byType(CircularProgressIndicator), findsNothing);

      // 3. Toggle Easy F: ON -> OFF -> ON and verify FMaj7 <-> F toggles cleanly.
      await tester.tap(find.text('Easy F: ON'));
      await tester.pumpAndSettle();
      expect(find.text('Easy F: OFF'), findsOneWidget);
      expect(find.text('FMaj7'), findsNothing);
      expect(find.text('F'), findsWidgets);

      await tester.tap(find.text('Easy F: OFF'));
      await tester.pumpAndSettle();
      expect(find.text('Easy F: ON'), findsOneWidget);
      expect(find.text('FMaj7'), findsWidgets);

      // 4. Tap FMaj7 chord -> Tap-a-Chord Sheet opens -> dismiss -> navigate back -> Continue Playing shows La La Lost You.
      await tester.tap(find.text('FMaj7').first);
      await tester.pumpAndSettle();

      expect(find.text('Beginner Friendly • No Barre'), findsOneWidget);
      expect(find.text('Hear FMaj7 Strum'), findsOneWidget);

      await tester.tap(find.byTooltip('Close chord sheet'));
      await tester.pumpAndSettle();
      expect(find.text('Hear FMaj7 Strum'), findsNothing);

      await tester.tap(find.byTooltip('Back to Songbook'));
      await tester.pumpAndSettle();

      expect(find.text('CONTINUE PLAYING'), findsOneWidget);
      expect(find.text('La La Lost You'), findsWidgets);
      expect(repo.getLastPlayedSong()?.title, 'La La Lost You');

      // 5. Switch to Chords tab -> tap Practice on C <-> FMaj7 banner -> Switch Drill opens -> navigate back.
      await tester.tap(find.text('Chords'));
      await tester.pumpAndSettle();

      expect(find.text('PRACTICE TRANSITIONS'), findsOneWidget);
      expect(find.text('C ↔ FMaj7'), findsOneWidget);

      await tester.tap(find.text('Practice'));
      await tester.pumpAndSettle();

      expect(find.text('C → FMaj7'), findsOneWidget);
      expect(find.text('ANCHOR'), findsWidgets);
      expect(find.text('1 Anchor Finger Planted'), findsOneWidget);
      expect(find.text('Slow Metronome'), findsOneWidget);
      expect(find.text('60 BPM'), findsOneWidget);

      await tester.tap(find.byTooltip('Back to Chords'));
      await tester.pumpAndSettle();
      expect(find.text('PRACTICE TRANSITIONS'), findsOneWidget);

      // 6. Switch to Discover tab -> search for Oceans & Engines -> tap Save Offline -> Saved Offline -> Songbook Saved tab.
      await tester.tap(find.text('Discover'));
      await tester.pumpAndSettle();

      final Finder discoverSearchField = find.byWidgetPredicate(
        (Widget w) =>
            w is TextField &&
            w.decoration?.hintText == 'Search any song or artist...',
      );
      expect(discoverSearchField, findsOneWidget);

      await tester.enterText(discoverSearchField, 'Oceans & Engines');
      await tester.testTextInput.receiveAction(TextInputAction.search);
      await tester.pumpAndSettle();

      expect(
        find.byWidgetPredicate(
          (Widget w) => w is Text && w.data == 'Oceans & Engines',
        ),
        findsOneWidget,
      );
      final Finder saveButton = find.byTooltip('Save Offline');
      expect(saveButton, findsOneWidget);

      await tester.tap(saveButton);
      await tester.pumpAndSettle();

      expect(find.byTooltip('Saved Offline'), findsOneWidget);

      // Switch to Songbook tab -> scroll FilterPillRow to Saved -> tap Saved -> verify Oceans & Engines appears.
      await tester.tap(find.text('Songbook'));
      await tester.pumpAndSettle();

      final Finder pillScrollable = find.descendant(
        of: find.byType(FilterPillRow),
        matching: find.byType(Scrollable),
      );
      await tester.scrollUntilVisible(
        find.text('Saved'),
        120.0,
        scrollable: pillScrollable,
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('Saved'));
      await tester.pumpAndSettle();

      expect(
        find.byWidgetPredicate(
          (Widget w) => w is Text && w.data == 'Oceans & Engines',
        ),
        findsOneWidget,
      );
    },
  );
}
