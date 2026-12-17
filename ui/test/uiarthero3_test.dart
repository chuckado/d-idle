// uiarthero3: the live Hero sheet lays the stat values on the boxes of the panel-char picture (the game's Character
// screen). Fake ArtSource with synthetic 320x432 PNG bytes drawn here; no game art anywhere. Rectangles are the inner text
// areas measured in the served picture (hero_section.dart, uiarthero4), relative to the picture.
import 'dart:io';
import 'dart:ui' as ui;

import 'package:didle_ui/art/art_cache.dart';
import 'package:didle_ui/panels/hero_section.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

class _Fake implements ArtSource {
  _Fake(this.have, this.png);
  final Set<String> have;
  final Uint8List png;
  @override
  Future<Uint8List?> fetch(String key) async => have.contains(key) ? png : null;
}

Future<Uint8List> _solid(int w, int h) async {
  final rec = ui.PictureRecorder();
  Canvas(rec).drawRect(
    Rect.fromLTWH(0, 0, w.toDouble(), h.toDouble()),
    Paint()..color = const Color(0xFF223344),
  );
  final img = await rec.endRecording().toImage(w, h);
  final bd = await img.toByteData(format: ui.ImageByteFormat.png);
  return bd!.buffer.asUint8List();
}

Future<_Fake> _src(WidgetTester t, {bool panel = true}) async => _Fake({
  if (panel) 'panel-char',
  'class-sor',
}, (await t.runAsync(() => _solid(320, 432)))!);

