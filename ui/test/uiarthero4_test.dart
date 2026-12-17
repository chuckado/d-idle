// uiarthero4: in the REAL app tree (DidleApp, Hero section, the app's tokens and typography, the bundled IBM Plex Sans) every
// text of the framed Character sheet sits in its cell: the cap band is centred on the inner cell within 1.5 px at 1x and
// 1.25x, and no painted glyph row lies outside the outer rectangles of the boxes. Fake ArtSource with a plain black 320x432
// PNG drawn here; no game art anywhere. The rectangles under test are the ones measured in the served picture (V,
// hero_section.dart); this test checks the placement of the text layer on them, not the measurement.
import 'dart:io';
import 'dart:ui' as ui;

import 'package:didle_ui/app.dart';
import 'package:didle_ui/art/art_cache.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/hero_section.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'live_support.dart';
import 'wire_support.dart';

class _Fake implements ArtSource {
  _Fake(this.png);
  final Uint8List png;
  @override
  Future<Uint8List?> fetch(String key) async =>
      key == 'panel-char' || key == 'class-sor' ? png : null;
}

Future<Uint8List> _black(int w, int h) async {
  final rec = ui.PictureRecorder();
  Canvas(rec).drawRect(
    Rect.fromLTWH(0, 0, w.toDouble(), h.toDouble()),
    Paint()..color = const Color(0xFF000000),
  );
  final img = await rec.endRecording().toImage(w, h);
  final bd = await img.toByteData(format: ui.ImageByteFormat.png);
  return bd!.buffer.asUint8List();
}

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

Future<void> _open(WidgetTester t, double width) async {
  await _loadPlex(t);
  final png = (await t.runAsync(() => _black(320, 432)))!;
  final w = FakeWire();
  final base = TestBase();
  base.seed(
    HeroStatus(Map<String, dynamic>.from(fixture('hero'))),
    Glance(fixture('glance')),
    Uptime(fixture('uptime')),
  );
  final lo = loadoutModel(null, null)..seed(LoadoutView(fixture('loadout')));
  final cx = codexModel(null, null)..seed(CodexView(fixture('codex')));
  final sv = Services(
    api: w.session.api,
    session: w.session,
    live: base,
    liveVm: LiveViewModel(base, FakeLiveApi()),
    makeVault: FakeVault.new,
    makeQuests: () => FakeQuests(),
    makeAlerts: FakeAlerts.new,
    makeJournal: FakeJournal.new,
    makeLoadout: () => lo,
    makeCodex: () => cx,
    makeCharacters: () => FakeRead<CharactersView>(CharactersView.new),
    makeCommands: () => FakeRead<CommandsView>(CommandsView.new),
  )..art = ArtCache(_Fake(png));
  t.view.physicalSize = Size(width, 1400);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final b = EffectsBudget(
    policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
  );
  addTearDown(b.dispose);
  await t.pumpWidget(
    DidleApp(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      services: sv,
      budget: b,
      collapsed: true,
      initialSection: 'hero',
    ),
  );
  await t.pump();
  await t.runAsync(
    () => Future<void>.delayed(const Duration(milliseconds: 50)),
  );
  await t.pump();
  await t.pump(const Duration(milliseconds: 300));
}

Rect _outer(Rect inner) => Rect.fromLTRB(
  inner.left - 2,
  inner.top - 2,
  inner.right + 2,
  inner.bottom + 3,
);

void main() {
  const frame = ValueKey('hero-frame');
  final raw = Map<String, dynamic>.from(fixture('hero'));
  final boxes = heroSheetBoxes(raw);

  // The texts under test: id -> expected string (value of the fixture hero) and which label lives in the same box.
  const values = <String, String>{
    'name': 'Simmy',
    'class': 'Sorceress',
    'level': '6',
    'str': '38',
    'life1': '36',
    'fire': '12',
  };

  for (final w in [(480.0, 1.0), (1000.0, 1.25), (1300.0, 1.25)]) {
    testWidgets(
      'real tree at ${w.$1.toInt()} px: texts centred in their cells, no ink outside the boxes',
      (t) async {
        await _open(t, w.$1);
        final f = find.byKey(frame);
        expect(f, findsOneWidget);
        final z = t.getSize(f).width / 320;
        expect(z, w.$2, reason: 'zoom step at this window width');
        final o = t.getTopLeft(f);
        final ink = <String, String>{};
        // Cap-band centre of every text of a box vs the centre of the inner cell, in picture px.
        double? capCentre(Finder text) {
          final rp = t.renderObject<RenderParagraph>(
            find.descendant(of: text, matching: find.byType(RichText)).first,
          );
          final base = rp.localToGlobal(
            Offset(
              0,
              rp.computeDistanceToActualBaseline(TextBaseline.alphabetic),
            ),
          );
          final fs = rp.text.style!.fontSize!;
          return ((base.dy - o.dy) / z) - 0.698 * fs / 2;
        }

        for (final e in values.entries) {
          final b = boxes.firstWhere((b) => b.id == e.key);
          final text = find.descendant(
            of: find.byKey(ValueKey('sheet-${e.key}')),
            matching: find.text(e.value),
          );
          expect(text, findsOneWidget, reason: e.key);
          // the two-line boxes centre the value line in the value rect
          final c = capCentre(text)!;
          ink[e.key] = '${c.toStringAsFixed(2)} vs ${b.rect.center.dy}';
          expect(c, closeTo(b.rect.center.dy, 1.5), reason: 'value ${e.key}');
          final r = t.getRect(text);
          expect((r.center.dx - o.dx) / z, closeTo(b.rect.center.dx, 2.5));
        }
        // labels: Strength (single line) in its label rect
        final str = boxes.firstWhere((b) => b.id == 'str');
        final lab = find.text('Strength');
        expect(lab, findsOneWidget);
        expect(capCentre(lab)!, closeTo(str.labelRect!.center.dy, 1.5));

        // Ink scan: render the nearest repaint boundary above the sheet at 4x; every non-black pixel inside the picture must
        // lie inside the outer rectangle of some box (the picture is black, so only glyphs are lit).
        final rb = t.renderObject<RenderRepaintBoundary>(
          find.ancestor(of: f, matching: find.byType(RepaintBoundary)).first,
        );
        final bo = rb.localToGlobal(Offset.zero);
        final img = (await t.runAsync(() => rb.toImage(pixelRatio: 4)))!;
        final bd = (await t.runAsync(() => img.toByteData()))!;
        final outers = <Rect>[
          for (final b in boxes) ...[
            _outer(b.rect),
            if (b.labelRect != null && b.label.isNotEmpty) _outer(b.labelRect!),
          ],
        ];
        var lit = 0;
        var outside = 0;
        final x0 = ((o.dx - bo.dx) * 4).round();
        final y0 = ((o.dy - bo.dy) * 4).round();
        for (var y = 0; y < 432 * z * 4; y++) {
          for (var x = 0; x < 320 * z * 4; x++) {
            final gx = x0 + x;
            final gy = y0 + y;
            if (gx >= img.width || gy >= img.height) continue;
            final p = (gy * img.width + gx) * 4;
            if (bd.getUint8(p) + bd.getUint8(p + 1) + bd.getUint8(p + 2) >
                300) {
              lit++;
              final px = x / 4 / z;
              final py = y / 4 / z;
              if (!outers.any((r) => r.inflate(0.3).contains(Offset(px, py)))) {
                outside++;
              }
            }
          }
        }
        expect(lit, greaterThan(200), reason: 'glyphs were painted');
        expect(outside, 0, reason: 'lit pixels outside every box; $ink');
        expect(t.takeException(), isNull);
      },
    );
  }
}
