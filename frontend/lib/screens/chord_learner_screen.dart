import 'dart:async';

import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../audio/chord_audio_engine.dart';
import '../models/models.dart';
import '../repositories/local_song_repository.dart';
import '../services/screen_wakelock.dart';
import '../theme/warm_paper_theme.dart';
import '../widgets/guitar_fretboard.dart';
import 'song_player_screen.dart';

enum _LearnerMode { singleChord, switchDrill }

/// Interactive Chord Learner & Smooth Switch Drill screen.
class ChordLearnerScreen extends StatefulWidget {
  const ChordLearnerScreen({
    super.key,
    required this.repository,
    this.initialChordSymbol = 'C',
    this.initialTargetSymbol,
    this.startInSwitchDrill = false,
    this.audioEngine,
  });

  final LocalSongRepository repository;
  final String initialChordSymbol;
  final String? initialTargetSymbol;
  final bool startInSwitchDrill;
  final ChordAudioEngine? audioEngine;

  @override
  State<ChordLearnerScreen> createState() => _ChordLearnerScreenState();
}

class _ChordLearnerScreenState extends State<ChordLearnerScreen> {
  late final ChordAudioEngine _audioEngine;
  late final bool _ownsAudioEngine;

  late _LearnerMode _mode;
  late String _singleSymbol;
  late String _fromSymbol;
  late String _toSymbol;

  Timer? _metronomeTimer;
  bool _metronomeRunning = false;
  int _metronomeBpm = 60;
  int _beatCount = 0;

  static const int _minBpm = 40;
  static const int _maxBpm = 90;
  static const int _bpmStep = 5;

  static const List<(String, String)> _quickPairs = <(String, String)>[
    ('C', 'FMaj7'),
    ('C', 'Am'),
    ('G', 'D'),
    ('G', 'C'),
    ('Am', 'FMaj7'),
  ];

  @override
  void initState() {
    super.initState();
    _ownsAudioEngine = widget.audioEngine == null;
    _audioEngine = widget.audioEngine ?? LocalChordAudioEngine();
    _mode = widget.startInSwitchDrill
        ? _LearnerMode.switchDrill
        : _LearnerMode.singleChord;
    _singleSymbol = widget.initialChordSymbol;
    _fromSymbol = widget.initialChordSymbol;
    _toSymbol = widget.initialTargetSymbol ??
        (_fromSymbol == 'C' ? 'FMaj7' : 'C');
  }

  @override
  void dispose() {
    _stopMetronome();
    unawaited(ScreenWakelock.disable());
    if (_ownsAudioEngine) {
      _audioEngine.dispose();
    }
    super.dispose();
  }

  void _setMode(_LearnerMode nextMode) {
    if (_mode == nextMode) {
      return;
    }
    if (nextMode == _LearnerMode.singleChord) {
      _stopMetronome();
    }
    setState(() {
      _mode = nextMode;
    });
  }

  ChordVoicing _resolveVoicing(String symbol) {
    return widget.repository.getChordBySymbol(symbol) ??
        ChordVoicing(
          symbol: symbol,
          displayName: symbol,
          isBarre: false,
          easyAlternative: null,
          frets: const <int>[-1, 0, 0, 0, 0, 0],
          fingers: const <int>[0, 0, 0, 0, 0, 0],
          baseFret: 1,
          beginnerTip: 'Keep your fingertips arched so open strings ring clearly.',
          usedInSongIds: const <String>[],
        );
  }

  void _selectPair(String from, String to) {
    setState(() {
      _fromSymbol = from;
      _toSymbol = to;
      _beatCount = 0;
    });
  }

  void _swapPair() {
    setState(() {
      final String prevFrom = _fromSymbol;
      _fromSymbol = _toSymbol;
      _toSymbol = prevFrom;
      _beatCount = 0;
    });
  }

  void _toggleMetronome() {
    if (_metronomeRunning) {
      _stopMetronome();
    } else {
      _startMetronome();
    }
  }

