// The hero data panels against the real-bot replies: the hero sheet, character dates, alert and journal extras.
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/panels/alerts.dart';
import 'package:didle_ui/panels/characters.dart';
import 'package:didle_ui/panels/hero_section.dart';
import 'package:didle_ui/panels/journal.dart';
import 'package:didle_ui/state/alerts_model.dart';
import 'package:didle_ui/state/journal_model.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

Map<String, dynamic> fx(String n) =>
    jsonDecode(File('test/fixtures/$n.json').readAsStringSync())
        as Map<String, dynamic>;

Future<void> pump(WidgetTester t, Widget w) async {
  t.view.physicalSize = const Size(900, 1600);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(textDirection: TextDirection.ltr, child: w),
    ),
  );
}

void main() {
  testWidgets('hero sheet shows the real reply', (t) async {
    await pump(
      t,
      SingleChildScrollView(child: HeroSheet(raw: fx('hero_real'))),
    );
    expect(
      find.text('Pgboardsmsp11  -  Paladin, level 17, normal'),
      findsOneWidget,
    );
    expect(
      find.text('16.3% to the next level, 37162 experience per hour'),
      findsOneWidget,
    );
    expect(find.text('Gold 3000, stash 201'), findsOneWidget);
    expect(find.text('Walking to Cathedral'), findsOneWidget);
    expect(find.text('Str 52   Dex 21   Vit 77   Energy 15'), findsOneWidget);
    expect(
      find.text('Resist fire 0  cold 0  lightning 0  poison 0'),
      findsOneWidget,
    );
    expect(find.text('Defense 10   Damage 2-7'), findsOneWidget);
    expect(find.text('Paladin Hammerdin'), findsOneWidget);
    expect(find.textContaining('Level 12: Around level 12'), findsOneWidget);
  });

  testWidgets('hero sheet: null is not read, a real 0 stays 0', (t) async {
    await pump(
      t,
      HeroSheet(
        raw: {
          'known': true,
          'name': 'A',
          'xpPerHour': null,
          'gold': null,
          'stats': {
            'resists': {'fire': 0, 'cold': -10, 'light': 0, 'poison': 0},
          },
          'goal': {
            'text': 'Kill Andariel',
            'pct': 0,
            'leftMin': null,
            'kills': 0,
          },
          'explored': {'visited': 3, 'total': 40, 'pct': 7, 'threshold': 80},
        },
      ),
    );
    expect(find.text('experience rate building up'), findsOneWidget);
    expect(find.text('Gold not read yet'), findsOneWidget);
    expect(
      find.text('Resist fire 0  cold -10  lightning 0  poison 0'),
      findsOneWidget,
    );
    expect(
      find.text('Order: Kill Andariel, 0% of the time gone, 0 kills'),
      findsOneWidget,
    );
    expect(find.text('Explored 3 of 40 (7%, moves on at 80%)'), findsOneWidget);
  });

  testWidgets('hero sheet: no stats block says so', (t) async {
    await pump(t, HeroSheet(raw: {'known': true, 'stats': null}));
    expect(find.text('Not read from the game yet.'), findsOneWidget);
  });

  testWidgets('Hero section adds the sheet only for a known hero', (t) async {
    final live = LiveModel(ApiClient('http://127.0.0.1:1'));
    await pump(
      t,
      HeroSection(
        loadout: loadoutModel(null, null),
        codex: codexModel(null, null),
        live: live,
      ),
    );
    expect(find.byType(HeroSheet), findsNothing);
    live.seed(
      HeroStatus(fx('hero_real')),
      Glance(fx('glance_real')),
      Uptime(fx('uptime_real')),
    );
    await t.pump();
    expect(find.byType(HeroSheet), findsOneWidget);
  });

  testWidgets('characters show the last played date', (t) async {
    final m = charactersModel(null, null)
      ..seed(CharactersView(fx('characters_real')));
    await pump(t, CharactersPanel(model: m));
    expect(find.text('last played 2026-12-13'), findsOneWidget);
    expect(find.text('Paladin, level 18'), findsOneWidget);
  });

  testWidgets('alerts show the outbound consent line', (t) async {
    final m = AlertsModel(null)..seed(AlertsView(fx('alerts_real')));
    await pump(t, AlertsPanel(model: m));
    expect(find.text('Costs tally.'), findsOneWidget);
    expect(
      find.text('Outbound alerts are off. Nothing leaves this machine.'),
      findsOneWidget,
    );
    expect(AlertsView(fx('alerts_real')).outboundOn, isFalse);
  });

  testWidgets('journal says when it shows only the latest lines', (t) async {
    final j = fx('journal_real');
    j['total'] = 500;
    final m = JournalModel(null)..seed(JournalView(j));
    await pump(t, JournalPanel(model: m));
    expect(find.text('Showing the latest 10 of 500.'), findsOneWidget);
  });
}
