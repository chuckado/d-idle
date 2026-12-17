// Hero section (read-only): the fighting Loadout and the Codex of firsts. Data: GET /api/loadout and GET /api/codex.
// No buttons: editing the loadout stays on the bot's own page. Game art (frame, class) only through the ArtCache, drawn placeholders otherwise; no emoji.
import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/widgets.dart';

import '../art/art_cache.dart' show ArtCache, ArtImage;
import '../state/live_model.dart';
import '../state/panel_models.dart';
import '../layout/panel_zoom.dart' show zoomStepFor;
import '../theme/tokens.dart';
import 'hero_panel.dart' show heroClassCode;
import 'section_bits.dart';
import 'whyline.dart' show Disclosure;

/// Whether the identity card lays its stats on the panel-char picture (the game's Character sheet frame) when that fits
/// (card uiarthero3; the earlier backdrop at opacity 0.55 under the text was unreadable, uiarthero2). Off, or below
/// [heroFrameMinWidth], or with no art: the plain layout. The Hero widgets take it as `frameBackdrop` so tests can turn it off.
const heroFrameBackdrop = true;

/// Content width from which the framed sheet is used: the class art (64) + gap (12) + the 320 px picture at 1x. U (a rule
/// of this card; below it the plain layout stays).
const heroFrameMinWidth = 64.0 + 12.0 + 320.0;

/// Zoom steps of the framed sheet (one uniform factor; the box rectangles scale with it). U (opinion): capped at 1.25 so
/// the sheet is at most 400x540: at 1.5 (480x648) the Gold/Stash line below it left the visible area of a 1000 px window.
const heroFrameZoomSteps = <double>[1, 1.25];

/// The picture as served, and the cap height of the bundled face in em (V: IBM Plex Sans Regular, OS/2 sCapHeight 698 of
/// 1000 units, read from the TTF 2026-12-16; hhea ascent 1025, descent 275). The glyph heights below are the game's measured cap/digit heights in px (V,
/// docs/probes/charboxes-2026-12-17.md), the font size is glyph height / cap height (U mapping).
const heroPictureSize = Size(320, 432);
const _capHeightEm = 0.698;
final _descenders = RegExp(r'[gjpqyQ,;()]');

/// Boxes whose game label the UI draws. The real art carries NO label text (V: real-art look on the lab Mac, 2026-12-16;
/// the label cells are empty black boxes), so every box that has a label rect gets its label. The words are the game's
/// own; U: the line splits, the sizes and the font ratio.
const heroSheetDrawLabels = <String>{
  'level',
  'xp',
  'xpNext',
  'str',
  'dex',
  'vit',
  'energy',
  'damage1',
  'damage2',
  'attack1',
  'attack2',
  'defense',
  'stamina1',
  'life1',
  'mana1',
  'fire',
  'cold',
  'light',
  'poison',
};

/// The outer rectangles below are MEASURED in the served 320x432 panel-char picture itself (V, 2026-12-16, card uiarthero4):
/// the picture was composed from the owner's install with the repo's own art code in a throwaway read-only probe and the
/// rows and columns of bright border lines (grey 70 or more, runs of 22 px horizontally, 12 px vertically) were read as
/// numbers, +-1 px. They replace the probe doc's A column, which was derived from an 800x600 screen capture with a guessed
/// y offset of 50 and is 10 px too low at the name box, 7 at Strength, 5 at Vitality, 3 at Energy, 0 at the Poison resist
/// (the cause of the "text sits low in the upper boxes" look).
///
/// One text on the framed sheet: [rect] is the inner text area in the 320x432 picture (inner = outer inset 2/2/2/3, see
/// [_in]; V +-1), [glyph] the measured glyph height in px, [text] null leaves the box empty
/// (no value the API gives). [label]/[labelRect] are the box's game label, drawn only when [id] is in [heroSheetDrawLabels].
class SheetBox {
  const SheetBox(
    this.id,
    this.rect,
    this.glyph,
    this.text, {
    this.label = '',
    this.labelRect,
    this.labelGlyph = 7,
  });
  final String id;
  final Rect rect;
  final double glyph;
  final String? text;
  final String label;
  final Rect? labelRect;
  final double labelGlyph;
}

Rect _r(double x, double y, double w, double h) => Rect.fromLTWH(x, y, w, h);

