// Live with the Automation summary line under the Why panel, at two window sizes (goldens/<os>/live_unlocks_*.png), plus
// the order check (summary above the Live feed, collapsed on open). Regenerate: flutter test --update-goldens test/live_unlocks_golden_test.dart
import 'dart:io';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/unlocks.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/state/scoped_loader.dart';
import 'package:didle_ui/state/unlocks_model.dart';
import 'package:didle_ui/state/why_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart' show Size;
import 'package:flutter_test/flutter_test.dart';

import 'live_support.dart';
import 'wire_support.dart';
import 'golden_guard.dart';

Services services() {
  final w = FakeWire();
  final base = TestBase()..load();
  final why = WhyView({'text': 'Killing fire elementals'}, null);
  final un = UnlocksView(
    {
      'automations': [
        {
          'id': 'a',
          'title': 'Auto potions',
          'text': 'Drinks for you',
          'unlocked': true,
          'active': true,
        },
        {
          'id': 'b',
          'title': 'Auto vendor',
          'text': 'Sells junk',
          'unlockText': 'Finish Act 1 once',
          'unlocked': false,
          'have': 1,
          'need': 3,
        },
      ],
    },
    {
      'next': {'title': 'Auto vendor', 'teaser': 'Sells junk', 'price': 0},
    },
  );
  return Services(
    api: w.session.api,
    session: w.session,
    live: base,
    liveVm: LiveViewModel(base, FakeLiveApi()),
    makeVault: () => FakeVault(),
    makeQuests: () => FakeQuests(),
    makeAlerts: FakeAlerts.new,
    makeJournal: FakeJournal.new,
    makeLoadout: () => FakeRead<LoadoutView>(LoadoutView.new),
    makeCodex: () => FakeRead<CodexView>(CodexView.new),
    makeCharacters: () => FakeRead<CharactersView>(CharactersView.new),
    makeCommands: () => FakeRead<CommandsView>(CommandsView.new),
    makeWhy: () => ScopedLoader<WhyView>(() async => why)..seed(why),
    makeUnlocks: () => ScopedLoader<UnlocksView>(() async => un)..seed(un),
  );
}

Future<void> open(WidgetTester tester, Size size) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final b = EffectsBudget(
    policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
  );
  addTearDown(b.dispose);
  await tester.pumpWidget(
    DidleApp(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      services: services(),
      budget: b,
      collapsed: true,
    ),
  );
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 300));
}

String g(String n) => 'goldens/${Platform.operatingSystem}/$n.png';

void main() {
  for (final s in const [(1280.0, 800.0), (800.0, 592.0)]) {
    testWidgets(
      'live with the automation summary ${s.$1.toInt()}x${s.$2.toInt()}',
      (tester) async {
        await open(tester, Size(s.$1, s.$2));
        final line = find.text('Next unlock: Auto vendor, have 1 of 3');
        expect(line, findsOneWidget);
        expect(find.byType(UnlocksPanel), findsOneWidget);
        expect(find.textContaining('Auto potions'), findsNothing);
        // visible without scrolling: the line sits inside the window
        expect(tester.getBottomLeft(line).dy, lessThan(s.$2));
        await expectLater(
          find.byType(DidleApp),
          osGolden(g('live_unlocks_${s.$1.toInt()}')),
        );
      },
    );
  }
}
