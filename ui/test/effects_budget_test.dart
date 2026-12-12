import 'dart:io';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

void main() {
  const p = EffectsPolicy();
  const s = Duration(seconds: 1);

  group('policy', () {
    test('focused and visible is full', () {
      expect(p.level(const BudgetInput()), MotionLevel.full);
      expect(p.tickersEnabled(const BudgetInput()), isTrue);
    });
    test('unfocused or hidden is off, with no glow and no transition', () {
      for (final i in const [
        BudgetInput(focused: false),
        BudgetInput(visible: false),
      ]) {
        expect(p.level(i), MotionLevel.off);
        expect(p.tickersEnabled(i), isFalse);
        expect(p.glowActive(i), isFalse);
        expect(
          p.transition(i, const Duration(milliseconds: 220)),
          Duration.zero,
        );
      }
    });
    test('reduce-motion has no tickers, no glow, instant transitions', () {
      const i = BudgetInput(reduceMotion: true);
      expect(p.level(i), MotionLevel.reduced);
      expect(p.tickersEnabled(i), isFalse);
      expect(p.glowActive(i), isFalse);
      expect(p.transition(i, s), Duration.zero);
    });
    test('glow stops after the idle delay, not before', () {
      expect(
        p.glowActive(
          const BudgetInput(sinceInput: Duration(milliseconds: 4999)),
        ),
        isTrue,
      );
      expect(
        p.glowActive(const BudgetInput(sinceInput: Duration(seconds: 5))),
        isFalse,
      );
    });
    test('the delay and fps are knobs', () {
      const q = EffectsPolicy(
        glowIdleAfter: Duration(seconds: 2),
        maxGlowFps: 10,
      );
      expect(
        q.glowActive(
          const BudgetInput(sinceInput: Duration(milliseconds: 2500)),
        ),
        isFalse,
      );
      expect(q.glowFrameInterval, const Duration(milliseconds: 100));
      expect(p.glowFrameInterval.inMicroseconds, 33333);
      final e = EffectsPolicy.fromEnv({
        'D2_GLOW_IDLE_S': '1.5',
        'D2_MAX_FPS': '99',
      });
      expect(e.glowIdleAfter, const Duration(milliseconds: 1500));
      expect(e.maxGlowFps, 60);
      final bad = EffectsPolicy.fromEnv({
        'D2_GLOW_IDLE_S': 'x',
        'D2_MAX_FPS': '-3',
      });
      expect(bad.glowIdleAfter, const Duration(seconds: 5));
      expect(bad.maxGlowFps, 30);
    });
  });

  group('widgets', () {
    late DateTime clock;
    late EffectsBudget budget;

    Future<void> pumpApp(WidgetTester tester, {bool reduce = false}) async {
      tester.view.physicalSize = const Size(1280, 800);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      clock = DateTime(2026);
      budget = EffectsBudget(now: () => clock);
      addTearDown(budget.dispose);
      await tester.pumpWidget(
        MediaQuery(
          data: MediaQueryData(disableAnimations: reduce),
          child: DidleApp(
            tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
            services: testServices(),
            budget: budget,
          ),
        ),
      );
      await tester.pump();
      await tester.pump();
    }

    testWidgets('focused and just used: the glow schedules frames', (
      tester,
    ) async {
      await pumpApp(tester);
      await tester.pump(const Duration(milliseconds: 100));
      expect(tester.binding.hasScheduledFrame, isTrue);
    });

    testWidgets('unfocus: no frame is scheduled', (tester) async {
      await pumpApp(tester);
      await tester.pump(const Duration(milliseconds: 100));
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));
      expect(tester.binding.hasScheduledFrame, isFalse);
    });

    testWidgets('minimise (hidden): no frame is scheduled', (tester) async {
      await pumpApp(tester);
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));
      expect(tester.binding.hasScheduledFrame, isFalse);
    });

    testWidgets('input idle: the glow stops after the delay', (tester) async {
      await pumpApp(tester);
      await tester.pump(const Duration(milliseconds: 100));
      expect(tester.binding.hasScheduledFrame, isTrue);
      clock = clock.add(const Duration(seconds: 6));
      await tester.pump(const Duration(seconds: 6)); // fires the one-shot timer
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));
      expect(tester.binding.hasScheduledFrame, isFalse);
      // input wakes it again
      await tester.sendEventToBinding(
        TestPointer(1).hover(const Offset(500, 400)),
      );
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 100));
      expect(tester.binding.hasScheduledFrame, isTrue);
    });

    testWidgets('reduce-motion: no frame is scheduled even when focused', (
      tester,
    ) async {
      await pumpApp(tester, reduce: true);
      await tester.pump(const Duration(milliseconds: 100));
      expect(tester.binding.hasScheduledFrame, isFalse);
    });
  });
}
