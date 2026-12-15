// Pixel-reference harness: the panel at a fixed size against a golden kept per OS (goldens/<os>/). Regenerate with
// `flutter test --update-goldens test/hero_panel_golden_test.dart`. The test font is Ahem (blocks): this pins layout, bars
// and colours, not glyph shapes; the real-window shot (SHOT_OUT) shows the text.
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/panels/hero_panel.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'golden_guard.dart';

void main() {
  testWidgets('hero panel golden', (tester) async {
    tester.view.physicalSize = const Size(560, 520);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final m = LiveModel(ApiClient('http://127.0.0.1:1'))
      ..seed(
        HeroStatus(fixture('hero')),
        Glance(fixture('glance')),
        Uptime(fixture('uptime')),
      );
    final tokens = Tokens.parse(File('assets/tokens.json').readAsStringSync());
    // The panel alone, laid out as before the shell existed.
    await tester.pumpWidget(
      TokenScope(
        tokens: tokens,
        child: WidgetsApp(
          color: tokens.color('bg'),
          debugShowCheckedModeBanner: false,
          pageRouteBuilder: <T>(settings, builder) => PageRouteBuilder<T>(
            settings: settings,
            pageBuilder: (c, _, _) => builder(c),
          ),
          builder: (c, _) => ColoredBox(
            color: tokens.color('bg'),
            child: Align(
              alignment: Alignment.topLeft,
              child: Padding(
                padding: EdgeInsets.all(tokens.space('x6')),
                child: HeroPanel(model: m),
              ),
            ),
          ),
        ),
      ),
    );
    await expectLater(
      find.byType(WidgetsApp),
      osGolden('goldens/${Platform.operatingSystem}/hero_panel.png'),
    );
  });
}
