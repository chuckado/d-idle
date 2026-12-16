// Mercenary line: Claim when no merc, Revive asks once more, Cancel, the bot's words, refusal shown as given.
import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/merc_bar.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

class FakeActions implements ActionApi {
  final sent = <String>[];
  final replies = <String, ActionReply>{};
  @override
  bool get hasToken => true;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    sent.add(path);
    return replies[path] ?? ActionReply.parse(200, const {'ok': true});
  }
}

Map<String, dynamic> view(
  String state, {
  String action = 'request',
  bool enabled = true,
  String why = '',
}) => {
  'state': state,
  'price': 450,
  'gold': 900,
  'button': {
    'action': action,
    'label': action == 'cancel' ? 'Cancel revive' : 'Revive mercenary',
    'enabled': enabled,
    if (why.isNotEmpty) 'reason': why,
  },
};

Future<MercModel> pump(
  WidgetTester t,
  FakeActions a,
  Map<String, dynamic> v,
) async {
  final m = MercModel(() async => v, a, poll: Duration.zero);
  addTearDown(m.dispose);
  await t.pumpWidget(
    TokenScope(
      tokens: testTokens(),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: MercBar(model: m),
      ),
    ),
  );
  await m.load();
  await t.pump();
  return m;
}

void main() {
  testWidgets('claim posts at once and shows the refusal words', (t) async {
    final a = FakeActions()
      ..replies['/api/merc/claim'] = ActionReply.parse(409, {
        'code': 'state',
        'error': 'Blood Raven is not dead yet',
      });
    await pump(t, a, view('none', action: 'none', enabled: false));
    await t.tap(find.byKey(const ValueKey('merc-claim')));
    await t.pump();
    await t.pump();
    expect(a.sent, ['/api/merc/claim']);
    expect(find.textContaining('Blood Raven'), findsNothing);
    await t.tap(find.byKey(const ValueKey('merc-why-toggle')));
    await t.pump();
    expect(
      find.text('Mercenary claim: Blood Raven is not dead yet'),
      findsOneWidget,
    );
  });

  testWidgets('revive needs a second tap and shows the price', (t) async {
    final a = FakeActions();
    await pump(t, a, view('dead'));
    await t.tap(find.byKey(const ValueKey('merc-revive')));
    await t.pump();
    expect(a.sent, isEmpty);
    expect(find.textContaining('450 gold'), findsWidgets);
    await t.tap(find.byKey(const ValueKey('merc-revive-confirm')));
    await t.pump();
    await t.pump();
    expect(a.sent, ['/api/merc/revive']);
  });

  testWidgets('a disabled revive shows the bot reason and sends nothing', (
    t,
  ) async {
    final a = FakeActions();
    await pump(t, a, view('dead', enabled: false, why: 'not enough gold'));
    await t.tap(find.byKey(const ValueKey('merc-revive')));
    await t.pump();
    expect(a.sent, isEmpty);
    expect(find.text('not enough gold'), findsNothing);
    await t.tap(find.byKey(const ValueKey('merc-why-toggle')));
    await t.pump();
    expect(find.text('not enough gold'), findsOneWidget);
  });

  String line(WidgetTester t) =>
      (t.widget(find.byKey(const ValueKey('merc-line'))) as Text).data!;

  testWidgets('one line in the game terms: dead, alive, none', (t) async {
    await pump(t, FakeActions(), {
      ...view('dead'),
      'name': 'Rogue',
      'level': 12,
      'life': 0,
      'life_max': 200,
    });
    expect(line(t), 'Rogue  Lv 12  Life 0/200  [dead]');
    expect(find.text('Revive mercenary, 450 gold'), findsOneWidget);
    expect(find.textContaining('you have'), findsNothing);
    await pump(t, FakeActions(), {
      ...view('alive', action: 'none', enabled: false),
      'name': 'Rogue',
      'level': 12,
      'life': 150,
      'life_max': 200,
    });
    expect(line(t), 'Rogue  Lv 12  Life 150/200');
    expect(find.byKey(const ValueKey('merc-revive')), findsNothing);
    await pump(t, FakeActions(), view('none', action: 'none', enabled: false));
    expect(line(t), 'No mercenary');
    expect(find.byKey(const ValueKey('merc-claim')), findsOneWidget);
  });

  testWidgets('lifePct wire: name, level and percent; kind when name empty', (
    t,
  ) async {
    await pump(t, FakeActions(), {
      ...view('alive'),
      'name': 'Kashya',
      'level': 12,
      'lifePct': 75,
      'kind': 'Rogue Scout',
    });
    expect(line(t), 'Kashya  Lv 12  Life 75%');
  });

  testWidgets('empty name falls back to kind; dead 0 percent shown', (t) async {
    await pump(t, FakeActions(), {
      ...view('dead'),
      'name': '',
      'level': 3,
      'lifePct': 0,
      'kind': 'Rogue Scout',
    });
    expect(line(t), 'Rogue Scout  Lv 3  Life 0%  [dead]');
  });

  testWidgets('a wire without name or life still gives one short line', (
    t,
  ) async {
    await pump(t, FakeActions(), view('dead'));
    expect(line(t), 'Mercenary  [dead]');
  });

  testWidgets('cancel posts without a confirm', (t) async {
    final a = FakeActions();
    await pump(t, a, view('dead', action: 'cancel'));
    await t.tap(find.byKey(const ValueKey('merc-cancel')));
    await t.pump();
    expect(a.sent, ['/api/merc/cancel']);
  });
}
