import 'dart:io';

import 'package:didle_ui/data/models.dart' show Glance;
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

  testWidgets('status line: the 1.6 server verdict wins, a 1.5 reply derives', (
    tester,
  ) async {
    final v6 = WhyView(whyLine, null, {
      'verdict': 'check',
      'verdictReason': 'The gear light is yellow.',
    });
    final m = ScopedLoader<WhyView>(() async => v6)..seed(v6);
    await host(tester, WhyPanel(model: m, needs: 3, worst: Light.bad));
    expect(find.textContaining('Check'), findsOneWidget);
    expect(find.textContaining('Needs you'), findsNothing);
    expect(find.text('The gear light is yellow.'), findsOneWidget);
    expect(Glance({'verdict': 'needs_you'}).verdict, 'needs_you');
    expect(Glance({}).verdict, '');
    expect(serverVerdictOf('weird'), isNull);
    expect(serverVerdictOf('going_well'), Verdict.ok);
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
    // One headline up front; the other two come with the timeline (card uiwords).
    expect(find.text('Quest hand-in is ready'), findsNothing);
    expect(find.textContaining('Cold Plains: 40 kills'), findsNothing);
    await tester.tap(find.textContaining('Timeline'));
    await tester.pump();
    expect(find.text('Quest hand-in is ready'), findsOneWidget);
    expect(
      find.textContaining(
        'Cold Plains: 40 kills, 1 drops, died: Mephisto fire',
      ),
      findsOneWidget,
    );
    expect(find.textContaining('Not recorded: gold gained'), findsOneWidget);
  });

  final record = {
    'deathRecords': [
      {
        't': 100.0,
        'cause': 'Mephisto fire',
        'area': 'Cold Plains',
        'level': 17,
        'lastFight': {'lifePct': 12, 'potions': 2},
        'decisions': [
          for (var i = 1; i <= 7; i++) {'t': i, 'kind': 'k', 'text': 'step $i'},
        ],
      },
    ],
  };

  test('post-mortem: words, last five decisions, absent stays absent', () {
    final r = AwayView(record).records.single;
    expect(r.summary, 'Died in Cold Plains at level 17: Mephisto fire.');
    expect(r.lastFight, 'Life was 12% in the last fight; drank 2 potions');
    expect(r.lastDecisions, ['step 3', 'step 4', 'step 5', 'step 6', 'step 7']);
    final bare = DeathRecord({'cause': 'Fire'});
    expect(bare.summary, 'Died: Fire.');
    expect(bare.lastFight, '');
    expect('${bare.summary}${bare.lastFight}', isNot(contains('null')));
    expect(AwayView({'deathRecords': 'x'}).records, isEmpty);
  });

  testWidgets('post-mortem: one line, decisions behind a disclosure', (
    tester,
  ) async {
    final v = AwayView(record);
    final m = ScopedLoader<AwayView>(() async => v)..seed(v);
    await host(tester, AwayPanel(model: m));
    expect(
      find.textContaining('Died in Cold Plains at level 17'),
      findsOneWidget,
    );
    expect(find.textContaining('Life was 12%'), findsOneWidget);
    expect(find.text('step 7'), findsNothing);
    await tester.tap(find.textContaining('What the bot decided'));
    await tester.pump();
    expect(find.text('step 7'), findsOneWidget);
    expect(find.text('step 2'), findsNothing);
  });

  test(
    'away: a passive read peeks, the first load and Refresh do not',
    () async {
      final seen = <String>[];
      final m = ScopedLoader<int>(
        () async {
          seen.add('full');
          return 1;
        },
        peek: () async {
          seen.add('peek');
          return 2;
        },
      );
      await m.reload();
      await m.reload(passive: true);
      expect(seen, ['full', 'peek']);
      expect(m.value, 2);
      m.dispose();
    },
  );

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
      // collapsed: one summary line, the list is a click away
      expect(find.text('Next unlock: Alerts, have 1 of 3'), findsOneWidget);
      expect(find.textContaining('Auto potions'), findsNothing);
      await tester.tap(find.text('Show all'));
      await tester.pump();
      expect(find.text('Hide list'), findsOneWidget);
      expect(find.textContaining('Auto potions: On'), findsOneWidget);
      expect(find.textContaining('Auto vendor: Locked'), findsOneWidget);
      expect(find.textContaining('Finish Act 1 once (1 of 3)'), findsOneWidget);
      expect(find.byKey(const ValueKey('unlock-bar-b')), findsOneWidget);
      expect(find.byKey(const ValueKey('unlock-bar-a')), findsNothing);
      expect(find.textContaining('Earned by a first death'), findsOneWidget);
      expect(UnlocksView(null, null).isEmpty, isTrue);
    },
  );
}
