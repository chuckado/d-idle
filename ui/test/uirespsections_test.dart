// Quests, Journal, Characters and Orders are centred and capped by the window class (card uirespsections).
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/layout/window_class.dart';
import 'package:didle_ui/panels/characters.dart';
import 'package:didle_ui/panels/journal.dart';
import 'package:didle_ui/panels/orders.dart';
import 'package:didle_ui/panels/quests.dart';
import 'package:didle_ui/panels/shell.dart';
import 'package:didle_ui/state/journal_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'shell_test.dart' show pumpShell;

Map<String, dynamic> fixture(String n) =>
    jsonDecode(File('test/fixtures/$n.json').readAsStringSync())
        as Map<String, dynamic>;

/// Quests and Journal show a bare note until their model has data, so they get a seeded model in a real Shell.
Future<void> pumpSeeded(
  WidgetTester t,
  double w,
  String id,
  Widget Function() panel,
) async {
  t.view.physicalSize = Size(w, 1000);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final budget = EffectsBudget(
    policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
  );
  addTearDown(budget.dispose);
  await t.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: EffectsScope(
          budget: budget,
          child: Shell(initial: id, content: (c, s) => panel()),
        ),
      ),
    ),
  );
  await t.pump();
  await t.pump(const Duration(milliseconds: 300));
}

void main() {
  // Arrow-key steps from Live in the real app; works at every window class.
  const steps = {'Characters': 7, 'Orders': 8};
  final panels = <String, (ContentKind, Type)>{
    'Quests': (ContentKind.list, QuestsPanel),
    'Journal': (ContentKind.list, JournalPanel),
    'Characters': (ContentKind.cards, CharactersPanel),
    'Orders': (ContentKind.list, OrdersPanel),
  };
  for (final w in [760.0, 1300.0, 1800.0]) {
    for (final e in panels.entries) {
      testWidgets('${e.key} is centred and capped at $w', (t) async {
        switch (e.key) {
          case 'Quests':
            await pumpSeeded(
              t,
              w,
              'quests',
              () => QuestsPanel(
                model: QuestsModel(null)..seed(QuestsView(fixture('quests'))),
              ),
            );
          case 'Journal':
            await pumpSeeded(
              t,
              w,
              'journal',
              () => JournalPanel(
                model: JournalModel(null)
                  ..seed(JournalView(fixture('journal'))),
              ),
            );
          default:
            await pumpShell(t, Size(w, 1000));
            for (var i = 0; i < steps[e.key]!; i++) {
              await t.sendKeyEvent(LogicalKeyboardKey.arrowDown);
              await t.pump(const Duration(milliseconds: 300));
            }
        }
        expect(t.takeException(), isNull);
        final cls = WindowClass.of(w);
        final cap = contentCap(cls, e.value.$1) ?? w;
        final area = t.getRect(find.byKey(const ValueKey('content-cap')));
        final avail = area.width - 2 * cls.margin;
        final want = avail < cap ? avail : cap;
        final col = t.getRect(
          find
              .descendant(
                of: find.byType(e.value.$2),
                matching: find.byType(SizedBox),
              )
              .first,
        );
        expect(col.width, closeTo(want, 0.5));
        expect(col.width, lessThanOrEqualTo(cap));
        expect(col.center.dx, closeTo(area.center.dx, 0.5));
      });
    }
  }
}
