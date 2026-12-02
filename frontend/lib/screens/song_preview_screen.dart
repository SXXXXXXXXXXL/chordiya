import 'package:flutter/material.dart';

import '../models/models.dart';
import '../repositories/local_song_repository.dart';
import '../theme/warm_paper_theme.dart';

/// Synchronous 1-tap Song Player preview displaying Easy F chord alignment.
class SongPreviewScreen extends StatefulWidget {
  const SongPreviewScreen({
    super.key,
    required this.songId,
    required this.repository,
  });

  final String songId;
  final LocalSongRepository repository;

  @override
  State<SongPreviewScreen> createState() => _SongPreviewScreenState();
}

class _SongPreviewScreenState extends State<SongPreviewScreen> {
  bool _easyMode = true;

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
      appBar: AppBar(
        backgroundColor: colors.bgPaper,
        elevation: 0,
        leading: SizedBox(
          width: WarmPaperTokens.minTouchTarget,
          height: WarmPaperTokens.minTouchTarget,
          child: IconButton(
            onPressed: () => Navigator.of(context).pop(),
            icon: Icon(Icons.arrow_back_rounded, color: colors.textPrimary),
            tooltip: 'Back to Songbook',
          ),
        ),
        title: Text(
          detail.title,
          style: WarmPaperTypography.songTitle(colors),
        ),
        actions: <Widget>[
          Padding(
            padding: const EdgeInsets.only(right: WarmPaperTokens.space12),
            child: ConstrainedBox(
              constraints: const BoxConstraints(
                minWidth: WarmPaperTokens.minTouchTarget,
                minHeight: WarmPaperTokens.minTouchTarget,
              ),
              child: OutlinedButton(
                onPressed: () {
                  setState(() {
                    _easyMode = !_easyMode;
                  });
                },
                style: OutlinedButton.styleFrom(
                  backgroundColor:
                      _easyMode ? colors.bgSubtle : colors.bgPaper,
                  side: BorderSide(
                    color: _easyMode
                        ? colors.accentSage
                        : colors.borderHairline,
                    width: WarmPaperTokens.borderWidth,
                  ),
                ),
                child: Text(
                  _easyMode ? 'Easy F: ON' : 'Easy F: OFF',
                  style: WarmPaperTypography.meta(colors).copyWith(
                    color: _easyMode
                        ? colors.accentSage
                        : colors.textPrimary,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            ),
          ),
        ],
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(WarmPaperTokens.borderWidth),
          child: Divider(
            height: WarmPaperTokens.borderWidth,
            color: colors.borderHairline,
          ),
        ),
      ),
      body: ListView(
        padding: const EdgeInsets.symmetric(
          horizontal: WarmPaperTokens.screenHorizontalPadding,
          vertical: WarmPaperTokens.space16,
        ),
        children: <Widget>[
          Text(
            '${detail.artist} • Capo ${detail.capoFret} • ${detail.tempoLabel} (${detail.bpm} BPM)',
            style: WarmPaperTypography.meta(colors),
          ),
          const SizedBox(height: WarmPaperTokens.space12),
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
              'Chords: ${detail.activeChords.join('  •  ')}   |   Strum: ${detail.strummingPattern}',
              style: WarmPaperTypography.meta(colors).copyWith(
                color: colors.textPrimary,
              ),
            ),
          ),
          const SizedBox(height: WarmPaperTokens.space24),
          for (final SongSection section in detail.sections) ...<Widget>[
            Text(
              '[${section.label.toUpperCase()}]',
              style: WarmPaperTypography.sectionTag(colors),
            ),
            const SizedBox(height: WarmPaperTokens.space12),
            for (final LyricLine line in section.lines) ...<Widget>[
              _ChordLyricLineView(line: line),
              const SizedBox(height: WarmPaperTokens.space16),
            ],
            const SizedBox(height: WarmPaperTokens.space12),
          ],
        ],
      ),
    );
  }
}

class _ChordLyricLineView extends StatelessWidget {
  const _ChordLyricLineView({required this.line});

  final LyricLine line;

  @override
  Widget build(BuildContext context) {
    final WarmPaperColors colors = WarmPaperTheme.of(context);
    final String chordRow = _buildAlignedChordLine(line);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        if (chordRow.trim().isNotEmpty)
          Text(
            chordRow,
            style: WarmPaperTypography.chordLabel(colors),
          ),
        Text(
          line.lyrics,
          style: WarmPaperTypography.lyricBody(colors),
        ),
      ],
    );
  }

  String _buildAlignedChordLine(LyricLine line) {
    if (line.chords.isEmpty) {
      return '';
    }
    final StringBuffer buffer = StringBuffer();
    int cursor = 0;
    for (final ChordToken token in line.chords) {
      final int target = token.charIndex > cursor ? token.charIndex : cursor;
      while (cursor < target) {
        buffer.write(' ');
        cursor++;
      }
      buffer.write(token.symbol);
      buffer.write(' ');
      cursor += token.symbol.length + 1;
    }
    return buffer.toString();
  }
}
