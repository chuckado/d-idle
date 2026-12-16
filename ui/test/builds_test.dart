// The Builds section against a fake desk: the plan, skills and catalogue from fixtures (builds_*.json, hand-written from
// the Go structs, card uibuilds; points_real.json is a recorded reply), the Change verb for the free, gold and refused cases.
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/builds.dart';
import 'package:didle_ui/panels/section_bits.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

class FakeActions implements ActionApi {
  final sent = <(String, Map<String, dynamic>?)>[];
  final replies = <ActionReply>[];
  @override
  bool get hasToken => true;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    sent.add((path, body));
    return replies.isEmpty
        ? const ActionReply(200, ok: true)
        : replies.removeAt(0);
  }
}

Future<(FakeActions, BuildsDesk, List<String>)> rig(
  WidgetTester tester, {
  String build = 'builds_build',
  Map<String, dynamic>? points,
  String? skills = 'skills',
  double width = 900,
}) async {
  tester.view.physicalSize = Size(width, 2600);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final a = FakeActions();
  final reads = <String>[];
  final desk = BuildsDesk(a, (path) async {
    reads.add(path);
    if (path == '/api/skills') {
      if (skills == null) throw StateError('503');
      return fixture(skills);
    }
    if (path == '/api/hero/points') return points ?? fixture('points_real');
    if (path == '/api/hero/build') return fixture(build);
    if (path.startsWith('/api/hero/build?detail=')) {
      return fixture('builds_detail');
    }
    if (path.startsWith('/api/plans')) return fixture('builds_plans');
    throw StateError(path);
  });
  await tester.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: BuildsPanel(desk: desk),
      ),
    ),
  );
  await tester.pump();
  await tester.pump();
  return (a, desk, reads);
}

Finder btn(String label) => find.byWidgetPredicate(
  (w) => w is PanelButton && (w.semanticLabel ?? w.label) == label,
);