/// The inner text area of a box from its OUTER rectangle in the picture: 2 px in on the left, right and top, 3 px on the
/// bottom (the 1 to 3 px bevel; V +-1, docs/probes/charboxes-2026-12-17.md).
Rect _in(double x, double y, double w, double h) =>
    _r(x + 2, y + 2, w - 4, h - 5);

/// The boxes of the Character screen filled from the hero reply (V: internal/watch/hero.go Hero). A box the reply has no
/// value for stays empty: the second Damage row and the second Attack Rating row (the API does not serve them, U), Stamina
/// and Attack Rating row 1 when the field is absent (never zero), Gold and Stash (the classic screen has no box for them: drawn below the frame). Damage 1 is the only damage row filled (U:
/// which of the two rows is which, the probe says "U").
List<SheetBox> heroSheetBoxes(Map<String, dynamic> raw) {
  Map<String, dynamic>? m(Object? v) =>
      v is Map ? v.cast<String, dynamic>() : null;
  String? v(Object? x) => x is num ? '${x.toInt()}' : null;
  String? str(Object? x) => x is String && x.isNotEmpty ? x : null;
  final stats = m(raw['stats']);
  final attrs = m(stats?['attrs']);
  final res = m(stats?['resists']);
  final dmg = m(stats?['damage']);
  SheetBox stat(
    String id,
    String label,
    Rect lab,
    Rect val,
    double g,
    String? text,
    double lg,
  ) => SheetBox(
    id,
    val,
    g,
    text,
    label: label,
    labelRect: lab,
    // The probe's label heights of 8-9 px include descenders; the caps are 7 px at most (V), the size follows the caps.
    labelGlyph: lg > 7 ? 7 : lg,
  );
  // Two-line boxes (Level, Experience, Next Level): the label line over the value line (V: label 7-8 px, value 8-9 px).
  SheetBox two(String id, String label, Rect inner, double g, String? text) =>
      SheetBox(
        id,
        _r(inner.left, inner.top + 16, inner.width, inner.height - 16),
        g,
        text,
        label: label,
        labelRect: _r(inner.left, inner.top, inner.width, 16),
        labelGlyph: 7,
      );
  return [
    SheetBox('name', _in(9, 8, 175, 20), 10, str(raw['name'])),
    SheetBox('class', _in(191, 8, 121, 20), 10, str(raw['class'])),
    two('level', 'Level', _in(9, 30, 47, 38), 8, v(raw['level'])),
    two('xp', 'Experience', _in(63, 30, 121, 38), 9, v(raw['xp'])),
    two('xpNext', 'Next Level', _in(191, 30, 121, 38), 9, v(raw['xpNext'])),
    stat(
      'str',
      'Strength',
      _in(9, 82, 67, 20),
      _in(75, 82, 42, 20),
      10,
      v(attrs?['str']),
      9,
    ),
    stat(
      'dex',
      'Dexterity',
      _in(9, 144, 67, 20),
      _in(75, 144, 42, 20),
      10,
      v(attrs?['dex']),
      9,
    ),
    stat(
      'vit',
      'Vitality',
      _in(9, 230, 67, 20),
      _in(75, 230, 42, 20),
      9,
      v(attrs?['vit']),
      8,
    ),
    stat(
      'energy',
      'Energy',
      _in(9, 291, 67, 21),
      _in(75, 291, 42, 21),
      10,
      v(attrs?['energy']),
      8,
    ),
    stat(
      'damage1',
      'Damage',
      _in(160, 81, 100, 21),
      _in(259, 81, 53, 21),
      10,
      dmg?['min'] is num && dmg?['max'] is num
          ? '${v(dmg!['min'])}-${v(dmg['max'])}'
          : null,
      7,
    ),
    stat(
      'damage2',
      'Damage',
      _in(160, 105, 100, 21),
      _in(259, 105, 53, 21),
      10,
      null,
      7,
    ),
    stat(
      'attack1',
      'Attack\nRating',
      _in(160, 143, 111, 21),
      _in(270, 143, 42, 21),
      10,
      v(stats?['attackRating']),
      7,
    ),
    stat(
      'attack2',
      'Attack\nRating',
      _in(160, 167, 111, 21),
      _in(270, 167, 42, 21),
      10,
      null,
      7,
    ),
    stat(
      'defense',
      'Defense',
      _in(160, 191, 111, 21),
      _in(270, 191, 42, 21),
      9,
      v(stats?['defense']),
      7,
    ),
    stat(
      'stamina1',
      'Stamina',
      _in(160, 229, 71, 21),
      _in(230, 229, 42, 21),
      9,
      v(stats?['stamina']),
      6,
    ),
    stat(
      'stamina2',
      '',
      _r(0, 0, 0, 0),
      _in(271, 229, 41, 21),
      9,
      v(stats?['maxStamina']),
      6,
    ),
    stat(
      'life1',
      'Life',
      _in(160, 253, 71, 21),
      _in(230, 253, 42, 21),
      10,
      v(raw['life']),
      9,
    ),
    stat(
      'life2',
      '',
      _r(0, 0, 0, 0),
      _in(271, 253, 41, 21),
      10,
      v(raw['maxLife']),
      9,
    ),
    stat(
      'mana1',
      'Mana',
      _in(160, 291, 71, 21),
      _in(230, 291, 42, 21),
      10,
      v(raw['mana']),
      6,
    ),
    stat(
      'mana2',
      '',
      _r(0, 0, 0, 0),
      _in(271, 291, 41, 21),
      10,
      v(raw['maxMana']),
      6,
    ),
    stat(
      'fire',
      'Fire Resist',
      _in(173, 330, 99, 21),
      _in(270, 330, 42, 21),
      10,
      v(res?['fire']),
      7,
    ),
    stat(
      'cold',
      'Cold\nResist',
      _in(173, 354, 99, 21),
      _in(270, 354, 42, 21),
      10,
      v(res?['cold']),
      7,
    ),
    stat(
      'light',
      'Lightning\nResist',
      _in(173, 378, 99, 21),
      _in(270, 378, 42, 21),
      10,
      v(res?['light']),
      7,
    ),
    stat(
      'poison',
      'Poison\nResist',
      _in(173, 402, 99, 21),
      _in(270, 402, 42, 21),
      10,
      v(res?['poison']),
      7,
    ),
  ];
}

