// Card uiscrollcompact: at compact window heights Live, Hero and the Vault grid reach their last row. The tests pump the real
// DidleApp (the same _scrolls host and Shell as the app) with fixtures and scroll to the end.
import 'dart:io';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'live_support.dart';
import 'wire_support.dart';

Services services({bool tabs = true}) {
  final w = FakeWire();
  final base = TestBase()..load();
  final lo = loadoutModel(null, null)..seed(LoadoutView(fixture('loadout')));
  final cx = codexModel(null, null)..seed(CodexView(fixture('codex')));
  final v = FakeVault()
    ..seed(
      [
        for (final j in fixture('vault_tabs')['items'] as List)
          VaultItem(j as Map<String, dynamic>),
      ],
      tabs: tabs
          ? [
              for (final j
                  in (fixture('vault_tabs')['tabs'] as Map)['tabs'] as List)
                VaultTab(j as Map<String, dynamic>),
            ]
          : const [],
      tab: tabs ? 'main' : '',
    );
  return Services(
    api: w.session.api,
    session: w.session,
    live: base,
    liveVm: LiveViewModel(base, FakeLiveApi()),
    makeVault: () => v,
    makeQuests: () => FakeQuests(),
    makeAlerts: FakeAlerts.new,
    makeJournal: FakeJournal.new,
    makeLoadout: () => lo,
    makeCodex: () => cx,
    makeCharacters: () => FakeRead<CharactersView>(CharactersView.new),
    makeCommands: () => FakeRead<CommandsView>(CommandsView.new),
  );
}

late Services sv0;

Future<void> open(
  WidgetTester t,
  Size s,
  String section, {
  bool tabs = true,
}) async {
  final sv = sv0 = services(tabs: tabs);
  t.view.physicalSize = s;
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
      initialSection: section,
    ),
  );
  await sv.liveVm.refresh();
  await t.pump();
  await t.pump(const Duration(milliseconds: 300));
}

void main() {
  const sizes = [Size(560, 480), Size(700, 560)];
  for (final s in sizes) {
    final n = '${s.width.toInt()}x${s.height.toInt()}';
    testWidgets('Live scrolls to its last child at $n', (t) async {
      await open(t, s, 'live');
      expect(t.takeException(), isNull);
      final sc = find.byType(Scrollable).first;
      final pos = t.state<ScrollableState>(sc).position;
      pos.jumpTo(pos.maxScrollExtent);
      await t.pump();
      expect(t.takeException(), isNull);
      final rows = sv0.liveVm.feed.take(8).toList();
      expect(rows, isNotEmpty);
      final last = find.text(rows.last.text);
      expect(last, findsOneWidget);
      final view = t.getRect(sc);
      expect(t.getRect(last).bottom, lessThanOrEqualTo(view.bottom));
      expect(pos.pixels, pos.maxScrollExtent);
    });

    testWidgets('Hero scrolls to the Codex at $n', (t) async {
      await open(t, s, 'hero');
      expect(t.takeException(), isNull);
      await t.scrollUntilVisible(
        find.text('2 of 37 Act 1 entries'),
        200,
        scrollable: find.byType(Scrollable).first,
      );
      final r = t.getRect(find.text('2 of 37 Act 1 entries'));
      expect(r.bottom, lessThanOrEqualTo(s.height));
      expect(t.takeException(), isNull);
    });

    testWidgets('Vault grid reaches its last row at $n', (t) async {
      await open(t, s, 'vault');
      expect(t.takeException(), isNull);
      final grid = find.byKey(const ValueKey('vault-tab-grid'));
      expect(grid, findsOneWidget);
      final sc = find.ancestor(of: grid, matching: find.byType(Scrollable));
      final pos = t.state<ScrollableState>(sc.first).position;
      pos.jumpTo(pos.maxScrollExtent);
      await t.pump();
      final view = t.getRect(sc.first);
      expect(t.getRect(grid).bottom, closeTo(view.bottom, 1.0));
    });

    testWidgets('Vault list grid reaches its last cell at $n', (t) async {
      await open(t, s, 'vault', tabs: false);
      expect(t.takeException(), isNull);
      final sc = find.byType(Scrollable);
      expect(sc, findsWidgets);
      final pos = t.state<ScrollableState>(sc.first).position;
      pos.jumpTo(pos.maxScrollExtent);
      await t.pump();
      expect(pos.pixels, pos.maxScrollExtent);
      expect(t.takeException(), isNull);
    });
  }

  testWidgets('Live at 1800x928: the last feed row is inside the card', (
    t,
  ) async {
    await open(t, const Size(1800, 928), 'live');
    expect(t.takeException(), isNull);
    final last = find.text(sv0.liveVm.feed.take(8).last.text);
    final card = t.getRect(
      find.ancestor(of: last, matching: find.byType(Container)).last,
    );
    expect(t.getRect(last).bottom, lessThanOrEqualTo(card.bottom));
  });
}
