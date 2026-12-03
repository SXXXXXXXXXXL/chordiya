import 'package:material_ui/material_ui.dart';

/// Design spacing, radius, ergonomics, and typography constants for HE KETIYAMA.
abstract final class WarmPaperTokens {
  // 4px spacing grid
  static const double space4 = 4.0;
  static const double space8 = 8.0;
  static const double space12 = 12.0;
  static const double space16 = 16.0;
  static const double space20 = 20.0;
  static const double space24 = 24.0;
  static const double space32 = 32.0;

  // Layout and ergonomics
  static const double screenHorizontalPadding = 20.0;
  static const double cardRadius = 16.0;
  static const double tipBoxRadius = 12.0;
  static const double pillRadius = 999.0;
  static const double borderWidth = 1.0;

  static const double minTouchTarget = 48.0;
  static const double dockActionSize = 52.0;
  static const double minSongRowHeight = 72.0;

  // Bundled local font family names
  static const String fontSerif = 'Newsreader';
  static const String fontSans = 'Plus Jakarta Sans';
  static const String fontMono = 'JetBrains Mono';

  // 60cm legibility typography scale
  static const double screenTitleSize = 28.0;
  static const double screenTitleLineHeight = 34.0;

  static const double songTitleSize = 20.0;
  static const double songTitleLineHeight = 26.0;

  static const double lyricBodySize = 19.0;
  static const double lyricBodyMinSize = 16.0;
  static const double lyricBodyMaxSize = 26.0;
  static const double lyricBodyLineHeight = 30.0;

  static const List<double> lyricFontScaleSteps = <double>[
    16.0,
    19.0,
    22.0,
    26.0,
  ];

  static const double chordLabelSize = 17.0;
  static const double chordLabelLineHeight = 22.0;

  static const double sectionTagSize = 13.0;
  static const double sectionTagLineHeight = 18.0;

  static const double metaSize = 14.0;
  static const double metaLineHeight = 20.0;

  // Warm Paper Light hex tokens
  static const Color lightBgPaper = Color(0xFFFAF7F2);
  static const Color lightBgCard = Color(0xFFFFFFFF);
  static const Color lightBgSubtle = Color(0xFFF3EFE6);
  static const Color lightBorderHairline = Color(0xFFE7E2D8);
  static const Color lightTextPrimary = Color(0xFF1C1917);
  static const Color lightTextMuted = Color(0xFF8C857B);
  static const Color lightAccentTerracotta = Color(0xFFC85A32);
  static const Color lightAccentSage = Color(0xFF4F775A);
  static const Color lightDockSurface = Color(0xFF1C1917);
  static const Color lightDockInk = Color(0xFFFAF7F2);
  static const Color lightTerracottaTint = Color(0xFFFFEDE8);
  static const Color lightTerracottaDeep = Color(0xFF822801);
  static const Color lightSageTint = Color(0xFFE8EFE6);
  static const Color lightSageDeep = Color(0xFF2D4F36);

  // Warm OLED Dark hex tokens
  static const Color darkBgPaper = Color(0xFF141210);
  static const Color darkBgCard = Color(0xFF1E1B18);
  static const Color darkBgSubtle = Color(0xFF26221E);
  static const Color darkBorderHairline = Color(0xFF2E2A25);
  static const Color darkTextPrimary = Color(0xFFF5EFE6);
  static const Color darkTextMuted = Color(0xFF9E9589);
  static const Color darkAccentTerracotta = Color(0xFFE07A52);
  static const Color darkAccentSage = Color(0xFF6FA07C);
  static const Color darkDockSurface = Color(0xFF26221E);
  static const Color darkDockInk = Color(0xFFF5EFE6);
  static const Color darkTerracottaTint = Color(0xFF331D15);
  static const Color darkTerracottaDeep = Color(0xFFFFCBB8);
  static const Color darkSageTint = Color(0xFF1E2B22);
  static const Color darkSageDeep = Color(0xFFAAD4B4);
}

/// Semantic color extension for Warm Paper Light and Warm OLED Dark palettes.
@immutable
class WarmPaperColors extends ThemeExtension<WarmPaperColors> {
  const WarmPaperColors({
    required this.bgPaper,
    required this.bgCard,
    required this.bgSubtle,
    required this.borderHairline,
    required this.textPrimary,
    required this.textMuted,
    required this.accentTerracotta,
    required this.accentSage,
    required this.dockSurface,
    required this.dockInk,
    required this.terracottaTint,
    required this.terracottaDeep,
    required this.sageTint,
    required this.sageDeep,
  });

