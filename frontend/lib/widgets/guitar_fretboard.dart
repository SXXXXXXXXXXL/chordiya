import 'package:material_ui/material_ui.dart';

import '../models/models.dart';
import '../theme/warm_paper_theme.dart';

/// Procedural 6-string vertical guitar fretboard widget with zero remote assets.
class GuitarFretboard extends StatelessWidget {
  const GuitarFretboard({
    super.key,
    required this.voicing,
    this.isCompact = false,
    this.showLegend,
    this.showFingerNumbers,
    this.anchorDots = const <AnchorDot>[],
    this.onStringTap,
    this.width,
    this.height,
  });

  final ChordVoicing voicing;
  final bool isCompact;
  final bool? showLegend;
  final bool? showFingerNumbers;
  final List<AnchorDot> anchorDots;
  final ValueChanged<int>? onStringTap;
  final double? width;
  final double? height;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final double canvasWidth = width ?? (isCompact ? 68.0 : 232.0);
    final double canvasHeight = height ?? (isCompact ? 76.0 : 216.0);
    final bool effectiveShowLegend = showLegend ?? !isCompact;
    final bool effectiveShowFingerNumbers = showFingerNumbers ?? !isCompact;

    Widget diagram = SizedBox(
      width: canvasWidth,
      height: canvasHeight,
      child: CustomPaint(
        painter: _GuitarFretboardPainter(
          voicing: voicing,
          colors: colors,
          isCompact: isCompact,
          showFingerNumbers: effectiveShowFingerNumbers,
          anchorDots: anchorDots,
        ),
      ),
    );

    if (onStringTap != null) {
      diagram = GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTapDown: (TapDownDetails details) {
          final double leftMargin = isCompact ? 8.0 : 26.0;
          final double rightMargin = isCompact ? 8.0 : 14.0;
          final double gridWidth =
              (canvasWidth - leftMargin - rightMargin).clamp(1.0, canvasWidth);
          final double dx =
              (details.localPosition.dx - leftMargin).clamp(0.0, gridWidth);
          final double spacing = gridWidth / 5.0;
          final int stringIndex = (dx / spacing).round().clamp(0, 5);
          onStringTap!(stringIndex);
        },
        child: diagram,
      );
    }

    if (!effectiveShowLegend) {
      return diagram;
    }

    return Column(
      mainAxisSize: MainAxisSize.min,
      children: <Widget>[
        diagram,
        const SizedBox(height: WarmPaperTokens.space8),
        Text(
          '1 Index • 2 Mid • 3 Ring • 4 Pinky',
          style: WarmPaperTypography.meta(colors).copyWith(
            fontSize: 12.0,
            color: colors.textMuted,
          ),
          textAlign: TextAlign.center,
        ),
      ],
    );
  }
}

class _GuitarFretboardPainter extends CustomPainter {
  const _GuitarFretboardPainter({
    required this.voicing,
    required this.colors,
    required this.isCompact,
    required this.showFingerNumbers,
    required this.anchorDots,
  });

  final ChordVoicing voicing;
  final WarmPaperColors colors;
  final bool isCompact;
  final bool showFingerNumbers;
  final List<AnchorDot> anchorDots;

  static const int _stringCount = 6;
  static const int _fretSpaces = 4;
  static const List<String> _stringNames = <String>[
    'E',
    'A',
    'D',
    'G',
    'B',
    'e',
  ];

