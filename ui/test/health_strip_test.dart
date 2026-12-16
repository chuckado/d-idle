import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/panels/health_strip.dart';
import 'package:didle_ui/state/health_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

Map<String, dynamic> fx(String n) =>
    jsonDecode(File('test/fixtures/$n.json').readAsStringSync())
        as Map<String, dynamic>;

Future<void> pump(WidgetTester t, HealthModel m) async {
  t.view.physicalSize = const Size(600, 300);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: HealthStrip(health: m),
      ),
    ),
  );
}

Color? dot(WidgetTester t, String k) =>
    ((t.widget<Container>(find.byKey(ValueKey('light-$k'))).decoration!)
            as BoxDecoration)
        .color;

void main() {
  test('model reads the five lights and the stats from the frozen replies', () {
    final m = HealthModel.from(fx('glance'), fx('hero'));
    expect(m.lights.map((l) => l.label), [
      'Life',
      'Gear',
      'Readiness',
      'Merc',
      'Supplies',
    ]);
    expect(m.lights[0].light, Light.warn);
    expect(m.lights[0].word, '36/120');
    expect(m.lights[2].detail, contains('Lightning'));
    expect(m.resists, {'fire': 12, 'cold': 30, 'light': -8, 'poison': 5});
    expect(m.defense, 214);
    expect(m.damage, (4, 9));
  });

  test('missing keys are unknown, never invented', () {
    final m = HealthModel.from({'health': {}}, {'stats': null});
    expect(m.hasLights, isFalse);
    expect(m.resists, isEmpty);
    expect(m.defense, isNull);
    expect(HealthModel.from(null, null).hasLights, isFalse);
  });

  testWidgets('lights show their word and tone colour', (t) async {
    await pump(t, HealthModel.from(fx('glance'), fx('hero')));
    final tk = Tokens.parse(File('assets/tokens.json').readAsStringSync());
    expect(find.text('36/120'), findsOneWidget);
    expect(find.text('Iron Wolf'), findsOneWidget);
    expect(dot(t, 'life'), tk.color('warn'));
    expect(dot(t, 'gear'), tk.color('good'));
    expect(find.textContaining('Lightning -8'), findsOneWidget);
    expect(find.textContaining('Defense 214'), findsOneWidget);
  });

  testWidgets('a bad light is the bad colour', (t) async {
    final g = fx('glance');
    (g['health'] as Map)['gear'] = {'light': 'bad', 'word': 'broken'};
    await pump(t, HealthModel.from(g, fx('hero')));
    final tk = Tokens.parse(File('assets/tokens.json').readAsStringSync());
    expect(dot(t, 'gear'), tk.color('bad'));
    expect(find.text('broken'), findsOneWidget);
  });

  testWidgets('no health data renders nothing', (t) async {
    await pump(t, HealthModel.from({}, {}));
    expect(find.byType(Container), findsNothing);
  });

  test('real replies: readiness reason, intake and a short damage block', () {
    final g = fx('glance_real');
    final h = fx('hero_real');
    (h['stats'] as Map)['readiness'] = {
      'light': 'amber',
      'area': 'Cave',
      'reason': 'no fire resistance',
    };
    final m = HealthModel.from(g, h);
    expect(m.readyReason, 'Cave: no fire resistance');
    expect(m.lifeLostPerMin, 95.2);
    expect(m.notes.map((l) => l.label), ['Merc', 'Supplies']);
    expect(m.damage, (2, 7));
    (h['stats'] as Map)['damage'] = {'min': 3};
    expect(HealthModel.from(g, h).damage, isNull);
    expect(HealthModel.from(g, {'stats': {}}).readyReason, '');
    expect(HealthModel.from({}, {}).lifeLostPerMin, isNull);
  });

  testWidgets('a light that is not ok says why under the strip', (t) async {
    await pump(t, HealthModel.from(fx('glance_real'), fx('hero_real')));
    expect(
      find.text('Supplies: healing 0 of 3, mana 0 of 1, portal yes'),
      findsOneWidget,
    );
    // The mercenary has its own bar; the strip does not say it twice.
    expect(find.textContaining('No mercenary is hired'), findsNothing);
    expect(find.text('Life loss 95/min'), findsOneWidget);
    expect(find.byKey(const ValueKey('ready-reason')), findsNothing);
  });
}
