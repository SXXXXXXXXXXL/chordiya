import 'package:material_ui/material_ui.dart';

import '../theme/warm_paper_theme.dart';

/// Filter chip identifiers shown on Songbook Home.
enum SongbookFilterOption {
  all('All'),
  niki('NIKI'),
  taylorSwift('Taylor Swift'),
  slowAndEasy('Slow & Easy'),
  saved('Saved');

  const SongbookFilterOption(this.label);
  final String label;
}

/// Horizontal row of 999px-radius filter pills with >= 48px touch targets.
class FilterPillRow extends StatelessWidget {
  const FilterPillRow({
    super.key,
    required this.selected,
    required this.onSelected,
  });

  final SongbookFilterOption selected;
  final ValueChanged<SongbookFilterOption> onSelected;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);

    return SizedBox(
      height: WarmPaperTokens.minTouchTarget,
      child: ListView.separated(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(
          horizontal: WarmPaperTokens.screenHorizontalPadding,
        ),
        itemCount: SongbookFilterOption.values.length,
        separatorBuilder: (_, __) =>
            const SizedBox(width: WarmPaperTokens.space8),
        itemBuilder: (BuildContext context, int index) {
          final SongbookFilterOption option =
              SongbookFilterOption.values[index];
          final bool isSelected = option == selected;

          return ConstrainedBox(
            constraints: const BoxConstraints(
              minWidth: WarmPaperTokens.minTouchTarget,
              minHeight: WarmPaperTokens.minTouchTarget,
            ),
            child: Material(
              color: isSelected ? colors.textPrimary : colors.bgSubtle,
              elevation: 0,
              shadowColor: Colors.transparent,
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
                side: BorderSide(
                  color: isSelected ? colors.textPrimary : colors.borderHairline,
                  width: WarmPaperTokens.borderWidth,
                ),
              ),
              child: InkWell(
                onTap: () => onSelected(option),
                borderRadius:
                    BorderRadius.circular(WarmPaperTokens.pillRadius),
                child: Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: WarmPaperTokens.space16,
                    vertical: WarmPaperTokens.space12,
                  ),
                  child: Center(
                    child: Text(
                      option.label,
                      style: WarmPaperTypography.meta(colors).copyWith(
                        color: isSelected ? colors.bgPaper : colors.textPrimary,
                        fontWeight:
                            isSelected ? FontWeight.w600 : FontWeight.w500,
                      ),
                    ),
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
