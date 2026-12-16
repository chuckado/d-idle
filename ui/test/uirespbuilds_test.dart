// Builds centred and capped by the window class like Live and Hero (card uirespbuilds), plus a read-only survey of the
// other list sections (Quests, Journal, Characters, Orders) through the real shell at 760, 1300 and 1800.
import 'dart:io';

import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/layout/window_class.dart';
import 'package:didle_ui/panels/builds.dart';
import 'package:didle_ui/panels/characters.dart';
import 'package:didle_ui/panels/journal.dart';
import 'package:didle_ui/panels/orders.dart';
import 'package:didle_ui/panels/quests.dart';
import 'package:didle_ui/panels/shell.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'builds_test.dart' show rig;
import 'shell_test.dart' show pumpShell;

void main() {
  for (final w in [760.0, 1300.0, 1800.0]) {
    testWidgets('builds is centred and capped at $w', (t) async {
      final (_, desk, _) = await rig(t, width: w);
      final budget = EffectsBudget(
        policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
      );
      addTearDown(budget.dispose);
      await t.pumpWidget(const SizedBox());
      await t.pumpWidget(
        TokenScope(
          tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
          child: Directionality(
            textDirection: TextDirection.ltr,
            child: EffectsScope(
              budget: budget,
              child: Shell(
                initial: 'builds',
                content: (c, s) =>
                    SingleChildScrollView(child: BuildsPanel(desk: desk)),
              ),
            ),
          ),
        ),
      );
      await t.pump();
      await t.pump(const Duration(milliseconds: 300));
      expect(t.takeException(), isNull);
      final cls = WindowClass.of(w);
      final cap = contentCap(cls, ContentKind.cards) ?? w;
      final area = t.getRect(find.byKey(const ValueKey('content-cap')));
      final avail = area.width - 2 * cls.margin;
      final want = avail < cap ? avail : cap;
      final col = t.getRect(
        find
            .descendant(
              of: find.byType(BuildsPanel),
              matching: find.byType(SizedBox),
            )
            .first,
      );
      expect(col.width, closeTo(want, 0.5));
      expect(col.width, lessThanOrEqualTo(cap));
      expect(col.center.dx, closeTo(area.center.dx, 0.5));
    });
  }

  // Read-only survey of the other panels through the real app shell (their data is empty here; the width limits are
  // structural). Prints left offset and width of the panel; asserts nothing about them (not in this card's owns).
  for (final w in [1300.0, 1800.0]) {
    for (final s in {
      'Quests': QuestsPanel,
      'Journal': JournalPanel,
      'Characters': CharactersPanel,
      'Orders': OrdersPanel,
    }.entries) {
      testWidgets('survey ${s.key} at $w', (t) async {
        await pumpShell(t, Size(w, 1000));
        await t.tap(find.text(s.key).first);
        await t.pump();
        await t.pump(const Duration(milliseconds: 300));
        final area = t.getRect(find.byKey(const ValueKey('content-cap')));
        final r = t.getRect(find.byType(s.value).first);
        final w760 = find.descendant(
          of: find.byType(s.value),
          matching: find.byWidgetPredicate(
            (x) => x is ConstrainedBox && x.constraints.maxWidth == 760,
          ),
        );
        // ignore: avoid_print
        print(
          'SURVEY ${s.key} w=$w area=${area.left}..${area.right} panel.left=${r.left} panel.width=${r.width} '
          'has760=${w760.evaluate().isNotEmpty}',
        );
      });
    }
  }
}
