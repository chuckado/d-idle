// The buttons: each test drives a real widget against a fake ActionApi and reads what was posted and what is drawn.
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/errors.dart';
import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/panels/quests.dart';
import 'package:didle_ui/state/pause_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'live_support.dart';
import 'wire_support.dart';

class FakeActions implements ActionApi {
  bool token = true;
  final sent = <(String, Map<String, dynamic>?)>[];
  ActionReply reply = const ActionReply(200, ok: true);
  Completer<ActionReply>? hold;
  Object? boom;
  @override
  bool get hasToken => token;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    sent.add((path, body));
    if (boom != null) throw boom!;
    return hold?.future ?? reply;
  }
}

Map<String, dynamic> board(
  Map<String, dynamic>? action, {
  String state = 'ready',
}) => {
  'enabled': true,
  'quests': [
    {
      'id': 'den_of_evil',
      'title': 'Den of Evil',
      'act': 1,
      'state': state,
      'chunks': [
        {
          'id': 'clear_den',
          'title': 'Clear the Den',
          'state': state,
          'action': ?action,
        },
      ],
    },
  ],
};

class Rig {
  Rig(Map<String, dynamic> first) : json = first;
  Map<String, dynamic> json;
  int reads = 0;
  final api = FakeActions();
  late final model = QuestsModel(
    null,
    actions: api,
    reader: () async {
      reads++;
      return json;
    },
  );
}

Future<void> pumpQ(WidgetTester tester, QuestsModel m) async {
  tester.view.physicalSize = const Size(900, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: QuestsPanel(model: m),
      ),
    ),
  );
}

