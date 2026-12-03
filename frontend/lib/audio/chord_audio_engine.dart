import 'dart:async';
import 'dart:io';
import 'dart:math' as math;

import 'package:audioplayers/audioplayers.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../models/models.dart';
import 'acoustic_wav_synth.dart';

/// Injectable local WAV playback backend used by [LocalChordAudioEngine].
abstract interface class AudioBytePlayer {
  /// Plays a complete RIFF/WAVE buffer from memory.
  Future<void> playWav(Uint8List wavBytes);

  /// Stops any currently playing buffer.
  Future<void> stop();

  /// Releases native audio player resources.
  void dispose();
}

/// Safe [AudioPlayer] wrapper backed by in-memory [BytesSource].
///
/// Short-circuits in headless `flutter test` bindings and catches
/// [MissingPluginException] / [PlatformException] so headless widget tests and
/// unsupported targets become silent no-ops without hanging `FakeAsync`.
class AudioPlayersBytePlayer implements AudioBytePlayer {
  AudioPlayer? _player;
  bool _disabled = _isHeadlessTestEnvironment();
  bool _disposed = false;

  static bool _isHeadlessTestEnvironment() {
    if (!kIsWeb && Platform.environment.containsKey('FLUTTER_TEST')) {
      return true;
    }
    try {
      final String bindingName = WidgetsBinding.instance.runtimeType.toString();
      if (bindingName.contains('TestWidgetsFlutterBinding')) {
        return true;
      }
    } catch (_) {
      // No initialized WidgetsBinding (e.g. pure Dart unit test).
      return true;
    }
    return false;
  }

  AudioPlayer? _ensurePlayer() {
    if (_disposed || _disabled) {
      return null;
    }
    if (_player != null) {
      return _player;
    }
    try {
      final AudioPlayer created = AudioPlayer();
      unawaited(
        created.setReleaseMode(ReleaseMode.stop).catchError((Object _) {}),
      );
      _player = created;
      return created;
    } on MissingPluginException {
      _disabled = true;
      return null;
    } on PlatformException {
      _disabled = true;
      return null;
    } on UnimplementedError {
      _disabled = true;
      return null;
    }
  }

  @override
  Future<void> playWav(Uint8List wavBytes) async {
    if (_disposed || _disabled || wavBytes.isEmpty) {
      return;
    }
    try {
      final AudioPlayer? player = _ensurePlayer();
      if (player == null) {
        return;
      }
      await player.stop();
      await player.play(BytesSource(wavBytes));
    } on MissingPluginException {
      _disabled = true;
    } on PlatformException {
      // Ignore transient platform audio errors without disrupting practice.
    } on UnimplementedError {
      _disabled = true;
    }
  }

  @override
  Future<void> stop() async {
    if (_disposed || _disabled || _player == null) {
      return;
    }
    try {
      await _player!.stop();
    } on MissingPluginException {
      _disabled = true;
    } on PlatformException {
      // Safe no-op on platform error.
    } on UnimplementedError {
      _disabled = true;
    }
  }

  @override
  void dispose() {
    _disposed = true;
    final AudioPlayer? player = _player;
    _player = null;
    if (player == null) {
      return;
    }
    try {
      unawaited(player.dispose().catchError((Object _) {}));
    } on MissingPluginException {
      _disabled = true;
    } on PlatformException {
      // Safe no-op on platform error.
    } on UnimplementedError {
      _disabled = true;
    }
  }
}

/// Offline audio engine abstraction for chord strum, pluck, transition, and
/// metronome previews.
abstract interface class ChordAudioEngine {
  /// Plays a downward acoustic strum across all unmuted strings in [voicing].
  Future<void> playChordStrum(ChordVoicing voicing);

  /// Plays a single string pluck at [stringIndex] (0 = Low E .. 5 = High e).
  Future<void> playStringPluck(ChordVoicing voicing, int stringIndex);

  /// Convenience alias for [playStringPluck].
  Future<void> pluckString(ChordVoicing voicing, int stringIndex);

