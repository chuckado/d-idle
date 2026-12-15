// One golden per state of the Live view (goldens/<os>/live_*.png). Ahem font: pins layout, bars and colours, not glyph shapes.
// Regenerate: flutter test --update-goldens test/live_golden_test.dart
import 'dart:io';

import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/live/live_app.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'live_support.dart';
import 'golden_guard.dart';

void main() {
  Future<void> shot(
    WidgetTester tester,
    String name,
    Future<LiveViewModel> Function() make,
  ) async {
    tester.view.physicalSize = const Size(620, 720);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final vm = await tester.runAsync(make);
    await tester.pumpWidget(
      LiveApp(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        vm: vm!,
      ),
    );
    await expectLater(
      find.byType(LiveApp),
      osGolden('goldens/${Platform.operatingSystem}/live_$name.png'),
    );
  }

  Future<LiveViewModel> ready(
    FakeLiveApi api,
    void Function(TestBase) tweak,
  ) async {
    final base = TestBase();
    final vm = LiveViewModel(base, api);
    base.load();
    await Future<void>.delayed(const Duration(milliseconds: 30));
    tweak(base);
    return vm;
  }

  testWidgets(
    'data',
    (t) => shot(t, 'data', () => ready(FakeLiveApi(), (_) {})),
  );
  testWidgets(
    'loading',
    (t) => shot(
      t,
      'loading',
      () async => LiveViewModel(TestBase(), FakeLiveApi()),
    ),
  );
  testWidgets(
    'empty',
    (t) => shot(t, 'empty', () async {
      final base = TestBase();
      final vm = LiveViewModel(base, FakeLiveApi());
      base.set(LinkState.ok, hero: HeroStatus({'known': false}));
      return vm;
    }),
  );
  testWidgets(
    'error',
    (t) => shot(t, 'error', () async {
      final base = TestBase();
      final vm = LiveViewModel(base, FakeLiveApi());
      base.set(
        LinkState.contractMismatch,
        err: 'API contract 2.0 does not fit this client',
      );
      return vm;
    }),
  );
  testWidgets(
    'disconnected',
    (t) => shot(
      t,
      'disconnected',
      () =>
          ready(FakeLiveApi(), (b) => b.set(LinkState.offline, err: 'closed')),
    ),
  );
  testWidgets(
    'no quests',
    (t) => shot(
      t,
      'noquests',
      () => ready(FakeLiveApi()..questsFail = true, (_) {}),
    ),
  );
}