void main() {
  // uibuildsload: the matrix shot read "Loading builds..." at >= 760 px; the load does not depend on the width.
  for (final w in [560.0, 700.0, 760.0, 900.0, 1300.0]) {
    testWidgets('loaded state renders at width ${w.toInt()}', (tester) async {
      await rig(tester, width: w);
      expect(find.text('Loading builds...'), findsNothing);
      expect(find.text('Plans'), findsOneWidget);
    });
  }
  testWidgets(
    'skills: three trees, points per skill, zero dimmed, plan labelled',
    (tester) async {
      await rig(tester);
      expect(find.text('Skills, 2 points left'), findsOneWidget);
      expect(find.text('Plan:'), findsOneWidget);
      // rows sorted by row then column
      expect(
        tester.getTopLeft(find.byKey(const ValueKey('skill-Sacrifice'))).dy <
            tester.getTopLeft(find.byKey(const ValueKey('skill-Smite'))).dy,
        isTrue,
      );
      expect(find.text('7+2'), findsOneWidget);
      expect(find.text('Might'), findsWidgets);
      expect(find.byKey(const ValueKey('skill-Prayer')), findsOneWidget);
      Text label(String n) => tester.widget<Text>(
        find.descendant(
          of: find.byKey(ValueKey('skill-$n')),
          matching: find.text(n),
        ),
      );
      final dim = label('Sacrifice');
      final lit = label('Smite');
      expect(dim.style!.color, isNot(lit.style!.color));
    },
  );

  testWidgets('skills: wide window headings use the game tab names', (
    tester,
  ) async {
    await rig(tester);
    expect(find.text('Combat Skills  8'), findsOneWidget);
    expect(find.text('Offensive Auras  6'), findsOneWidget);
    expect(find.text('Tree 3  0'), findsOneWidget);
  });

  testWidgets('skills: one tree at a time on a narrow window', (tester) async {
    await rig(tester, width: 500);
    expect(find.byKey(const ValueKey('skill-Holy Bolt')), findsOneWidget);
    expect(find.byKey(const ValueKey('skill-Prayer')), findsNothing);
    expect(btn('Combat Skills'), findsOneWidget);
    expect(btn('Offensive Auras'), findsOneWidget);
    expect(btn('Tree 1'), findsNothing);
    await tester.tap(btn('Tree 3')); // tree 3 has no name in the fixture
    await tester.pump();
    expect(find.byKey(const ValueKey('skill-Prayer')), findsOneWidget);
    expect(find.byKey(const ValueKey('skill-Holy Bolt')), findsNothing);
  });

  testWidgets('skills: empty view and error keep the section working', (
    tester,
  ) async {
    await rig(tester, skills: 'skills_empty');
    expect(find.text('No skills yet'), findsOneWidget);
    expect(find.text('Paladin Smiter'), findsOneWidget);
  });

  testWidgets('skills: 404 or 503 shows one line', (tester) async {
    await rig(tester, skills: null);
    expect(find.text('Skills unavailable'), findsOneWidget);
    expect(find.text('Paladin Smiter'), findsOneWidget);
  });

  testWidgets('shows the plan, the skills and the catalogue of the class', (
    tester,
  ) async {
    final (_, _, reads) = await rig(tester);
    expect(reads, contains('/api/plans?class=paladin'));
    expect(find.text('Paladin Hammerdin'), findsWidgets);
    expect(find.text('Paladin Hammerdin  (current)'), findsOneWidget);
    expect(find.text('Paladin Smiter'), findsOneWidget);
    expect(find.text('Hammer, fast start'), findsOneWidget);
    expect(find.text('On plan'), findsOneWidget);
    expect(find.text('Might'), findsWidgets);
    // the free Akara line is shown before any press
    expect(find.text('This spends your free respec at Akara.'), findsOneWidget);
    // the current plan has no Change button; the others do
    expect(btn('Change to Paladin Hammerdin'), findsNothing);
    expect(btn('Change to Paladin Smiter'), findsOneWidget);
  });

  testWidgets(
    'ok: Change asks, then respecs with the default variant and the free spend',
    (tester) async {
      final (a, _, reads) = await rig(tester);
      await tester.tap(btn('Change to Paladin Smiter'));
      await tester.pump();
      expect(find.textContaining('Change to Paladin Smiter?'), findsOneWidget);
      expect(a.sent, isEmpty);
      await tester.tap(btn('Yes, change to Paladin Smiter'));
      await tester.pump();
      await tester.pump();
      expect(a.sent.single.$1, '/api/respec');
      expect(a.sent.single.$2, {
        'build': 'paladin_smiter',
        'confirm': true,
        'spend': 'free',
      });
      expect(reads, contains('/api/hero/build?detail=paladin-smiter'));
      expect(
        find.text('The respec is ordered. It runs in town.'),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    'refuse: the bot\'s own words are shown, nothing else is invented',
    (tester) async {
      final (a, _, _) = await rig(tester);
      a.replies.add(
        const ActionReply(
          409,
          code: 'not_now',
          reason: 'Turn Auto-spend on first: the bot spends your points again after the respec.',
        ),
      );
      await tester.tap(btn('Change to Paladin Smiter'));
      await tester.pump();
      await tester.tap(btn('Yes, change to Paladin Smiter'));
      await tester.pump();
      await tester.pump();
      expect(
        find.text(
          'Turn Auto-spend on first: the bot spends your points again after the respec.',
        ),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    'a switch the bot says is not legal shows its why and still lets the bot refuse',
    (tester) async {
      final (a, _, _) = await rig(tester, build: 'builds_build_gold');
      expect(
        find.text('You need 1750 more gold in the stash.'),
        findsOneWidget,
      );
      a.replies.add(
        const ActionReply(
          409,
          code: 'not_now',
          reason: 'You need 1750 more gold in the stash.',
        ),
      );
      await tester.tap(btn('Change to Paladin Smiter'));
      await tester.pump();
      await tester.tap(btn('Yes, change to Paladin Smiter'));
      await tester.pump();
      await tester.pump();
      expect(a.sent.single.$2!['spend'], '');
      expect(
        find.text('You need 1750 more gold in the stash.'),
        findsNWidgets(2),
      );
    },
  );

  testWidgets(
    'a hero with no plan picks through the build route and confirms once',
    (tester) async {
      final (a, _, _) = await rig(tester, build: 'builds_build_unlocked');
      a.replies.add(
        const ActionReply(
          200,
          ok: false,
          body: {'needsConfirm': true},
          reason: 'This plan is experimental.',
        ),
      );
      await tester.tap(btn('Change to Paladin Smiter'));
      await tester.pump();
      expect(find.textContaining('free respec'), findsNothing);
      await tester.tap(btn('Yes, change to Paladin Smiter'));
      await tester.pump();
      await tester.pump();
      expect(a.sent.map((e) => e.$1), ['/api/hero/build', '/api/hero/build']);
      expect(a.sent.map((e) => e.$2!['confirm']), [false, true]);
      expect(find.text('Plan chosen.'), findsOneWidget);
    },
  );

  testWidgets(
    'an older bot with no plans route shows the empty line, not an error',
    (tester) async {
      tester.view.physicalSize = const Size(900, 1200);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final desk = BuildsDesk(FakeActions(), (path) async {
        if (path == '/api/hero/points') return fixture('points_real');
        throw StateError(path);
      });
      await tester.pumpWidget(
        TokenScope(
          tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
          child: Directionality(
            textDirection: TextDirection.ltr,
            child: BuildsPanel(desk: desk),
          ),
        ),
      );
      await tester.pump();
      await tester.pump();
      expect(find.text('No plans for this class.'), findsOneWidget);
      expect(find.text('Paladin Hammerdin'), findsWidgets);
    },
  );
}