/// The panel-char picture (320x432 as the bot serves it, never stretched) with [boxes] drawn on it, scaled by ONE factor
/// (a [heroFrameZoomSteps] step that fits the width; the rectangles scale with it). While the art is not there, and on a
/// miss, [fallback] is shown instead (the plain layout); with the art, [below] follows the picture. No animation.
class CharacterSheetFrame extends StatefulWidget {
  const CharacterSheetFrame({
    super.key,
    required this.cache,
    required this.boxes,
    required this.fallback,
    this.below = const SizedBox.shrink(),
    this.drawLabels = heroSheetDrawLabels,
  });
  final ArtCache? cache;
  final List<SheetBox> boxes;
  final Widget fallback;
  final Widget below;
  final Set<String> drawLabels;
  @override
  State<CharacterSheetFrame> createState() => _CharacterSheetFrameState();
}

class _CharacterSheetFrameState extends State<CharacterSheetFrame> {
  static const _key = 'panel-char';
  Uint8List? _bytes;
  Timer? _again;
  int _tries = 0;

  @override
  void initState() {
    super.initState();
    _resolve();
  }

  @override
  void dispose() {
    _again?.cancel();
    super.dispose();
  }

  @override
  void didUpdateWidget(CharacterSheetFrame old) {
    super.didUpdateWidget(old);
    if (old.cache != widget.cache) _resolve();
  }

  void _resolve() {
    final c = widget.cache;
    _bytes = null;
    _again?.cancel();
    if (c == null) return;
    _bytes = c.peek(_key);
    if (_bytes != null) return;
    c.get(_key).then((b) {
      if (!mounted || widget.cache != c) return;
      if (b != null) {
        setState(() => _bytes = b);
      } else if (++_tries <= 4) {
        _again = Timer(c.retryAfter, () {
          if (mounted) _resolve();
        });
      }
    });
  }

