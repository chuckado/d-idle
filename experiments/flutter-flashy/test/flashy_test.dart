// Offscreen renders (flutter_tester, 1x) of the rarity glow tooltip, plus the effects-budget rules as tests.
// Update the pictures: flutter test --update-goldens test/flashy_test.dart  (frozen glow phase, so they are reproducible).
import 'dart:io';

import 'package:didle_ui/data/fixture.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/effects/glow.dart';
import 'package:didle_ui/main.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:didle_ui/views/vault.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:material_ui/material_ui.dart' show Theme;
import 'package:flutter_test/flutter_test.dart';

Future<void> _fonts() async {
  for (final (fam, file) in [
    ('Inter', 'assets/fonts/Inter.ttf'),
    ('Cinzel', 'assets/fonts/Cinzel.ttf'),
  ]) {
    final l = FontLoader(fam)
      ..addFont(
        Future.value(ByteData.sublistView(File(file).readAsBytesSync())),
      );
    await l.load();
  }
}

const _tips = {
  Rarity.magic: (
    'Grim Loop',
    'Ring',
    [
      'Required Level: 12',
      '+9 to Dexterity',
      '+14 to Life',
      'Fire Resist +18%',
    ],
  ),
  Rarity.rare: (
    'Rune Spiral',
    'Amulet',
    [
      'Required Level: 24',
      '+2 to Fire Ball (Sorceress Only)',
      'All Resistances +12',
      '+38 to Mana',
      'Regenerate Mana 15%',
    ],
  ),
  Rarity.set: (
    'Tal Rasha\'s Guardianship',
    'Lacquered Plate',
    [
      'Defense: 398',
      'Required Level: 71',
      '+10% to Fire Skill Damage',
      'Magic Damage Reduced by 15',
      'Lightning Resist +50%',
    ],
  ),
  Rarity.unique: (
    'Stone of Jordan',
    'Ring',
    [
      'Required Level: 29',
      '+1 to All Skills',
      '+1 to Mana per Level',
      'Increase Maximum Mana 25%',
      'Lightning Absorb 5',
      'Adds 1-12 Lightning Damage',
    ],
  ),
};

Widget _card(Rarity r, GlowMode mode, {double? frozen = 0.3}) {
  final (name, base, lines) = _tips[r]!;
  final tip = ItemTip({
    'name': name,
    'quality': r.name,
    'base': base,
    'lines': [
      for (final l in lines)
        [
          l,
          l.startsWith('Required') || l.startsWith('Defense')
              ? 'plain'
              : 'magic',
        ],
    ],
  });
  final item = Item({
    'name': name,
    'quality': r.name,
    'kind': base.toLowerCase(),
    'identified': true,
    'ethereal': false,
    'pinned': false,
    'ilvl': 40,
  });
  return Center(
    child: SizedBox(
      width: 300,
      child: RarityGlow(
        rarity: r,
        mode: mode,
        frozenAt: frozen,
        child: ItemTooltip(item: item, rich: tip),
      ),
    ),
  );
}

Widget _stage(Widget child, EffectsBudget budget) => BudgetScope(
  budget: budget,
  child: Directionality(
    textDirection: TextDirection.ltr,
    child: Theme(
      data: buildTheme(),
      child: DefaultTextStyle(
        style: Txt.body,
        child: ColoredBox(color: const Color(0xFF0B0908), child: child),
      ),
    ),
  ),
);

void main() {
  setUpAll(_fonts);

  for (final mode in GlowMode.values) {
    for (final r in _tips.keys) {
      testWidgets('tooltip ${r.name} ${mode.name}', (tester) async {
        tester.view.physicalSize = const Size(420, 400);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.runAsync(RarityGlow.load);
        final b = EffectsBudget();
        addTearDown(b.dispose);
        await tester.pumpWidget(
          _stage(
            RepaintBoundary(
              child: ColoredBox(
                color: const Color(0xFF0B0908),
                child: _card(r, mode),
              ),
            ),
            b,
          ),
        );
        await tester.pump(const Duration(milliseconds: 50));
        await expectLater(
          find.byType(RepaintBoundary).first,
          matchesGoldenFile('goldens/tooltip-${r.name}-${mode.name}.png'),
        );
      });
    }
  }

  group('effects budget', () {
    testWidgets('idle after 5 s, poke wakes, reduced and unfocus stop it', (
      tester,
    ) async {
      final b = EffectsBudget();
      addTearDown(b.dispose);
      expect(b.animating, isTrue);
      await tester.pump(const Duration(seconds: 5));
      expect(b.why, 'idle');
      b.poke();
      expect(b.animating, isTrue);
      b.manualReduced = true;
      expect(b.why, 'reduced');
      b.manualReduced = false;
      b.didChangeAppLifecycleState(AppLifecycleState.inactive);
      expect(b.why, 'unfocused');
      b.didChangeAppLifecycleState(AppLifecycleState.resumed);
      expect(b.animating, isTrue);
      b.setOsReduced(true);
      expect(b.why, 'reduced');
    });

    testWidgets('the glow schedules no frame when the budget says no', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(420, 400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final b = EffectsBudget();
      addTearDown(b.dispose);
      await tester.pumpWidget(
        _stage(_card(Rarity.rare, GlowMode.blur, frozen: null), b),
      );
      // The pulse is timer-driven (30 fps): after a tick the glow has asked for a frame, between ticks and when stopped it has not.
      Future<bool> ticks() async {
        await tester.pump(); // flush any pending frame
        await tester.binding.delayed(const Duration(milliseconds: 100));
        return SchedulerBinding.instance.hasScheduledFrame;
      }

      expect(
        await ticks(),
        isTrue,
        reason: 'the pulse runs while focused and active',
      );
      b.didChangeAppLifecycleState(AppLifecycleState.inactive);
      await tester.pump();
      expect(await ticks(), isFalse, reason: 'unfocused: no frame requested');
      b.didChangeAppLifecycleState(AppLifecycleState.resumed);
      await tester.pump();
      expect(await ticks(), isTrue);
      await tester.binding.delayed(const Duration(seconds: 5));
      expect(b.why, 'idle');
      expect(await ticks(), isFalse, reason: 'idle for 5 s: static frame');
    });
  });

  testWidgets('app: page switch carries the header, level up bumps the level', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1280, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final fx = Fixture.parse(
      File('assets/data/fixture.json').readAsStringSync(),
    );
    final b = EffectsBudget();
    addTearDown(b.dispose);
    await tester.pumpWidget(DidleApp(fixture: fx, budget: b));
    await tester.pump(const Duration(milliseconds: 100));
    expect(find.text('${fx.hero.clvl}'), findsOneWidget);
    shellKey.currentState!.goto(AppPage.vault);
    await tester.pump(const Duration(milliseconds: 600));
    expect(shellKey.currentState!.page, AppPage.vault);
    unawaited(shellKey.currentState!.levelUp());
    await tester.pump(const Duration(milliseconds: 900));
    await tester.pump(const Duration(milliseconds: 100));
    expect(find.text('${fx.hero.clvl + 1}'), findsOneWidget);
    await tester.pump(const Duration(seconds: 2));
  });
}

void unawaited(Future<void> f) {}
