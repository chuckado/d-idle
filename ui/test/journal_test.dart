import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/session.dart';
import 'package:didle_ui/panels/journal.dart';
import 'package:didle_ui/state/journal_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

JournalView fixtureView() => JournalView(
  jsonDecode(File('test/fixtures/journal.json').readAsStringSync())
      as Map<String, dynamic>,
);

Future<void> pump(WidgetTester tester, JournalModel m) async {
  tester.view.physicalSize = const Size(900, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: JournalPanel(model: m),
      ),
    ),
  );
}

class StubApi extends ApiClient {
  StubApi() : super('http://127.0.0.1:1');
  Map<String, dynamic> reply = {'lines': <dynamic>[], 'total': 0};
  int calls = 0;
  @override
  Future<Map<String, dynamic>> getJson(String path) async {
    calls++;
    return reply;
  }
}

void main() {
  test('parse: the recorded /api/journal reply', () {
    final v = fixtureView();
    expect(v.lines.map((l) => l.id), ['q1', 'a1', 'l1']);
    expect(v.lines.last.kind, 'learned');
    expect(v.lines.first.t, 40);
    expect(v.total, 3);
  });

  testWidgets('lists lines newest first with kind and time', (tester) async {
    final m = JournalModel(null)..seed(fixtureView());
    await pump(tester, m);
    expect(find.text('Bought potions first.'), findsOneWidget);
    expect(find.text('Learned'), findsOneWidget);
    expect(find.text('05:00'), findsOneWidget);
    final newer = tester.getTopLeft(
      find.text('Rule saved: always restock before a cave.'),
    );
    final older = tester.getTopLeft(
      find.text('Should I buy potions before the Den?'),
    );
    expect(newer.dy, lessThan(older.dy));
  });

  testWidgets('loading, error and empty states', (tester) async {
    final m = JournalModel(null);
    await pump(tester, m);
    expect(find.text('Loading journal...'), findsOneWidget);
    m.state = JournalState.error;
    m.notifyListeners();
    await tester.pump();
    expect(find.text('Journal unavailable'), findsOneWidget);
    m.seed(JournalView({'lines': <dynamic>[], 'total': 0}));
    await tester.pump();
    expect(find.textContaining('Nothing yet'), findsOneWidget);
  });

  testWidgets('a glance change re-reads the journal', (tester) async {
    final api = StubApi();
    final ctl = StreamController<Change>.broadcast();
    final m = JournalModel(api, session: FakeChanges(ctl.stream));
    await tester.runAsync(() => m.run());
    expect(api.calls, 1);
    ctl.add(const Change({'orders'}));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 400)),
    );
    expect(api.calls, 1);
    api.reply = {
      'total': 1,
      'lines': [
        {'id': 'x', 't': 9, 'kind': 'answer', 'text': 'Took the left door.'},
      ],
    };
    ctl.add(const Change({'glance'}));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 400)),
    );
    expect(api.calls, 2);
    expect(m.view!.lines.single.text, 'Took the left door.');
    m.dispose();
    await ctl.close();
  });

  testWidgets('a failed load with no data shows unavailable', (tester) async {
    final m = JournalModel(null);
    await tester.runAsync(() => m.run());
    expect(m.state, JournalState.error);
  });
}

class FakeChanges implements Session {
  FakeChanges(this.changes);
  @override
  final Stream<Change> changes;
  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}