  /// One text (or several lines split at \n) centred in [r]: the cap height of every line is [glyph] px and the block of
  /// lines is centred vertically on the cap tops and baselines, not on the line boxes, so the text sits inside the box
  /// whatever the font's ascent and descent are. A line wider than [r] gets a smaller font (same ratio as the height).
  Widget _text(
    Tokens t,
    Rect r,
    double glyph,
    String text, {
    String? id,
    String? sem,
  }) {
    final lines = text.split('\n');
    final style0 = DefaultTextStyle.of(context).style.merge(
      TextStyle(
        color: t.color('text'),
        fontSize: glyph / _capHeightEm,
        height: 1,
        fontFeatures: const [FontFeature.tabularFigures()],
      ),
    );
    // Descenders (g, y, p ...) hang below the baseline of the last line and must stay inside the box: the cap block
    // is centred, so when the descent of the face (measured from a laid-out paragraph, not assumed) would pass the box
    // bottom, the whole text shrinks by the ratio that makes it fit (U: only the ratio; V: the pixel scan in the test).
    var fit = 1.0;
    if (_descenders.hasMatch(lines.last)) {
      final m = (TextPainter(
        text: TextSpan(text: lines.last, style: style0),
        textDirection: TextDirection.ltr,
        textScaler: TextScaler.noScaling,
      )..layout()).computeLineMetrics();
      final descent = m.isEmpty ? 0.0 : m.first.descent;
      final block0 = (lines.length - 1) * (glyph + 1) + glyph;
      final need = block0 + 2 * descent;
      if (need > r.height && need > 0) fit = r.height / need;
    }
    final g = glyph * fit;
    final pitch = g + 1 * fit;
    final block = (lines.length - 1) * pitch + g;
    final top = (r.height - block) / 2;
    final base = style0.copyWith(fontSize: style0.fontSize! * fit);
    Widget line(int i) {
      var style = base;
      final w = (TextPainter(
        text: TextSpan(text: lines[i], style: base),
        textDirection: TextDirection.ltr,
        textScaler: TextScaler.noScaling,
        maxLines: 1,
      )..layout()).width;
      var cap = g;
      if (w > r.width && r.width > 0) {
        final k = r.width / w;
        style = base.copyWith(fontSize: base.fontSize! * k);
        cap = g * k;
      }
      final y = top + i * pitch + (g - cap) / 2;
      return Positioned(
        left: 0,
        width: r.width,
        top: y,
        height: cap,
        child: Align(
          alignment: Alignment.topCenter,
          child: Baseline(
            baseline: cap,
            baselineType: TextBaseline.alphabetic,
            // overflow visible: the default clip cuts the paragraph at its box (the cap height here), which shaved the
            // bottom of every glyph and all descenders (V: pixel scan with the real face). No text scaling: the box is in
            // picture px.
            child: Text(
              lines[i],
              maxLines: 1,
              softWrap: false,
              overflow: TextOverflow.visible,
              textScaler: TextScaler.noScaling,
              style: style,
            ),
          ),
        ),
      );
    }

    final body = Stack(
      clipBehavior: Clip.none,
      children: [for (var i = 0; i < lines.length; i++) line(i)],
    );
    return Positioned.fromRect(
      key: id == null ? null : ValueKey('sheet-$id'),
      rect: r,
      child: sem == null
          ? ExcludeSemantics(child: body)
          : Semantics(label: sem, child: body),
    );
  }

  @override
  Widget build(BuildContext context) {
    final bytes = _bytes;
    if (bytes == null) return widget.fallback;
    final t = TokenScope.of(context);
    return LayoutBuilder(
      builder: (c, box) {
        final z = zoomStepFor(
          heroPictureSize,
          Size(box.maxWidth.isFinite ? box.maxWidth : 320, double.maxFinite),
          steps: heroFrameZoomSteps,
        );
        final sheet = SizedBox(
          key: const ValueKey('hero-frame'),
          width: heroPictureSize.width * z,
          height: heroPictureSize.height * z,
          child: FittedBox(
            fit: BoxFit.fill,
            child: SizedBox.fromSize(
              size: heroPictureSize,
              child: Stack(
                children: [
                  Positioned.fill(
                    child: Image.memory(
                      bytes,
                      fit: BoxFit.fill,
                      filterQuality:
                          FilterQuality.none, // pixel art: no smoothing
                      gaplessPlayback: true,
                    ),
                  ),
                  for (final b in widget.boxes) ...[
                    if (b.text != null)
                      _text(
                        t,
                        b.rect,
                        b.glyph,
                        b.text!,
                        id: b.id,
                        sem: '${b.label.replaceAll('\n', ' ')} ${b.text}'
                            .trim(),
                      ),
                    if (widget.drawLabels.contains(b.id) &&
                        b.labelRect != null &&
                        b.label.isNotEmpty)
                      _text(t, b.labelRect!, b.labelGlyph, b.label),
                  ],
                ],
              ),
            ),
          ),
        );
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [sheet, widget.below],
        );
      },
    );
  }
}

