// uiarthero3: the live Hero sheet lays the stat values on the boxes of the panel-char picture (the game's Character
// screen). Fake ArtSource with synthetic 320x432 PNG bytes drawn here; no game art anywhere. Rectangles are the A columns
// of docs/probes/charboxes-2026-12-17.md (inner text areas, relative to the picture).
import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:didle_ui/art/art_cache.dart';
import 'package:didle_ui/panels/hero_section.dart';
import 'package:didle_ui/theme/tokens.dart';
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

void main() {
  const frame = ValueKey('hero-frame');
  // id -> (A inner rect x, y, w, h, expected text) from the fixture hero.
  const cases = <String, (double, double, double, double, String)>{
    'name': (11, 20, 171, 14, 'Simmy'),
    'class': (193, 20, 117, 14, 'Sorceress'),
    'level': (11, 57, 43, 16, '6'),
    'xp': (65, 57, 117, 16, '14175'),
    'xpNext': (193, 57, 117, 16, '22680'),
    'str': (77, 91, 38, 15, '38'),
    'dex': (77, 152, 38, 15, '25'),
    'vit': (77, 237, 38, 14, '30'),
    'energy': (77, 296, 38, 16, '22'),
    'damage1': (261, 91, 49, 16, '4-9'),
    'defense': (272, 199, 38, 15, '214'),
    'life1': (232, 259, 36, 16, '36'),
    'life2': (271, 259, 39, 16, '120'),
    'mana1': (232, 296, 36, 16, '105'),
    'mana2': (271, 296, 39, 16, '140'),
    'fire': (272, 335, 38, 15, '12'),
    'cold': (272, 358, 38, 16, '30'),
    'light': (272, 381, 38, 16, '-8'),
    'poison': (272, 404, 38, 17, '5'),
  };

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
      expect(
        box.inflate(0.01).contains(r.topLeft) &&
            box.inflate(0.01).contains(r.bottomRight),
        isTrue,
        reason: '${e.key}: $r not in $box',
      );
    }
    expect(t.takeException(), isNull);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('no data, no text: stamina, attack rating, damage 2 stay empty', (
    t,
  ) async {
    await _show(t, await _src(t), 420);
    for (final id in [
      'stamina1',
      'stamina2',
      'attack1',
      'attack2',
      'damage2',
    ]) {
      expect(find.byKey(ValueKey('sheet-$id')), findsNothing, reason: id);
    }
    // Gold stays outside the frame (the classic screen has no box for it).
    expect(find.text('1240'), findsOneWidget);
    expect(find.text('Gold'), findsOneWidget);
    // The art carries the labels: none drawn by default.
    expect(find.text('Strength'), findsNothing);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('wider: one uniform zoom step, never a stretch', (t) async {
    await _show(t, await _src(t), 520);
    final sz = t.getSize(find.byKey(frame));
    expect(sz.width / sz.height, closeTo(320 / 432, 0.001));
    expect(
      sz.width,
      400,
    ); // 1.25 x 320 (the 1.5 step needs 556 px with the class art)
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

  testWidgets('drawLabels: a listed box draws its game label', (t) async {
    final png = (await t.runAsync(() => _solid(320, 432)))!;
    await t.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: SingleChildScrollView(
            child: CharacterSheetFrame(
              cache: ArtCache(_Fake({'panel-char'}, png)),
              boxes: heroSheetBoxes(Map<String, dynamic>.from(fixture('hero'))),
              drawLabels: const {'str'},
              fallback: const SizedBox(),
            ),
          ),
        ),
      ),
    );
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await t.pump();
    expect(find.text('Strength'), findsOneWidget);
    expect(find.text('Dexterity'), findsNothing);
    await t.pumpWidget(const SizedBox());
  });
}
