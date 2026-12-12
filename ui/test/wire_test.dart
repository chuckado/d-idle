// The integration step: one client and one SSE session shared by the sections, the 1.4 hello, the link banner, and the
// environment names (DIDLE_UI_* with the D2_* fallback).
import 'dart:async';
import 'dart:convert';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/session.dart';
import 'package:didle_ui/data/sse.dart';
import 'package:didle_ui/data/token.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

Future<void> tick([int ms = 30]) =>
    Future<void>.delayed(Duration(milliseconds: ms));

void main() {
  group('environment', () {
    test('DIDLE_UI_* wins and prints no note', () {
      final notes = <String>[];
      final e = ClientEnv.withLegacy({
        'DIDLE_UI_ADDR': 'http://a:1',
        'DIDLE_UI_TOKEN': 'new-secret',
        'D2_API': 'http://old:2',
        'D2_TOKEN': 'old-secret',
      }, note: notes.add);
      expect(e.addr, 'http://a:1');
      expect(e.token().reveal(), 'new-secret');
      expect(notes, isEmpty);
    });

    test('D2_API and D2_TOKEN fall back with one note that holds no value', () {
      final notes = <String>[];
      final e = ClientEnv.withLegacy({
        'D2_API': 'http://old:2',
        'D2_TOKEN': 'old-secret',
      }, note: notes.add);
      expect(e.addr, 'http://old:2');
      expect(e.token().reveal(), 'old-secret');
      expect(notes, hasLength(1));
      expect(notes.single, contains('deprecated'));
      expect(notes.single, isNot(contains('old-secret')));
      expect(notes.single, isNot(contains('http://old')));
      expect(e.token().toString(), '***');
    });

    test('nothing set gives the default address and no note', () {
      final notes = <String>[];
      final e = ClientEnv.withLegacy({}, note: notes.add);
      expect(e.addr, defaultAddr);
      expect(e.token().isEmpty, isTrue);
      expect(notes, isEmpty);
    });

    test('the injected client reaches every model', () {
      final sv = Services.fromEnv(
        ClientEnv('http://example.invalid:9', fixedToken('t')),
      );
      addTearDown(sv.dispose);
      expect(sv.api.base, 'http://example.invalid:9');
      expect(sv.api.hasToken, isTrue);
      expect(identical(sv.live.api, sv.api), isTrue);
      expect(identical(sv.session.api, sv.api), isTrue);
      expect(identical(sv.live.session, sv.session), isTrue);
    });
  });

  group('hello (contract 1.4)', () {
    Future<List<SseSignal>> run(List<String> frames, {int last = -1}) async {
      var n = 0;
      final got = <SseSignal>[];
      final sub =
          reconnectingEvents(
            (id) {
              final c = StreamController<List<int>>();
              if (n++ == 0) {
                c.add(utf8.encode('event: hello\ndata: {"seq":$last}\n\n'));
                Future<void>(() async {
                  await tick(5);
                  await c.close();
                });
              } else {
                c.add(utf8.encode(frames.join()));
              }
              return c.stream;
            },
            sleep: (_) async {},
          ).listen(got.add);
      await tick(80);
      await sub.cancel();
      return got;
    }

    SseHello second(List<SseSignal> g) => g.whereType<SseHello>().elementAt(1);

    test('resumed:true is no gap even though the seq moved', () async {
      final g = await run([
        'event: hello\ndata: {"seq":9,"resumed":true}\n\n',
      ], last: 5);
      expect(second(g).resumed, isTrue);
      expect(second(g).gap, isFalse);
    });

    test('gap:true is a gap', () async {
      final g = await run([
        'event: hello\ndata: {"seq":2,"gap":true}\n\n',
      ], last: 5);
      expect(second(g).gap, isTrue);
    });

    test('no key: the seq comparison decides', () async {
      expect(
        second(await run(['event: hello\ndata: {"seq":8}\n\n'], last: 5)).gap,
        isTrue,
      );
      expect(
        second(await run(['event: hello\ndata: {"seq":5}\n\n'], last: 5)).gap,
        isFalse,
      );
    });
  });

  group('session', () {
    Future<(FakeWire, List<Change>)> started({FakeWire? w}) async {
      final wire = w ?? FakeWire();
      final got = <Change>[];
      wire.session.changes.listen(got.add);
      wire.session.run();
      await tick();
      return (wire, got);
    }

    tearDown(() {});

    test('first hello: link ok and one resync; changes carry topics', () async {
      final (w, got) = await started();
      addTearDown(w.session.dispose);
      expect(w.session.link, LinkState.connecting);
      w.sig.add(const SseHello(3, gap: false));
      await tick();
      expect(w.session.link, LinkState.ok);
      expect(got.single.resync, isTrue);
      w.sig.add(const SseChange(4, ['vault']));
      await tick();
      expect(got.last.resync, isFalse);
      expect(got.last.has('vault'), isTrue);
      expect(got.last.has('hero'), isFalse);
    });

    test('resumed hello does not resync, a gap hello does', () async {
      final (w, got) = await started();
      addTearDown(w.session.dispose);
      w.sig.add(const SseHello(3, gap: false));
      await tick();
      got.clear();
      w.sig.add(SseReconnecting(Duration.zero, 1, 'x'));
      await tick();
      expect(w.session.link, LinkState.offline);
      w.sig.add(const SseHello(5, gap: false, resumed: true));
      await tick();
      expect(w.session.link, LinkState.ok);
      expect(got, isEmpty);
      w.sig.add(const SseHello(9, gap: true));
      await tick();
      expect(got.single.resync, isTrue);
    });

    test('a server that does not fit this client is a mismatch, not a retry loop of data', () async {
      final (w, _) = await started(w: FakeWire(contract: '2.0', min: '2.0'));
      addTearDown(w.session.dispose);
      expect(w.session.link, LinkState.contractMismatch);
      expect(w.session.error, contains('2.0'));
    });

    test('a newer server minor is accepted and noted', () async {
      final (w, _) = await started(w: FakeWire(contract: '1.9'));
      addTearDown(w.session.dispose);
      w.sig.add(const SseHello(1, gap: false));
      await tick();
      expect(w.session.link, LinkState.ok);
      expect(w.session.contract, ContractStatus.serverNewer);
    });
  });

  group('window', () {
    Future<void> pump(WidgetTester t, Services sv) async {
      t.view.physicalSize = const Size(1280, 800);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final b = EffectsBudget(
        policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
      );
      addTearDown(b.dispose);
      await t.pumpWidget(
        DidleApp(tokens: testTokens(), services: sv, budget: b),
      );
      await t.pump(const Duration(milliseconds: 300));
    }

    testWidgets('Live is the default; Vault starts its model on first open', (
      t,
    ) async {
      final v = FakeVault();
      final sv = testServices(vault: v);
      await pump(t, sv);
      expect(find.byType(LivePanel), findsOneWidget);
      expect(v.started, isFalse);
      await t.tap(find.text('Vault'));
      await t.pump(const Duration(milliseconds: 300));
      expect(find.byType(VaultPanel), findsOneWidget);
      expect(v.started, isTrue);
      await t.tap(find.text('Quests'));
      await t.pump(const Duration(milliseconds: 300));
      expect(find.text('Quests: coming soon'), findsOneWidget);
    });

    testWidgets('the banner follows the link on every section', (t) async {
      final w = FakeWire();
      final sv = testServices(wire: w);
      await pump(t, sv);
      expect(find.byKey(const ValueKey('link-banner')), findsNothing);
      w.session.link = LinkState.offline;
      w.session.notifyListeners();
      await t.pump();
      expect(find.text('Bot not reachable. Retrying...'), findsOneWidget);
      await t.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await t.pump(const Duration(milliseconds: 300));
      expect(find.text('Bot not reachable. Retrying...'), findsOneWidget);
      w.session.link = LinkState.ok;
      w.session.notifyListeners();
      await t.pump();
      expect(find.byKey(const ValueKey('link-banner')), findsNothing);
    });
  });
}
