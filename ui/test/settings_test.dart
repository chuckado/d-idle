import 'dart:async';

import 'package:didle_ui/data/errors.dart';
import 'package:didle_ui/panels/settings.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

class FakeSettingsApi implements SettingsApi {
  Map<String, dynamic> cfg = {
    'schema': 'config/1',
    'build': 'abc123',
    'contract': '1.4',
    'answerPort': 8081,
    'fadeSec': 30,
    'currency': true,
    'surprise': 1,
  };
  Map<String, dynamic>? stat = {
    'state': 'idle',
    'running': '0.1.6',
    'check_enabled': true,
    'last_check': '0001-01-01T00:00:00Z',
  };
  Map<String, dynamic>? sett = {'available': true, 'check_on_start': false};
  bool cfgFails = false, statFails = false;
  Completer<CheckResult>? pending;
  CheckResult result = const CheckResult(true, '');
  int checks = 0;
  bool token = true;

  @override
  bool get hasToken => token;
  @override
  String get base => 'http://127.0.0.1:8080';
  @override
  Future<ConfigSummary> config() async {
    if (cfgFails) throw const ApiError(ApiErrorKind.offline, 'x');
    return ConfigSummary(cfg);
  }

  @override
  Future<UpdateStatus> status() async {
    if (statFails) throw const ApiError(ApiErrorKind.server, 'x', status: 500);
    final s = stat;
    if (s == null) throw const ApiError(ApiErrorKind.notFound, 'x');
    return UpdateStatus(s);
  }

  @override
  Future<UpdateSettings> settings() async => UpdateSettings(sett ?? {});
  final setCalls = <bool>[];
  CheckResult setResult = const CheckResult(true, '');
  @override
  Future<CheckResult> setCheckOnStart(ConfigSummary c, bool on) async {
    setCalls.add(on);
    if (setResult.ok) sett = {...?sett, 'check_on_start': on};
    return setResult;
  }

  List<Map<String, dynamic>>? autos;
  final autoCalls = <(String, bool)>[];
  CheckResult autoResult = const CheckResult(true, '');
  @override
  Future<List<AutomationRow>> automations() async {
    final a = autos;
    if (a == null) throw const ApiError(ApiErrorKind.notFound, 'x');
    return a.map(AutomationRow.new).toList();
  }

  @override
  Future<CheckResult> setAutomation(ConfigSummary c, String id, bool on) async {
    autoCalls.add((id, on));
    if (autoResult.ok) {
      autos = [
        for (final a in autos!) id == a['id'] ? {...a, 'on': on} : a,
      ];
    }
    return autoResult;
  }

  @override
  Future<CheckResult> checkNow(ConfigSummary c) {
    checks++;
    return pending?.future ?? Future.value(result);
  }
}

Future<void> pumpPanel(WidgetTester tester, FakeSettingsApi api) async {
  tester.view.physicalSize = const Size(1000, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final w = FakeWire();
  addTearDown(w.session.dispose);
  await tester.pumpWidget(
    TokenScope(
      tokens: testTokens(),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: SettingsPanel(api: api, session: w.session),
      ),
    ),
  );
}

Finder text(String s) => find.textContaining(s);

