import 'dart:io';

import 'package:didle_ui/panels/away.dart';
import 'package:didle_ui/panels/unlocks.dart';
import 'package:didle_ui/panels/whyline.dart';
import 'package:didle_ui/state/away_model.dart';
import 'package:didle_ui/state/health_model.dart';
import 'package:didle_ui/state/scoped_loader.dart';
import 'package:didle_ui/state/unlocks_model.dart';
import 'package:didle_ui/state/why_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

Future<void> host(WidgetTester tester, Widget w) async {
  tester.view.physicalSize = const Size(700, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: SingleChildScrollView(child: w),
      ),
    ),
  );
}

final whyLine = {
  'text': 'Killing fire elementals for the cold resist rune',
  'history': [
    {'t': 1.0, 'code': 'a', 'text': 'Walking to the waypoint'},
    {
      't': 5.0,
      'code': 'b',
      'text': 'Killing fire elementals for the cold resist rune',
    },
  ],
};
final explain = {
  'decisions': [
    {'code': 'hunt', 'area': 'Cold Plains', 'family': 'farm'},
  ],
  'refusals': [
    {'what': 'Buy potions', 'need': 'gold', 'wake': 'gold above 500'},
  ],
  'journey': 'Waiting for level 12',
};

void main() {
  test(
    'verdict: waiting or a bad light needs you, unknown never claims well',
    () {
      expect(verdictOf(0, Light.ok), Verdict.ok);
      expect(verdictOf(0, Light.warn), Verdict.check);
      expect(verdictOf(2, Light.ok), Verdict.act);
      expect(verdictOf(0, Light.bad), Verdict.act);
      expect(verdictOf(0, Light.unknown), Verdict.unknown);
      expect(worstOf([Light.ok, Light.bad, Light.unknown]), Light.bad);
      expect(worstOf([Light.unknown]), Light.unknown);
    },
  );

  test('WhyView tolerates a missing explain and unknown fields', () {
    final v = WhyView({'text': 'x'}, null);
    expect(v.hasExplain, isFalse);
    expect(v.refusals, isEmpty);
    expect(WhyView(whyLine, explain).refusals.single.need, 'gold');
  });

  testWidgets('status line: verdict in words, Why opens two levels only', (
    tester,
  ) async {
    final m = ScopedLoader<WhyView>(() async => WhyView(whyLine, explain))
      ..seed(WhyView(whyLine, explain));
    await host(tester, WhyPanel(model: m, needs: 1, worst: Light.ok));
    expect(find.textContaining('Needs you'), findsOneWidget);
    expect(find.textContaining('1 waiting'), findsOneWidget);
    expect(find.textContaining('Buy potions'), findsNothing);
    await tester.tap(find.textContaining('Why'));
    await tester.pump();
    expect(
      find.textContaining('Needs gold, ends when gold above 500'),
      findsOneWidget,
    );
    expect(
      find.textContaining('Before: Walking to the waypoint'),
      findsOneWidget,
    );
    expect(find.textContaining('Cold Plains'), findsNothing);
    await tester.tap(find.textContaining('Details'));
    await tester.pump();
    expect(find.textContaining('hunt in Cold Plains (farm)'), findsOneWidget);
  });

  testWidgets('status line before data and after a failed read', (
    tester,
  ) async {
    final m = ScopedLoader<WhyView>(() async => throw StateError('x'));
    await host(tester, WhyPanel(model: m));
    expect(find.textContaining('Status unknown'), findsOneWidget);
    await m.reload();
    await tester.pump();
    expect(find.textContaining('unavailable'), findsOneWidget);
  });

  test('loader keeps the last good value when a read fails', () async {
    var n = 0;
    final m = ScopedLoader<int>(
      () async => n++ == 0 ? 7 : throw StateError('down'),
    );
    await m.reload();
    await m.reload();
    expect(m.value, 7);
    expect(m.error, isNotEmpty);
  });

  final away = {
    'headline': 'You gained 2 levels.',
    'deaths': ['Mephisto fire'],
    'deathNotes': ['Revived in town, then rested'],
    'waiting': [
      {'kind': 'handin', 'text': 'Quest hand-in is ready'},
    ],
    'trips': [
      {
        'zones': ['Cold Plains'],
        'kills': 40,
        'drops': ['Rune'],
        'deaths': ['Mephisto fire'],
      },
    ],
    'gaps': ['gold gained'],
  };

  test('digest: deaths first, at most three headlines', () {
    final v = AwayView(away);
    expect(v.headlines, [
      'Died once: Mephisto fire',
      'Quest hand-in is ready',
      'You gained 2 levels.',
    ]);
    expect(AwayView({}).isEmpty, isTrue);
  });

  testWidgets('digest: timeline collapsed until opened, no progress bar', (
    tester,
  ) async {
    final m = ScopedLoader<AwayView>(() async => AwayView(away))
      ..seed(AwayView(away));
    await host(tester, AwayPanel(model: m));
    expect(find.textContaining('Died once'), findsOneWidget);
    expect(find.textContaining('Cold Plains: 40 kills'), findsNothing);
    await tester.tap(find.textContaining('Timeline'));
    await tester.pump();
    expect(
      find.textContaining(
        'Cold Plains: 40 kills, 1 drops, died: Mephisto fire',
      ),
      findsOneWidget,
    );
    expect(find.textContaining('Not recorded: gold gained'), findsOneWidget);
  });

  testWidgets(
    'unlocks: a locked row shows its condition and progress in words',
    (tester) async {
      final v = UnlocksView(
        {
          'automations': [
            {
              'id': 'a',
              'title': 'Auto potions',
              'text': 'Drinks for you',
              'unlocked': true,
              'active': true,
              'on': true,
            },
            {
              'id': 'b',
              'title': 'Auto vendor',
              'text': 'Sells junk',
              'unlockText': 'Finish Act 1 once',
              'unlocked': false,
              'have': 1,
              'need': 3,
            },
          ],
        },
        {
          'next': {
            'title': 'Alerts',
            'teaser': 'Earned by a first death',
            'price': 0,
          },
        },
      );
      final m = ScopedLoader<UnlocksView>(() async => v)..seed(v);
      await host(tester, UnlocksPanel(model: m));
      expect(find.textContaining('Auto potions: On'), findsOneWidget);
      expect(find.textContaining('Auto vendor: Locked'), findsOneWidget);
      expect(find.textContaining('Finish Act 1 once (1 of 3)'), findsOneWidget);
      expect(find.byKey(const ValueKey('unlock-bar-b')), findsOneWidget);
      expect(find.byKey(const ValueKey('unlock-bar-a')), findsNothing);
      expect(find.textContaining('Next unlock: Alerts'), findsOneWidget);
      expect(UnlocksView(null, null).isEmpty, isTrue);
    },
  );
}
