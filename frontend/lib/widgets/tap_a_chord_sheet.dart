import 'package:material_ui/material_ui.dart';

import '../audio/chord_audio_engine.dart';
import '../models/models.dart';
import '../repositories/local_song_repository.dart';
import '../theme/warm_paper_theme.dart';
import 'guitar_fretboard.dart';

/// Opens the flat Warm Paper Tap-a-Chord bottom sheet with zero blur scrim.
Future<void> showTapAChordSheet({
  required BuildContext context,
  required String chordSymbol,
  required LocalSongRepository repository,
  required ChordAudioEngine audioEngine,
}) {
  return showModalBottomSheet<void>(
    context: context,
    isScrollControlled: true,
    useSafeArea: true,
    elevation: 0,
    barrierColor: const Color(0x8A1C1917),
    backgroundColor: Colors.transparent,
    builder: (BuildContext sheetContext) {
      return TapAChordSheet(
        chordSymbol: chordSymbol,
        repository: repository,
        audioEngine: audioEngine,
      );
    },
  );
}

/// Tactile Tap-a-Chord modal sheet showing oversized fretboard, tip, audio
/// strum/pluck controls, and standard-vs-easy comparison toggle.
class TapAChordSheet extends StatefulWidget {
  const TapAChordSheet({
    super.key,
    required this.chordSymbol,
    required this.repository,
    required this.audioEngine,
  });

  final String chordSymbol;
  final LocalSongRepository repository;
  final ChordAudioEngine audioEngine;

  @override
  State<TapAChordSheet> createState() => _TapAChordSheetState();
}

class _TapAChordSheetState extends State<TapAChordSheet> {
  late String _activeSymbol;

  @override
  void initState() {
    super.initState();
    _activeSymbol = widget.chordSymbol;
  }

  ChordVoicing _resolveVoicing() {
    final ChordVoicing? found = widget.repository.getChordBySymbol(_activeSymbol);
    if (found != null) {
      return found;
    }
    return ChordVoicing(
      symbol: _activeSymbol,
      displayName: _activeSymbol,
      isBarre: false,
      easyAlternative: null,
      frets: const <int>[-1, 0, 0, 0, 0, 0],
      fingers: const <int>[0, 0, 0, 0, 0, 0],
      baseFret: 1,
      beginnerTip: 'Let open strings ring clearly and keep your wrist relaxed.',
      usedInSongIds: const <String>[],
    );
  }

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final ChordVoicing voicing = _resolveVoicing();
    final ChordComparisonPair pair =
        widget.repository.getChordComparisonPair(voicing.symbol);

    final bool showingStandard =
        pair.hasComparisonPair &&
        pair.standard != null &&
        voicing.symbol == pair.standard!.symbol;
    final String? compareTarget = showingStandard
        ? pair.simplified?.symbol
        : pair.standard?.symbol;
    final String? compareButtonLabel = showingStandard && compareTarget != null
        ? 'Back to Easy $compareTarget'
        : compareTarget != null
            ? 'Compare with Standard $compareTarget'
            : null;

    return Container(
      decoration: BoxDecoration(
        color: colors.bgPaper,
        borderRadius: const BorderRadius.vertical(
          top: Radius.circular(WarmPaperTokens.cardRadius),
        ),
        border: Border(
          top: BorderSide(
            color: colors.borderHairline,
            width: WarmPaperTokens.borderWidth,
          ),
        ),
      ),
      padding: const EdgeInsets.fromLTRB(
        WarmPaperTokens.screenHorizontalPadding,
        WarmPaperTokens.space12,
        WarmPaperTokens.screenHorizontalPadding,
        WarmPaperTokens.space24,
      ),
      child: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Center(
              child: Container(
                width: 36.0,
                height: 4.0,
                decoration: BoxDecoration(
                  color: colors.borderHairline,
                  borderRadius:
                      BorderRadius.circular(WarmPaperTokens.pillRadius),
                ),
              ),
            ),
            const SizedBox(height: WarmPaperTokens.space12),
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
                      const SizedBox(height: WarmPaperTokens.space8),
                      Container(
                        padding: const EdgeInsets.symmetric(
                          horizontal: WarmPaperTokens.space12,
                          vertical: WarmPaperTokens.space4,
                        ),
                        decoration: BoxDecoration(
                          color: voicing.isBarre
                              ? colors.bgSubtle
                              : colors.sageTint,
                          borderRadius: BorderRadius.circular(
                            WarmPaperTokens.pillRadius,
                          ),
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
                            color: voicing.isBarre
                                ? colors.textMuted
                                : colors.sageDeep,
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
                SizedBox(
                  width: WarmPaperTokens.minTouchTarget,
                  height: WarmPaperTokens.minTouchTarget,
                  child: IconButton(
                    onPressed: () => Navigator.of(context).pop(),
                    tooltip: 'Close chord sheet',
                    icon: Icon(
                      Icons.close_rounded,
                      color: colors.textPrimary,
                      size: 24.0,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: WarmPaperTokens.space16),
            Center(
              child: GuitarFretboard(
                voicing: voicing,
                isCompact: false,
                onStringTap: (int stringIndex) {
                  widget.audioEngine.playStringPluck(voicing, stringIndex);
                },
              ),
            ),
            const SizedBox(height: WarmPaperTokens.space8),
            Center(
              child: Text(
                'Tap any string above to pluck a single note',
                style: WarmPaperTypography.meta(colors).copyWith(
                  fontSize: 12.0,
                ),
              ),
            ),
            const SizedBox(height: WarmPaperTokens.space16),
            Container(
              padding: const EdgeInsets.all(WarmPaperTokens.space12),
              decoration: BoxDecoration(
                color: colors.bgSubtle,
                borderRadius:
                    BorderRadius.circular(WarmPaperTokens.tipBoxRadius),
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
              valueListenable: widget.audioEngine.isPlayingListenable,
              builder: (BuildContext context, bool isPlaying, Widget? _) {
                return SizedBox(
                  height: WarmPaperTokens.dockActionSize,
                  child: ElevatedButton.icon(
                    onPressed: () {
                      widget.audioEngine.playChordStrum(voicing);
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
                        borderRadius: BorderRadius.circular(
                          WarmPaperTokens.pillRadius,
                        ),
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
            if (compareButtonLabel != null && compareTarget != null) ...<Widget>[
              const SizedBox(height: WarmPaperTokens.space12),
              ConstrainedBox(
                constraints: const BoxConstraints(
                  minHeight: WarmPaperTokens.minTouchTarget,
                ),
                child: OutlinedButton(
                  onPressed: () {
                    setState(() {
                      _activeSymbol = compareTarget;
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
                      borderRadius: BorderRadius.circular(
                        WarmPaperTokens.pillRadius,
                      ),
                    ),
                  ),
                  child: Text(
                    compareButtonLabel,
                    style: WarmPaperTypography.meta(colors).copyWith(
                      color: colors.textPrimary,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
