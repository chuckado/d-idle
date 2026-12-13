// Hero at a small height: the whole page (merc bar included) is one scroll view, so the Codex is reachable and nothing clips.
import 'dart:io';

import 'package:didle_ui/panels/hero_section.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

void main() {
  testWidgets('Hero scrolls to the Codex at 300 px high', (t) async {
    t.view.physicalSize = const Size(900, 300);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final lo = loadoutModel(null, null)..seed(LoadoutView(fixture('loadout')));
    final cx = codexModel(null, null)..seed(CodexView(fixture('codex')));
    await t.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: HeroSection(
            loadout: lo,
            codex: cx,
            top: const SizedBox(height: 120, key: ValueKey('top-bar')),
          ),
        ),
      ),
    );
    expect(tester0(t), isNull);
    await t.scrollUntilVisible(
      find.text('2 of 37 Act 1 entries'),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    expect(find.text('2 of 37 Act 1 entries'), findsOneWidget);
    expect(find.byType(Scrollable), findsOneWidget);
  });
}

Object? tester0(WidgetTester t) => t.takeException();
