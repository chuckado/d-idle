// The Characters verbs against a fake ActionApi: what is posted, the bot's own refusal words, the delete confirm.
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/characters.dart';
import 'package:didle_ui/panels/section_bits.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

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

Map<String, dynamic> list() => {
  'active': 'Zapp',
  'caps': {'create': true, 'switch': true, 'delete': true, 'restore': true},
  'characters': [
    {'name': 'Zapp', 'className': 'Sorceress', 'level': 24, 'active': true},
    {'name': 'Hammerin', 'className': 'Paladin', 'level': 31},
  ],
  'deleted': [
    {'id': 'Old@1', 'name': 'Old', 'class': 'amazon', 'level': 5},
  ],
};

Future<(FakeActions, int Function())> rig(WidgetTester tester) async {
  tester.view.physicalSize = const Size(900, 2400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final a = FakeActions();
  var reloads = 0;
  final desk = CharactersDesk(a, (path) async {
    if (path.startsWith('/api/plans')) {
      return {
        'default': 'p2',
        'plans': [
          {'id': 'p1', 'name': 'Blizzard'},
          {'id': 'p2', 'name': 'Static'},
        ],
      };
    }
    return {
      'classes': [
        {'id': 'sorceress', 'name': 'Sorceress'},
        {'id': 'paladin', 'name': 'Paladin'},
      ],
      'name': {'min': 2, 'max': 15, 'separators': '-_'},
      'hardcore': false,
    };
  }, () async => reloads++);
  final m = CharactersReadModel(null, desk: desk)..seed(CharactersView(list()));
  await tester.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: CharactersPanel(model: m),
      ),
    ),
  );
  await tester.pump();
  return (a, () => reloads);
}

Finder btn(String label) => find.byWidgetPredicate(
  (w) => w is PanelButton && (w.semanticLabel ?? w.label) == label,
);

void expectSent(FakeActions a, (String, Map<String, String>) want) {
  expect(a.sent.last.$1, want.$1);
  expect(a.sent.last.$2, want.$2);
}

void main() {
  testWidgets('switch posts the name and reloads; active row has no Play', (
    tester,
  ) async {
    final (a, reloads) = await rig(tester);
    expect(btn('Switch to Zapp'), findsNothing);
    await tester.tap(btn('Switch to Hammerin'));
    await tester.pump();
    expectSent(a, ('/api/characters/switch', {'name': 'Hammerin'}));
    expect(reloads(), 1);
  });

  testWidgets('a refusal shows the bot words verbatim', (tester) async {
    final (a, reloads) = await rig(tester);
    a.replies.add(
      const ActionReply(
        409,
        code: 'measured_run',
        reason: 'a measured run is going; wait for it to end',
      ),
    );
    await tester.tap(btn('Switch to Hammerin'));
    await tester.pump();
    expect(
      find.text('a measured run is going; wait for it to end'),
      findsOneWidget,
    );
    expect(reloads(), 0);
  });

  testWidgets('delete asks first, then sends the name as confirm', (
    tester,
  ) async {
    final (a, _) = await rig(tester);
    await tester.tap(btn('Delete Hammerin'));
    await tester.pump();
    expect(a.sent, isEmpty);
    await tester.tap(btn('Yes, delete Hammerin'));
    await tester.pump();
    expectSent(a, (
      '/api/characters/delete',
      {'name': 'Hammerin', 'confirm': 'Hammerin'},
    ));
  });

  testWidgets('restore posts the archive id', (tester) async {
    final (a, _) = await rig(tester);
    await tester.tap(btn('Restore Old'));
    await tester.pump();
    expectSent(a, ('/api/characters/restore', {'archive': 'Old@1'}));
  });

  testWidgets('create: name, class, default plan from the bot', (tester) async {
    final (a, _) = await rig(tester);
    await tester.pump();
    expect(
      find.text('Character Name: 2 to 15 characters, letters and - _'),
      findsOneWidget,
    );
    await tester.enterText(find.byKey(const ValueKey('new-name')), 'Bolt');
    await tester.tap(btn('Class Sorceress'));
    await tester.pumpAndSettle();
    expect(btn('Plan Static, chosen'), findsOneWidget);
    await tester.tap(btn('Create the character'));
    await tester.pump();
    expectSent(a, (
      '/api/characters',
      {'name': 'Bolt', 'class': 'sorceress', 'plan': 'p2'},
    ));
  });
}
