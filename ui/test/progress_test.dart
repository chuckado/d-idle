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

Map<String, dynamic> fx(String n) =>
    jsonDecode(File('test/fixtures/$n.json').readAsStringSync())
        as Map<String, dynamic>;

class StubApi extends ApiClient {
  StubApi() : super('http://127.0.0.1:1');
  bool pointsFail = false;
  final paths = <String>[];
  @override
  Future<Map<String, dynamic>> getJson(String path) async {
    paths.add(path);
    if (path == '/api/hero/points') {
      if (pointsFail) throw StateError('404');
      return fx('points');
    }
    return fx('history');
  }
}

class _Live extends LiveModel {
  _Live() : super(ApiClient('http://127.0.0.1:1'));
}

Future<(ProgressModel, _Live)> pump(
  WidgetTester t,
  ProgressView? v, {
  bool hero = true,
}) async {
  t.view.physicalSize = const Size(600, 300);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final m = ProgressModel(null);
  final l = _Live();
  if (hero) {
    l.seed(HeroStatus(fx('hero')), Glance(fx('glance')), Uptime(fx('uptime')));
  }
  if (v != null) m.seed(v);
  await t.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: DefaultTextStyle(
          style: const TextStyle(fontSize: 14),
          child: ProgressPanel(model: m, live: l),
        ),
      ),
    ),
  );
  return (m, l);
}

void main() {
  test('model reads the history and points replies', () {
    final v = ProgressView.from(fx('history'), fx('points'));
    expect(v.points.map((p) => p.xp), [1000, 1400, 2600, 4100]);
    expect(v.points.map((p) => p.level), [5, 5, 6, 6]);
    expect(v.points.first.t, -600);
    expect(v.gained, 3100);
    expect(v.levelsGained, 1);
    expect(v.spanMinutes, 10);
    expect(v.statPoints, 5);
    expect(v.skillPoints, 1);
  });

  test('samples without xp and level are skipped; no points reply is null', () {
    final v = ProgressView.from({
      'samples': [
        {'ago': 1000, 'l': 50},
        {'ago': 500, 'xp': 10, 'lv': 2},
      ],
    }, null);
    expect(v.points.length, 1);
    expect(v.hasSeries, isFalse);
    expect(v.statPoints, isNull);
  });

  test(
    'run loads both routes; a missing points route keeps the series',
    () async {
      final api = StubApi()..pointsFail = true;
      final m = ProgressModel(api);
      await m.run();
      expect(api.paths, containsAll(['/api/history', '/api/hero/points']));
      expect(m.view!.hasSeries, isTrue);
      expect(m.view!.statPoints, isNull);
      m.dispose();
    },
  );

  testWidgets('shows the sparkline summary, attributes and points to spend', (
    t,
  ) async {
    await pump(t, ProgressView.from(fx('history'), fx('points')));
    expect(
      find.text('Progress: 3100 experience, 1 level in the last 10 minutes'),
      findsOneWidget,
    );
    expect(find.byKey(const ValueKey('sparkline')), findsOneWidget);
    expect(find.byType(CustomPaint), findsWidgets);
    expect(
      find.text(
        'Str 38   Dex 25   Vit 30   Energy 22   To spend: 5 stat, 1 skill',
      ),
      findsOneWidget,
    );
  });

  testWidgets('too little history says so and draws no line', (t) async {
    await pump(t, ProgressView.from({'samples': []}, null), hero: false);
    expect(find.text('Progress: not enough history yet'), findsOneWidget);
    expect(find.byKey(const ValueKey('hero-stats')), findsNothing);
  });

  testWidgets('without history the hero experience per hour is shown', (
    t,
  ) async {
    final (_, l) = await pump(t, ProgressView.from({'samples': []}, null));
    l.hero = HeroStatus({...fx('hero'), 'xpPerHour': 77866.4});
    l.notifyListeners();
    await t.pump();
    expect(
      find.text('Progress: not enough history yet; 77866 experience per hour'),
      findsOneWidget,
    );
  });

  test('level progress: null stays null, hero fills the gaps', () {
    final p = LevelProgress.from(fx('glance'), fx('hero'));
    expect((p.from, p.to, p.pct, p.etaSeconds), (7, 8, 62.0, 1500));
    expect(p.xpPerHour, 12400);
    expect(p.goldPerHour, 2100);
    expect(p.xpSeries.length, 30);
    final real = LevelProgress.from(
      {
        'progress': {
          'level': {'from': 17, 'to': 18, 'pct': null},
          'xpPerHour': null,
          'goldPerHour': 0,
        },
      },
      {'xpPct': 16.3},
    );
    expect(real.pct, 16.3);
    expect(real.xpPerHour, isNull);
    expect(real.goldPerHour, 0);
    expect(real.etaSeconds, isNull);
    expect(LevelProgress.from(null, null).isEmpty, isTrue);
    expect(LevelProgress.from({}, {'xpPct': 0}).isEmpty, isFalse);
  });

  test('level line says building up for a null rate and keeps a real 0', () {
    expect(
      ProgressPanel.levelLine(
        LevelProgress.from({
          'progress': {
            'level': {'from': 17, 'to': 18, 'pct': 16.3, 'etaSeconds': 5577},
            'xpPerHour': null,
            'goldPerHour': 0,
          },
        }, null),
      ),
      'Level 17 to 18: 16% done, about 1 h 33 min to go. '
      'experience rate building up. 0 gold per hour.',
    );
  });

  testWidgets('the level line shows next to the sparkline', (t) async {
    await pump(t, ProgressView.from(fx('history'), fx('points')));
    expect(
      find.text(
        'Level 7 to 8: 62% done, about 25 min to go. '
        '12400 experience per hour. 2100 gold per hour.',
      ),
      findsOneWidget,
    );
  });

  testWidgets('before the first load it says loading', (t) async {
    await pump(t, null, hero: false);
    expect(find.text('Loading progress...'), findsOneWidget);
  });

  test('painter repaints only for new data', () {
    final a = ProgressView.from(fx('history'), null).points;
    final p = SparklinePainter(
      a,
      line: const Color(0xFF000000),
      base: const Color(0xFF111111),
    );
    final same = SparklinePainter(
      a,
      line: const Color(0xFF000000),
      base: const Color(0xFF111111),
    );
    expect(p.shouldRepaint(same), isFalse);
    expect(
      p.shouldRepaint(
        SparklinePainter(
          [...a],
          line: const Color(0xFF000000),
          base: const Color(0xFF111111),
        ),
      ),
      isTrue,
    );
  });
}
