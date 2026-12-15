// Golden of the progress sparkline and hero stats, per OS (test font is Ahem: layout, line and colours only).
// Regenerate on the Mac with `flutter test --update-goldens test/progress_golden_test.dart`.
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/panels/progress_panel.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:didle_ui/state/progress_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'golden_guard.dart';

void main() {
  testWidgets('progress panel golden', (tester) async {
    tester.view.physicalSize = const Size(520, 200);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    Map<String, dynamic> f(String n) =>
        jsonDecode(File('test/fixtures/$n.json').readAsStringSync())
            as Map<String, dynamic>;
    final live = LiveModel(ApiClient('http://127.0.0.1:1'))
      ..seed(
        HeroStatus(fixture('hero')),
        Glance(fixture('glance')),
        Uptime(fixture('uptime')),
      );
    final m = ProgressModel(null)
      ..seed(ProgressView.from(f('history'), f('points')));
    final tokens = Tokens.parse(File('assets/tokens.json').readAsStringSync());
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
            child: Padding(
              padding: EdgeInsets.all(tokens.space('x4')),
              child: DefaultTextStyle(
                style: TextStyle(
                  color: tokens.color('text'),
                  fontSize: tokens.type('body'),
                ),
                child: ProgressPanel(model: m, live: live),
              ),
            ),
          ),
        ),
      ),
    );
    await expectLater(
      find.byType(WidgetsApp),
      osGolden('goldens/${Platform.operatingSystem}/progress_panel.png'),
    );
  });
}
