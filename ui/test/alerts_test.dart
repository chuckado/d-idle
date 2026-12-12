import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/session.dart';
import 'package:didle_ui/panels/alerts.dart';
import 'package:didle_ui/state/alerts_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

AlertsView fixtureView() => AlertsView(
  jsonDecode(File('test/fixtures/alerts.json').readAsStringSync())
      as Map<String, dynamic>,
);

Future<void> pump(WidgetTester tester, AlertsModel m) async {
  tester.view.physicalSize = const Size(900, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: AlertsPanel(model: m),
      ),
    ),
  );
}

class StubApi extends ApiClient {
  StubApi() : super('http://127.0.0.1:1');
  Map<String, dynamic> reply = {'alerts': <dynamic>[], 'seq': 0};
  int calls = 0;
  @override
  Future<Map<String, dynamic>> getJson(String path) async {
    calls++;
    return reply;
  }
}

void main() {
  test('parse: the recorded /api/alerts reply', () {
    final v = fixtureView();
    expect(v.rows.map((r) => r.seq), [1, 2]);
    expect(v.rows.last.severity, 'alarm');
    expect(v.rows.last.t, 20);
    expect(v.open, isFalse);
  });

  test('clock formats seconds', () {
    expect(clock(20), '00:20');
    expect(clock(3725), '1:02:05');
  });

  testWidgets('lists alerts newest first with kind and severity', (
    tester,
  ) async {
    final m = AlertsModel(null)..seed(fixtureView());
    await pump(tester, m);
    expect(find.text('Life under 25% in Blood Moor.'), findsOneWidget);
    expect(find.text('Short Staff is broken.'), findsOneWidget);
    expect(find.text('life  -  Alarm'), findsOneWidget);
    expect(find.text('gear  -  Warning'), findsOneWidget);
    final newer = tester.getTopLeft(find.text('Life under 25% in Blood Moor.'));
    final older = tester.getTopLeft(find.text('Short Staff is broken.'));
    expect(newer.dy, lessThan(older.dy));
  });

  testWidgets('loading, error and empty states', (tester) async {
    final m = AlertsModel(null);
    await pump(tester, m);
    expect(find.text('Loading alerts...'), findsOneWidget);
    m.state = AlertsState.error;
    m.notifyListeners();
    await tester.pump();
    expect(find.text('Alerts unavailable'), findsOneWidget);
    m.seed(AlertsView({'alerts': <dynamic>[], 'seq': 0}));
    await tester.pump();
    expect(find.textContaining('No alerts'), findsOneWidget);
  });

  testWidgets('a new alert on the SSE topic re-reads the list', (tester) async {
    final api = StubApi();
    final ctl = StreamController<Change>.broadcast();
    final m = AlertsModel(api, session: FakeChanges(ctl.stream));
    await tester.runAsync(() => m.run());
    expect(api.calls, 1);
    ctl.add(const Change({'hero'}));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 400)),
    );
    expect(api.calls, 1);
    api.reply = {
      'seq': 3,
      'alerts': [
        {
          'seq': 3,
          'kind': 'boss',
          'severity': 'info',
          'text': 'Andariel ahead.',
        },
      ],
    };
    ctl.add(const Change({'alerts'}));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 400)),
    );
    expect(api.calls, 2);
    expect(m.view!.rows.single.text, 'Andariel ahead.');
    m.dispose();
    await ctl.close();
  });

  testWidgets('a failed load with no data shows unavailable', (tester) async {
    final m = AlertsModel(null);
    await tester.runAsync(() => m.run());
    expect(m.state, AlertsState.error);
  });
}

class FakeChanges implements Session {
  FakeChanges(this.changes);
  @override
  final Stream<Change> changes;
  @override
  dynamic noSuchMethod(Invocation i) => super.noSuchMethod(i);
}
