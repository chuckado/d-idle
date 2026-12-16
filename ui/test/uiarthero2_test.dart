// uiarthero2: the LIVE Hero section (HeroSection/HeroSheet, mounted by the real DidleApp) draws panel-char and class-<code>
// through the ArtCache, placeholders on a miss. Fake ArtSource with synthetic PNG bytes drawn here; no game art anywhere.
import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:didle_ui/app.dart';
import 'package:didle_ui/art/art_cache.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/hero_section.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'live_support.dart';
import 'wire_support.dart';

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

Future<void> _open(WidgetTester t, ArtSource? src, {String? cls}) async {
  final w = FakeWire();
  final base = TestBase();
  final j = Map<String, dynamic>.from(fixture('hero'));
  if (cls != null) j['class'] = cls;
  base.seed(
    HeroStatus(j),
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
  );
  if (src != null) sv.art = ArtCache(src);
  t.view.physicalSize = const Size(700, 900);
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

void main() {
  const frame = ValueKey('hero-frame');
  const cls = ValueKey('hero-class-art');

  testWidgets(
    'art present: the live Hero section draws class art and the framed sheet',
    (t) async {
      expect(heroFrameBackdrop, isTrue);
      final src = _Fake({
        'panel-char',
        'class-sor',
      }, (await t.runAsync(() => _solid(320, 432)))!);
      await _open(t, src); // 700 px window: wide enough for the framed sheet
      expect(src.calls, containsAll(['class-sor', 'panel-char']));
      expect(find.byKey(frame), findsOneWidget);
      expect(
        find.descendant(of: find.byKey(cls), matching: find.byType(Image)),
        findsOneWidget,
      );
      expect(find.text('Simmy'), findsWidgets);
      expect(t.takeException(), isNull);
      await t.pumpWidget(const SizedBox());
    },
  );

  testWidgets('frameBackdrop on: HeroSheet draws panel-char in its ratio', (
    t,
  ) async {
    final src = _Fake({
      'panel-char',
      'class-sor',
    }, (await t.runAsync(() => _solid(320, 432)))!);
    await t.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: SingleChildScrollView(
            child: HeroSheet(
              raw: Map<String, dynamic>.from(fixture('hero')),
              art: ArtCache(src),
              frameBackdrop: true,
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
    expect(src.calls, containsAll(['panel-char', 'class-sor']));
    expect(
      find.descendant(of: find.byKey(frame), matching: find.byType(Image)),
      findsOneWidget,
    );
    final sz = t.getSize(find.byKey(frame));
    expect(sz.width / sz.height, closeTo(320 / 432, 0.01));
    await t.pumpWidget(const SizedBox());
  });

  testWidgets('art missing: placeholders, no images, labels kept', (t) async {
    final src = _Fake({}, Uint8List(0));
    await _open(t, src);
    expect(find.byType(Image), findsNothing);
    expect(find.byKey(cls), findsOneWidget);
    expect(find.text('S'), findsOneWidget); // drawn class badge
    expect(find.text('Experience'), findsWidgets);
    await t.pumpWidget(const SizedBox()); // dispose retry timers
  });

  testWidgets('unknown class: no class fetch, badge shown', (t) async {
    final src = _Fake({
      'panel-char',
      'class-sor',
    }, (await t.runAsync(() => _solid(8, 8)))!);
    await _open(t, src, cls: 'Warlock');
    expect(src.calls.where((k) => k.startsWith('class-')), isEmpty);
    expect(find.byKey(cls), findsNothing);
    expect(find.text('W'), findsOneWidget);
    await t.pumpWidget(const SizedBox());
  });
}
