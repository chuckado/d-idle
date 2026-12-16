// Counts the text lines of the Hero page for the recorded real-bot replies (card uiwords): the page stays short.
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/panels/hero_section.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

Map<String, dynamic> fx(String n) =>
    jsonDecode(File('test/fixtures/$n.json').readAsStringSync())
        as Map<String, dynamic>;

void main() {
  testWidgets('the Hero page of the real replies is short', (t) async {
    t.view.physicalSize = const Size(600, 3000);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final live = LiveModel(ApiClient('http://127.0.0.1:1'))
      ..seed(
        HeroStatus(fx('hero_real')),
        Glance(fx('glance_real')),
        Uptime(fx('uptime_real')),
      );
    await t.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: HeroSection(
            loadout: loadoutModel(null, null)
              ..seed(LoadoutView(fx('loadout_real'))),
            codex: codexModel(null, null)..seed(CodexView(fx('codex_real'))),
            live: live,
          ),
        ),
      ),
    );
    // A line is one row on screen: texts sharing a top edge (a stat row) count once.
    final ys = [
      for (final e in find.byType(Text).evaluate())
        t.getCenter(find.byWidget(e.widget)).dy,
    ]..sort();
    final rows = <double>[];
    for (final y in ys) {
      if (rows.isEmpty || y - rows.last > 4) rows.add(y);
    }
    // ignore: avoid_print
    print('HERO-LINES ${rows.length}');
    // Before the card the same page had 39 text lines (and 4 long sentences); keep it near the game's own sheet.
    expect(rows.length, lessThanOrEqualTo(34));
  });
}
