// Live and Hero panels at six window widths (card uiresp3): centered, capped by the window class, no overflow.
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/layout/window_class.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/hero_panel.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'live_support.dart';

void main() {
  final tokens = Tokens.parse(File('assets/tokens.json').readAsStringSync());
  Future<void> host(WidgetTester t, double w, Widget child) async {
    t.view.physicalSize = Size(w, 900);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    await t.pumpWidget(
      Directionality(
        textDirection: TextDirection.ltr,
        child: MediaQuery(
          data: MediaQueryData(size: Size(w, 900)),
          child: TokenScope(
            tokens: tokens,
            child: SingleChildScrollView(child: child),
          ),
        ),
      ),
    );
  }

  for (final w in [700.0, 900.0, 1100.0, 1300.0, 1600.0, 1800.0]) {
    final cap = contentCap(WindowClass.of(w), ContentKind.cards) ?? w;
    final want = w < cap ? w : cap;
    testWidgets('hero at $w', (t) async {
      final m = LiveModel(ApiClient('http://127.0.0.1:1'))
        ..seed(
          HeroStatus(fixture('hero')),
          Glance(fixture('glance')),
          Uptime(fixture('uptime')),
        );
      await host(t, w, HeroPanel(model: m));
      expect(t.takeException(), isNull);
      final r = t.getRect(find.byType(HeroPanel));
      final box = t.getRect(
        find
            .descendant(
              of: find.byType(HeroPanel),
              matching: find.byType(Container),
            )
            .first,
      );
      expect(box.width, want);
      expect(box.center.dx, closeTo(w / 2, 0.5));
      expect(r.width, w);
    });
    testWidgets('live at $w', (t) async {
      final base = TestBase()..load();
      final vm = LiveViewModel(base, FakeLiveApi());
      await host(t, w, LivePanel(vm: vm));
      await t.pump(const Duration(milliseconds: 50));
      expect(t.takeException(), isNull);
      final box = t.getRect(
        find
            .descendant(
              of: find.byType(LivePanel),
              matching: find.byType(Container),
            )
            .first,
      );
      expect(box.width, want);
      expect(box.center.dx, closeTo(w / 2, 0.5));
    });
  }
}
