import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/rendering.dart';
import 'package:flutter/scheduler.dart';
import 'package:material_ui/material_ui.dart';

import '../audio/chord_audio_engine.dart';
import '../models/models.dart';
import '../repositories/local_song_repository.dart';
import '../services/screen_wakelock.dart';
import '../theme/warm_paper_theme.dart';
import '../widgets/guitar_fretboard.dart';
import '../widgets/tap_a_chord_sheet.dart';

/// 60cm-legible hands-free Song Player with sticky controls, pinned chord
/// strip, aligned tappable chords, and floating charcoal Auto-Scroll dock.
class SongPlayerScreen extends StatefulWidget {
  const SongPlayerScreen({
    super.key,
    required this.songId,
    required this.repository,
    this.audioEngine,
    this.initialEasyMode,
  });

  final String songId;
  final LocalSongRepository repository;
  final ChordAudioEngine? audioEngine;
  final bool? initialEasyMode;

  @override
  State<SongPlayerScreen> createState() => _SongPlayerScreenState();
}

class _SongPlayerScreenState extends State<SongPlayerScreen>
    with SingleTickerProviderStateMixin {
  final ScrollController _scrollController = ScrollController();
  late final ChordAudioEngine _audioEngine;
  late final bool _ownsAudioEngine;
  late final Ticker _autoScrollTicker;

  late bool _easyMode;
  late double _lyricFontSize;
  late double _scrollSpeed;
  bool _isAutoScrolling = false;
  Duration? _lastTickElapsed;

  static const double _basePixelsPerSecond = 28.0;
  static const double _minSpeed = 0.5;
  static const double _maxSpeed = 2.0;
  static const double _speedStep = 0.1;

  @override
  void initState() {
    super.initState();
    _ownsAudioEngine = widget.audioEngine == null;
    _audioEngine = widget.audioEngine ?? LocalChordAudioEngine();
    if (widget.initialEasyMode != null) {
      _easyMode = widget.initialEasyMode!;
      widget.repository.setEasyMode(_easyMode);
    } else {
      _easyMode = widget.repository.getEasyMode();
    }
    _lyricFontSize = _snapToFontStep(
      WarmPaperTokens.lyricBodySize * widget.repository.getFontScale(),
    );

    final SongDetail initialDetail = widget.repository.getSongDetail(
      widget.songId,
      easyMode: _easyMode,
      transposeSemitones: 0,
    );
    _scrollSpeed = initialDetail.lastScrollSpeed.clamp(_minSpeed, _maxSpeed);
    _autoScrollTicker = createTicker(_onAutoScrollTick);
  }

  @override
  void dispose() {
    unawaited(ScreenWakelock.disable());
    _autoScrollTicker.dispose();
    _scrollController.dispose();
    if (_ownsAudioEngine) {
      _audioEngine.dispose();
    }
    super.dispose();
  }

  double _snapToFontStep(double candidate) {
    double best = WarmPaperTokens.lyricFontScaleSteps.first;
    double bestDiff = (candidate - best).abs();
    for (final double step in WarmPaperTokens.lyricFontScaleSteps) {
      final double diff = (candidate - step).abs();
      if (diff < bestDiff) {
        best = step;
        bestDiff = diff;
      }
    }
    return best;
  }

  void _onAutoScrollTick(Duration elapsed) {
    if (!_isAutoScrolling || !_scrollController.hasClients) {
      _lastTickElapsed = elapsed;
      return;
    }
    final Duration? prev = _lastTickElapsed;
    _lastTickElapsed = elapsed;
    if (prev == null) {
      return;
    }

    final double dtSeconds =
        (elapsed.inMicroseconds - prev.inMicroseconds) / 1000000.0;
    if (dtSeconds <= 0) {
      return;
    }

    final ScrollPosition position = _scrollController.position;
    final double delta = _basePixelsPerSecond * _scrollSpeed * dtSeconds;
    final double nextOffset = position.pixels + delta;

    if (nextOffset >= position.maxScrollExtent) {
      _scrollController.jumpTo(position.maxScrollExtent);
      _pauseAutoScroll();
      return;
    }
    _scrollController.jumpTo(nextOffset);
  }

  void _toggleAutoScroll() {
    if (_isAutoScrolling) {
      _pauseAutoScroll();
    } else {
      _startAutoScroll();
    }
  }

  void _startAutoScroll() {
    if (_isAutoScrolling) {
      return;
    }
    _lastTickElapsed = null;
    unawaited(ScreenWakelock.enable());
    setState(() {
      _isAutoScrolling = true;
    });
    if (!_autoScrollTicker.isActive) {
      _autoScrollTicker.start();
    }
  }

  void _pauseAutoScroll() {
    if (!_isAutoScrolling && !_autoScrollTicker.isActive) {
      return;
    }
    if (_autoScrollTicker.isActive) {
      _autoScrollTicker.stop();
    }
    _lastTickElapsed = null;
    unawaited(ScreenWakelock.disable());
    if (mounted) {
      setState(() {
        _isAutoScrolling = false;
      });
    }
  }

  void _toggleEasyMode() {
    final bool next = !_easyMode;
    widget.repository.setEasyMode(next);
    setState(() {
      _easyMode = next;
    });
  }

  void _cycleFontSize() {
    const List<double> steps = WarmPaperTokens.lyricFontScaleSteps;
    final int currentIdx = steps.indexOf(_lyricFontSize);
    final int nextIdx = (currentIdx + 1) % steps.length;
    final double nextSize = steps[nextIdx];
    widget.repository.setFontScale(nextSize / WarmPaperTokens.lyricBodySize);
    setState(() {
      _lyricFontSize = nextSize;
    });
  }

  void _adjustScrollSpeed(double delta) {
    final double updated = ((_scrollSpeed + delta) * 10.0).round() / 10.0;
    final double clamped = updated.clamp(_minSpeed, _maxSpeed);
    widget.repository.updateScrollSpeed(widget.songId, clamped);
    setState(() {
      _scrollSpeed = clamped;
    });
  }

  void _openChordSheet(String symbol) {
    showTapAChordSheet(
      context: context,
      chordSymbol: symbol,
      repository: widget.repository,
      audioEngine: _audioEngine,
    );
  }

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final SongDetail detail = widget.repository.getSongDetail(
      widget.songId,
      easyMode: _easyMode,
      transposeSemitones: 0,
    );

    return Scaffold(
      backgroundColor: colors.bgPaper,
      body: SafeArea(
        child: Stack(
          children: <Widget>[
            Column(
              children: <Widget>[
                _StickyPlayerHeader(
                  detail: detail,
                  easyMode: _easyMode,
                  lyricFontSize: _lyricFontSize,
                  onBack: () => Navigator.of(context).pop(),
                  onToggleEasyMode: _toggleEasyMode,
                  onCycleFontSize: _cycleFontSize,
                ),
                _PinnedChordStrip(
                  activeChords: detail.activeChords,
                  repository: widget.repository,
                  onTapChord: _openChordSheet,
                ),
                Expanded(
                  child: NotificationListener<UserScrollNotification>(
                    onNotification: (UserScrollNotification notification) {
                      if (_isAutoScrolling &&
                          notification.direction != ScrollDirection.idle) {
                        _pauseAutoScroll();
                      }
                      return false;
                    },
                    child: ListView(
                      controller: _scrollController,
                      padding: const EdgeInsets.fromLTRB(
                        WarmPaperTokens.screenHorizontalPadding,
                        WarmPaperTokens.space20,
                        WarmPaperTokens.screenHorizontalPadding,
                        128.0,
                      ),
                      children: <Widget>[
                        for (final SongSection section in detail.sections) ...<Widget>[
                          Text(
                            '[${section.label.toUpperCase()}]',
                            style: WarmPaperTypography.sectionTag(colors),
                          ),
                          const SizedBox(height: WarmPaperTokens.space12),
                          for (final LyricLine line in section.lines) ...<Widget>[
                            _AlignedChordLyricLine(
                              line: line,
                              lyricFontSize: _lyricFontSize,
                              onTapChord: _openChordSheet,
                            ),
                            const SizedBox(height: WarmPaperTokens.space16),
                          ],
                          const SizedBox(height: WarmPaperTokens.space12),
                        ],
                      ],
                    ),
                  ),
                ),
              ],
            ),
            Positioned(
              left: WarmPaperTokens.screenHorizontalPadding,
              right: WarmPaperTokens.screenHorizontalPadding,
              bottom: WarmPaperTokens.space16,
              child: Center(
                child: _FloatingAutoScrollDock(
                  isPlaying: _isAutoScrolling,
                  scrollSpeed: _scrollSpeed,
                  strummingPattern: detail.strummingPattern,
                  onTogglePlay: _toggleAutoScroll,
                  onDecreaseSpeed: () => _adjustScrollSpeed(-_speedStep),
                  onIncreaseSpeed: () => _adjustScrollSpeed(_speedStep),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _StickyPlayerHeader extends StatelessWidget {
  const _StickyPlayerHeader({
    required this.detail,
    required this.easyMode,
    required this.lyricFontSize,
    required this.onBack,
    required this.onToggleEasyMode,
    required this.onCycleFontSize,
  });

  final SongDetail detail;
  final bool easyMode;
  final double lyricFontSize;
  final VoidCallback onBack;
  final VoidCallback onToggleEasyMode;
  final VoidCallback onCycleFontSize;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return Container(
      decoration: BoxDecoration(
        color: colors.bgPaper,
        border: Border(
          bottom: BorderSide(
            color: colors.borderHairline,
            width: WarmPaperTokens.borderWidth,
          ),
        ),
      ),
      padding: const EdgeInsets.fromLTRB(
        WarmPaperTokens.space8,
        WarmPaperTokens.space8,
        WarmPaperTokens.space12,
        WarmPaperTokens.space8,
      ),
      child: Row(
        children: <Widget>[
          SizedBox(
            width: WarmPaperTokens.minTouchTarget,
            height: WarmPaperTokens.minTouchTarget,
            child: IconButton(
              onPressed: onBack,
              tooltip: 'Back to Songbook',
              icon: Icon(
                Icons.arrow_back_rounded,
                color: colors.textPrimary,
                size: 24.0,
              ),
            ),
          ),
          const SizedBox(width: WarmPaperTokens.space4),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: <Widget>[
                Text(
                  detail.title,
                  style: WarmPaperTypography.songTitle(colors),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
                Text(
                  '${detail.artist} • Capo ${detail.capoFret}',
                  style: WarmPaperTypography.meta(colors),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
              ],
            ),
          ),
          const SizedBox(width: WarmPaperTokens.space8),
          ConstrainedBox(
            constraints: const BoxConstraints(
              minWidth: WarmPaperTokens.minTouchTarget,
              minHeight: WarmPaperTokens.minTouchTarget,
            ),
            child: Material(
              color: easyMode ? colors.sageTint : colors.bgSubtle,
              elevation: 0,
              shadowColor: Colors.transparent,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
                side: BorderSide(
                  color: easyMode ? colors.accentSage : colors.borderHairline,
                  width: WarmPaperTokens.borderWidth,
                ),
              ),
              child: InkWell(
                onTap: onToggleEasyMode,
                borderRadius:
                    BorderRadius.circular(WarmPaperTokens.pillRadius),
                child: Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: WarmPaperTokens.space12,
                  ),
                  child: Center(
                    child: Text(
                      easyMode ? 'Easy F: ON' : 'Easy F: OFF',
                      style: WarmPaperTypography.meta(colors).copyWith(
                        fontSize: 12.0,
                        fontWeight: FontWeight.w600,
                        color: easyMode ? colors.sageDeep : colors.textPrimary,
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
          const SizedBox(width: WarmPaperTokens.space8),
          ConstrainedBox(
            constraints: const BoxConstraints(
              minWidth: WarmPaperTokens.minTouchTarget,
              minHeight: WarmPaperTokens.minTouchTarget,
            ),
            child: Material(
              color: colors.bgSubtle,
              elevation: 0,
              shadowColor: Colors.transparent,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
                side: BorderSide(
                  color: colors.borderHairline,
                  width: WarmPaperTokens.borderWidth,
                ),
              ),
              child: InkWell(
                onTap: onCycleFontSize,
                borderRadius:
                    BorderRadius.circular(WarmPaperTokens.pillRadius),
                child: Tooltip(
                  message: 'Lyric size ${lyricFontSize.toInt()}sp',
                  child: Center(
                    child: Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: WarmPaperTokens.space12,
                      ),
                      child: Text(
                        'Aa',
                        style: WarmPaperTypography.meta(colors).copyWith(
                          color: colors.textPrimary,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _PinnedChordStrip extends StatelessWidget {
  const _PinnedChordStrip({
    required this.activeChords,
    required this.repository,
    required this.onTapChord,
  });

  final List<String> activeChords;
  final LocalSongRepository repository;
  final ValueChanged<String> onTapChord;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return Container(
      height: 112.0,
      decoration: BoxDecoration(
        color: colors.bgSubtle,
        border: Border(
          bottom: BorderSide(
            color: colors.borderHairline,
            width: WarmPaperTokens.borderWidth,
          ),
        ),
      ),
      child: ListView.separated(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(
          horizontal: WarmPaperTokens.screenHorizontalPadding,
          vertical: WarmPaperTokens.space8,
        ),
        itemCount: activeChords.length,
        separatorBuilder: (_, __) =>
            const SizedBox(width: WarmPaperTokens.space8),
        itemBuilder: (BuildContext context, int index) {
          final String symbol = activeChords[index];
          final ChordVoicing voicing = repository.getChordBySymbol(symbol) ??
              ChordVoicing(
                symbol: symbol,
                displayName: symbol,
                isBarre: false,
                easyAlternative: null,
                frets: const <int>[-1, 0, 0, 0, 0, 0],
                fingers: const <int>[0, 0, 0, 0, 0, 0],
                baseFret: 1,
                beginnerTip: 'Keep your wrist relaxed.',
                usedInSongIds: const <String>[],
              );

          return Material(
            color: colors.bgCard,
            elevation: 0,
            shadowColor: Colors.transparent,
            shape: RoundedRectangleBorder(
              borderRadius: BorderRadius.circular(WarmPaperTokens.tipBoxRadius),
              side: BorderSide(
                color: colors.borderHairline,
                width: WarmPaperTokens.borderWidth,
              ),
            ),
            child: InkWell(
              onTap: () => onTapChord(symbol),
              borderRadius:
                  BorderRadius.circular(WarmPaperTokens.tipBoxRadius),
              child: ConstrainedBox(
                constraints: const BoxConstraints(
                  minWidth: 74.0,
                  minHeight: WarmPaperTokens.minTouchTarget,
                ),
                child: Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: WarmPaperTokens.space8,
                    vertical: WarmPaperTokens.space4,
                  ),
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    children: <Widget>[
                      Text(
                        symbol,
                        style: WarmPaperTypography.chordLabel(colors).copyWith(
                          fontSize: 13.0,
                          height: 1.1,
                        ),
                      ),
                      const SizedBox(height: 2.0),
                      GuitarFretboard(
                        voicing: voicing,
                        isCompact: true,
                        width: 58.0,
                        height: 66.0,
                      ),
                    ],
                  ),
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}

class _AlignedChordLyricLine extends StatelessWidget {
  const _AlignedChordLyricLine({
    required this.line,
    required this.lyricFontSize,
    required this.onTapChord,
  });

  final LyricLine line;
  final double lyricFontSize;
  final ValueChanged<String> onTapChord;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final TextStyle lyricStyle = WarmPaperTypography.lyricBody(
      colors,
      fontSize: lyricFontSize,
    );
    final TextStyle chordStyle = WarmPaperTypography.chordLabel(
      colors,
      lyricFontSize: lyricFontSize,
    );

    if (line.chords.isEmpty) {
      return Text(line.lyrics, style: lyricStyle);
    }

    return LayoutBuilder(
      builder: (BuildContext context, BoxConstraints constraints) {
        final TextPainter lyricPainter = TextPainter(
          text: TextSpan(text: line.lyrics, style: lyricStyle),
          textDirection: TextDirection.ltr,
        )..layout();

        final List<_PlacedChord> placed = <_PlacedChord>[];
        double minNextX = 0.0;

        for (final ChordToken token in line.chords) {
          final int safeOffset = token.charIndex.clamp(0, line.lyrics.length);
          final Offset caretOffset = lyricPainter.getOffsetForCaret(
            TextPosition(offset: safeOffset),
            Rect.zero,
          );
          final TextPainter chordPainter = TextPainter(
            text: TextSpan(text: token.symbol, style: chordStyle),
            textDirection: TextDirection.ltr,
          )..layout();

          final double pillWidth = chordPainter.width + 12.0;
          final double desiredX = math.max(caretOffset.dx, minNextX);
          final double maxAllowedX =
              math.max(0.0, constraints.maxWidth - pillWidth);
          final double x = math.min(desiredX, maxAllowedX);

          placed.add(
            _PlacedChord(
              token: token,
              left: x,
              width: pillWidth,
            ),
          );
          minNextX = x + pillWidth + 6.0;
        }

        final double chordRowHeight =
            (chordStyle.fontSize ?? 17.0) * (chordStyle.height ?? 1.3) + 6.0;

        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            SizedBox(
              width: constraints.maxWidth,
              height: chordRowHeight,
              child: Stack(
                clipBehavior: Clip.none,
                children: <Widget>[
                  for (final _PlacedChord item in placed)
                    Positioned(
                      left: item.left,
                      top: 0.0,
                      child: GestureDetector(
                        behavior: HitTestBehavior.opaque,
                        onTap: () => onTapChord(item.token.symbol),
                        child: Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 6.0,
                            vertical: 2.0,
                          ),
                          decoration: BoxDecoration(
                            color: colors.terracottaTint,
                            borderRadius: BorderRadius.circular(
                              WarmPaperTokens.space8,
                            ),
                          ),
                          child: Text(
                            item.token.symbol,
                            style: chordStyle,
                          ),
                        ),
                      ),
                    ),
                ],
              ),
            ),
            const SizedBox(height: 2.0),
            Text(
              line.lyrics,
              style: lyricStyle,
            ),
          ],
        );
      },
    );
  }
}

class _PlacedChord {
  const _PlacedChord({
    required this.token,
    required this.left,
    required this.width,
  });

  final ChordToken token;
  final double left;
  final double width;
}

class _FloatingAutoScrollDock extends StatelessWidget {
  const _FloatingAutoScrollDock({
    required this.isPlaying,
    required this.scrollSpeed,
    required this.strummingPattern,
    required this.onTogglePlay,
    required this.onDecreaseSpeed,
    required this.onIncreaseSpeed,
  });

  final bool isPlaying;
  final double scrollSpeed;
  final String strummingPattern;
  final VoidCallback onTogglePlay;
  final VoidCallback onDecreaseSpeed;
  final VoidCallback onIncreaseSpeed;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: WarmPaperTokens.space12,
        vertical: WarmPaperTokens.space8,
      ),
      decoration: BoxDecoration(
        color: colors.dockSurface,
        borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
        border: Border.all(
          color: colors.borderHairline,
          width: WarmPaperTokens.borderWidth,
        ),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: <Widget>[
          Semantics(
            button: true,
            label: isPlaying ? 'Pause auto-scroll' : 'Start auto-scroll',
            child: Material(
              color: colors.accentTerracotta,
              elevation: 0,
              shadowColor: Colors.transparent,
              shape: const CircleBorder(),
              child: InkWell(
                onTap: onTogglePlay,
                customBorder: const CircleBorder(),
                child: SizedBox(
                  width: WarmPaperTokens.dockActionSize,
                  height: WarmPaperTokens.dockActionSize,
                  child: Icon(
                    isPlaying ? Icons.pause_rounded : Icons.play_arrow_rounded,
                    color: colors.dockInk,
                    size: 28.0,
                  ),
                ),
              ),
            ),
          ),
          const SizedBox(width: WarmPaperTokens.space8),
          SizedBox(
            width: WarmPaperTokens.minTouchTarget,
            height: WarmPaperTokens.minTouchTarget,
            child: IconButton(
              onPressed: onDecreaseSpeed,
              tooltip: 'Slower scroll',
              icon: Icon(
                Icons.remove_rounded,
                color: colors.dockInk,
                size: 20.0,
              ),
            ),
          ),
          Text(
            '${scrollSpeed.toStringAsFixed(1)}x',
            style: TextStyle(
              fontFamily: WarmPaperTokens.fontMono,
              fontSize: 14.0,
              fontWeight: FontWeight.w700,
              color: colors.dockInk,
              fontFeatures: const <FontFeature>[FontFeature.tabularFigures()],
            ),
          ),
          SizedBox(
            width: WarmPaperTokens.minTouchTarget,
            height: WarmPaperTokens.minTouchTarget,
            child: IconButton(
              onPressed: onIncreaseSpeed,
              tooltip: 'Faster scroll',
              icon: Icon(
                Icons.add_rounded,
                color: colors.dockInk,
                size: 20.0,
              ),
            ),
          ),
          const SizedBox(width: WarmPaperTokens.space8),
          Flexible(
            child: Container(
              padding: const EdgeInsets.symmetric(
                horizontal: WarmPaperTokens.space12,
                vertical: WarmPaperTokens.space8,
              ),
              decoration: BoxDecoration(
                color: colors.bgSubtle,
                borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
              ),
              child: Text(
                strummingPattern,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  fontFamily: WarmPaperTokens.fontMono,
                  fontSize: 12.0,
                  fontWeight: FontWeight.w700,
                  color: colors.textPrimary,
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
