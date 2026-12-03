import 'package:material_ui/material_ui.dart';

import '../models/models.dart';
import '../theme/warm_paper_theme.dart';

/// Flat 16px-radius card resuming the most recently played song.
class ContinuePlayingCard extends StatelessWidget {
  const ContinuePlayingCard({
    super.key,
    required this.song,
    required this.onTap,
  });

  final SongSummary song;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return Material(
      color: colors.bgCard,
      elevation: 0,
      shadowColor: Colors.transparent,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
        side: BorderSide(
          color: colors.borderHairline,
          width: WarmPaperTokens.borderWidth,
        ),
      ),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
        child: Padding(
          padding: const EdgeInsets.all(WarmPaperTokens.space16),
          child: Row(
            children: <Widget>[
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: <Widget>[
                    Text(
                      'CONTINUE PLAYING',
                      style: WarmPaperTypography.sectionTag(colors).copyWith(
                        color: colors.accentTerracotta,
                      ),
                    ),
                    const SizedBox(height: WarmPaperTokens.space4),
                    Text(
                      song.title,
                      style: WarmPaperTypography.songTitle(colors),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                    const SizedBox(height: WarmPaperTokens.space4),
                    Text(
                      '${song.artist} • Capo ${song.capoFret} • ${song.tempoLabel}',
                      style: WarmPaperTypography.meta(colors),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ],
                ),
              ),
              const SizedBox(width: WarmPaperTokens.space12),
              Semantics(
                button: true,
                label: 'Resume ${song.title}',
                child: Container(
                  width: WarmPaperTokens.minTouchTarget,
                  height: WarmPaperTokens.minTouchTarget,
                  decoration: BoxDecoration(
                    color: colors.textPrimary,
                    borderRadius: BorderRadius.circular(
                      WarmPaperTokens.pillRadius,
                    ),
                  ),
                  child: Icon(
                    Icons.play_arrow_rounded,
                    color: colors.bgPaper,
                    size: 24.0,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