  final Color bgPaper;
  final Color bgCard;
  final Color bgSubtle;
  final Color borderHairline;
  final Color textPrimary;
  final Color textMuted;
  final Color accentTerracotta;
  final Color accentSage;
  final Color dockSurface;
  final Color dockInk;
  final Color terracottaTint;
  final Color terracottaDeep;
  final Color sageTint;
  final Color sageDeep;

  static const WarmPaperColors light = WarmPaperColors(
    bgPaper: WarmPaperTokens.lightBgPaper,
    bgCard: WarmPaperTokens.lightBgCard,
    bgSubtle: WarmPaperTokens.lightBgSubtle,
    borderHairline: WarmPaperTokens.lightBorderHairline,
    textPrimary: WarmPaperTokens.lightTextPrimary,
    textMuted: WarmPaperTokens.lightTextMuted,
    accentTerracotta: WarmPaperTokens.lightAccentTerracotta,
    accentSage: WarmPaperTokens.lightAccentSage,
    dockSurface: WarmPaperTokens.lightDockSurface,
    dockInk: WarmPaperTokens.lightDockInk,
    terracottaTint: WarmPaperTokens.lightTerracottaTint,
    terracottaDeep: WarmPaperTokens.lightTerracottaDeep,
    sageTint: WarmPaperTokens.lightSageTint,
    sageDeep: WarmPaperTokens.lightSageDeep,
  );

  static const WarmPaperColors dark = WarmPaperColors(
    bgPaper: WarmPaperTokens.darkBgPaper,
    bgCard: WarmPaperTokens.darkBgCard,
    bgSubtle: WarmPaperTokens.darkBgSubtle,
    borderHairline: WarmPaperTokens.darkBorderHairline,
    textPrimary: WarmPaperTokens.darkTextPrimary,
    textMuted: WarmPaperTokens.darkTextMuted,
    accentTerracotta: WarmPaperTokens.darkAccentTerracotta,
    accentSage: WarmPaperTokens.darkAccentSage,
    dockSurface: WarmPaperTokens.darkDockSurface,
    dockInk: WarmPaperTokens.darkDockInk,
    terracottaTint: WarmPaperTokens.darkTerracottaTint,
    terracottaDeep: WarmPaperTokens.darkTerracottaDeep,
    sageTint: WarmPaperTokens.darkSageTint,
    sageDeep: WarmPaperTokens.darkSageDeep,
  );

  @override
  WarmPaperColors copyWith({
    Color? bgPaper,
    Color? bgCard,
    Color? bgSubtle,
    Color? borderHairline,
    Color? textPrimary,
    Color? textMuted,
    Color? accentTerracotta,
    Color? accentSage,
    Color? dockSurface,
    Color? dockInk,
    Color? terracottaTint,
    Color? terracottaDeep,
    Color? sageTint,
    Color? sageDeep,
  }) {
    return WarmPaperColors(
      bgPaper: bgPaper ?? this.bgPaper,
      bgCard: bgCard ?? this.bgCard,
      bgSubtle: bgSubtle ?? this.bgSubtle,
      borderHairline: borderHairline ?? this.borderHairline,
      textPrimary: textPrimary ?? this.textPrimary,
      textMuted: textMuted ?? this.textMuted,
      accentTerracotta: accentTerracotta ?? this.accentTerracotta,
      accentSage: accentSage ?? this.accentSage,
      dockSurface: dockSurface ?? this.dockSurface,
      dockInk: dockInk ?? this.dockInk,
      terracottaTint: terracottaTint ?? this.terracottaTint,
      terracottaDeep: terracottaDeep ?? this.terracottaDeep,
      sageTint: sageTint ?? this.sageTint,
      sageDeep: sageDeep ?? this.sageDeep,
    );
  }

  @override
  WarmPaperColors lerp(covariant ThemeExtension<WarmPaperColors>? other, double t) {
    if (other is! WarmPaperColors) {
      return this;
    }
    return WarmPaperColors(
      bgPaper: Color.lerp(bgPaper, other.bgPaper, t) ?? bgPaper,
      bgCard: Color.lerp(bgCard, other.bgCard, t) ?? bgCard,
      bgSubtle: Color.lerp(bgSubtle, other.bgSubtle, t) ?? bgSubtle,
      borderHairline: Color.lerp(borderHairline, other.borderHairline, t) ?? borderHairline,
      textPrimary: Color.lerp(textPrimary, other.textPrimary, t) ?? textPrimary,
      textMuted: Color.lerp(textMuted, other.textMuted, t) ?? textMuted,
      accentTerracotta: Color.lerp(accentTerracotta, other.accentTerracotta, t) ?? accentTerracotta,
      accentSage: Color.lerp(accentSage, other.accentSage, t) ?? accentSage,
      dockSurface: Color.lerp(dockSurface, other.dockSurface, t) ?? dockSurface,
      dockInk: Color.lerp(dockInk, other.dockInk, t) ?? dockInk,
      terracottaTint: Color.lerp(terracottaTint, other.terracottaTint, t) ?? terracottaTint,
      terracottaDeep: Color.lerp(terracottaDeep, other.terracottaDeep, t) ?? terracottaDeep,
      sageTint: Color.lerp(sageTint, other.sageTint, t) ?? sageTint,
      sageDeep: Color.lerp(sageDeep, other.sageDeep, t) ?? sageDeep,
    );
  }
}