  void _startMetronome() {
    _metronomeTimer?.cancel();
    final Duration interval = Duration(
      milliseconds: (60000 / _metronomeBpm).round(),
    );
    unawaited(ScreenWakelock.enable());
    unawaited(HapticFeedback.selectionClick());
    unawaited(_audioEngine.playMetronomeTick(accented: true));
    setState(() {
      _metronomeRunning = true;
      _beatCount = 0;
    });
    _metronomeTimer = Timer.periodic(interval, (_) {
      if (!mounted) {
        return;
      }
      final int nextBeat = (_beatCount + 1) % 8;
      final bool isDownbeat = (nextBeat % 4) == 0;
      unawaited(HapticFeedback.selectionClick());
      unawaited(_audioEngine.playMetronomeTick(accented: isDownbeat));
      setState(() {
        _beatCount = nextBeat;
      });
    });
  }

  void _stopMetronome() {
    _metronomeTimer?.cancel();
    _metronomeTimer = null;
    unawaited(ScreenWakelock.disable());
    if (mounted && _metronomeRunning) {
      setState(() {
        _metronomeRunning = false;
        _beatCount = 0;
      });
    } else {
      _metronomeRunning = false;
    }
  }

  void _adjustMetronomeBpm(int delta) {
    final int nextBpm = (_metronomeBpm + delta).clamp(_minBpm, _maxBpm);
    if (nextBpm == _metronomeBpm) {
      return;
    }
    setState(() {
      _metronomeBpm = nextBpm;
    });
    if (_metronomeRunning) {
      _startMetronome();
    }
  }