class HeroSection extends StatelessWidget {
  const HeroSection({
    super.key,
    required this.loadout,
    required this.codex,
    this.live,
    this.top,
    this.art,
    this.frameBackdrop = heroFrameBackdrop,
  });
  final LoadoutModel loadout;

  /// Game art from the bot (panel-char frame, class art) for the sheet; null or a miss draws the placeholders.
  final ArtCache? art;

  /// Draw the panel-char backdrop in the sheet (default [heroFrameBackdrop]).
  final bool frameBackdrop;

  /// A bar above the sheet (the mercenary line). It lives inside the scroll view, so nothing is an Expanded sibling of it.
  final Widget? top;
  final CodexModel codex;

  /// The Live model's hero reply (/api/hero) for the sheet card; null leaves the card out.
  final LiveModel? live;

  /// From this width the sheet sits beside the loadout and codex (one scroll view either way).
  static const _twoColumnsFrom = 900.0;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (c, box) {
      final wide = box.maxWidth >= _twoColumnsFrom;
      final sheet = <Widget>[
        ?top,
        if (live != null)
          ListenableBuilder(
            listenable: live!,
            builder: (c, _) {
              final h = live!.hero;
              return h == null || !h.known
                  ? const SizedBox.shrink()
                  : HeroSheet(
                      raw: h.raw,
                      art: art,
                      frameBackdrop: frameBackdrop,
                    );
            },
          ),
      ];
      final plan = <Widget>[
        const Heading('Loadout'),
        ModelBody<LoadoutView>(
          model: loadout,
          what: 'Loadout',
          builder: (v) => _Loadout(v: v),
        ),
        const Heading('Codex'),
        ModelBody<CodexView>(
          model: codex,
          what: 'Codex',
          builder: (v) => _Codex(v: v),
        ),
      ];
      if (!wide) {
        return SectionPage(title: 'Hero', children: [...sheet, ...plan]);
      }
      return SectionPage(
        title: 'Hero',
        maxWidth: 1240,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: sheet,
                ),
              ),
              SizedBox(width: TokenScope.of(c).space('x6')),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: plan,
                ),
              ),
            ],
          ),
        ],
      );
    },
  );
}

class _Loadout extends StatelessWidget {
  const _Loadout({required this.v});
  final LoadoutView v;

  /// Lines the page shows elsewhere (the mercenary bar, the gear) or that repeat the refusal above.
  static bool _skip(String s) =>
      s.startsWith('Mercenary:') || s.startsWith('Gear:');

  @override
  Widget build(BuildContext context) {
    // One refusal or ceiling line, never both; the bot words them alike.
    final note = v.problem.isNotEmpty ? v.problem : v.ceiling;
    final sum = [
      for (final s in v.summary)
        if (!_skip(s) && s != note) s,
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (note.isNotEmpty) Line(note, dim: true, small: true),
        CardBox(
          label: 'How the hero fights',
          children: [
            if (sum.isEmpty) const Line('No fighting summary yet.', dim: true),
            for (final s in sum.take(2)) Line(s),
            if (sum.length > 2)
              Disclosure(
                label: 'More (${sum.length - 2})',
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    for (final s in sum.skip(2))
                      Line(s, dim: true, small: true),
                  ],
                ),
              ),
          ],
        ),
        if (v.slots.isNotEmpty)
          CardBox(
            label: 'Skill order',
            children: [
              for (var i = 0; i < v.slots.length; i++)
                Line(
                  '${i + 1}. ${v.slots[i].skill}'
                  '${v.slots[i].label.isEmpty ? '' : ' (${v.slots[i].label})'}'
                  '${v.slots[i].state == 'usable' ? '' : ', not learned yet'}',
                  dim: v.slots[i].state != 'usable',
                ),
            ],
          ),
      ],
    );
  }
}

