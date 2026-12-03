import 'dart:collection';
import 'dart:math' as math;
import 'dart:typed_data';

/// Pure-Dart offline Karplus-Strong acoustic guitar string synthesizer and
/// soft woodblock metronome tick generator.
///
/// Produces 16-bit PCM mono 22050 Hz RIFF/WAVE [Uint8List] buffers in memory
/// with lightweight caching and zero external assets or network calls.
class AcousticWavSynth {
  AcousticWavSynth({this.maxCacheEntries = 48});

  static const int sampleRate = 22050;
  static const int _bitsPerSample = 16;
  static const int _numChannels = 1;

  final int maxCacheEntries;
  final LinkedHashMap<String, Uint8List> _wavCache =
      LinkedHashMap<String, Uint8List>();

  /// Synthesizes and caches a single acoustic string pluck WAV buffer.
  Uint8List synthesizePluckWav(
    double frequencyHz, {
    int durationMs = 720,
  }) {
    final double clampedHz = frequencyHz.clamp(55.0, 1400.0);
    final int clampedMs = durationMs.clamp(80, 3000);
    final String key = 'pluck:${clampedHz.toStringAsFixed(2)}:$clampedMs';
    final Uint8List? cached = _getCached(key);
    if (cached != null) {
      return cached;
    }

    final Float64List samples = synthesizePluckSamples(
      clampedHz,
      durationMs: clampedMs,
    );
    final Uint8List wav = encodePcm16MonoWav(samples);
    _putCached(key, wav);
    return wav;
  }

  /// Synthesizes and caches a multi-string strum WAV buffer staggered by [staggerMs].
  Uint8List synthesizeStrumWav(
    List<double> frequenciesHz, {
    int staggerMs = 35,
    int sustainMs = 880,
  }) {
    if (frequenciesHz.isEmpty) {
      return encodePcm16MonoWav(Float64List(0));
    }

    final List<double> normalized = frequenciesHz
        .map((double hz) => hz.clamp(55.0, 1400.0))
        .toList(growable: false);
    final int clampedStagger = staggerMs.clamp(0, 200);
    final int clampedSustain = sustainMs.clamp(120, 3000);

    final String key =
        'strum:${normalized.map((double hz) => hz.toStringAsFixed(2)).join(",")}:$clampedStagger:$clampedSustain';
    final Uint8List? cached = _getCached(key);
    if (cached != null) {
      return cached;
    }

    final int staggerSamples = (clampedStagger * sampleRate) ~/ 1000;
    final int sustainSamples = (clampedSustain * sampleRate) ~/ 1000;
    final int totalSamples =
        ((normalized.length - 1) * staggerSamples) + sustainSamples;
    final Float64List mix = Float64List(totalSamples);
    final double gain = 0.78 / math.sqrt(normalized.length);

    for (int i = 0; i < normalized.length; i++) {
      final int offset = i * staggerSamples;
      final int remainingSamples = totalSamples - offset;
      final int stringDurationMs =
          ((remainingSamples * 1000) / sampleRate).ceil();
      final Float64List stringSamples = synthesizePluckSamples(
        normalized[i],
        durationMs: stringDurationMs,
      );
      final int count = math.min(stringSamples.length, remainingSamples);
      for (int s = 0; s < count; s++) {
        mix[offset + s] += stringSamples[s] * gain;
      }
    }

    final Uint8List wav = encodePcm16MonoWav(mix);
    _putCached(key, wav);
    return wav;
  }

  /// Synthesizes and caches a soft woodblock metronome tick WAV buffer.
  Uint8List synthesizeMetronomeTickWav({bool accented = false}) {
    final String key = accented ? 'tick:accented' : 'tick:regular';
    final Uint8List? cached = _getCached(key);
    if (cached != null) {
      return cached;
    }

    const int durationMs = 65;
    const int totalSamples = (durationMs * sampleRate) ~/ 1000;
    final Float64List samples = Float64List(totalSamples);

    final double f1 = accented ? 1120.0 : 840.0;
    final double f2 = accented ? 1680.0 : 1260.0;
    final double peak = accented ? 0.76 : 0.54;
    final double decaySec = accented ? 0.011 : 0.0095;
    final int attackSamples = (0.002 * sampleRate).round();
    final int fadeOutSamples = (0.010 * sampleRate).round();

    for (int i = 0; i < totalSamples; i++) {
      final double t = i / sampleRate;
      final double envAttack =
          i < attackSamples ? (i / attackSamples) : 1.0;
      final double envDecay = math.exp(-t / decaySec);
      final int fromEnd = totalSamples - 1 - i;
      final double envTail =
          fromEnd < fadeOutSamples ? (fromEnd / fadeOutSamples) : 1.0;
      final double tone = (0.72 * math.sin(2.0 * math.pi * f1 * t)) +
          (0.28 * math.sin(2.0 * math.pi * f2 * t));
      samples[i] = tone * peak * envAttack * envDecay * envTail;
    }

    final Uint8List wav = encodePcm16MonoWav(samples);
    _putCached(key, wav);
    return wav;
  }