  @override
  void paint(Canvas canvas, Size size) {
    final double leftMargin = isCompact ? 8.0 : 26.0;
    final double rightMargin = isCompact ? 8.0 : 14.0;
    final double topMargin = isCompact ? 18.0 : 26.0;
    final double bottomMargin = isCompact ? 6.0 : 22.0;

    final double gridWidth = size.width - leftMargin - rightMargin;
    final double gridHeight = size.height - topMargin - bottomMargin;
    final double stringSpacing = gridWidth / (_stringCount - 1);
    final double fretSpacing = gridHeight / _fretSpaces;

    final Paint fretPaint = Paint()
      ..color = colors.borderHairline
      ..strokeWidth = isCompact ? 1.0 : 1.5
      ..style = PaintingStyle.stroke;

    // Horizontal fret lines (4 visible fret spaces = 5 lines)
    for (int f = 0; f <= _fretSpaces; f++) {
      final double y = topMargin + f * fretSpacing;
      if (f == 0 && voicing.baseFret == 1) {
        final Paint nutPaint = Paint()
          ..color = colors.textPrimary
          ..strokeWidth = isCompact ? 3.0 : 4.5
          ..strokeCap = StrokeCap.square
          ..style = PaintingStyle.stroke;
        canvas.drawLine(
          Offset(leftMargin, y),
          Offset(leftMargin + gridWidth, y),
          nutPaint,
        );
      } else {
        canvas.drawLine(
          Offset(leftMargin, y),
          Offset(leftMargin + gridWidth, y),
          fretPaint,
        );
      }
    }

    // Left fret numbers in detail mode
    if (!isCompact) {
      for (int f = 0; f < _fretSpaces; f++) {
        final int fretNumber = voicing.baseFret + f;
        final double centerY = topMargin + (f + 0.5) * fretSpacing;
        _drawCenteredText(
          canvas,
          '$fretNumber',
          Offset(leftMargin - 13.0, centerY),
          TextStyle(
            fontFamily: WarmPaperTokens.fontMono,
            fontSize: 11.0,
            fontWeight: FontWeight.w600,
            color: colors.textMuted,
          ),
        );
      }
    }

    // 6 vertical strings: Low E thickest (2.2px) tapering to High e (1.0px)
    for (int s = 0; s < _stringCount; s++) {
      final double x = leftMargin + s * stringSpacing;
      final double strokeWidth = isCompact
          ? 1.5 - (s * (0.7 / 5.0))
          : 2.2 - (s * (1.2 / 5.0));
      final Paint stringPaint = Paint()
        ..color = colors.textPrimary
        ..strokeWidth = strokeWidth
        ..style = PaintingStyle.stroke;
      canvas.drawLine(
        Offset(x, topMargin),
        Offset(x, topMargin + gridHeight),
        stringPaint,
      );

      // Bottom string tuning labels (E A D G B e) in non-compact mode
      if (!isCompact) {
        _drawCenteredText(
          canvas,
          _stringNames[s],
          Offset(x, topMargin + gridHeight + 12.0),
          TextStyle(
            fontFamily: WarmPaperTokens.fontMono,
            fontSize: 11.0,
            fontWeight: FontWeight.w600,
            color: colors.textMuted,
          ),
        );
      }
    }

    // Above-nut markers (X muted, O open) + finger dots + anchor rings
    final double dotRadius = isCompact
        ? 5.5
        : (stringSpacing * 0.40).clamp(6.8, 12.0);
    final Paint dotFillPaint = Paint()
      ..color = colors.accentTerracotta
      ..style = PaintingStyle.fill;
    final Paint anchorRingPaint = Paint()
      ..color = colors.accentSage
      ..strokeWidth = 3.0
      ..style = PaintingStyle.stroke;

    for (int s = 0; s < _stringCount; s++) {
      final int fret = s < voicing.frets.length ? voicing.frets[s] : -1;
      final int finger = s < voicing.fingers.length ? voicing.fingers[s] : 0;
      final double x = leftMargin + s * stringSpacing;
      final double markerY = topMargin - (isCompact ? 9.0 : 13.0);

      if (fret < 0) {
        _drawCenteredText(
          canvas,
          '×',
          Offset(x, markerY),
          TextStyle(
            fontFamily: WarmPaperTokens.fontSans,
            fontSize: isCompact ? 11.0 : 14.0,
            fontWeight: FontWeight.w700,
            color: colors.textMuted,
          ),
        );
        continue;
      }

      if (fret == 0) {
        _drawCenteredText(
          canvas,
          'O',
          Offset(x, markerY),
          TextStyle(
            fontFamily: WarmPaperTokens.fontSans,
            fontSize: isCompact ? 10.0 : 12.5,
            fontWeight: FontWeight.w700,
            color: colors.textPrimary,
          ),
        );
        continue;
      }

      final int relativeFret = fret - voicing.baseFret + 1;
      if (relativeFret < 1 || relativeFret > _fretSpaces) {
        continue;
      }

      final double y = topMargin + (relativeFret - 0.5) * fretSpacing;
      final Offset center = Offset(x, y);

      final bool isAnchor = anchorDots.any(
        (AnchorDot dot) =>
            dot.stringIndex == s && dot.fret == fret && dot.finger == finger,
      );
      if (isAnchor) {
        canvas.drawCircle(center, dotRadius + 3.5, anchorRingPaint);
      }

      canvas.drawCircle(center, dotRadius, dotFillPaint);

      if (showFingerNumbers && finger > 0) {
        _drawCenteredText(
          canvas,
          '$finger',
          center,
          TextStyle(
            fontFamily: WarmPaperTokens.fontMono,
            fontSize: dotRadius >= 10.0 ? 12.5 : 10.0,
            fontWeight: FontWeight.w700,
            color: const Color(0xFFFFFFFF),
          ),
        );
      }
    }
  }

  void _drawCenteredText(
    Canvas canvas,
    String text,
    Offset center,
    TextStyle style,
  ) {
    final TextPainter painter = TextPainter(
      text: TextSpan(text: text, style: style),
      textDirection: TextDirection.ltr,
      textAlign: TextAlign.center,
    )..layout();
    final Offset topLeft = Offset(
      center.dx - (painter.width / 2.0),
      center.dy - (painter.height / 2.0),
    );
    painter.paint(canvas, topLeft);
  }

  @override
  bool shouldRepaint(covariant _GuitarFretboardPainter oldDelegate) {
    return oldDelegate.voicing != voicing ||
        oldDelegate.colors != colors ||
        oldDelegate.isCompact != isCompact ||
        oldDelegate.showFingerNumbers != showFingerNumbers ||
        oldDelegate.anchorDots != anchorDots;
  }
}