class _Codex extends StatelessWidget {
  const _Codex({required this.v});
  final CodexView v;
  @override
  Widget build(BuildContext context) {
    final tips = [
      for (final e in v.recent)
        if (e.tip.isNotEmpty) e,
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Line('${v.filled} of ${v.total} Act 1 entries'),
        if (v.recent.isEmpty)
          const Line('Nothing met yet.', dim: true, small: true)
        else
          CardBox(
            label: 'Codex entries',
            children: [
              // The decision word is the bot's; "(default)" says nothing the word does not.
              for (final e in v.recent)
                Line(
                  e.label.isEmpty
                      ? e.title
                      : '${e.title}: ${e.label}${e.source == 'default' || e.source.isEmpty ? '' : ' (${e.source})'}',
                ),
              if (tips.isNotEmpty)
                Disclosure(
                  label: 'Tips (${tips.length})',
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      for (final e in tips)
                        Line('${e.title}: ${e.tip}', dim: true, small: true),
                    ],
                  ),
                ),
            ],
          ),
      ],
    );
  }
}

String _pct(Object? v) =>
    v is num ? '${v.toStringAsFixed(v == v.roundToDouble() ? 0 : 1)}%' : '';

/// The hero's sheet from the /api/hero reply (V: internal/watch/hero.go Hero). Null stays "not read yet" or is left out;
/// a real 0 is shown as 0.
class HeroSheet extends StatelessWidget {
  const HeroSheet({
    super.key,
    required this.raw,
    this.art,
    this.frameBackdrop = heroFrameBackdrop,
  });
  final Map<String, dynamic> raw;

  /// Frame (panel-char, backdrop of the identity card) and class art (class-<code>); null leaves the card as it was.
  final ArtCache? art;

  /// Draw the panel-char backdrop behind the lines (default [heroFrameBackdrop]).
  final bool frameBackdrop;

  Map<String, dynamic>? _m(Object? v) =>
      v is Map ? v.cast<String, dynamic>() : null;
  String _s(Object? v) => v is String ? v : '';