/// 60cm legibility text styles for HE KETIYAMA screens.
abstract final class WarmPaperTypography {
  static TextStyle screenTitle(WarmPaperColors colors) => TextStyle(
        fontFamily: WarmPaperTokens.fontSerif,
        fontSize: WarmPaperTokens.screenTitleSize,
        fontWeight: FontWeight.w600,
        height: WarmPaperTokens.screenTitleLineHeight / WarmPaperTokens.screenTitleSize,
        color: colors.textPrimary,
      );

  static TextStyle songTitle(WarmPaperColors colors) => TextStyle(
        fontFamily: WarmPaperTokens.fontSerif,
        fontSize: WarmPaperTokens.songTitleSize,
        fontWeight: FontWeight.w600,
        height: WarmPaperTokens.songTitleLineHeight / WarmPaperTokens.songTitleSize,
        color: colors.textPrimary,
      );

  static TextStyle lyricBody(
    WarmPaperColors colors, {
    double fontSize = WarmPaperTokens.lyricBodySize,
  }) {
    final double clampedSize = fontSize.clamp(
      WarmPaperTokens.lyricBodyMinSize,
      WarmPaperTokens.lyricBodyMaxSize,
    );
    final double scale = clampedSize / WarmPaperTokens.lyricBodySize;
    return TextStyle(
      fontFamily: WarmPaperTokens.fontSans,
      fontSize: clampedSize,
      fontWeight: FontWeight.w400,
      height: (WarmPaperTokens.lyricBodyLineHeight * scale) / clampedSize,
      color: colors.textPrimary,
    );
  }

  static TextStyle chordLabel(
    WarmPaperColors colors, {
    double lyricFontSize = WarmPaperTokens.lyricBodySize,
  }) {
    final double clampedLyric = lyricFontSize.clamp(
      WarmPaperTokens.lyricBodyMinSize,
      WarmPaperTokens.lyricBodyMaxSize,
    );
    final double scale = clampedLyric / WarmPaperTokens.lyricBodySize;
    final double chordSize = WarmPaperTokens.chordLabelSize * scale;
    return TextStyle(
      fontFamily: WarmPaperTokens.fontMono,
      fontSize: chordSize,
      fontWeight: FontWeight.w700,
      height: (WarmPaperTokens.chordLabelLineHeight * scale) / chordSize,
      color: colors.accentTerracotta,
      fontFeatures: const <FontFeature>[FontFeature.tabularFigures()],
    );
  }

  static TextStyle sectionTag(WarmPaperColors colors) => TextStyle(
        fontFamily: WarmPaperTokens.fontSans,
        fontSize: WarmPaperTokens.sectionTagSize,
        fontWeight: FontWeight.w600,
        height: WarmPaperTokens.sectionTagLineHeight / WarmPaperTokens.sectionTagSize,
        letterSpacing: 0.8,
        color: colors.textMuted,
      );

  static TextStyle meta(WarmPaperColors colors) => TextStyle(
        fontFamily: WarmPaperTokens.fontSans,
        fontSize: WarmPaperTokens.metaSize,
        fontWeight: FontWeight.w500,
        height: WarmPaperTokens.metaLineHeight / WarmPaperTokens.metaSize,
        color: colors.textMuted,
      );
}

/// Builds flat, paper-tactile ThemeData instances with zero elevation.
abstract final class WarmPaperTheme {
  static ThemeData light() => _buildTheme(
        brightness: Brightness.light,
        colors: WarmPaperColors.light,
      );

  static ThemeData dark() => _buildTheme(
        brightness: Brightness.dark,
        colors: WarmPaperColors.dark,
      );

  static WarmPaperColors of(BuildContext context) {
    final WarmPaperColors? ext = Theme.of(context).extension<WarmPaperColors>();
    if (ext != null) {
      return ext;
    }
    return Theme.of(context).brightness == Brightness.dark
        ? WarmPaperColors.dark
        : WarmPaperColors.light;
  }