  /// Plays [from] strum followed smoothly by [to] strum for Switch Drill.
  Future<void> playTransitionPreview(ChordVoicing from, ChordVoicing to);

  /// Plays a soft woodblock metronome beat ([accented] on bar downbeats).
  Future<void> playMetronomeTick({bool accented = false});

  /// Whether an audio preview is currently sounding.
  bool get isPlaying;

  /// Listenable active playback state for button feedback.
  ValueListenable<bool> get isPlayingListenable;

  /// Releases timers and native audio resources.
  void dispose();
}

/// Offline Karplus-Strong acoustic guitar and woodblock metronome engine.
///
/// Computes exact equal-temperament frequencies from [ChordVoicing.frets] and
/// synthesizes 16-bit PCM WAV buffers in memory with zero network calls.
class LocalChordAudioEngine implements ChordAudioEngine {
  LocalChordAudioEngine({
    AudioBytePlayer? player,
    AudioBytePlayer? metronomePlayer,
    AcousticWavSynth? synth,
  })  : _player = player ?? AudioPlayersBytePlayer(),
        _metronomePlayer = metronomePlayer ?? AudioPlayersBytePlayer(),
        _synth = synth ?? AcousticWavSynth();

  /// Standard guitar open-string fundamental frequencies (E2, A2, D3, G3, B3, E4).
  static const List<double> standardTuningHz = <double>[
    82.41,
    110.00,
    146.83,
    196.00,
    246.94,
    329.63,
  ];

  final AudioBytePlayer _player;
  final AudioBytePlayer _metronomePlayer;
  final AcousticWavSynth _synth;
  final ValueNotifier<bool> _isPlaying = ValueNotifier<bool>(false);
  final List<Timer> _activeTimers = <Timer>[];
  final List<Completer<void>> _pendingCompleters = <Completer<void>>[];
  bool _disposed = false;

  @override
  bool get isPlaying => _isPlaying.value;

  @override
  ValueListenable<bool> get isPlayingListenable => _isPlaying;

  /// Computes the pitch in Hz for [stringIndex] (0..5) or null when muted (-1).
  double? frequencyForString(ChordVoicing voicing, int stringIndex) {
    if (stringIndex < 0 ||
        stringIndex >= standardTuningHz.length ||
        stringIndex >= voicing.frets.length) {
      return null;
    }
    final int fret = voicing.frets[stringIndex];
    if (fret < 0) {
      return null;
    }
    final double openHz = standardTuningHz[stringIndex];
    return openHz * math.pow(2.0, fret / 12.0);
  }

  /// Computes the active string frequencies for a Low-E-to-High-e strum.
  List<double> computeStrumFrequencies(ChordVoicing voicing) {
    final List<double> frequencies = <double>[];
    for (int i = 0; i < standardTuningHz.length; i++) {
      final double? hz = frequencyForString(voicing, i);
      if (hz != null) {
        frequencies.add(hz);
      }
    }
    return List<double>.unmodifiable(frequencies);
  }

  @override
  Future<void> playChordStrum(ChordVoicing voicing) async {
    if (_disposed) {
      return;
    }
    _cancelActiveTimers();

    final List<double> frequencies = computeStrumFrequencies(voicing);
    if (frequencies.isEmpty) {
      return;
    }

    _isPlaying.value = true;
    unawaited(HapticFeedback.selectionClick());

    final Uint8List wavBytes = _synth.synthesizeStrumWav(
      frequencies,
      staggerMs: 35,
      sustainMs: 880,
    );
    unawaited(_player.playWav(wavBytes));

    // Stagger string onset at 35ms intervals to match an acoustic downstroke.
    const Duration perStringStep = Duration(milliseconds: 35);
    const Duration sustainTail = Duration(milliseconds: 420);
    final Duration totalDuration =
        (perStringStep * (frequencies.length - 1)) + sustainTail;

    final Completer<void> completer = Completer<void>();
    _pendingCompleters.add(completer);
    final Timer endTimer = Timer(totalDuration, () {
      if (!_disposed) {
        _isPlaying.value = false;
      }
      _complete(completer);
    });
    _activeTimers.add(endTimer);
    return completer.future;
  }

