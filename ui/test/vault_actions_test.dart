// Vault item verbs: quote then confirm for Sell, Equip, Identify with confirm, the bot's words, no token no verbs.
import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/panels/vault_actions.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

class FakeActions implements ActionApi {
  FakeActions({this.token = true});
  bool token;
  final sent = <(String, Map<String, dynamic>?)>[];
  final replies = <String, ActionReply>{};
  @override
  bool get hasToken => token;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    sent.add((path, body));
    return replies[path] ?? ActionReply.parse(200, const {'ok': true});
  }
}

VaultItem item({bool identified = true}) =>
    VaultItem({'id': 'a1', 'name': 'Grand Charm', 'identified': identified});

Future<void> pump(
  WidgetTester t,
  FakeActions a,
  VaultItem? it, {
  WearSet? wear,
}) async {
  var changed = 0;
  await t.pumpWidget(
    TokenScope(
      tokens: testTokens(),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: WidgetsApp(
          color: const Color(0xFF000000),
          pageRouteBuilder: <T>(s, b) =>
              PageRouteBuilder<T>(settings: s, pageBuilder: (c, _, _) => b(c)),
          home: VaultActionBar(
            api: a,
            item: it,
            wear: wear,
            onChanged: () => changed++,
          ),
        ),
      ),
    ),
  );
}