  /// The identity card body. With art: the class picture beside the lines. When the frame is on and the width is at least
  /// [heroFrameMinWidth], the lines give way to the panel-char picture with the stat values laid on its boxes (and
  /// [below] under it: area, difficulty, Gold, Stash, xp/h, which the classic screen has no box for); while that picture
  /// is missing the plain lines stay. Without art the lines alone, as before.
  Widget _framed(BuildContext context, List<Widget> lines, List<Widget> below) {
    final a = art;
    final body = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: lines,
    );
    if (a == null) return body;
    final t = TokenScope.of(context);
    final code = heroClassCode(_s(raw['class']));
    final letter = _s(raw['class']).isEmpty ? '?' : _s(raw['class'])[0];
    final badge = Container(
      width: 56,
      height: 56,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: t.color('inset'),
        border: Border.all(color: t.color('gold'), width: 2),
      ),
      child: Text(
        letter,
        style: TextStyle(color: t.color('gold'), fontSize: t.type('display')),
      ),
    );
    return LayoutBuilder(
      builder: (c, box) {
        final framed = frameBackdrop && box.maxWidth >= heroFrameMinWidth;
        return Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (code.isEmpty)
              badge
            else
              SizedBox(
                key: const ValueKey('hero-class-art'),
                width: 64,
                height: 108,
                child: ArtImage(
                  cache: a,
                  artKey: 'class-$code',
                  fallback: Align(alignment: Alignment.topCenter, child: badge),
                ),
              ),
            SizedBox(width: t.space('x3')),
            Expanded(
              child: framed
                  ? CharacterSheetFrame(
                      cache: a,
                      boxes: heroSheetBoxes(raw),
                      fallback: body,
                      below: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: below,
                      ),
                    )
                  : body,
            ),
          ],
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final stats = _m(raw['stats']);
    final attrs = _m(stats?['attrs']);
    final res = _m(stats?['resists']);
    final dmg = _m(stats?['damage']);
    final why = _m(raw['why']);
    final goal = _m(raw['goal']);
    final ex = _m(raw['explored']);
    final plan = _m(raw['plan']);
    final queue = [for (final q in (raw['queue'] as List?) ?? const []) '$q'];
    String n(Object? v) => v is num ? '${v.toInt()}' : '-';
    final who = [
      _s(raw['name']),
      [
        if (_s(raw['class']).isNotEmpty) _s(raw['class']),
        if (raw['level'] is num) 'Level ${n(raw['level'])}',
        if (_s(raw['difficulty']).isNotEmpty) _s(raw['difficulty']),
      ].join('   '),
    ].where((x) => x.isNotEmpty).toList();
    final left = goal?['leftMin'];
    final rate = raw['xpPerHour'];
    // The game's character screen order: Experience, Next Level, the four attributes, Defense, Damage, Life, Mana, the
    // resistances, then Gold. A value the bot has not read is left out; a real 0 is shown.
    String? v(Object? x) => x is num ? '${x.toInt()}' : null;
    final cells = <(String, String)>[
      for (final c in <(String, String?)>[
        ('Experience', v(raw['xp'])),
        ('Next Level', v(raw['xpNext'])),
        ('Strength', v(attrs?['str'])),
        ('Dexterity', v(attrs?['dex'])),
        ('Vitality', v(attrs?['vit'])),
        ('Energy', v(attrs?['energy'])),
        ('Defense', v(stats?['defense'])),
        (
          'Damage',
          dmg?['min'] is num && dmg?['max'] is num
              ? '${n(dmg!['min'])}-${n(dmg['max'])}'
              : null,
        ),
        (
          'Life',
          raw['life'] is num ? '${n(raw['life'])}/${n(raw['maxLife'])}' : null,
        ),
        (
          'Mana',
          raw['mana'] is num ? '${n(raw['mana'])}/${n(raw['maxMana'])}' : null,
        ),
        ('Fire', v(res?['fire'])),
        ('Cold', v(res?['cold'])),
        ('Lightning', v(res?['light'])),
        ('Poison', v(res?['poison'])),
        ('Gold', v(raw['gold'])),
        ('Stash', v(raw['stashGold'])),
      ])
        if (c.$2 != null) (c.$1, c.$2!),
    ];
    final goldCells = [
      for (final c in cells)
        if (c.$1 == 'Gold' || c.$1 == 'Stash') c,
    ];
    final whyLines = [
      for (final k in const ['now', 'change', 'next'])
        if (_s(why?[k]).isNotEmpty) _s(why![k]),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        CardBox(
          label: 'Hero ${who.join(', ')}',
          children: [
            _framed(
              context,
              [
                for (final w in who) Line(w),
                if (_s(raw['area']).isNotEmpty)
                  Line(_s(raw['area']), dim: true),
                if (cells.isNotEmpty) StatGrid(cells),
                if (rate is num)
                  Line('${rate.round()} xp/h', dim: true, small: true),
              ],
              [
                if (_s(raw['difficulty']).isNotEmpty)
                  Line(_s(raw['difficulty']), dim: true),
                if (_s(raw['area']).isNotEmpty)
                  Line(_s(raw['area']), dim: true),
                if (goldCells.isNotEmpty) StatGrid(goldCells),
                if (rate is num)
                  Line('${rate.round()} xp/h', dim: true, small: true),
              ],
            ),
          ],
        ),
        CardBox(
          label: 'What the hero is doing',
          children: [
            Line(
              _s(raw['stateLabel']).isNotEmpty
                  ? _s(raw['stateLabel'])
                  : _s(raw['activity']),
            ),
            if (goal != null)
              Line(
                'Order: ${_s(goal['text'])} (${[if (goal['pct'] is num) _pct(goal['pct']), if (left is num) '$left min left', '${n(goal['kills'])} kills'].join(', ')})',
                small: true,
              ),
            if (queue.isNotEmpty)
              Line('Next: ${queue.join(', ')}', dim: true, small: true),
            if (ex != null)
              Line(
                'Explored ${n(ex['visited'])} of ${n(ex['total'])} (${n(ex['pct'])}%)',
                dim: true,
                small: true,
              ),
            if (whyLines.isNotEmpty)
              Disclosure(
                label: 'Why',
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    for (final w in whyLines) Line(w, dim: true, small: true),
                  ],
                ),
              ),
          ],
        ),
        if (plan != null)
          CardBox(
            label: 'Build ${_s(plan['name'])}',
            children: [
              Line(_s(plan['name'])),
              if (_s(plan['style']).isNotEmpty ||
                  ((_m(plan['facts'])?['youWillSee'] as List?) ?? const [])
                      .isNotEmpty)
                Disclosure(
                  label: 'About this build',
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      if (_s(plan['style']).isNotEmpty)
                        Line(_s(plan['style']), dim: true, small: true),
                      for (final y
                          in (_m(plan['facts'])?['youWillSee'] as List?) ??
                              const [])
                        if (y is Map && y['text'] is String)
                          Line(
                            'Level ${n(y['clvl'])}: ${y['text']}',
                            dim: true,
                            small: true,
                          ),
                    ],
                  ),
                ),
            ],
          ),
      ],
    );
  }
}