  void _openSong(String songId) {
    Navigator.of(context).push<void>(
      MaterialPageRoute<void>(
        builder: (_) => SongPlayerScreen(
          songId: songId,
          repository: widget.repository,
          audioEngine: _audioEngine,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return Scaffold(
      backgroundColor: colors.bgPaper,
      body: SafeArea(
        child: Column(
          children: <Widget>[
            _TopLearnerBar(
              mode: _mode,
              onBack: () => Navigator.of(context).pop(),
              onModeChanged: _setMode,
            ),
            Expanded(
              child: _mode == _LearnerMode.singleChord
                  ? _buildSingleChordBody(colors)
                  : _buildSwitchDrillBody(colors),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildSingleChordBody(WarmPaperColors colors) {
    final ChordVoicing voicing = _resolveVoicing(_singleSymbol);
    final ChordComparisonPair pair =
        widget.repository.getChordComparisonPair(voicing.symbol);
    final bool showingStandard = pair.hasComparisonPair &&
        pair.standard != null &&
        voicing.symbol == pair.standard!.symbol;
    final String? compareTarget = showingStandard
        ? pair.simplified?.symbol
        : pair.standard?.symbol;
    final String? compareLabel = showingStandard && compareTarget != null
        ? 'Back to Easy $compareTarget'
        : compareTarget != null
            ? 'Compare with Standard $compareTarget'
            : null;

    final Map<String, SongSummary> songsById = <String, SongSummary>{
      for (final SongSummary s in widget.repository.listSongs()) s.id: s,
    };
    final List<SongSummary> usedSongs = <SongSummary>[
      for (final String id in voicing.usedInSongIds)
        if (songsById[id] != null) songsById[id]!,
    ];

    return ListView(
      padding: const EdgeInsets.fromLTRB(
        WarmPaperTokens.screenHorizontalPadding,
        WarmPaperTokens.space20,
        WarmPaperTokens.screenHorizontalPadding,
        WarmPaperTokens.space32,
      ),
      children: <Widget>[
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(
                    voicing.symbol,
                    style: WarmPaperTypography.screenTitle(colors),
                  ),
                  const SizedBox(height: WarmPaperTokens.space4),
                  Text(
                    voicing.displayName,
                    style: WarmPaperTypography.meta(colors),
                  ),
                ],
              ),
            ),
            Container(
              padding: const EdgeInsets.symmetric(
                horizontal: WarmPaperTokens.space12,
                vertical: WarmPaperTokens.space8,
              ),
              decoration: BoxDecoration(
                color: voicing.isBarre ? colors.bgSubtle : colors.sageTint,
                borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
                border: Border.all(
                  color: voicing.isBarre
                      ? colors.borderHairline
                      : colors.accentSage,
                  width: WarmPaperTokens.borderWidth,
                ),
              ),
              child: Text(
                voicing.isBarre
                    ? 'Standard Barre Shape'
                    : 'Beginner Friendly • No Barre',
                style: WarmPaperTypography.meta(colors).copyWith(
                  fontSize: 12.0,
                  fontWeight: FontWeight.w600,
                  color: voicing.isBarre ? colors.textMuted : colors.sageDeep,
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: WarmPaperTokens.space20),
        Center(
          child: GuitarFretboard(
            voicing: voicing,
            isCompact: false,
            showLegend: true,
            showFingerNumbers: true,
            onStringTap: (int stringIndex) {
              _audioEngine.pluckString(voicing, stringIndex);
            },
          ),
        ),
        const SizedBox(height: WarmPaperTokens.space8),
        Center(
          child: Text(
            'Tap any string to pluck a single note',
            style: WarmPaperTypography.meta(colors).copyWith(fontSize: 12.0),
          ),
        ),
        const SizedBox(height: WarmPaperTokens.space16),
        Container(
          padding: const EdgeInsets.all(WarmPaperTokens.space16),
          decoration: BoxDecoration(
            color: colors.bgSubtle,
            borderRadius: BorderRadius.circular(WarmPaperTokens.tipBoxRadius),
            border: Border.all(
              color: colors.borderHairline,
              width: WarmPaperTokens.borderWidth,
            ),
          ),
          child: Text(
            voicing.beginnerTip,
            style: WarmPaperTypography.meta(colors).copyWith(
              color: colors.textPrimary,
            ),
          ),
        ),
        const SizedBox(height: WarmPaperTokens.space16),
        ValueListenableBuilder<bool>(
          valueListenable: _audioEngine.isPlayingListenable,
          builder: (BuildContext context, bool isPlaying, Widget? _) {
            return SizedBox(
              height: WarmPaperTokens.dockActionSize,
              child: ElevatedButton.icon(
                onPressed: () {
                  _audioEngine.playChordStrum(voicing);
                },
                style: ElevatedButton.styleFrom(
                  elevation: 0,
                  shadowColor: Colors.transparent,
                  backgroundColor: colors.dockSurface,
                  foregroundColor: colors.dockInk,
                  minimumSize: const Size(
                    double.infinity,
                    WarmPaperTokens.dockActionSize,
                  ),
                  shape: RoundedRectangleBorder(
                    borderRadius:
                        BorderRadius.circular(WarmPaperTokens.pillRadius),
                  ),
                ),
                icon: Icon(
                  isPlaying
                      ? Icons.graphic_eq_rounded
                      : Icons.volume_up_rounded,
                  size: 20.0,
                ),
                label: Text(
                  'Hear ${voicing.symbol} Strum',
                  style: WarmPaperTypography.meta(colors).copyWith(
                    color: colors.dockInk,
                    fontWeight: FontWeight.w600,
                    fontSize: 15.0,
                  ),
                ),
              ),
            );
          },
        ),
        if (compareLabel != null && compareTarget != null) ...<Widget>[
          const SizedBox(height: WarmPaperTokens.space12),
          ConstrainedBox(
            constraints: const BoxConstraints(
              minHeight: WarmPaperTokens.minTouchTarget,
            ),
            child: OutlinedButton(
              onPressed: () {
                setState(() {
                  _singleSymbol = compareTarget;
                });
              },
              style: OutlinedButton.styleFrom(
                elevation: 0,
                shadowColor: Colors.transparent,
                backgroundColor: colors.bgCard,
                foregroundColor: colors.textPrimary,
                side: BorderSide(
                  color: colors.borderHairline,
                  width: WarmPaperTokens.borderWidth,
                ),
                minimumSize: const Size(
                  double.infinity,
                  WarmPaperTokens.minTouchTarget,
                ),
                shape: RoundedRectangleBorder(
                  borderRadius:
                      BorderRadius.circular(WarmPaperTokens.pillRadius),
                ),
              ),
              child: Text(
                compareLabel,
                style: WarmPaperTypography.meta(colors).copyWith(
                  color: colors.textPrimary,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
          ),
        ],
        if (usedSongs.isNotEmpty) ...<Widget>[
          const SizedBox(height: WarmPaperTokens.space24),
          Text(
            'USED IN YOUR SONGS',
            style: WarmPaperTypography.sectionTag(colors),
          ),
          const SizedBox(height: WarmPaperTokens.space8),
          Wrap(
            spacing: WarmPaperTokens.space8,
            runSpacing: WarmPaperTokens.space8,
            children: <Widget>[
              for (final SongSummary song in usedSongs)
                ConstrainedBox(
                  constraints: const BoxConstraints(
                    minWidth: WarmPaperTokens.minTouchTarget,
                    minHeight: WarmPaperTokens.minTouchTarget,
                  ),
                  child: Material(
                    color: colors.bgCard,
                    elevation: 0,
                    shadowColor: Colors.transparent,
                    shape: RoundedRectangleBorder(
                      borderRadius:
                          BorderRadius.circular(WarmPaperTokens.pillRadius),
                      side: BorderSide(
                        color: colors.borderHairline,
                        width: WarmPaperTokens.borderWidth,
                      ),
                    ),
                    child: InkWell(
                      onTap: () => _openSong(song.id),
                      borderRadius:
                          BorderRadius.circular(WarmPaperTokens.pillRadius),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(
                          horizontal: WarmPaperTokens.space16,
                          vertical: WarmPaperTokens.space12,
                        ),
                        child: Text(
                          'Used in: ${song.title}',
                          style: WarmPaperTypography.meta(colors).copyWith(
                            color: colors.textPrimary,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ],
      ],
    );
  }

  Widget _buildSwitchDrillBody(WarmPaperColors colors) {
    final ChordTransition transition =
        widget.repository.getChordTransition(_fromSymbol, _toSymbol);
    final ChordVoicing fromVoicing =
        transition.fromVoicing ?? _resolveVoicing(transition.fromChord);
    final ChordVoicing toVoicing =
        transition.toVoicing ?? _resolveVoicing(transition.toChord);

    final int activeCardSide = _beatCount < 4 ? 0 : 1;
    final int beatInBar = (_beatCount % 4) + 1;
    final int anchorCount = transition.anchorDots.length;

    return ListView(
      padding: const EdgeInsets.fromLTRB(
        WarmPaperTokens.screenHorizontalPadding,
        WarmPaperTokens.space16,
        WarmPaperTokens.screenHorizontalPadding,
        WarmPaperTokens.space32,
      ),
      children: <Widget>[
        SizedBox(
          height: WarmPaperTokens.minTouchTarget,
          child: Row(
            children: <Widget>[
              Expanded(
                child: ListView.separated(
                  scrollDirection: Axis.horizontal,
                  itemCount: _quickPairs.length,
                  separatorBuilder: (_, __) =>
                      const SizedBox(width: WarmPaperTokens.space8),
                  itemBuilder: (BuildContext context, int index) {
                    final (String pFrom, String pTo) = _quickPairs[index];
                    final bool isSelected =
                        (pFrom == _fromSymbol && pTo == _toSymbol) ||
                            (pFrom == _toSymbol && pTo == _fromSymbol);

                    return ConstrainedBox(
                      constraints: const BoxConstraints(
                        minWidth: WarmPaperTokens.minTouchTarget,
                        minHeight: WarmPaperTokens.minTouchTarget,
                      ),
                      child: Material(
                        color:
                            isSelected ? colors.textPrimary : colors.bgSubtle,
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
                          onTap: () => _selectPair(pFrom, pTo),
                          borderRadius:
                              BorderRadius.circular(WarmPaperTokens.pillRadius),
                          child: Padding(
                            padding: const EdgeInsets.symmetric(
                              horizontal: WarmPaperTokens.space12,
                            ),
                            child: Center(
                              child: Text(
                                '$pFrom ↔ $pTo',
                                style:
                                    WarmPaperTypography.meta(colors).copyWith(
                                  fontSize: 13.0,
                                  color: isSelected
                                      ? colors.bgPaper
                                      : colors.textPrimary,
                                  fontWeight: FontWeight.w600,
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
              const SizedBox(width: WarmPaperTokens.space8),
              SizedBox(
                width: WarmPaperTokens.minTouchTarget,
                height: WarmPaperTokens.minTouchTarget,
                child: OutlinedButton(
                  onPressed: _swapPair,
                  style: OutlinedButton.styleFrom(
                    padding: EdgeInsets.zero,
                    backgroundColor: colors.bgCard,
                    side: BorderSide(
                      color: colors.borderHairline,
                      width: WarmPaperTokens.borderWidth,
                    ),
                    shape: const CircleBorder(),
                  ),
                  child: Icon(
                    Icons.swap_horiz_rounded,
                    color: colors.textPrimary,
                    size: 22.0,
                  ),
                ),
              ),
            ],
          ),
        ),
        const SizedBox(height: WarmPaperTokens.space16),
        Text(
          '${transition.fromChord} → ${transition.toChord}',
          style: WarmPaperTypography.screenTitle(colors),
        ),
        const SizedBox(height: WarmPaperTokens.space4),
        Text(
          anchorCount > 0
              ? '$anchorCount Anchor Finger${anchorCount == 1 ? '' : 's'} Planted'
              : '0 Shared Anchors • Lift & place calmly',
          style: WarmPaperTypography.meta(colors).copyWith(
            color: anchorCount > 0 ? colors.sageDeep : colors.textMuted,
            fontWeight: FontWeight.w600,
          ),
        ),
        const SizedBox(height: WarmPaperTokens.space16),
        Row(
          children: <Widget>[
            Expanded(
              child: _SwitchDrillDiagramCard(
                voicing: fromVoicing,
                anchorDots: transition.anchorDots,
                isActive: activeCardSide == 0,
                beatLabel: _metronomeRunning && activeCardSide == 0
                    ? 'Beat $beatInBar of 4'
                    : 'Beat 1–4',
                hasAnchorBadge: transition.anchorDots.isNotEmpty,
                onStringTap: (int s) => _audioEngine.pluckString(fromVoicing, s),
              ),
            ),
            const SizedBox(width: WarmPaperTokens.space12),
            Expanded(
              child: _SwitchDrillDiagramCard(
                voicing: toVoicing,
                anchorDots: transition.anchorDots,
                isActive: activeCardSide == 1,
                beatLabel: _metronomeRunning && activeCardSide == 1
                    ? 'Beat $beatInBar of 4'
                    : 'Beat 5–8',
                hasAnchorBadge: transition.anchorDots.isNotEmpty,
                onStringTap: (int s) => _audioEngine.pluckString(toVoicing, s),
              ),
            ),
          ],
        ),
        const SizedBox(height: WarmPaperTokens.space8),
        Center(
          child: Text(
            '1 Index • 2 Mid • 3 Ring • 4 Pinky',
            style: WarmPaperTypography.meta(colors).copyWith(fontSize: 12.0),
          ),
        ),
        const SizedBox(height: WarmPaperTokens.space16),
        Container(
          padding: const EdgeInsets.all(WarmPaperTokens.space16),
          decoration: BoxDecoration(
            color: colors.bgSubtle,
            borderRadius: BorderRadius.circular(WarmPaperTokens.tipBoxRadius),
            border: Border.all(
              color: colors.borderHairline,
              width: WarmPaperTokens.borderWidth,
            ),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              Text(
                transition.coachingTip,
                style: WarmPaperTypography.meta(colors).copyWith(
                  color: colors.textPrimary,
                ),
              ),
              if (transition.usedInSongTitles.isNotEmpty) ...<Widget>[
                const SizedBox(height: WarmPaperTokens.space8),
                Text(
                  'Used in: ${transition.usedInSongTitles.join(', ')}',
                  style: WarmPaperTypography.meta(colors).copyWith(
                    fontSize: 12.0,
                    color: colors.textMuted,
                  ),
                ),
              ],
            ],
          ),
        ),
        const SizedBox(height: WarmPaperTokens.space16),
        ValueListenableBuilder<bool>(
          valueListenable: _audioEngine.isPlayingListenable,
          builder: (BuildContext context, bool isPlaying, Widget? _) {
            return SizedBox(
              height: WarmPaperTokens.dockActionSize,
              child: ElevatedButton.icon(
                onPressed: () {
                  _audioEngine.playTransitionPreview(fromVoicing, toVoicing);
                },
                style: ElevatedButton.styleFrom(
                  elevation: 0,
                  shadowColor: Colors.transparent,
                  backgroundColor: colors.dockSurface,
                  foregroundColor: colors.dockInk,
                  minimumSize: const Size(
                    double.infinity,
                    WarmPaperTokens.dockActionSize,
                  ),
                  shape: RoundedRectangleBorder(
                    borderRadius:
                        BorderRadius.circular(WarmPaperTokens.pillRadius),
                  ),
                ),
                icon: Icon(
                  isPlaying
                      ? Icons.graphic_eq_rounded
                      : Icons.volume_up_rounded,
                  size: 20.0,
                ),
                label: Text(
                  'Hear ${transition.fromChord} → ${transition.toChord}',
                  style: WarmPaperTypography.meta(colors).copyWith(
                    color: colors.dockInk,
                    fontWeight: FontWeight.w600,
                    fontSize: 15.0,
                  ),
                ),
              ),
            );
          },
        ),
        const SizedBox(height: WarmPaperTokens.space12),
        Container(
          padding: const EdgeInsets.symmetric(
            horizontal: WarmPaperTokens.space12,
            vertical: WarmPaperTokens.space8,
          ),
          decoration: BoxDecoration(
            color: colors.bgCard,
            borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
            border: Border.all(
              color: colors.borderHairline,
              width: WarmPaperTokens.borderWidth,
            ),
          ),
          child: Row(
            children: <Widget>[
              Expanded(
                child: SizedBox(
                  height: WarmPaperTokens.dockActionSize,
                  child: OutlinedButton.icon(
                    onPressed: _toggleMetronome,
                    style: OutlinedButton.styleFrom(
                      elevation: 0,
                      shadowColor: Colors.transparent,
                      backgroundColor: _metronomeRunning
                          ? colors.terracottaTint
                          : colors.bgSubtle,
                      foregroundColor: _metronomeRunning
                          ? colors.terracottaDeep
                          : colors.textPrimary,
                      side: BorderSide(
                        color: _metronomeRunning
                            ? colors.accentTerracotta
                            : colors.borderHairline,
                        width: WarmPaperTokens.borderWidth,
                      ),
                      shape: RoundedRectangleBorder(
                        borderRadius:
                            BorderRadius.circular(WarmPaperTokens.pillRadius),
                      ),
                    ),
                    icon: Icon(
                      _metronomeRunning
                          ? Icons.stop_rounded
                          : Icons.timer_outlined,
                      size: 20.0,
                    ),
                    label: Text(
                      _metronomeRunning ? 'Stop Metronome' : 'Slow Metronome',
                      style: WarmPaperTypography.meta(colors).copyWith(
                        color: _metronomeRunning
                            ? colors.terracottaDeep
                            : colors.textPrimary,
                        fontWeight: FontWeight.w600,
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
                  onPressed: () => _adjustMetronomeBpm(-_bpmStep),
                  tooltip: 'Decrease BPM',
                  icon: Icon(
                    Icons.remove_rounded,
                    color: colors.textPrimary,
                  ),
                ),
              ),
              Text(
                '$_metronomeBpm BPM',
                style: TextStyle(
                  fontFamily: WarmPaperTokens.fontMono,
                  fontSize: 13.0,
                  fontWeight: FontWeight.w700,
                  color: colors.textPrimary,
                ),
              ),
              SizedBox(
                width: WarmPaperTokens.minTouchTarget,
                height: WarmPaperTokens.minTouchTarget,
                child: IconButton(
                  onPressed: () => _adjustMetronomeBpm(_bpmStep),
                  tooltip: 'Increase BPM',
                  icon: Icon(
                    Icons.add_rounded,
                    color: colors.textPrimary,
                  ),
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }
}

class _TopLearnerBar extends StatelessWidget {
  const _TopLearnerBar({
    required this.mode,
    required this.onBack,
    required this.onModeChanged,
  });

  final _LearnerMode mode;
  final VoidCallback onBack;
  final ValueChanged<_LearnerMode> onModeChanged;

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
      padding: const EdgeInsets.symmetric(
        horizontal: WarmPaperTokens.space8,
        vertical: WarmPaperTokens.space8,
      ),
      child: Row(
        children: <Widget>[
          SizedBox(
            width: WarmPaperTokens.minTouchTarget,
            height: WarmPaperTokens.minTouchTarget,
            child: IconButton(
              onPressed: onBack,
              tooltip: 'Back to Chords',
              icon: Icon(
                Icons.arrow_back_rounded,
                color: colors.textPrimary,
                size: 24.0,
              ),
            ),
          ),
          const SizedBox(width: WarmPaperTokens.space8),
          Expanded(
            child: Container(
              height: WarmPaperTokens.minTouchTarget,
              padding: const EdgeInsets.all(4.0),
              decoration: BoxDecoration(
                color: colors.bgSubtle,
                borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
                border: Border.all(
                  color: colors.borderHairline,
                  width: WarmPaperTokens.borderWidth,
                ),
              ),
              child: Row(
                children: <Widget>[
                  _SegmentButton(
                    label: 'Single Chord',
                    isSelected: mode == _LearnerMode.singleChord,
                    onTap: () => onModeChanged(_LearnerMode.singleChord),
                  ),
                  _SegmentButton(
                    label: 'Switch Drill',
                    isSelected: mode == _LearnerMode.switchDrill,
                    onTap: () => onModeChanged(_LearnerMode.switchDrill),
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(width: WarmPaperTokens.space8),
        ],
      ),
    );
  }
}

class _SegmentButton extends StatelessWidget {
  const _SegmentButton({
    required this.label,
    required this.isSelected,
    required this.onTap,
  });

  final String label;
  final bool isSelected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return Expanded(
      child: Material(
        color: isSelected ? colors.textPrimary : Colors.transparent,
        elevation: 0,
        shadowColor: Colors.transparent,
        borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
          child: Center(
            child: Text(
              label,
              style: WarmPaperTypography.meta(colors).copyWith(
                fontSize: 13.0,
                fontWeight: FontWeight.w600,
                color: isSelected ? colors.bgPaper : colors.textPrimary,
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _SwitchDrillDiagramCard extends StatelessWidget {
  const _SwitchDrillDiagramCard({
    required this.voicing,
    required this.anchorDots,
    required this.isActive,
    required this.beatLabel,
    required this.hasAnchorBadge,
    required this.onStringTap,
  });

  final ChordVoicing voicing;
  final List<AnchorDot> anchorDots;
  final bool isActive;
  final String beatLabel;
  final bool hasAnchorBadge;
  final ValueChanged<int> onStringTap;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return Container(
      padding: const EdgeInsets.all(WarmPaperTokens.space12),
      decoration: BoxDecoration(
        color: colors.bgCard,
        borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
        border: Border.all(
          color: isActive ? colors.textPrimary : colors.borderHairline,
          width: isActive ? 2.0 : WarmPaperTokens.borderWidth,
        ),
      ),
      child: Column(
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
              if (hasAnchorBadge)
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 6.0,
                    vertical: 2.0,
                  ),
                  decoration: BoxDecoration(
                    color: colors.sageTint,
                    borderRadius:
                        BorderRadius.circular(WarmPaperTokens.pillRadius),
                    border: Border.all(
                      color: colors.accentSage,
                      width: WarmPaperTokens.borderWidth,
                    ),
                  ),
                  child: Text(
                    'ANCHOR',
                    style: WarmPaperTypography.meta(colors).copyWith(
                      fontSize: 10.0,
                      fontWeight: FontWeight.w700,
                      color: colors.sageDeep,
                    ),
                  ),
                ),
            ],
          ),
          const SizedBox(height: WarmPaperTokens.space8),
          GuitarFretboard(
            voicing: voicing,
            isCompact: false,
            showLegend: false,
            showFingerNumbers: true,
            anchorDots: anchorDots,
            width: 126.0,
            height: 142.0,
            onStringTap: onStringTap,
          ),
          const SizedBox(height: WarmPaperTokens.space8),
          Text(
            beatLabel,
            style: WarmPaperTypography.meta(colors).copyWith(
              fontSize: 12.0,
              color: isActive ? colors.textPrimary : colors.textMuted,
              fontWeight: isActive ? FontWeight.w600 : FontWeight.w500,
            ),
          ),
        ],
      ),
    );
  }
}
