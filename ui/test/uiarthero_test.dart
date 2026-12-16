// uiarthero: the Hero panel draws panel-char and class-<code> through the ArtCache, placeholders on a miss.
// Fake ArtSource with synthetic PNG bytes drawn here (solid colour); no game art anywhere.
import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:didle_ui/art/art_cache.dart';
import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/panels/hero_panel.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

class _Fake implements ArtSource {
  _Fake(this.have, this.png);
  final Set<String> have;
  final Uint8List png;
  final calls = <String>[];
  @override
  Future<Uint8List?> fetch(String key) async {
    calls.add(key);
    return have.contains(key) ? png : null;
  }
}

Future<Uint8List> _solid(int w, int h) async {
  final rec = ui.PictureRecorder();
  Canvas(rec).drawRect(
    Rect.fromLTWH(0, 0, w.toDouble(), h.toDouble()),
    Paint()..color = const Color(0xFF336699),
  );
  final img = await rec.endRecording().toImage(w, h);
  final bd = await img.toByteData(format: ui.ImageByteFormat.png);
  return bd!.buffer.asUint8List();
}

Future<void> _pump(WidgetTester t, ArtCache? art, {String? cls}) async {
  t.view.physicalSize = const Size(560, 700);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final j = Map<String, dynamic>.from(fixture('hero'));
  if (cls != null) j['class'] = cls;
  final m = LiveModel(ApiClient('http://127.0.0.1:1'))
    ..seed(HeroStatus(j), Glance(fixture('glance')), Uptime(fixture('uptime')));
  await t.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: HeroPanel(model: m, art: art),
      ),
    ),
  );
  await t.pump();
  await t.pump();
}

void main() {
  test('class names map to codes, unknown and empty stay empty', () {
    expect(heroClassCode('Sorceress'), 'sor');
    expect(heroClassCode(' paladin '), 'pal');
    for (final c in [
      'Amazon',
      'Necromancer',
      'Barbarian',
      'Assassin',
      'Druid',
    ]) {
      expect(heroClassCode(c), isNotEmpty);
    }
    expect(heroClassCode(''), '');
    expect(heroClassCode('Warlock'), '');
  });

  testWidgets('art present: frame and class art are drawn, ratio kept', (
    t,
  ) async {
    final src = _Fake({
      'panel-char',
      'class-sor',
    }, (await t.runAsync(() => _solid(8, 8)))!);
    await _pump(t, ArtCache(src));
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await t.pump();
    await t.pump();
    expect(src.calls, containsAll(['panel-char', 'class-sor']));
    expect(
      find.descendant(
        of: find.byKey(const ValueKey('hero-frame')),
        matching: find.byType(Image),
      ),
      findsOneWidget,
    );
    expect(
      find.descendant(
        of: find.byKey(const ValueKey('hero-class-art')),
        matching: find.byType(Image),
      ),
      findsOneWidget,
    );
    final sz = t.getSize(find.byKey(const ValueKey('hero-frame')));
    expect(sz.width / sz.height, closeTo(320 / 432, 0.01));
    expect(sz.width, lessThanOrEqualTo(320));
    expect(find.text('Life'), findsOneWidget);
  });

  testWidgets('source returns null: placeholders, no images', (t) async {
    final src = _Fake({}, Uint8List(0));
    await _pump(t, ArtCache(src));
    expect(find.byType(Image), findsNothing);
    expect(find.text('S'), findsOneWidget); // drawn class badge
    expect(find.text('Life'), findsOneWidget);
    await t.pumpWidget(const SizedBox()); // dispose retry timers
  });

  testWidgets('unknown class: no class fetch, badge shown', (t) async {
    final src = _Fake({
      'panel-char',
      'class-sor',
    }, (await t.runAsync(() => _solid(8, 8)))!);
    await _pump(t, ArtCache(src), cls: 'Warlock');
    expect(src.calls.where((k) => k.startsWith('class-')), isEmpty);
    expect(find.byKey(const ValueKey('hero-class-art')), findsNothing);
    expect(find.text('W'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('no cache: as before, no art widgets', (t) async {
    await _pump(t, null);
    expect(find.byKey(const ValueKey('hero-frame')), findsNothing);
    expect(find.byType(Image), findsNothing);
  });
}