Future<void> _show(WidgetTester t, ArtSource src, double width) async {
  await t.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: Align(
          alignment: Alignment.topLeft,
          child: SizedBox(
            width: width,
            child: SingleChildScrollView(
              child: HeroSheet(
                raw: Map<String, dynamic>.from(fixture('hero')),
                art: ArtCache(src),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  await t.runAsync(
    () => Future<void>.delayed(const Duration(milliseconds: 50)),
  );
  await t.pump();
  await t.pump();
}

double _baseline(WidgetTester t, Finder f) {
  final rp = t.renderObject<RenderParagraph>(
    find.descendant(of: f, matching: find.byType(RichText)).first,
  );
  return t.getTopLeft(f).dy +
      rp.computeDistanceToActualBaseline(TextBaseline.alphabetic);
}

void main() {
  realFontTests();
  const frame = ValueKey('hero-frame');
  // id -> (A inner rect x, y, w, h, expected text) from the fixture hero.
  const cases = <String, (double, double, double, double, String)>{
    'name': (11, 10, 171, 15, 'Simmy'),
    'class': (193, 10, 117, 15, 'Sorceress'),
    'level': (11, 48, 43, 17, '6'),
    'xp': (65, 48, 117, 17, '14175'),
    'xpNext': (193, 48, 117, 17, '22680'),
    'str': (77, 84, 38, 15, '38'),
    'dex': (77, 146, 38, 15, '25'),
    'vit': (77, 232, 38, 15, '30'),
    'energy': (77, 293, 38, 16, '22'),
    'damage1': (261, 83, 49, 16, '4-9'),
    'defense': (272, 193, 38, 16, '214'),
    'attack1': (272, 145, 38, 16, '96'),
    'stamina1': (232, 231, 38, 16, '118'),
    'stamina2': (273, 231, 37, 16, '135'),
    'life1': (232, 255, 38, 16, '36'),
    'life2': (273, 255, 37, 16, '120'),
    'mana1': (232, 293, 38, 16, '105'),
    'mana2': (273, 293, 37, 16, '140'),
    'fire': (272, 332, 38, 16, '12'),
    'cold': (272, 356, 38, 16, '30'),
    'light': (272, 380, 38, 16, '-8'),
    'poison': (272, 404, 38, 16, '5'),
  };

  double glyphOf(String id) =>
      heroSheetBoxes(Map<String, dynamic>.from(fixture('hero')))
          .firstWhere((b) => b.id == id)
          .glyph;

  testWidgets('wide with art: every value sits in its box rect at 1x', (
    t,
  ) async {
    await _show(t, await _src(t), 420);
    expect(find.byKey(frame), findsOneWidget);
    final o = t.getTopLeft(find.byKey(frame));
    expect(t.getSize(find.byKey(frame)), const Size(320, 432));
    for (final e in cases.entries) {
      final f = find.descendant(
        of: find.byKey(ValueKey('sheet-${e.key}')),
        matching: find.text(e.value.$5),
      );
      expect(f, findsOneWidget, reason: e.key);
      final r = t.getRect(f);
      final box = Rect.fromLTWH(
        o.dx + e.value.$1,
        o.dy + e.value.$2,
        e.value.$3,
        e.value.$4,
      );
      // Horizontally inside the box; vertically the cap block (baseline up by the glyph height) is inside the box and
      // centred on it (the line box may stick out: the font's ascent and descent are not the caps).
      expect(r.left, greaterThanOrEqualTo(box.left - 0.01), reason: e.key);
      expect(r.right, lessThanOrEqualTo(box.right + 0.01), reason: e.key);
      final g = glyphOf(e.key);
      final base = _baseline(t, f);
      expect(base - g, greaterThanOrEqualTo(box.top - 0.01), reason: e.key);
      expect(base, lessThanOrEqualTo(box.bottom + 0.01), reason: e.key);
      expect(
        base - g / 2,
        closeTo(
          box.center.dy,
          r.width >= e.value.$3 - 0.5 || e.key == 'name' ? 1.5 : 0.6,
        ),
        reason: e.key,
      );
    }
    expect(t.takeException(), isNull);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('no data, no text: attack rating 2 and damage 2 stay empty', (
    t,
  ) async {
    await _show(t, await _src(t), 420);
    for (final id in ['attack2', 'damage2']) {
      expect(find.byKey(ValueKey('sheet-$id')), findsNothing, reason: id);
    }
    // Gold stays outside the frame (the classic screen has no box for it).
    expect(find.text('1240'), findsOneWidget);
    expect(find.text('Gold'), findsOneWidget);
    // The real art has no label text: the labels are drawn, also for the boxes with no value.
    expect(find.text('Strength'), findsOneWidget);
    expect(find.text('Stamina'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });

  test('stamina and attack rating: absent field means an empty box', () {
    final raw = Map<String, dynamic>.from(fixture('hero'));
    String? text(Map<String, dynamic> r, String id) =>
        heroSheetBoxes(r).firstWhere((b) => b.id == id).text;
    expect(text(raw, 'stamina1'), '118');
    expect(text(raw, 'stamina2'), '135');
    expect(text(raw, 'attack1'), '96');
    expect(text(raw, 'attack2'), isNull);
    final stats = Map<String, dynamic>.from(raw['stats'] as Map)
      ..remove('stamina')
      ..remove('maxStamina')
      ..remove('attackRating');
    final bare = {...raw, 'stats': stats};
    for (final id in ['stamina1', 'stamina2', 'attack1']) {
      expect(text(bare, id), isNull, reason: id);
    }
  });

  testWidgets('wider: one uniform zoom step, never a stretch', (t) async {
    await _show(t, await _src(t), 520);
    final sz = t.getSize(find.byKey(frame));
    expect(sz.width / sz.height, closeTo(320 / 432, 0.001));
    expect(sz.width, 400); // 1.25 x 320, the largest step
    expect(heroFrameZoomSteps.last, 1.25);
    await _show(t, await _src(t), 1000);
    expect(t.getSize(find.byKey(frame)), const Size(400, 540));
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('narrow: plain layout, labels and terms unchanged', (t) async {
    await _show(t, await _src(t), heroFrameMinWidth - 1);
    expect(find.byKey(frame), findsNothing);
    expect(find.text('Experience'), findsOneWidget);
    expect(find.text('Strength'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('panel-char missing: plain layout', (t) async {
    await _show(t, await _src(t, panel: false), 420);
    expect(find.byKey(frame), findsNothing);
    expect(find.text('Experience'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('frame off: plain layout even when wide', (t) async {
    await t.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: SingleChildScrollView(
            child: HeroSheet(
              raw: Map<String, dynamic>.from(fixture('hero')),
              art: ArtCache(await _src(t)),
              frameBackdrop: false,
            ),
          ),
        ),
      ),
    );
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await t.pump();
    expect(find.byKey(frame), findsNothing);
    expect(find.text('Strength'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });

  Future<void> showFrame(WidgetTester t, Set<String> labels) async {
    final png = (await t.runAsync(() => _solid(320, 432)))!;
    await t.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: Align(
            alignment: Alignment.topLeft,
            child: SizedBox(
              width: 330, // the 1x step
              child: SingleChildScrollView(
                child: CharacterSheetFrame(
                  cache: ArtCache(_Fake({'panel-char'}, png)),
                  boxes: heroSheetBoxes(
                    Map<String, dynamic>.from(fixture('hero')),
                  ),
                  drawLabels: labels,
                  fallback: const SizedBox(),
                ),
              ),
            ),
          ),
        ),
      ),
    );
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await t.pump();
  }

  testWidgets('drawLabels: a listed box draws its game label only', (t) async {
    await showFrame(t, const {'str'});
    expect(find.text('Strength'), findsOneWidget);
    expect(find.text('Dexterity'), findsNothing);
    await showFrame(t, const {});
    expect(find.text('Strength'), findsNothing);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('every labelled box draws its label inside its label rect', (
    t,
  ) async {
    await showFrame(t, heroSheetDrawLabels);
    final o = t.getTopLeft(find.byType(CharacterSheetFrame));
    final boxes = heroSheetBoxes(Map<String, dynamic>.from(fixture('hero')));
    final labelled = boxes.where((b) => b.labelRect != null && b.label != '');
    expect(
      heroSheetDrawLabels,
      labelled.map((b) => b.id).toSet(),
      reason: 'the set lists every box that has a label rect',
    );
    expect(
      heroSheetDrawLabels,
      containsAll(['damage2', 'attack1', 'stamina1']),
    );
    for (final b in labelled) {
      final lines = b.label.split('\n');
      final rect = b.labelRect!.shift(o);
      for (var i = 0; i < lines.length; i++) {
        final f = find.text(lines[i]);
        final hits = f.evaluate().length;
        expect(hits, greaterThanOrEqualTo(1), reason: b.id);
        // the matching widget for this box: the one whose cap block lies in the rect
        final ok = [for (var k = 0; k < hits; k++) f.at(k)].any((one) {
          final base = _baseline(t, one);
          final r = t.getRect(one);
          return base >= rect.top - 0.01 &&
              base <= rect.bottom + 0.01 &&
              base - b.labelGlyph >= rect.top - 0.01 &&
              r.left >= rect.left - 0.01 &&
              r.right <= rect.right + 0.01;
        });
        expect(ok, isTrue, reason: '${b.id} line ${lines[i]} not in $rect');
      }
    }
    await t.pumpWidget(const SizedBox());
  });
}

// Real-font placement (the default test font, Ahem, has no descent and hides the face's metrics). The bundled Plex Sans
// is loaded by hand, one text is drawn on a black picture and the painted rows are scanned: the cap band must be centred
// on the box and every painted row (descenders included) must lie inside it.
Future<void> _loadPlex(WidgetTester t) async {
  final fl = FontLoader('IBMPlexSans')
    ..addFont(
      Future.value(
        ByteData.sublistView(
          File('assets/fonts/IBMPlexSans-Regular.ttf').readAsBytesSync(),
        ),
      ),
    );
  await t.runAsync(fl.load);
}

/// Paints [box] alone on a black picture at [width] and returns the painted rows (first row, end of the last row, in px
/// of the 320x432 picture, scanned at 4x) and the cap band the layout placed (top of the first line's caps, baseline of
/// the last line, from the real paragraphs and the face's cap height).
Future<({double first, double last, double capTop, double capBottom})> _ink(
  WidgetTester t,
  SheetBox box,
  double width,
) async {
  final rec = ui.PictureRecorder();
  Canvas(rec).drawRect(
    const Rect.fromLTWH(0, 0, 320, 432),
    Paint()..color = const Color(0xFF000000),
  );
  final png = (await t.runAsync(() async {
    final img = await rec.endRecording().toImage(320, 432);
    final bd = await img.toByteData(format: ui.ImageByteFormat.png);
    return bd!.buffer.asUint8List();
  }))!;
  final key = GlobalKey();
  await t.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: DefaultTextStyle(
          style: const TextStyle(fontFamily: 'IBMPlexSans', fontSize: 14),
          child: Align(
            alignment: Alignment.topLeft,
            child: SizedBox(
              width: width,
              child: RepaintBoundary(
                key: key,
                child: CharacterSheetFrame(
                  cache: ArtCache(_Fake({'panel-char'}, png)),
                  boxes: [box],
                  drawLabels: {box.id},
                  fallback: const SizedBox(),
                ),
              ),
            ),
          ),
        ),
      ),
    ),
  );
  await t.runAsync(
    () => Future<void>.delayed(const Duration(milliseconds: 50)),
  );
  await t.pump();
  final o = t.getTopLeft(find.byKey(const ValueKey('hero-frame')));
  final z = t.getSize(find.byKey(const ValueKey('hero-frame'))).width / 320;
  final img = (await t.runAsync(
    () async =>
        (key.currentContext!.findRenderObject() as RenderRepaintBoundary)
            .toImage(pixelRatio: 4),
  ))!;
  final bd = (await t.runAsync(() => img.toByteData()))!;
  int? first, last;
  for (var y = 0; y < img.height; y++) {
    for (var x = 0; x < img.width; x++) {
      final p = (y * img.width + x) * 4;
      if (bd.getUint8(p) + bd.getUint8(p + 1) + bd.getUint8(p + 2) > 300) {
        first ??= y;
        last = y;
        break;
      }
    }
  }
  expect(first, isNotNull, reason: 'nothing painted for ${box.id}');
  var capTop = double.infinity;
  var capBottom = -double.infinity;
  for (final e in find.byType(RichText).evaluate()) {
    final rp = e.renderObject as RenderParagraph;
    final fs = rp.text.style!.fontSize!;
    final base = rp.localToGlobal(
      Offset(0, rp.computeDistanceToActualBaseline(TextBaseline.alphabetic)),
    );
    final b = (base.dy - o.dy) / z;
    capBottom = capBottom > b ? capBottom : b;
    final top = b - 0.698 * fs;
    capTop = capTop < top ? capTop : top;
  }
  return (
    first: first! / 4 / z,
    last: (last! + 1) / 4 / z,
    capTop: capTop,
    capBottom: capBottom,
  );
}

void realFontTests() {
  const valueBox = SheetBox('str', Rect.fromLTWH(77, 91, 38, 15), 10, '38');
  // label alone: the box carries no value text, only the label to draw
  const labelBox = SheetBox(
    'str',
    Rect.fromLTWH(77, 91, 38, 15),
    10,
    null,
    label: 'Strength',
    labelRect: Rect.fromLTWH(11, 91, 63, 15),
    labelGlyph: 7,
  );
  const label2Box = SheetBox(
    'attack1',
    Rect.fromLTWH(272, 152, 38, 15),
    10,
    null,
    label: 'Attack\nRating',
    labelRect: Rect.fromLTWH(162, 152, 107, 15),
    labelGlyph: 7,
  );
  const nameBox = SheetBox('name', Rect.fromLTWH(11, 20, 171, 14), 10, 'Simmy');
  final cases = <String, (SheetBox, Rect)>{
    'name (descender y)': (nameBox, nameBox.rect),
    'stat value': (valueBox, valueBox.rect),
    'label (descender g)': (labelBox, labelBox.labelRect!),
    'two-line label (descender g)': (label2Box, label2Box.labelRect!),
  };
  for (final w in [(330.0, '1x'), (420.0, '1.25x')]) {
    for (final e in cases.entries) {
      testWidgets(
        'real font: ${e.key} at ${w.$2}: cap band centred, rows inside',
        (t) async {
          await _loadPlex(t);
          final r = e.value.$2;
          final ink = await _ink(t, e.value.$1, w.$1);
          // Every painted row, descenders included, lies inside the box.
          expect(ink.first, greaterThanOrEqualTo(r.top - 0.3), reason: 'top');
          expect(ink.last, lessThanOrEqualTo(r.bottom + 0.3), reason: 'bottom');
          // The cap band the layout placed is centred on the box.
          expect((ink.capTop + ink.capBottom) / 2, closeTo(r.center.dy, 1.5));
          // and the painted caps agree with it: the first painted row is the cap top (letters overshoot a fraction).
          expect(ink.first, closeTo(ink.capTop, 1.5), reason: 'ink vs layout');
          // The descender of g / y is painted below the baseline (a clipped paragraph cut it off: V, negative control).
          if (e.key.contains('descender')) {
            expect(
              ink.last,
              greaterThan(ink.capBottom + 0.8),
              reason: 'descender missing',
            );
          }
        },
      );
    }
  }
  testWidgets('real font: a stat value paints its digits on the band', (
    t,
  ) async {
    await _loadPlex(t);
    final ink = await _ink(t, valueBox, 330);
    // no descenders: the painted rows are the cap band, centred within 1.5 px
    expect((ink.first + ink.last) / 2, closeTo(valueBox.rect.center.dy, 1.5));
  });
}