void main() {
  const start = {'verb': 'start', 'label': 'Start'};

  group('quest buttons', () {
    testWidgets('Start posts the verb the bot offered, then re-reads', (
      tester,
    ) async {
      final r = Rig(board(start));
      await r.model.run();
      await pumpQ(tester, r.model);
      expect(r.reads, 1);
      r.json = board({
        'verb': 'cancel',
        'label': 'Stop',
        'confirm': true,
      }, state: 'in_progress');
      await tester.tap(find.text('Start'));
      await tester.pump();
      await tester.pump();
      expect(r.api.sent.single.$1, '/api/quests/den_of_evil/start');
      expect(r.api.sent.single.$2, {'chunk': 'clear_den'});
      expect(r.reads, 2, reason: 'the board is re-read after the post');
      expect(
        find.text('Stop'),
        findsOneWidget,
        reason: 'the new button comes from the re-read, not from the tap',
      );
      expect(find.text('Start'), findsNothing);
    });

    testWidgets('Hand in posts the handin verb', (tester) async {
      final r = Rig(
        board({'verb': 'handin', 'label': 'Hand in'}, state: 'awaiting_handin'),
      );
      await r.model.run();
      await pumpQ(tester, r.model);
      await tester.tap(find.text('Hand in'));
      await tester.pump();
      expect(r.api.sent.single.$1, '/api/quests/den_of_evil/handin');
    });

    testWidgets('Stop needs a second tap and sends confirm', (tester) async {
      final r = Rig(
        board({
          'verb': 'cancel',
          'label': 'Stop',
          'confirm': true,
        }, state: 'in_progress'),
      );
      await r.model.run();
      await pumpQ(tester, r.model);
      await tester.tap(find.text('Stop'));
      await tester.pump();
      expect(r.api.sent, isEmpty, reason: 'the first tap only arms');
      await tester.tap(find.text('Keep going'));
      await tester.pump();
      expect(r.api.sent, isEmpty);
      await tester.tap(find.text('Stop'));
      await tester.pump();
      await tester.tap(find.text('Really stop?'));
      await tester.pump();
      expect(r.api.sent.single.$1, '/api/quests/den_of_evil/cancel');
      expect(r.api.sent.single.$2, {'chunk': 'clear_den', 'confirm': true});
    });

    testWidgets(
      'busy: the button reads Working and a second tap sends nothing',
      (tester) async {
        final r = Rig(board(start));
        r.api.hold = Completer();
        await r.model.run();
        await pumpQ(tester, r.model);
        await tester.tap(find.text('Start'));
        await tester.pump();
        expect(find.text('Working...'), findsOneWidget);
        await tester.tap(find.text('Working...'));
        await tester.pump();
        expect(r.api.sent, hasLength(1));
        r.api.hold!.complete(const ActionReply(200, ok: true, pending: true));
        await tester.pump();
        await tester.pump();
        expect(find.text('Working...'), findsNothing);
        expect(find.textContaining('the bot is on it'), findsOneWidget);
      },
    );

    testWidgets('a refusal shows the bot words and keeps the button', (
      tester,
    ) async {
      final r = Rig(board(start));
      r.api.reply = const ActionReply(
        409,
        code: 'busy',
        reason: 'Another chunk is running.',
      );
      await r.model.run();
      await pumpQ(tester, r.model);
      await tester.tap(find.text('Start'));
      await tester.pump();
      await tester.pump();
      expect(find.text('Start: Another chunk is running.'), findsOneWidget);
      expect(find.text('Start'), findsOneWidget);
    });

    testWidgets('a dead link shows a plain failure', (tester) async {
      final r = Rig(board(start));
      r.api.boom = const SocketException('gone');
      await r.model.run();
      await pumpQ(tester, r.model);
      await tester.tap(find.text('Start'));
      await tester.pump();
      await tester.pump();
      expect(find.textContaining('the bot did not answer'), findsOneWidget);
      expect(find.text('Start'), findsOneWidget);
    });

    testWidgets('without a token nothing is sent', (tester) async {
      final r = Rig(board(start));
      r.api.token = false;
      await r.model.run();
      await pumpQ(tester, r.model);
      await tester.tap(find.text('Start'));
      await tester.pump();
      expect(r.api.sent, isEmpty);
      expect(find.textContaining('access token'), findsOneWidget);
    });

    testWidgets('a disabled action is drawn disabled with its reason', (
      tester,
    ) async {
      final r = Rig(
        board({
          'verb': 'start',
          'label': 'Start',
          'disabled': true,
          'why': 'Paused: resume the bot first',
        }, state: 'awaiting_handin'),
      );
      await r.model.run();
      await pumpQ(tester, r.model);
      expect(find.text('Paused: resume the bot first'), findsOneWidget);
      await tester.tap(find.text('Start'));
      await tester.pump();
      expect(r.api.sent, isEmpty);
    });

    testWidgets('the choose verb is not drawn', (tester) async {
      final r = Rig(
        board({
          'verb': 'choose',
          'label': 'Choose an item',
        }, state: 'awaiting_choice'),
      );
      await r.model.run();
      await pumpQ(tester, r.model);
      expect(find.text('Choose an item'), findsNothing);
    });

    testWidgets('Try anyway states the risk before it sends', (tester) async {
      final r = Rig(
        board({
          'verb': 'try',
          'label': 'Try anyway (risk)',
          'confirm': true,
          'confirmLabel': 'Really try?',
          'risk': 'It may die.',
        }, state: 'available'),
      );
      await r.model.run();
      await pumpQ(tester, r.model);
      await tester.tap(find.text('Try anyway (risk)'));
      await tester.pump();
      expect(find.text('It may die.'), findsOneWidget);
      expect(r.api.sent, isEmpty);
      await tester.tap(find.text('Really try?'));
      await tester.pump();
      expect(r.api.sent.single.$1, '/api/quests/den_of_evil/try');
      expect(r.api.sent.single.$2!['confirm'], true);
    });
  });

  group('pause', () {
    Future<(PauseModel, FakeActions, List<Map<String, dynamic>>)> rig(
      Map<String, dynamic> first,
    ) async {
      final a = FakeActions();
      final views = [first];
      final m = PauseModel(() async => views.last, a, poll: Duration.zero);
      await m.refresh();
      return (m, a, views);
    }

    Future<void> pumpLive(WidgetTester tester, PauseModel m) async {
      tester.view.physicalSize = const Size(900, 1400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final base = TestBase()..load();
      final vm = LiveViewModel(base, FakeLiveApi());
      addTearDown(vm.dispose);
      await tester.pumpWidget(
        TokenScope(
          tokens: testTokens(),
          child: Directionality(
            textDirection: TextDirection.ltr,
            child: LivePanel(vm: vm, pause: m),
          ),
        ),
      );
      await tester.pump(const Duration(milliseconds: 50));
    }

    testWidgets('Pause posts on:true, the view is re-read, then Resume shows', (
      tester,
    ) async {
      final (m, a, views) = await rig({'state': 'running'});
      await pumpLive(tester, m);
      views.add({'state': 'paused', 'frozen': true});
      await tester.tap(find.text('Pause'));
      await tester.pump();
      await tester.pump();
      expect(a.sent.single.$1, '/api/pause');
      expect(a.sent.single.$2, {'on': true});
      expect(find.text('Resume'), findsOneWidget);
      expect(find.textContaining('the game is frozen'), findsOneWidget);
      views.add({'state': 'running'});
      await tester.tap(find.text('Resume'));
      await tester.pump();
      await tester.pump();
      expect(a.sent.last.$2, {'on': false});
      expect(find.text('Pause'), findsOneWidget);
    });

    testWidgets('the button stays Pause until the bot says paused', (
      tester,
    ) async {
      final (m, a, _) = await rig({'state': 'running'});
      a.hold = Completer();
      await pumpLive(tester, m);
      await tester.tap(find.text('Pause'));
      await tester.pump();
      expect(find.text('Working...'), findsOneWidget);
      expect(find.text('Resume'), findsNothing);
      a.hold!.complete(const ActionReply(200, ok: true));
      await tester.pump();
      await tester.pump();
      expect(
        find.text('Pause'),
        findsOneWidget,
        reason: 'the re-read still says running',
      );
    });

    testWidgets('a refusal is shown in the bot words', (tester) async {
      final (m, a, _) = await rig({'state': 'running'});
      a.reply = const ActionReply(
        409,
        code: 'x',
        reason: 'Not while the bot is dead.',
      );
      await pumpLive(tester, m);
      await tester.tap(find.text('Pause'));
      await tester.pump();
      await tester.pump();
      expect(find.text('Pause: Not while the bot is dead.'), findsOneWidget);
    });

    testWidgets('no pause route: nothing drawn', (tester) async {
      final m = PauseModel(
        () async =>
            throw const ApiError(ApiErrorKind.server, 'off', status: 503),
        FakeActions(),
        poll: Duration.zero,
      );
      await m.refresh();
      await pumpLive(tester, m);
      expect(find.text('Pause'), findsNothing);
    });
  });

  test('ActionReply words', () {
    expect(const ActionReply(401).line('Start'), contains('access token'));
    expect(
      ActionReply.parse(
        200,
        jsonDecode('{"ok":true,"already":true}'),
      ).line('Start'),
      'Start: already done',
    );
    expect(
      ActionReply.parse(
        400,
        jsonDecode('{"error":"on is required"}'),
      ).line('Pause'),
      'Pause: on is required',
    );
  });
}
