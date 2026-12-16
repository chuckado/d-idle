// Density by window class, the user override in Settings, the text scaler clamp and a 1.5x text-scale pass (card uiresp7).
import 'dart:io';

import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/layout/responsive_scope.dart';
import 'package:didle_ui/layout/window_class.dart';
import 'package:didle_ui/panels/settings.dart';
import 'package:didle_ui/panels/shell.dart';
import 'package:didle_ui/theme/density.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'settings_test.dart' show FakeSettingsApi;
import 'wire_support.dart';

Future<DensityPref> pumpApp(
  WidgetTester tester,
  Size size, {
  double textScale = 1.0,
  DensityPref? pref,
  Widget Function(BuildContext, String)? content,
  String initial = 'settings',
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  tester.platformDispatcher.textScaleFactorTestValue = textScale;
  addTearDown(tester.view.reset);
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  final w = FakeWire();
  addTearDown(w.session.dispose);
  final b = EffectsBudget(
    policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
  );
  addTearDown(b.dispose);
  final p = pref ?? DensityPref();
  addTearDown(p.dispose);
  final api = FakeSettingsApi();
  await tester.pumpWidget(
    TokenScope(
      tokens: testTokens(),
      child: WidgetsApp(
        color: const Color(0xFF000000),
        pageRouteBuilder: <T>(s, builder) => PageRouteBuilder<T>(
          settings: s,
          pageBuilder: (c, _, _) => builder(c),
        ),
        builder: (c, _) => EffectsScope(
          budget: b,
          child: ResponsiveScope(
            pref: p,
            child: Shell(
              initial: initial,
              content:
                  content ??
                  (c, s) => SettingsPanel(api: api, session: w.session),
            ),
          ),
        ),
      ),
    ),
  );
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 300));
  await tester.pump();
  return p;
}

double _x4(WidgetTester t) =>
    TokenScope.of(t.element(find.byKey(const ValueKey('content-cap'))))
        .space('x4');

void main() {
  test('auto: tight in compact and medium, comfortable above', () {
    for (final (c, tight) in [
      (WindowClass.compact, true),
      (WindowClass.medium, true),
      (WindowClass.expanded, false),
      (WindowClass.large, false),
    ]) {
      expect(useCompactSpace(DensityChoice.auto, c), tight, reason: '$c');
      expect(useCompactSpace(DensityChoice.compact, c), isTrue);
      expect(useCompactSpace(DensityChoice.comfortable, c), isFalse);
    }
  });

  test('compact tokens shrink space only', () {
    final t = testTokens();
    expect(t.space('x4'), 16);
    expect(t.compact.space('x4'), 12);
    expect(t.compact.space('x6'), lessThan(t.space('x6')));
    expect(t.compact.type('body'), t.type('body'));
    expect(identical(t.compact, t.compact), isTrue);
  });

  test('the choice persists and a bad file means auto', () {
    final d = Directory.systemTemp.createTempSync('prefs');
    addTearDown(() => d.deleteSync(recursive: true));
    final f = '${d.path}/ui-prefs';
    expect(DensityPref(path: f).choice, DensityChoice.auto);
    DensityPref(path: f).choice = DensityChoice.compact;
    expect(DensityPref(path: f).choice, DensityChoice.compact);
    File(f).writeAsStringSync('???');
    expect(DensityPref(path: f).choice, DensityChoice.auto);
    expect(prefsFilePath({'DIDLE_UI_PREFS_FILE': '/x/p'}), '/x/p');
    expect(
      prefsFilePath({'DIDLE_UI_TOKEN_FILE': '/a/ui-token'}),
      '/a/ui-prefs',
    );
    expect(prefsFilePath({}), isNull);
  });

  testWidgets('density follows the window class', (tester) async {
    await pumpApp(tester, const Size(700, 700));
    expect(_x4(tester), 12);
    await pumpApp(tester, const Size(1300, 800));
    expect(_x4(tester), 16);
  });

  testWidgets('Settings override wins over the class and sticks', (
    tester,
  ) async {
    final p = await pumpApp(tester, const Size(1300, 800));
    await tester.pump(const Duration(milliseconds: 50));
    expect(find.text('Spacing'), findsOneWidget);
    expect(_x4(tester), 16);
    await tester.tap(find.byKey(const ValueKey('density-compact')));
    await tester.pump();
    expect(p.choice, DensityChoice.compact);
    expect(_x4(tester), 12);
    await tester.tap(find.byKey(const ValueKey('density-comfortable')));
    await tester.pump();
    expect(_x4(tester), 16);
  });

  testWidgets('the text scaler is clamped to 1.0..1.5', (tester) async {
    for (final (os, want) in [(0.5, 1.0), (1.25, 1.25), (3.0, 1.5)]) {
      await pumpApp(tester, const Size(1300, 800), textScale: os);
      final mq = MediaQuery.of(
        tester.element(find.byKey(const ValueKey('content-cap'))),
      );
      expect(mq.textScaler.scale(10), closeTo(10 * want, 1e-6), reason: '$os');
    }
  });

  for (final size in [
    const Size(700, 700),
    const Size(1000, 700),
    const Size(1300, 800),
  ]) {
    testWidgets(
      '1.5x text scale, Settings in the shell, no overflow at ${size.width.toInt()}',
      (tester) async {
        await pumpApp(tester, size, textScale: 1.5);
        expect(tester.takeException(), isNull);
        expect(find.text('Spacing'), findsOneWidget);
        await tester.tap(find.byKey(const ValueKey('density-compact')));
        await tester.pump();
        expect(tester.takeException(), isNull);
      },
    );
  }
}