void main() {
  testWidgets('sell asks the quote, then needs a confirm and sends ack', (
    t,
  ) async {
    final a = FakeActions()
      ..replies['/api/vault/sellquote'] = ActionReply.parse(200, {
        'count': 1,
        'total': 2500,
        'stashAfter': 9000,
        'needConfirm': true,
      })
      ..replies['/api/vault/sell'] = ActionReply.parse(200, {
        'ok': true,
        'sale': {'line': 'Sold 1 item for 2500 gold'},
      });
    await pump(t, a, item());
    await t.tap(find.byKey(const ValueKey('vault-sell')));
    await t.pump();
    expect(a.sent.single.$1, '/api/vault/sellquote');
    expect(find.textContaining('2500 gold'), findsOneWidget);
    expect(a.sent.length, 1, reason: 'nothing sold before the confirm');
    await t.tap(find.byKey(const ValueKey('vault-confirm')));
    await t.pump();
    final (path, body) = a.sent.last;
    expect(path, '/api/vault/sell');
    expect(body!['confirm'], isTrue);
    expect(body['ack'], isTrue);
    expect(body['ids'], ['a1']);
    expect(find.text('Sell: Sold 1 item for 2500 gold'), findsOneWidget);
  });

  testWidgets('a refused quote shows the server words and arms nothing', (
    t,
  ) async {
    final a = FakeActions()
      ..replies['/api/vault/sellquote'] = ActionReply.parse(200, {
        'count': 0,
        'why': 'this item is pinned',
      });
    await pump(t, a, item());
    await t.tap(find.byKey(const ValueKey('vault-sell')));
    await t.pump();
    expect(find.text('Sell: this item is pinned'), findsOneWidget);
    expect(find.byKey(const ValueKey('vault-confirm')), findsNothing);
  });

  testWidgets('cancel after a quote sends nothing more', (t) async {
    final a = FakeActions()
      ..replies['/api/vault/sellquote'] = ActionReply.parse(200, {
        'count': 1,
        'total': 5,
        'stashAfter': 6,
      });
    await pump(t, a, item());
    await t.tap(find.byKey(const ValueKey('vault-sell')));
    await t.pump();
    await t.tap(find.byKey(const ValueKey('vault-cancel')));
    await t.pump();
    expect(a.sent.length, 1);
    expect(find.byKey(const ValueKey('vault-sell')), findsOneWidget);
  });

  testWidgets('equip posts at once and shows the failure reason', (t) async {
    final a = FakeActions()
      ..replies['/api/vault/equip'] = ActionReply.parse(409, {
        'ok': false,
        'failed': [
          {'id': 'a1', 'code': 'level', 'error': 'needs level 30'},
        ],
      });
    await pump(t, a, item());
    await t.tap(find.byKey(const ValueKey('vault-equip')));
    await t.pump();
    expect(a.sent.single.$1, '/api/vault/equip');
    expect(a.sent.single.$2!['ids'], ['a1']);
    expect(find.text('Equip: needs level 30'), findsOneWidget);
  });

  testWidgets('identify needs a confirm and is off for an identified item', (
    t,
  ) async {
    final a = FakeActions();
    await pump(t, a, item());
    await t.tap(find.byKey(const ValueKey('vault-identify')));
    await t.pump();
    expect(a.sent, isEmpty, reason: 'identify is disabled on identified');
    await pump(t, a, item(identified: false));
    await t.tap(find.byKey(const ValueKey('vault-identify')));
    await t.pump();
    expect(a.sent, isEmpty);
    await t.tap(find.byKey(const ValueKey('vault-confirm')));
    await t.pump();
    expect(a.sent.single.$1, '/api/vault/revealgold');
    expect(a.sent.single.$2!['confirm'], isTrue);
  });

  testWidgets('no token or no item leaves the verbs disabled', (t) async {
    final a = FakeActions(token: false);
    await pump(t, a, item());
    await t.tap(find.byKey(const ValueKey('vault-equip')));
    await t.pump();
    expect(a.sent, isEmpty);
    expect(find.textContaining('No access token'), findsOneWidget);
    await pump(t, FakeActions(), null);
    await t.tap(find.byKey(const ValueKey('vault-sell')));
    await t.pump();
  });

  testWidgets('a ring offers left and right and sends the chosen slot', (
    t,
  ) async {
    final a = FakeActions();
    await pump(
      t,
      a,
      VaultItem({'id': 'r1', 'name': 'Raven Frost', 'kind': 'ring'}),
    );
    expect(find.byKey(const ValueKey('vault-equip')), findsNothing);
    await t.tap(find.byKey(const ValueKey('vault-equip-right')));
    await t.pump();
    expect(a.sent.single.$2, {
      'ids': ['r1'],
      'slot': 'right',
    });
  });

  testWidgets('pin and unpin follow the item and show the server words', (
    t,
  ) async {
    final a = FakeActions()
      ..replies['/api/vault/pin'] = ActionReply.parse(409, {
        'ok': false,
        'failed': [
          {'id': 'a1', 'code': 'pincap', 'error': 'pin limit reached'},
        ],
      });
    await pump(t, a, item());
    await t.tap(find.byKey(const ValueKey('vault-pin')));
    await t.pump();
    expect(a.sent.single.$1, '/api/vault/pin');
    expect(find.text('Pin: pin limit reached'), findsOneWidget);
    final b = FakeActions();
    await pump(t, b, VaultItem({'id': 'a1', 'name': 'X', 'pin': true}));
    expect(find.text('Unpin'), findsOneWidget);
    await t.tap(find.byKey(const ValueKey('vault-pin')));
    await t.pump();
    expect(b.sent.single.$1, '/api/vault/unpin');
  });

  testWidgets('discard asks first and sends confirm only on the second tap', (
    t,
  ) async {
    final a = FakeActions();
    await pump(t, a, item());
    await t.tap(find.byKey(const ValueKey('vault-discard')));
    await t.pump();
    expect(a.sent, isEmpty);
    expect(find.textContaining('Discard Grand Charm'), findsOneWidget);
    await t.tap(find.byKey(const ValueKey('vault-cancel')));
    await t.pump();
    expect(a.sent, isEmpty);
    await t.tap(find.byKey(const ValueKey('vault-discard')));
    await t.pump();
    await t.tap(find.byKey(const ValueKey('vault-confirm')));
    await t.pump();
    expect(a.sent.single.$1, '/api/vault/discard');
    expect(a.sent.single.$2, {
      'ids': ['a1'],
      'confirm': true,
    });
  });

  testWidgets('wear set collects pieces, confirms, then posts all ids', (
    t,
  ) async {
    final w = WearSet()
      ..toggle(VaultItem({'id': 'h1', 'name': 'Helm'}))
      ..toggle(VaultItem({'id': 'b1', 'name': 'Boots'}));
    final a = FakeActions()
      ..replies['/api/vault/equip'] = ActionReply.parse(200, {
        'ok': false,
        'done': ['h1'],
        'failed': [
          {'id': 'b1', 'code': 'level', 'error': 'needs level 40'},
        ],
      });
    await pump(t, a, item(), wear: w);
    expect(find.text('Wear set (2)'), findsOneWidget);
    await t.tap(find.byKey(const ValueKey('vault-wear-set')));
    await t.pump();
    expect(a.sent, isEmpty);
    await t.tap(find.byKey(const ValueKey('vault-confirm')));
    await t.pump();
    expect(a.sent.single.$2!['ids'], ['h1', 'b1']);
    expect(
      find.textContaining('Left in the vault: needs level 40'),
      findsOneWidget,
    );
  });
}
