import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:he_ketiyama/audio/acoustic_wav_synth.dart';
import 'package:he_ketiyama/audio/chord_audio_engine.dart';
import 'package:he_ketiyama/models/models.dart';
import 'package:he_ketiyama/repositories/bundled_local_song_repository.dart';
import 'package:he_ketiyama/screens/chord_learner_screen.dart';
import 'package:he_ketiyama/screens/song_player_screen.dart';
import 'package:he_ketiyama/services/screen_wakelock.dart';
import 'package:he_ketiyama/theme/warm_paper_theme.dart';
import 'package:material_ui/material_ui.dart';

void _expectValidPcm16MonoWav(
  Uint8List wav, {
  required int expectedSampleRate,
}) {
  expect(wav.length, greaterThan(44));

  // RIFF / WAVE / fmt / data ASCII chunk IDs
  expect(ascii.decode(wav.sublist(0, 4)), 'RIFF');
  expect(ascii.decode(wav.sublist(8, 12)), 'WAVE');
  expect(ascii.decode(wav.sublist(12, 16)), 'fmt ');
  expect(ascii.decode(wav.sublist(36, 40)), 'data');

  final ByteData view = ByteData.sublistView(wav);
  final int riffSize = view.getUint32(4, Endian.little);
  final int fmtSize = view.getUint32(16, Endian.little);
  final int audioFormat = view.getUint16(20, Endian.little);
  final int numChannels = view.getUint16(22, Endian.little);
  final int sampleRate = view.getUint32(24, Endian.little);
  final int byteRate = view.getUint32(28, Endian.little);
  final int blockAlign = view.getUint16(32, Endian.little);
  final int bitsPerSample = view.getUint16(34, Endian.little);
  final int dataSize = view.getUint32(40, Endian.little);

  expect(riffSize, wav.length - 8);
  expect(fmtSize, 16);
  expect(audioFormat, 1); // PCM
  expect(numChannels, 1); // Mono
  expect(sampleRate, expectedSampleRate);
  expect(bitsPerSample, 16);
  expect(blockAlign, 2);
  expect(byteRate, expectedSampleRate * 2);
  expect(dataSize, wav.length - 44);
  expect(dataSize, greaterThan(0));

  // Verify non-empty audible PCM energy (at least one non-zero 16-bit sample).
  int peakAbs = 0;
  for (int offset = 44; offset + 1 < wav.length; offset += 2) {
    final int sample = view.getInt16(offset, Endian.little).abs();
    if (sample > peakAbs) {
      peakAbs = sample;
    }
  }
  expect(peakAbs, greaterThan(100));
}

void main() {
  test('AcousticWavSynth produces valid RIFF/WAVE headers and non-empty PCM audio', () {
    final AcousticWavSynth synth = AcousticWavSynth();

    // 1. Karplus-Strong single-string pluck
    final Uint8List pluckWav = synth.synthesizePluckWav(196.00, durationMs: 320);
    _expectValidPcm16MonoWav(pluckWav, expectedSampleRate: 22050);

    // Cached buffer returned identically
    final Uint8List pluckCached = synth.synthesizePluckWav(196.00, durationMs: 320);
    expect(identical(pluckWav, pluckCached), isTrue);

    // 2. Karplus-Strong multi-string strum (35ms stagger)
    final Uint8List strumWav = synth.synthesizeStrumWav(
      const <double>[130.81, 164.81, 196.00, 261.63, 329.63],
      staggerMs: 35,
      sustainMs: 420,
    );
    _expectValidPcm16MonoWav(strumWav, expectedSampleRate: 22050);

    // 3. Regular and accented woodblock metronome ticks
    final Uint8List regularTick =
        synth.synthesizeMetronomeTickWav(accented: false);
    final Uint8List accentedTick =
        synth.synthesizeMetronomeTickWav(accented: true);
    _expectValidPcm16MonoWav(regularTick, expectedSampleRate: 22050);
    _expectValidPcm16MonoWav(accentedTick, expectedSampleRate: 22050);
    expect(regularTick, isNot(equals(accentedTick)));
  });

  testWidgets(
    'headless LocalChordAudioEngine and ScreenWakelock never throw',
    (WidgetTester tester) async {
      final LocalChordAudioEngine engine = LocalChordAudioEngine();
      final BundledLocalSongRepository repo = BundledLocalSongRepository();
      final ChordVoicing cChord = repo.getChordBySymbol('C')!;
      final ChordVoicing fMaj7Chord = repo.getChordBySymbol('FMaj7')!;

      // Direct engine and wakelock calls in headless test binding must never throw.
      await ScreenWakelock.enable();
      await ScreenWakelock.disable();

      await expectLater(engine.playMetronomeTick(accented: true), completes);
      await expectLater(engine.playMetronomeTick(accented: false), completes);

      final Future<void> pluckFuture = engine.playStringPluck(cChord, 1);
      await tester.pump(const Duration(milliseconds: 300));
      await expectLater(pluckFuture, completes);

      final Future<void> strumFuture = engine.playChordStrum(fMaj7Chord);
      await tester.pump(const Duration(milliseconds: 700));
      await expectLater(strumFuture, completes);

      final Future<void> transitionFuture =
          engine.playTransitionPreview(cChord, fMaj7Chord);
      await tester.pump(const Duration(milliseconds: 1200));
      await expectLater(transitionFuture, completes);

      engine.dispose();

      // Also verify SongPlayerScreen auto-scroll + ChordLearnerScreen metronome
      // trigger ScreenWakelock & LocalChordAudioEngine safely in widget trees.
      tester.view.physicalSize = const Size(412, 480);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      await tester.pumpWidget(
        MaterialApp(
          theme: WarmPaperTheme.light(),
          home: SongPlayerScreen(
            songId: 'niki-la-la-lost-you',
            repository: repo,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byIcon(Icons.play_arrow_rounded));
      await tester.pump(const Duration(milliseconds: 100));
      final Finder pauseFinder = find.byIcon(Icons.pause_rounded);
      if (pauseFinder.evaluate().isNotEmpty) {
        await tester.tap(pauseFinder);
      }
      await tester.pumpAndSettle();

      tester.view.physicalSize = const Size(412, 915);
      await tester.pumpWidget(
        MaterialApp(
          theme: WarmPaperTheme.light(),
          home: ChordLearnerScreen(
            repository: repo,
            initialChordSymbol: 'C',
            initialTargetSymbol: 'FMaj7',
            startInSwitchDrill: true,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.scrollUntilVisible(
        find.text('Slow Metronome'),
        200.0,
        scrollable: find.byWidgetPredicate(
          (Widget w) =>
              w is Scrollable &&
              (w.axisDirection == AxisDirection.down ||
                  w.axisDirection == AxisDirection.up),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('Slow Metronome'));
      await tester.pump(const Duration(milliseconds: 1050));
      await tester.tap(find.text('Stop Metronome'));
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
    },
  );
}
