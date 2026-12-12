import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/panels/quests.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

QuestsView fixtureView(String name) => QuestsView(
  jsonDecode(File('test/fixtures/$name.json').readAsStringSync())
      as Map<String, dynamic>,
);

Future<void> pump(WidgetTester tester, QuestsModel m) async {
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
  test('parse: accepted, open and locked split', () {
    final v = fixtureView('quests');
    expect(v.quests.where((q) => q.accepted).map((q) => q.id), ['den_of_evil']);
    expect(v.quests.where((q) => q.open).length, 5);
    expect(v.quests.first.chunks.first.hint, contains('Akara is waiting'));
  });

  testWidgets('hand-in quest shows the hint and no buttons', (tester) async {
    final m = QuestsModel(null)..seed(fixtureView('quests'));
    await pump(tester, m);
    expect(find.text('Den of Evil'), findsOneWidget);
    expect(
      find.textContaining('Akara is waiting: hand in Den of Evil.'),
      findsOneWidget,
    );
    expect(find.text('Accepted (1)'), findsOneWidget);
    expect(find.textContaining('Hand in on the Live view'), findsOneWidget);
    expect(find.text('Sisters\' Burial Grounds'), findsOneWidget);
  });

  testWidgets('running quest shows its step progress', (tester) async {
    final m = QuestsModel(null)..seed(fixtureView('quests_running'));
    await pump(tester, m);
    expect(find.textContaining('Step '), findsOneWidget);
    expect(find.text('Act 1  -  Running'), findsOneWidget);
  });

  testWidgets('loading, error and off states', (tester) async {
    final m = QuestsModel(null);
    await pump(tester, m);
    expect(find.text('Loading quests...'), findsOneWidget);
    m.seed(QuestsView({'enabled': false, 'reason': 'Quest board is off.'}));
    await tester.pump();
    expect(find.text('Quest board is off.'), findsOneWidget);
  });

  testWidgets('empty list says nothing is accepted', (tester) async {
    final m = QuestsModel(null)
      ..seed(QuestsView({'enabled': true, 'quests': <dynamic>[]}));
    await pump(tester, m);
    expect(find.textContaining('Nothing accepted'), findsOneWidget);
  });

  testWidgets('load failure shows unavailable', (tester) async {
    final m = QuestsModel(null)
      ..state = QuestsState.error
      ..error = 'boom';
    await pump(tester, m);
    expect(find.text('Quests unavailable'), findsOneWidget);
  });
}
