// The Orders verbs against a fake ActionApi: what is posted, the server's words, the charter yes, the cancel confirm.
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/orders.dart';
import 'package:didle_ui/panels/section_bits.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

class FakeActions implements ActionApi {
  bool token = true;
  final sent = <(String, Map<String, dynamic>?)>[];
  final replies = <ActionReply>[];
  @override
  bool get hasToken => token;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    sent.add((path, body));
    return replies.isEmpty
        ? const ActionReply(200, ok: true)
        : replies.removeAt(0);
  }
}

Map<String, dynamic> cmds() => {
  'rows': [
    {
      'id': 'order:7',
      'text': 'Farm Cold Plains for 30 min',
      'source': 'order',
      'state': 'active',
      'can': {'cancel': true},
      'cancel': {
        'path': '/api/orders/cancel',
        'body': {'id': 7},
      },
    },
    {
      'id': 'order:6',
      'text': 'Rest in town',
      'state': 'done',
      'can': {'cancel': false},
    },
  ],
};

Future<(FakeActions, int Function())> rig(WidgetTester tester) async {
  tester.view.physicalSize = const Size(900, 1800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final a = FakeActions();
  var reloads = 0;
  final desk = OrdersDesk(
    a,
    () async => {
      'areas': ['Blood Moor', 'Cold Plains'],
      'maxMinutes': 60,
    },
    () async => reloads++,
  );
  final m = CommandsReadModel(null, desk: desk)..seed(CommandsView(cmds()));
  await tester.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: OrdersPanel(model: m),
      ),
    ),
  );
  await tester.pump();
  return (a, () => reloads);
}

Finder btn(String label) => find.byWidgetPredicate(
  (w) => w is PanelButton && (w.semanticLabel ?? w.label) == label,
);

void main() {
  testWidgets('rest and fight here post the exact bodies', (tester) async {
    final (a, reloads) = await rig(tester);
    await tester.tap(btn('Rest in town'));
    await tester.pump();
    expect(a.sent.last.$2, {'kind': 'home'});
    expect(reloads(), 1);
    await tester.tap(btn('Ten minutes longer'));
    await tester.pump();
    await tester.tap(btn('Fight here for 40 minutes'));
    await tester.pump();
    expect(a.sent.last.$2, {
      'kind': 'fight',
      'until': 'minutes',
      'minutes': 40,
    });
    expect(find.text('Order: done'), findsOneWidget);
  });

  testWidgets('farm needs an area; the server area list is offered', (
    tester,
  ) async {
    final (a, _) = await rig(tester);
    expect(find.text('Farm (choose an area first)'), findsOneWidget);
    await tester.tap(btn('Choose Cold Plains'));
    await tester.pump();
    await tester.tap(find.text('Farm Cold Plains for 30 min').last);
    await tester.pump();
    expect(a.sent.last.$2, {
      'kind': 'go',
      'area': 'Cold Plains',
      'until': 'minutes',
      'minutes': 30,
    });
  });

  testWidgets('a refusal shows the bot words and does not reload', (
    tester,
  ) async {
    final (a, reloads) = await rig(tester);
    a.replies.add(
      const ActionReply(
        409,
        code: 'order-state',
        reason: 'at most 5 open orders',
      ),
    );
    await tester.tap(btn('Rest in town'));
    await tester.pump();
    expect(find.text('Order: at most 5 open orders'), findsOneWidget);
    expect(reloads(), 0);
  });

  testWidgets('charter: nothing paid until the player says yes', (
    tester,
  ) async {
    final (a, _) = await rig(tester);
    a.replies.add(
      const ActionReply(
        402,
        code: 'charter-needed',
        charterPrice: 500,
        charterText: 'Too deep for you.',
      ),
    );
    await tester.tap(btn('Rest in town'));
    await tester.pump();
    expect(find.text('Too deep for you.'), findsOneWidget);
    expect(a.sent.length, 1);
    await tester.tap(btn('Pay 500 gold and go'));
    await tester.pump();
    expect(a.sent.last.$2, {'kind': 'home', 'approve': true});
    expect(find.text('Too deep for you.'), findsNothing);
  });

  testWidgets('declining a charter sends nothing', (tester) async {
    final (a, _) = await rig(tester);
    a.replies.add(const ActionReply(402, code: 'charter-needed'));
    await tester.tap(btn('Rest in town'));
    await tester.pump();
    await tester.tap(btn('Not now'));
    await tester.pump();
    expect(a.sent.length, 1);
    expect(find.text('Order not placed.'), findsOneWidget);
  });

  testWidgets('cancel asks first, then posts the row own route', (
    tester,
  ) async {
    final (a, reloads) = await rig(tester);
    expect(btn('Cancel the order Rest in town'), findsNothing);
    await tester.tap(btn('Cancel the order Farm Cold Plains for 30 min'));
    await tester.pump();
    expect(a.sent, isEmpty);
    await tester.tap(btn('Keep it'));
    await tester.pump();
    expect(a.sent, isEmpty);
    await tester.tap(btn('Cancel the order Farm Cold Plains for 30 min'));
    await tester.pump();
    await tester.tap(btn('Yes, cancel the order Farm Cold Plains for 30 min'));
    await tester.pump();
    expect(a.sent.single.$1, '/api/orders/cancel');
    expect(a.sent.single.$2, {'id': 7});
    expect(reloads(), 1);
  });

  testWidgets('no token: buttons say so and post nothing', (tester) async {
    final (a, _) = await rig(tester);
    a.token = false;
    await tester.tap(btn('Rest in town'));
    await tester.pump();
    expect(a.sent, isEmpty);
    expect(find.textContaining('access token'), findsOneWidget);
  });

  testWidgets('a model without a desk stays read-only', (tester) async {
    tester.view.physicalSize = const Size(900, 1400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final m = CommandsReadModel(null)..seed(CommandsView(cmds()));
    await tester.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: OrdersPanel(model: m),
        ),
      ),
    );
    expect(find.text('Rest in town'), findsOneWidget); // the done row only
    expect(btn('Cancel the order Farm Cold Plains for 30 min'), findsNothing);
  });
}
