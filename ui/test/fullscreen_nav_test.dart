// The Shell is a home route, so a Navigator sits above it and the video Fullscreen button can push a route.
import 'package:didle_ui/app.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/panels/shell.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

void main() {
  testWidgets('a Navigator is above the Shell and routes can be pushed', (
    t,
  ) async {
    t.view.physicalSize = const Size(1280, 800);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final b = EffectsBudget(
      policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
    );
    addTearDown(b.dispose);
    await t.pumpWidget(
      DidleApp(tokens: testTokens(), services: testServices(), budget: b),
    );
    await t.pump(const Duration(milliseconds: 300));
    final nav = Navigator.maybeOf(t.element(find.byType(Shell)));
    expect(nav, isNotNull);
    nav!.push(
      PageRouteBuilder<void>(
        pageBuilder: (c, _, _) => const Text('pushed'),
      ),
    );
    await t.pumpAndSettle();
    expect(find.text('pushed'), findsOneWidget);
    // The effects scope reaches the pushed route.
    expect(
      EffectsScope.of(t.element(find.text('pushed'))),
      isNotNull,
    );
    nav.pop();
    await t.pumpAndSettle();
    expect(find.text('pushed'), findsNothing);
  });
}
