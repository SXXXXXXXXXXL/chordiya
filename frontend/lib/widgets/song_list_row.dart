import 'package:material_ui/material_ui.dart';

import '../models/models.dart';
import '../theme/warm_paper_theme.dart';

/// Tactile song row (>= 72px tall) with serif title, metadata, Easy/No Barre
/// badge, and >= 48x48 favorite toggle.
class SongListRow extends StatelessWidget {
  const SongListRow({
    super.key,
    required this.song,
    required this.onTap,
    required this.onToggleFavorite,
  });

  final SongSummary song;
  final VoidCallback onTap;
  final VoidCallback onToggleFavorite;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return ConstrainedBox(
      constraints: const BoxConstraints(
        minHeight: WarmPaperTokens.minSongRowHeight,
      ),
      child: Material(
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
            padding: const EdgeInsets.symmetric(
              horizontal: WarmPaperTokens.space16,
              vertical: WarmPaperTokens.space12,
            ),
            child: Row(
              children: <Widget>[
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: <Widget>[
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
                      if (song.isEasyNoBarre) ...<Widget>[
                        const SizedBox(height: WarmPaperTokens.space8),
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: WarmPaperTokens.space8,
                            vertical: WarmPaperTokens.space4,
                          ),
                          decoration: BoxDecoration(
                            color: colors.bgSubtle,
                            borderRadius: BorderRadius.circular(
                              WarmPaperTokens.pillRadius,
                            ),
                            border: Border.all(
                              color: colors.accentSage,
                              width: WarmPaperTokens.borderWidth,
                            ),
                          ),
                          child: Text(
                            'Easy / No Barre',
                            style: WarmPaperTypography.meta(colors).copyWith(
                              fontSize: 12.0,
                              height: 1.2,
                              color: colors.accentSage,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
                const SizedBox(width: WarmPaperTokens.space8),
                SizedBox(
                  width: WarmPaperTokens.minTouchTarget,
                  height: WarmPaperTokens.minTouchTarget,
                  child: IconButton(
                    onPressed: onToggleFavorite,
                    tooltip: song.isFavorite
                        ? 'Remove from Saved'
                        : 'Save song',
                    constraints: const BoxConstraints(
                      minWidth: WarmPaperTokens.minTouchTarget,
                      minHeight: WarmPaperTokens.minTouchTarget,
                    ),
                    icon: Icon(
                      song.isFavorite
                          ? Icons.bookmark_rounded
                          : Icons.bookmark_border_rounded,
                      color: song.isFavorite
                          ? colors.accentTerracotta
                          : colors.textMuted,
                      size: 24.0,
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