  @override
  Future<void> playStringPluck(ChordVoicing voicing, int stringIndex) async {
    if (_disposed) {
      return;
    }
    final double? hz = frequencyForString(voicing, stringIndex);
    if (hz == null) {
      unawaited(HapticFeedback.lightImpact());
      return;
    }

    _cancelActiveTimers();
    _isPlaying.value = true;
    unawaited(HapticFeedback.selectionClick());

    final Uint8List wavBytes = _synth.synthesizePluckWav(hz, durationMs: 720);
    unawaited(_player.playWav(wavBytes));

    final Completer<void> completer = Completer<void>();
    _pendingCompleters.add(completer);
    final Timer endTimer = Timer(const Duration(milliseconds: 280), () {
      if (!_disposed) {
        _isPlaying.value = false;
      }
      _complete(completer);
    });
    _activeTimers.add(endTimer);
    return completer.future;
  }

  @override
  Future<void> pluckString(ChordVoicing voicing, int stringIndex) {
    return playStringPluck(voicing, stringIndex);
  }

  @override
  Future<void> playTransitionPreview(ChordVoicing from, ChordVoicing to) async {
    if (_disposed) {
      return;
    }
    _cancelActiveTimers();

    final List<double> fromFreqs = computeStrumFrequencies(from);
    final List<double> toFreqs = computeStrumFrequencies(to);
    if (fromFreqs.isEmpty && toFreqs.isEmpty) {
      return;
    }

    _isPlaying.value = true;
    unawaited(HapticFeedback.selectionClick());

    if (fromFreqs.isNotEmpty) {
      final Uint8List fromWav = _synth.synthesizeStrumWav(
        fromFreqs,
        staggerMs: 35,
        sustainMs: 520,
      );
      unawaited(_player.playWav(fromWav));
    }

    final Uint8List? toWav = toFreqs.isNotEmpty
        ? _synth.synthesizeStrumWav(
            toFreqs,
            staggerMs: 35,
            sustainMs: 650,
          )
        : null;

    final Completer<void> completer = Completer<void>();
    _pendingCompleters.add(completer);
    final Timer secondStrumTimer = Timer(const Duration(milliseconds: 520), () {
      if (_disposed) {
        return;
      }
      unawaited(HapticFeedback.selectionClick());
      if (toWav != null) {
        unawaited(_player.playWav(toWav));
      }
    });
    final Timer endTimer = Timer(const Duration(milliseconds: 1120), () {
      if (!_disposed) {
        _isPlaying.value = false;
      }
      _complete(completer);
    });

    _activeTimers.add(secondStrumTimer);
    _activeTimers.add(endTimer);
    return completer.future;
  }

  @override
  Future<void> playMetronomeTick({bool accented = false}) async {
    if (_disposed) {
      return;
    }
    final Uint8List tickWav =
        _synth.synthesizeMetronomeTickWav(accented: accented);
    await _metronomePlayer.playWav(tickWav);
  }

  void _complete(Completer<void> completer) {
    _pendingCompleters.remove(completer);
    if (!completer.isCompleted) {
      completer.complete();
    }
  }

  void _cancelActiveTimers() {
    for (final Timer timer in _activeTimers) {
      timer.cancel();
    }
    _activeTimers.clear();
    final List<Completer<void>> pending =
        List<Completer<void>>.of(_pendingCompleters);
    _pendingCompleters.clear();
    for (final Completer<void> completer in pending) {
      if (!completer.isCompleted) {
        completer.complete();
      }
    }
  }

  @override
  void dispose() {
    _disposed = true;
    _cancelActiveTimers();
    _player.dispose();
    _metronomePlayer.dispose();
    _isPlaying.dispose();
  }
}