  /// Generates normalized [-1.0, 1.0] Karplus-Strong plucked string samples.
  Float64List synthesizePluckSamples(
    double frequencyHz, {
    int durationMs = 720,
  }) {
    final double clampedHz = frequencyHz.clamp(55.0, 1400.0);
    final int totalSamples = ((durationMs * sampleRate) ~/ 1000).clamp(1, 90000);
    final int delayLength =
        (sampleRate / clampedHz).round().clamp(4, sampleRate ~/ 20);
    final Float64List delayLine = Float64List(delayLength);

    // Deterministic xorshift32 noise burst smoothed for warm fingerstyle attack.
    int seed = (clampedHz * 100).round() ^ 0x5A17C3;
    if (seed == 0) {
      seed = 0x13579BDF;
    }
    double sum = 0.0;
    double prevRaw = 0.0;
    for (int i = 0; i < delayLength; i++) {
      seed ^= (seed << 13) & 0xFFFFFFFF;
      seed ^= (seed >> 17);
      seed ^= (seed << 5) & 0xFFFFFFFF;
      final double white = ((seed & 0xFFFF) / 32767.5) - 1.0;
      final double warm = (0.55 * prevRaw) + (0.45 * white);
      prevRaw = warm;
      delayLine[i] = warm;
      sum += warm;
    }
    final double dcOffset = sum / delayLength;
    for (int i = 0; i < delayLength; i++) {
      delayLine[i] -= dcOffset;
    }

    final double damping =
        (0.995 - ((clampedHz / 1200.0) * 0.004)).clamp(0.988, 0.996);
    final int attackSamples = math.min((0.003 * sampleRate).round(), totalSamples);
    final int tailFadeSamples =
        math.min((0.035 * sampleRate).round(), totalSamples ~/ 3);

    final Float64List output = Float64List(totalSamples);
    int cursor = 0;

    for (int i = 0; i < totalSamples; i++) {
      final double current = delayLine[cursor];
      final int nextIndex = (cursor + 1) % delayLength;
      final double averaged = 0.5 * (current + delayLine[nextIndex]);
      delayLine[cursor] = damping * averaged;
      cursor = nextIndex;

      double env = 1.0;
      if (attackSamples > 0 && i < attackSamples) {
        env *= i / attackSamples;
      }
      final int remaining = totalSamples - 1 - i;
      if (tailFadeSamples > 0 && remaining < tailFadeSamples) {
        env *= remaining / tailFadeSamples;
      }
      output[i] = current * env * 0.85;
    }

    return output;
  }

  /// Encodes floating-point mono samples into a 16-bit PCM RIFF/WAVE buffer.
  Uint8List encodePcm16MonoWav(List<double> samples) {
    final int dataBytes = samples.length * (_bitsPerSample ~/ 8);
    final int totalBytes = 44 + dataBytes;
    final ByteData header = ByteData(totalBytes);

    // 'RIFF'
    header.setUint8(0, 0x52);
    header.setUint8(1, 0x49);
    header.setUint8(2, 0x46);
    header.setUint8(3, 0x46);
    header.setUint32(4, 36 + dataBytes, Endian.little);
    // 'WAVE'
    header.setUint8(8, 0x57);
    header.setUint8(9, 0x41);
    header.setUint8(10, 0x56);
    header.setUint8(11, 0x45);
    // 'fmt '
    header.setUint8(12, 0x66);
    header.setUint8(13, 0x6D);
    header.setUint8(14, 0x74);
    header.setUint8(15, 0x20);
    header.setUint32(16, 16, Endian.little);
    header.setUint16(20, 1, Endian.little); // PCM format
    header.setUint16(22, _numChannels, Endian.little);
    header.setUint32(24, sampleRate, Endian.little);
    header.setUint32(
      28,
      sampleRate * _numChannels * (_bitsPerSample ~/ 8),
      Endian.little,
    );
    header.setUint16(32, _numChannels * (_bitsPerSample ~/ 8), Endian.little);
    header.setUint16(34, _bitsPerSample, Endian.little);
    // 'data'
    header.setUint8(36, 0x64);
    header.setUint8(37, 0x61);
    header.setUint8(38, 0x74);
    header.setUint8(39, 0x61);
    header.setUint32(40, dataBytes, Endian.little);

    for (int i = 0; i < samples.length; i++) {
      final double clamped = samples[i].clamp(-0.98, 0.98);
      final int pcm = (clamped * 32767.0).round().clamp(-32768, 32767);
      header.setInt16(44 + (i * 2), pcm, Endian.little);
    }

    return header.buffer.asUint8List();
  }

  Uint8List? _getCached(String key) {
    final Uint8List? value = _wavCache.remove(key);
    if (value != null) {
      _wavCache[key] = value;
    }
    return value;
  }

  void _putCached(String key, Uint8List value) {
    if (maxCacheEntries <= 0) {
      return;
    }
    _wavCache.remove(key);
    _wavCache[key] = value;
    while (_wavCache.length > maxCacheEntries) {
      _wavCache.remove(_wavCache.keys.first);
    }
  }
}
