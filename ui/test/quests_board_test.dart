// Board-level quest verbs: between-quests mode, per-quest auto-start, the away card. Fake ActionApi; the bot's words show.
import 'package:didle_ui/live/action_api.dart';
import 'package:flutter_test/flutter_test.dart';

import 'actions_test.dart' show Rig, board, pumpQ;

Map<String, dynamic> withBoard({
  String mode = 'train',
  bool auto = false,
  bool autoOk = true,
  List<String> away = const [],
}) {
  final b = board({'verb': 'start', 'label': 'Start'});
  (b['quests'] as List).first
    ..['auto'] = auto
    ..['autoOk'] = autoOk;
  b['mode'] = mode;
  if (away.isNotEmpty) {
    b['whileAway'] = {
      'events': [
        for (final a in away) {'text': a},
      ],
    };
  }
  return b;
}

void main() {
  testWidgets('mode: current is disabled, another posts and re-reads', (
    tester,
  ) async {
    final r = Rig(withBoard());
    await r.model.run();
    await pumpQ(tester, r.model);
    await tester.tap(find.text('Train (now)'));
    await tester.pump();
    expect(r.api.sent, isEmpty);
    r.json = withBoard(mode: 'farm');
    await tester.tap(find.text('Farm'));
    await tester.pump();
    await tester.pump();
    expect(r.api.sent.single.$1, '/api/quests/mode');
    expect(r.api.sent.single.$2, {'mode': 'farm'});
    expect(find.text('Farm (now)'), findsOneWidget);
    expect(find.text('Mode Farm: done'), findsOneWidget);
  });

  testWidgets('mode refusal shows the bot words', (tester) async {
    final r = Rig(withBoard());
    r.api.reply = const ActionReply(
      400,
      code: 'bad_mode',
      reason: 'Mode must be train, idle or farm.',
    );
    await r.model.run();
    await pumpQ(tester, r.model);
    await tester.tap(find.text('Idle'));
    await tester.pump();
    await tester.pump();
    expect(
      find.text('Mode Idle: Mode must be train, idle or farm.'),
      findsOneWidget,
    );
  });

  testWidgets('auto-start toggle posts on and shows what the bot holds', (
    tester,
  ) async {
    final r = Rig(withBoard());
    await r.model.run();
    await pumpQ(tester, r.model);
    expect(find.text('You start this one'), findsOneWidget);
    r.json = withBoard(auto: true);
    await tester.tap(find.text('Allow auto-start'));
    await tester.pump();
    await tester.pump();
    expect(r.api.sent.single.$1, '/api/quests/den_of_evil/auto');
    expect(r.api.sent.single.$2, {'on': true});
    expect(find.text('Starts by itself when safe'), findsOneWidget);
  });

  testWidgets('no toggle when the data says the quest always needs you', (
    tester,
  ) async {
    final r = Rig(withBoard(autoOk: false));
    await r.model.run();
    await pumpQ(tester, r.model);
    expect(find.text('Allow auto-start'), findsNothing);
  });

  testWidgets('away card lists the lines and Dismiss posts', (tester) async {
    final r = Rig(withBoard(away: ['Started Den of Evil by itself']));
    await r.model.run();
    await pumpQ(tester, r.model);
    expect(find.text('Started Den of Evil by itself'), findsOneWidget);
    r.json = withBoard();
    await tester.tap(find.text('Dismiss'));
    await tester.pump();
    await tester.pump();
    expect(r.api.sent.single.$1, '/api/quests/away/dismiss');
    expect(find.text('Started Den of Evil by itself'), findsNothing);
  });

  testWidgets('no token: nothing is sent', (tester) async {
    final r = Rig(withBoard());
    r.api.token = false;
    await r.model.run();
    await pumpQ(tester, r.model);
    await tester.tap(find.text('Idle'));
    await tester.pump();
    expect(r.api.sent, isEmpty);
    expect(find.textContaining('access token'), findsOneWidget);
  });
}
