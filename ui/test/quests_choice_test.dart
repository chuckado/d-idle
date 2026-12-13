// The item pick card of the Quests panel: pick then confirm with the nonce, Decide later, Cancel pick, the bot's words.
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/quests.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

class Fake implements ActionApi {
  final sent = <(String, Map<String, dynamic>?)>[];
  ActionReply reply = ActionReply.parse(202, const {'ok': true});
  @override
  bool get hasToken => true;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    sent.add((path, body));
    return reply;
  }
}

Map<String, dynamic> board({String phase = ''}) => {
  'enabled': true,
  'quests': <dynamic>[],
  'choice': {
    'quest': 'smith',
    'questTitle': 'Tools of the Trade',
    'chunk': 'c1',
    'npc': 'Charsi',
    'prompt':
        'Choose the item Charsi imbues. This is permanent and happens once.',
    'nonce': 'n-7',
    'hintNote': 'The score hint is a guide only. Nothing is picked for you.',
    'candidates': [
      {
        'item': 11,
        'name': 'Short Sword',
        'adds': {'text': 'adds a rare property'},
      },
      {
        'item': 12,
        'name': 'Buckler',
        'warns': ['has sockets already'],
      },
    ],
    if (phase.isNotEmpty) 'chosen': {'item': 11, 'phase': phase},
  },
};

Future<QuestsModel> pump(
  WidgetTester t,
  Fake api,
  Map<String, dynamic> j,
) async {
  t.view.physicalSize = const Size(900, 800);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final m = QuestsModel(null, actions: api, reader: () async => j)
    ..seed(QuestsView(j));
  await t.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: QuestsPanel(model: m),
      ),
    ),
  );
  return m;
}

void main() {
  testWidgets('pick needs a second tap and sends the nonce', (t) async {
    final a = Fake();
    await pump(t, a, board());
    expect(find.textContaining('Nothing is picked for you'), findsOneWidget);
    await t.tap(find.byKey(const ValueKey('choice-pick-12')));
    await t.pump();
    expect(a.sent, isEmpty);
    expect(find.textContaining('Use it on Buckler'), findsOneWidget);
    await t.tap(find.byKey(const ValueKey('choice-confirm')));
    await t.pumpAndSettle();
    expect(a.sent.single.$1, '/api/quests/smith/choose');
    expect(a.sent.single.$2, {
      'chunk': 'c1',
      'item': 12,
      'nonce': 'n-7',
      'confirm': true,
    });
  });

  testWidgets('Decide later posts skip and shows the refusal words', (t) async {
    final a = Fake()
      ..reply = ActionReply.parse(409, {
        'ok': false,
        'reason': 'the list changed',
      });
    await pump(t, a, board());
    await t.tap(find.byKey(const ValueKey('choice-skip')));
    await t.pumpAndSettle();
    expect(a.sent.single.$1, '/api/quests/smith/choose/skip');
    expect(find.textContaining('the list changed'), findsOneWidget);
  });

  testWidgets('a held pick shows who is on it and can be cancelled', (t) async {
    final a = Fake();
    await pump(t, a, board(phase: 'queued'));
    expect(find.text('Charsi is on it.'), findsOneWidget);
    expect(find.byKey(const ValueKey('choice-pick-11')), findsNothing);
    await t.tap(find.byKey(const ValueKey('choice-cancel')));
    await t.pumpAndSettle();
    expect(a.sent.single.$1, '/api/quests/smith/choose/cancel');
  });

  testWidgets('a sent pick has no cancel', (t) async {
    await pump(t, Fake(), board(phase: 'sent'));
    expect(find.byKey(const ValueKey('choice-cancel')), findsNothing);
  });
}