  static ThemeData _buildTheme({
    required Brightness brightness,
    required WarmPaperColors colors,
  }) {
    final ColorScheme colorScheme = ColorScheme(
      brightness: brightness,
      primary: colors.accentTerracotta,
      onPrimary: colors.bgPaper,
      secondary: colors.accentSage,
      onSecondary: colors.bgPaper,
      error: colors.accentTerracotta,
      onError: colors.bgPaper,
      surface: colors.bgPaper,
      onSurface: colors.textPrimary,
    );

    return ThemeData(
      useMaterial3: true,
      brightness: brightness,
      colorScheme: colorScheme,
      scaffoldBackgroundColor: colors.bgPaper,
      fontFamily: WarmPaperTokens.fontSans,
      extensions: <ThemeExtension<dynamic>>[colors],
      dividerColor: colors.borderHairline,
      dividerTheme: DividerThemeData(
        color: colors.borderHairline,
        thickness: WarmPaperTokens.borderWidth,
        space: WarmPaperTokens.borderWidth,
      ),
      appBarTheme: AppBarTheme(
        backgroundColor: colors.bgPaper,
        foregroundColor: colors.textPrimary,
        elevation: 0,
        scrolledUnderElevation: 0,
        shadowColor: Colors.transparent,
        surfaceTintColor: Colors.transparent,
        centerTitle: false,
        titleTextStyle: WarmPaperTypography.screenTitle(colors),
      ),
      cardTheme: CardThemeData(
        color: colors.bgCard,
        elevation: 0,
        shadowColor: Colors.transparent,
        surfaceTintColor: Colors.transparent,
        margin: EdgeInsets.zero,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
          side: BorderSide(
            color: colors.borderHairline,
            width: WarmPaperTokens.borderWidth,
          ),
        ),
      ),
      bottomNavigationBarTheme: BottomNavigationBarThemeData(
        backgroundColor: colors.bgPaper,
        selectedItemColor: colors.accentTerracotta,
        unselectedItemColor: colors.textMuted,
        elevation: 0,
        type: BottomNavigationBarType.fixed,
        selectedLabelStyle: const TextStyle(
          fontFamily: WarmPaperTokens.fontSans,
          fontSize: 12.0,
          fontWeight: FontWeight.w600,
        ),
        unselectedLabelStyle: const TextStyle(
          fontFamily: WarmPaperTokens.fontSans,
          fontSize: 12.0,
          fontWeight: FontWeight.w500,
        ),
      ),
      elevatedButtonTheme: ElevatedButtonThemeData(
        style: ElevatedButton.styleFrom(
          elevation: 0,
          shadowColor: Colors.transparent,
          backgroundColor: colors.textPrimary,
          foregroundColor: colors.bgPaper,
          minimumSize: const Size(
            WarmPaperTokens.minTouchTarget,
            WarmPaperTokens.minTouchTarget,
          ),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
          ),
        ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          elevation: 0,
          shadowColor: Colors.transparent,
          foregroundColor: colors.textPrimary,
          side: BorderSide(
            color: colors.borderHairline,
            width: WarmPaperTokens.borderWidth,
          ),
          minimumSize: const Size(
            WarmPaperTokens.minTouchTarget,
            WarmPaperTokens.minTouchTarget,
          ),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(WarmPaperTokens.pillRadius),
          ),
        ),
      ),
      textButtonTheme: TextButtonThemeData(
        style: TextButton.styleFrom(
          elevation: 0,
          shadowColor: Colors.transparent,
          foregroundColor: colors.accentTerracotta,
          minimumSize: const Size(
            WarmPaperTokens.minTouchTarget,
            WarmPaperTokens.minTouchTarget,
          ),
        ),
      ),
      iconButtonTheme: IconButtonThemeData(
        style: IconButton.styleFrom(
          minimumSize: const Size(
            WarmPaperTokens.minTouchTarget,
            WarmPaperTokens.minTouchTarget,
          ),
        ),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: colors.bgCard,
        hintStyle: WarmPaperTypography.meta(colors),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: WarmPaperTokens.space16,
          vertical: WarmPaperTokens.space12,
        ),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
          borderSide: BorderSide(
            color: colors.borderHairline,
            width: WarmPaperTokens.borderWidth,
          ),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
          borderSide: BorderSide(
            color: colors.borderHairline,
            width: WarmPaperTokens.borderWidth,
          ),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(WarmPaperTokens.cardRadius),
          borderSide: BorderSide(
            color: colors.accentTerracotta,
            width: WarmPaperTokens.borderWidth,
          ),
        ),
      ),
      textTheme: TextTheme(
        headlineMedium: WarmPaperTypography.screenTitle(colors),
        titleLarge: WarmPaperTypography.songTitle(colors),
        bodyLarge: WarmPaperTypography.lyricBody(colors),
        bodyMedium: WarmPaperTypography.meta(colors),
        labelLarge: WarmPaperTypography.sectionTag(colors),
      ),
    );
  }
}