void main() {
  test('status parses the never-checked zero time as null', () {
    expect(
      UpdateStatus({'last_check': '0001-01-01T00:00:00Z'}).lastCheck,
      isNull,
    );
    expect(UpdateStatus({}).lastCheck, isNull);
    expect(
      UpdateStatus({'last_check': '2026-12-01T10:00:00Z'}).lastCheck,
      isNotNull,
    );
    expect(UpdateStatus({'state': 'checking'}).busy, isTrue);
    expect(UpdateStatus({'state': 'brand-new'}).busy, isFalse);
  });

  testWidgets('loading shows a plain line, then the sections', (tester) async {
    final api = FakeSettingsApi();
    await pumpPanel(tester, api);
    expect(text('Loading settings'), findsOneWidget);
    await tester.pump();
    await tester.pump();
    expect(text('Loading settings'), findsNothing);
    expect(text('d.idle 0.1.6'), findsOneWidget);
    expect(text('abc123'), findsOneWidget);
    expect(text('Not checked since this start'), findsOneWidget);
    expect(text('Check on start'), findsOneWidget);
    expect(text('set'), findsWidgets);
    expect(find.byKey(const ValueKey('check-now')), findsOneWidget);
  });

  testWidgets('about block shows the not-affiliated notice', (tester) async {
    await pumpPanel(tester, FakeSettingsApi());
    await tester.pump();
    await tester.pump();
    expect(
      text('not affiliated with or endorsed by Blizzard Entertainment'),
      findsOneWidget,
    );
    expect(text('trademark'), findsOneWidget);
  });

  testWidgets('empty: no updater hides the Updates section', (tester) async {
    final api = FakeSettingsApi()..stat = null;
    await pumpPanel(tester, api);
    await tester.pump();
    await tester.pump();
    expect(text('Updates'), findsNothing);
    expect(find.byKey(const ValueKey('check-now')), findsNothing);
    expect(text('Configuration'), findsOneWidget);
  });

  testWidgets('error: bot down shows a line and Retry reloads', (tester) async {
    final api = FakeSettingsApi()..cfgFails = true;
    await pumpPanel(tester, api);
    await tester.pump();
    await tester.pump();
    expect(text('d.idle did not answer'), findsOneWidget);
    api.cfgFails = false;
    await tester.tap(find.byKey(const ValueKey('settings-retry')));
    await tester.pump();
    await tester.pump();
    expect(text('Configuration'), findsOneWidget);
  });

  testWidgets('update status error keeps the rest of the page', (tester) async {
    final api = FakeSettingsApi()..statFails = true;
    await pumpPanel(tester, api);
    await tester.pump();
    await tester.pump();
    expect(text('Update status unavailable'), findsOneWidget);
    expect(text('Configuration'), findsOneWidget);
  });

  testWidgets('success: available, last error and container engine', (
    tester,
  ) async {
    final api = FakeSettingsApi()
      ..stat = {
        'state': 'ready',
        'running': '0.1.6',
        'last_check': '2026-12-01T10:00:00Z',
        'last_error': 'offline',
        'available': {'version': '0.1.7', 'notes': 'fixes'},
      }
      ..sett = {'available': false};
    await pumpPanel(tester, api);
    await tester.pump();
    await tester.pump();
    expect(text('0.1.7: fixes'), findsOneWidget);
    expect(find.text('offline'), findsOneWidget);
    expect(text('Check on start'), findsNothing);
  });

  testWidgets('no token: the row says not set and never shows a value', (
    tester,
  ) async {
    final api = FakeSettingsApi()..token = false;
    await pumpPanel(tester, api);
    await tester.pump();
    await tester.pump();
    expect(text('not set'), findsOneWidget);
  });

  testWidgets('nothing checks on its own', (tester) async {
    final api = FakeSettingsApi();
    await pumpPanel(tester, api);
    await tester.pump();
    await tester.pump();
    await tester.pump(const Duration(minutes: 5));
    expect(api.checks, 0);
  });

  testWidgets('check now: disabled while running, then shows the result', (
    tester,
  ) async {
    final api = FakeSettingsApi()..pending = Completer();
    await pumpPanel(tester, api);
    await tester.pump();
    await tester.pump();
    await tester.tap(find.byKey(const ValueKey('check-now')));
    await tester.pump();
    expect(api.checks, 1);
    expect(text('Checking...'), findsOneWidget);
    await tester.tap(
      find.byKey(const ValueKey('check-now')),
      warnIfMissed: false,
    );
    await tester.pump();
    expect(api.checks, 1, reason: 'second click is ignored while running');
    api.stat = {
      'state': 'idle',
      'running': '0.1.6',
      'available': {'version': '0.1.7'},
    };
    api.pending!.complete(const CheckResult(true, ''));
    await tester.pump();
    await tester.pump();
    expect(find.byKey(const ValueKey('check-line')), findsOneWidget);
    expect(text('Update 0.1.7 is available.'), findsOneWidget);
    expect(text('Check now'), findsOneWidget);
  });

  testWidgets('check now: up to date and refused', (tester) async {
    final api = FakeSettingsApi();
    await pumpPanel(tester, api);
    await tester.pump();
    await tester.pump();
    await tester.tap(find.byKey(const ValueKey('check-now')));
    await tester.pump();
    await tester.pump();
    expect(text('You are up to date.'), findsOneWidget);
    api.result = const CheckResult(false, 'Access token rejected');
    await tester.tap(find.byKey(const ValueKey('check-now')));
    await tester.pump();
    await tester.pump();
    expect(text('The check failed: Access token rejected'), findsOneWidget);
  });

  testWidgets('check now is disabled while the bot is already checking', (
    tester,
  ) async {
    final api = FakeSettingsApi()
      ..stat = {'state': 'checking', 'running': '0.1.6'};
    await pumpPanel(tester, api);
    await tester.pump();
    await tester.pump();
    await tester.tap(
      find.byKey(const ValueKey('check-now')),
      warnIfMissed: false,
    );
    await tester.pump();
    expect(api.checks, 0);
  });

  group('check on start toggle', () {
    Future<FakeSettingsApi> ready(WidgetTester tester) async {
      final api = FakeSettingsApi();
      await pumpPanel(tester, api);
      await tester.pump();
      await tester.pump();
      return api;
    }

    testWidgets('needs the confirm tap, then posts and re-reads', (
      tester,
    ) async {
      final api = await ready(tester);
      await tester.tap(find.byKey(const ValueKey('cos-toggle')));
      await tester.pump();
      expect(api.setCalls, isEmpty, reason: 'the first tap only arms');
      await tester.tap(find.text('Cancel'));
      await tester.pump();
      expect(api.setCalls, isEmpty);
      await tester.tap(find.byKey(const ValueKey('cos-toggle')));
      await tester.pump();
      await tester.tap(find.byKey(const ValueKey('cos-confirm')));
      await tester.pump();
      await tester.pump();
      expect(api.setCalls, [true]);
      expect(find.text('On'), findsOneWidget);
    });

    testWidgets('a refusal leaves the value and says why', (tester) async {
      final api = await ready(tester);
      api.setResult = const CheckResult(
        false,
        'this install keeps no update setting',
      );
      await tester.tap(find.byKey(const ValueKey('cos-toggle')));
      await tester.pump();
      await tester.tap(find.byKey(const ValueKey('cos-confirm')));
      await tester.pump();
      await tester.pump();
      expect(find.text('Off'), findsOneWidget);
      expect(
        find.textContaining(
          'Not changed: this install keeps no update setting',
        ),
        findsOneWidget,
      );
    });
  });

  group('automation switches', () {
    final rows = [
      {
        'id': 'pots',
        'title': 'Potions',
        'text': 'Drinks for you.',
        'unlocked': true,
        'on': true,
      },
      {
        'id': 'gamble',
        'title': 'Gambling',
        'text': 'Gambles.',
        'unlockText': 'Earn 3 feats',
        'unlocked': false,
        'have': 1,
        'need': 3,
      },
    ];

    testWidgets('hidden when the bot has no desk', (tester) async {
      final api = FakeSettingsApi();
      await pumpPanel(tester, api);
      await tester.pumpAndSettle();
      expect(text('Automation'), findsNothing);
    });

    testWidgets(
      'unlocked flips and shows what the bot holds; locked has no button',
      (tester) async {
        final api = FakeSettingsApi()..autos = rows;
        await pumpPanel(tester, api);
        await tester.pumpAndSettle();
        expect(text('Earn 3 feats (1 of 3)'), findsOneWidget);
        expect(find.byKey(const ValueKey('auto-gamble')), findsNothing);
        await tester.tap(find.byKey(const ValueKey('auto-pots')));
        await tester.pumpAndSettle();
        expect(api.autoCalls, [('pots', false)]);
        expect(
          find.descendant(
            of: find.byKey(const ValueKey('auto-pots')),
            matching: find.text('Turn on'),
          ),
          findsOneWidget,
        );
      },
    );

    testWidgets('a refusal shows the bot words and the row stays', (
      tester,
    ) async {
      final api = FakeSettingsApi()
        ..autos = rows
        ..autoResult = const CheckResult(
          false,
          'this automation is still locked or unknown',
        );
      await pumpPanel(tester, api);
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const ValueKey('auto-pots')));
      await tester.pumpAndSettle();
      expect(text('still locked or unknown'), findsOneWidget);
      expect(
        find.descendant(
          of: find.byKey(const ValueKey('auto-pots')),
          matching: find.text('Turn off'),
        ),
        findsOneWidget,
      );
    });

    testWidgets('no token sends nothing', (tester) async {
      final api = FakeSettingsApi()
        ..autos = rows
        ..token = false;
      await pumpPanel(tester, api);
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const ValueKey('auto-pots')));
      await tester.pumpAndSettle();
      expect(api.autoCalls, isEmpty);
      expect(text('access token'), findsWidgets);
    });
  });
}
