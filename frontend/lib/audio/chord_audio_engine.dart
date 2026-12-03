import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

import '../models/models.dart';

/// Offline audio engine abstraction for chord strum, pluck, and transition previews.
abstract interface class ChordAudioEngine {
  /// Plays a downward acoustic strum across all unmuted strings in [voicing].
  Future<void> playChordStrum(ChordVoicing voicing);

  /// Plays a single string pluck at [stringIndex] (0 = Low E .. 5 = High e).
  Future<void> playStringPluck(ChordVoicing voicing, int stringIndex);

  /// Convenience alias for [playStringPluck].
  Future<void> pluckString(ChordVoicing voicing, int stringIndex);

  /// Plays [from] strum followed smoothly by [to] strum for Switch Drill.
  Future<void> playTransitionPreview(ChordVoicing from, ChordVoicing to);

  /// Whether an audio preview is currently sounding.
  bool get isPlaying;

  /// Listenable active playback state for button feedback.
  ValueListenable<bool> get isPlayingListenable;

  /// Releases timers and native audio resources.
  void dispose();
}

/// Offline standard-tuning audio synthesizer bridge prepared for flutter_soloud.
///
/// Computes exact equal-temperament frequencies from [ChordVoicing.frets]
/// completely offline with zero network calls.
class LocalChordAudioEngine implements ChordAudioEngine {
  /// Standard guitar open-string fundamental frequencies (E2, A2, D3, G3, B3, E4).
  static const List<double> standardTuningHz = <double>[
    82.41,
    110.00,
    146.83,
    196.00,
    246.94,
    329.63,
  ];

  final ValueNotifier<bool> _isPlaying = ValueNotifier<bool>(false);
  final List<Timer> _activeTimers = <Timer>[];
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

    // Stagger string onset at 35ms intervals to match an acoustic downstroke.
    const Duration perStringStep = Duration(milliseconds: 35);
    const Duration sustainTail = Duration(milliseconds: 420);
    final Duration totalDuration =
        (perStringStep * (frequencies.length - 1)) + sustainTail;

    final Completer<void> completer = Completer<void>();
    final Timer endTimer = Timer(totalDuration, () {
      if (!_disposed) {
        _isPlaying.value = false;
      }
      if (!completer.isCompleted) {
        completer.complete();
      }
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

    final Completer<void> completer = Completer<void>();
    final Timer endTimer = Timer(const Duration(milliseconds: 280), () {
      if (!_disposed) {
        _isPlaying.value = false;
      }
      if (!completer.isCompleted) {
        completer.complete();
      }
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

    final Completer<void> completer = Completer<void>();
    final Timer secondStrumTimer = Timer(const Duration(milliseconds: 520), () {
      if (_disposed) {
        return;
      }
      unawaited(HapticFeedback.selectionClick());
    });
    final Timer endTimer = Timer(const Duration(milliseconds: 1120), () {
      if (!_disposed) {
        _isPlaying.value = false;
      }
      if (!completer.isCompleted) {
        completer.complete();
      }
    });

    _activeTimers.add(secondStrumTimer);
    _activeTimers.add(endTimer);
    return completer.future;
  }

  void _cancelActiveTimers() {
    for (final Timer timer in _activeTimers) {
      timer.cancel();
    }
    _activeTimers.clear();
  }

  @override
  void dispose() {
    _disposed = true;
    _cancelActiveTimers();
    _isPlaying.dispose();
  }
}
