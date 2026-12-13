import 'dart:async';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/errors.dart';
import 'package:didle_ui/data/session.dart';
import 'package:didle_ui/panels/characters.dart';
import 'package:didle_ui/panels/hero_section.dart';
import 'package:didle_ui/panels/orders.dart';
import 'package:didle_ui/state/hero_plan.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/state/read_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

Future<void> pump(WidgetTester tester, Widget w) async {
  tester.view.physicalSize = const Size(900, 1400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(textDirection: TextDirection.ltr, child: w),
    ),
  );
}

class FakeApi extends ApiClient {
  FakeApi() : super('http://127.0.0.1:1');
  final replies = <String, Map<String, dynamic>>{};
  final calls = <String>[];
  @override
  Future<Map<String, dynamic>> getJson(String path) async {
    calls.add(path);
    return replies[path] ?? (throw const ApiError(ApiErrorKind.notFound, 'no'));
  }
}

class FakeChanges implements Session {
  FakeChanges(this.changes);
  @override
  final Stream<Change> changes;
  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}

void main() {
  test('parse: loadout, codex, characters, commands fixtures', () {
    final l = LoadoutView(fixture('loadout'));
    expect(l.slots.length, 3);
    expect(l.slots[1].label, 'Attack');
    final c = CommandsView(fixture('commands'));
    expect(c.rows.map((r) => r.state), ['active', 'queued', 'failed']);
    expect(c.safety, startsWith('Safety first'));
    expect(CharactersView(fixture('characters')).archived, 1);
    expect(CodexView(fixture('codex')).filled, 2);
  });

  test(
    'parse: replies recorded from a real bot (M4 Proving Ground, 2026-12-12)',
    () {
      final l = LoadoutView(fixture('loadout_real'));
      expect(l.summary.first, 'Your Paladin fights with Zeal.');
      expect(l.slots.map((s) => s.skill).first, 'Zeal');
      final c = CodexView(fixture('codex_real'));
      expect((c.total, c.filled, c.recent.first.title), (37, 2, 'Andariel'));
      final ch = CharactersView(fixture('characters_real'));
      expect((ch.rows.length, ch.rows.single.active), (1, true));
      final cm = CommandsView(fixture('commands_real'));
      expect(cm.rows, isEmpty);
      expect(cm.plan + cm.safety, '');
    },
  );

  testWidgets('Hero shows the loadout and the codex', (tester) async {
    final lo = loadoutModel(null, null)..seed(LoadoutView(fixture('loadout')));
    final cx = codexModel(null, null)..seed(CodexView(fixture('codex')));
    await pump(tester, HeroSection(loadout: lo, codex: cx));
    expect(
      find.text('Fights from range with Static Field first.'),
      findsOneWidget,
    );
    expect(find.text('2. Static Field (Attack)'), findsOneWidget);
    expect(
      find.text('3. Holy Shield (Keep up), not learned yet'),
      findsOneWidget,
    );
    expect(find.text('2 of 37 Act 1 entries'), findsOneWidget);
    expect(find.text('Bishibosh'), findsOneWidget);
    expect(find.text('Fight it (default)'), findsOneWidget);
  });

  test('hero plan view: real reply and an empty one', () {
    final v = HeroPlanView(fixture('hero_real'));
    expect(
      (v.state, v.difficulty, v.ether),
      ('Walking to Cathedral', 'normal', 'Ether 205'),
    );
    expect(
      (v.planName, v.milestones.length, v.hasWhy),
      ('Paladin Hammerdin', 3, true),
    );
    expect(v.explored, '');
    final e = HeroPlanView({
      'explored': {'pct': 40, 'threshold': 70},
    });
    expect(
      (e.explored, e.hasPlan, e.hasWhy),
      ('Explored 40% (moves on at 70%)', false, false),
    );
  });

  testWidgets('Hero shows status, why and the build plan from /api/hero', (
    tester,
  ) async {
    final lo = loadoutModel(null, null)..seed(LoadoutView(fixture('loadout')));
    final cx = codexModel(null, null)..seed(CodexView(fixture('codex')));
    final live = LiveModel(FakeApi())..hero = HeroStatus(fixture('hero_real'));
    await pump(tester, HeroSection(loadout: lo, codex: cx, live: live));
    expect(find.text('Walking to Cathedral'), findsOneWidget);
    expect(find.text('Paladin Hammerdin'), findsOneWidget);
    expect(find.textContaining('No order from you'), findsOneWidget);
    expect(find.textContaining('By level 30'), findsOneWidget);
  });

  testWidgets('Hero: loading, error and empty codex', (tester) async {
    final lo = loadoutModel(null, null);
    final cx = codexModel(null, null);
    await pump(tester, HeroSection(loadout: lo, codex: cx));
    expect(find.text('Loading loadout...'), findsOneWidget);
    expect(find.text('Loading codex...'), findsOneWidget);
    lo.state = ReadState.error;
    lo.notifyListeners();
    cx.seed(CodexView({'total': 37, 'filled': 0, 'recent': <dynamic>[]}));
    await tester.pump();
    expect(find.text('Loadout unavailable'), findsOneWidget);
    expect(find.textContaining('Nothing met yet'), findsOneWidget);
  });

  testWidgets('Characters lists heroes and marks the active one', (
    tester,
  ) async {
    final m = charactersModel(null, null)
      ..seed(CharactersView(fixture('characters')));
    await pump(tester, CharactersPanel(model: m));
    expect(find.text('Zapp  (playing now)'), findsOneWidget);
    expect(find.text('Hammerin'), findsOneWidget);
    expect(find.text('Paladin, level 31, hardcore, died'), findsOneWidget);
    expect(find.textContaining('1 deleted'), findsOneWidget);
  });

  testWidgets('Characters: loading, error and empty', (tester) async {
    final m = charactersModel(null, null);
    await pump(tester, CharactersPanel(model: m));
    expect(find.text('Loading characters...'), findsOneWidget);
    m.state = ReadState.error;
    m.notifyListeners();
    await tester.pump();
    expect(find.text('Characters unavailable'), findsOneWidget);
    m.seed(CharactersView({'active': '', 'characters': <dynamic>[]}));
    await tester.pump();
    expect(find.text('No characters yet.'), findsOneWidget);
  });

  testWidgets('Orders shows rows, blocked, plan and safety', (tester) async {
    final m = commandsModel(null, null)
      ..seed(CommandsView(fixture('commands')));
    await pump(tester, OrdersPanel(model: m));
    expect(find.text('Go to the Blood Moor'), findsOneWidget);
    expect(find.text('Active, travelling'), findsOneWidget);
    expect(find.text('Queued, 2 of 5 runs, about 10 min'), findsOneWidget);
    expect(find.text('No portal scroll.'), findsOneWidget);
    expect(find.textContaining('Waiting for gold'), findsOneWidget);
    expect(
      find.text('Then: Keep levelling in the Cold Plains.'),
      findsOneWidget,
    );
    expect(find.textContaining('Safety first'), findsOneWidget);
    expect(find.textContaining('Paused'), findsNothing);
  });

  testWidgets('Orders: paused, empty, loading, error', (tester) async {
    final m = commandsModel(null, null);
    await pump(tester, OrdersPanel(model: m));
    expect(find.text('Loading orders...'), findsOneWidget);
    m.state = ReadState.error;
    m.notifyListeners();
    await tester.pump();
    expect(find.text('Orders unavailable'), findsOneWidget);
    m.seed(CommandsView({'paused': true, 'rows': <dynamic>[]}));
    await tester.pump();
    expect(find.textContaining('Paused.'), findsOneWidget);
    expect(find.textContaining('No orders'), findsOneWidget);
  });

  testWidgets(
    'an orders change re-reads the commands, a vault change does not',
    (tester) async {
      final api = FakeApi()..replies['/api/commands'] = fixture('commands');
      final ctl = StreamController<Change>.broadcast();
      final m = commandsModel(api, FakeChanges(ctl.stream));
      await tester.runAsync(() => m.run());
      expect(api.calls.length, 1);
      expect(m.view!.rows.length, 3);
      ctl.add(const Change({'vault'}));
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 400)),
      );
      expect(api.calls.length, 1);
      api.replies['/api/commands'] = {'rows': <dynamic>[]};
      ctl.add(const Change({'orders'}));
      await tester.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 400)),
      );
      expect(api.calls.length, 2);
      expect(m.view!.rows, isEmpty);
      m.dispose();
      await ctl.close();
    },
  );

  testWidgets('a missing endpoint shows unavailable', (tester) async {
    final m = loadoutModel(FakeApi(), null);
    await tester.runAsync(() => m.run());
    expect(m.state, ReadState.error);
    m.dispose();
  });
}
