import 'dart:io';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/panels/settings.dart';
import 'package:didle_ui/panels/alerts.dart';
import 'package:didle_ui/panels/characters.dart';
import 'package:didle_ui/panels/hero_section.dart';
import 'package:didle_ui/panels/journal.dart';
import 'package:didle_ui/panels/orders.dart';
import 'package:didle_ui/panels/quests.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

Future<void> pumpShell(WidgetTester tester, Size size) async {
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
    ),
  );
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 300));
}

void main() {
  testWidgets(
    'sidebar shows Live, Vault, Quests, Alerts, Journal, Hero, Builds, Characters, Orders, Settings',
    (tester) async {
      await pumpShell(tester, const Size(1280, 800));
      for (final l in [
        'Live',
        'Vault',
        'Quests',
        'Alerts',
        'Journal',
        'Hero',
        'Builds',
        'Characters',
        'Orders',
        'Settings',
      ]) {
        expect(find.text(l), findsOneWidget);
      }
    },
  );

  testWidgets('arrow keys move the selection and the content follows', (
    tester,
  ) async {
    await pumpShell(tester, const Size(1280, 800));
    expect(find.byType(LivePanel), findsOneWidget);
    expect(find.byType(VaultPanel), findsNothing);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(VaultPanel), findsOneWidget);
    expect(find.byType(LivePanel), findsNothing);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(QuestsPanel), findsOneWidget);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(AlertsPanel), findsOneWidget);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(JournalPanel), findsOneWidget);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(HeroSection), findsOneWidget);
    await tester.sendKeyEvent(
      LogicalKeyboardKey.arrowDown,
    ); // Builds: panel content comes with the app.dart patch (card uibuilds)
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(HeroSection), findsNothing);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(CharactersPanel), findsOneWidget);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(OrdersPanel), findsOneWidget);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(SettingsPanel), findsOneWidget);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown); // wraps to Live
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(LivePanel), findsOneWidget);
  });

  testWidgets(
    'narrow window collapses to the rail; wide shows labels; Ctrl+B toggles',
    (tester) async {
      await pumpShell(tester, const Size(1000, 640));
      expect(find.text('Vault'), findsNothing);
      await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
      await tester.sendKeyEvent(LogicalKeyboardKey.keyB);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
      await tester.pump(const Duration(milliseconds: 300));
      expect(find.text('Vault'), findsOneWidget);
    },
  );

  testWidgets('three sizes lay out without overflow', (tester) async {
    for (final s in const [Size(1000, 640), Size(1600, 900), Size(1280, 800)]) {
      await pumpShell(tester, s);
      expect(tester.takeException(), isNull);
    }
  });
}
