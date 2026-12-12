// Shell states against goldens kept per OS (goldens/<os>/): collapsed and expanded sidebar at two widths, and the focus ring.
// Regenerate on the lab Mac with `flutter test --update-goldens test/shell_golden_test.dart`. The glow is off here
// (idle delay zero) so the frames are deterministic; the test font is Ahem, so this pins layout and colour.
import 'dart:io';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

Future<void> shell(WidgetTester tester, Size size, {bool? collapsed}) async {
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
      services: testServices(),
      budget: b,
      collapsed: collapsed,
    ),
  );
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 300));
}

String g(String n) => 'goldens/${Platform.operatingSystem}/$n.png';

void main() {
  testWidgets('expanded 1280x800', (tester) async {
    await shell(tester, const Size(1280, 800), collapsed: false);
    await expectLater(
      find.byType(DidleApp),
      matchesGoldenFile(g('shell_expanded_1280')),
    );
  });
  testWidgets('collapsed 1280x800', (tester) async {
    await shell(tester, const Size(1280, 800), collapsed: true);
    await expectLater(
      find.byType(DidleApp),
      matchesGoldenFile(g('shell_collapsed_1280')),
    );
  });
  testWidgets('narrow 1000x640 follows the width (collapsed)', (tester) async {
    await shell(tester, const Size(1000, 640));
    await expectLater(
      find.byType(DidleApp),
      matchesGoldenFile(g('shell_narrow_1000')),
    );
  });
  testWidgets('wide 1600x900 (expanded)', (tester) async {
    await shell(tester, const Size(1600, 900));
    await expectLater(
      find.byType(DidleApp),
      matchesGoldenFile(g('shell_wide_1600')),
    );
  });
  testWidgets('focus ring on the second item', (tester) async {
    await shell(tester, const Size(1280, 800), collapsed: false);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump(const Duration(milliseconds: 300));
    await expectLater(
      find.byType(DidleApp),
      matchesGoldenFile(g('shell_focus_ring')),
    );
  });
}
