// Tripwires T2 (scaling) and T3 (semantics) over all nine sections of the real shell (card uitrip,
// docs/research/ui-tripwires-2026-12-13.md). Sections hold fake models, so they show their loading or empty state.
import 'dart:io';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/panels/shell.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

Future<void> pumpAt(WidgetTester tester, Size logical, double ratio) async {
  tester.view.physicalSize = logical * ratio;
  tester.view.devicePixelRatio = ratio;
  addTearDown(tester.view.reset);
  final b = EffectsBudget(
    policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
  );
  addTearDown(b.dispose);
  await tester.pumpWidget(
    DidleApp(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      services: testServices(),
      budget: b,
    ),
  );
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 300));
}

Future<void> next(WidgetTester tester) async {
  await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
  await tester.pump(const Duration(milliseconds: 300));
}

void walk(SemanticsNode n, void Function(SemanticsNode) f) {
  f(n);
  n.visitChildren((c) {
    walk(c, f);
    return true;
  });
}

void main() {
  for (final ratio in [1.0, 1.25, 1.5, 2.0]) {
    testWidgets('T2: all nine sections at ratio $ratio draw without errors', (
      tester,
    ) async {
      await pumpAt(tester, const Size(1280, 800), ratio);
      for (final s in sections) {
        expect(tester.takeException(), isNull, reason: '${s.id} at $ratio');
        expect(find.text(s.label), findsWidgets);
        await next(tester);
      }
      // a narrow window at the same ratio: the rail, no overflow
      await pumpAt(tester, const Size(700, 500), ratio);
      expect(tester.takeException(), isNull, reason: 'narrow at $ratio');
    });
  }

  testWidgets('T3: every tappable node in every section has a name', (
    tester,
  ) async {
    final h = tester.ensureSemantics();
    await pumpAt(tester, const Size(1280, 800), 1);
    var nodes = 0, taps = 0;
    for (final s in sections) {
      final root = tester
          .binding
          .renderViews
          .first
          .owner!
          .semanticsOwner!
          .rootSemanticsNode!;
      walk(root, (n) {
        nodes++;
        if (n.getSemanticsData().hasAction(SemanticsAction.tap)) {
          taps++;
          expect(
            n.label.trim().isNotEmpty,
            true,
            reason: 'unnamed tap target in ${s.id}: ${n.rect}',
          );
        }
      });
      await next(tester);
    }
    expect(taps >= sections.length, true); // at least the sidebar
    // ignore: avoid_print
    print('T3: $nodes nodes visited, $taps tap targets, all named');
    h.dispose();
  });
}
