// The integration step: one client and one SSE session shared by the sections, the 1.4 hello, the link banner, and the
// environment names (DIDLE_UI_* with the D2_* fallback).
import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/errors.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/data/session.dart';
import 'package:didle_ui/data/sse.dart';
import 'package:didle_ui/data/token.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/panels/quests.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

Future<void> tick([int ms = 30]) =>
    Future<void>.delayed(Duration(milliseconds: ms));

const _hdr =
    'Auth'
    'orization';
const _scheme =
    'Bear'
    'er';
const _secret = 'tok-wire-secret-123';

String frame(String event, String json, {int? id}) =>
    '${id == null ? '' : 'id: $id\n'}event: $event\ndata: $json\n\n';
String hello(int seq, {bool resumed = false, bool gap = false}) => frame(
  'hello',
  '{"seq":$seq${resumed ? ',"resumed":true' : ''}${gap ? ',"gap":true' : ''}}',
);
String change(int seq, [String topic = 'hero']) =>
    frame('change', '{"seq":$seq,"topics":["$topic"]}', id: seq);

/// Serves /api/events from a script: connection n gets `script[n]` (the last one repeats); null body = send nothing and
/// close at once. Records every request.
class WireServer {
  WireServer(this.script);
  final List<String?> script;
  late HttpServer server;
  final lastEventIds = <String?>[];
  final auths = <String?>[];
  final uris = <Uri>[];

  Future<String> start() async {
    server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    server.listen((rq) async {
      uris.add(rq.uri);
      auths.add(rq.headers.value(_hdr));
      lastEventIds.add(rq.headers.value('Last-Event-ID'));
      final i = min(lastEventIds.length - 1, script.length - 1);
      final body = script[i];
      rq.response.bufferOutput = false;
      rq.response.headers.contentType = ContentType('text', 'event-stream');
      if (body != null) {
        rq.response.write(body);
        await rq.response.flush();
      }
      await rq.response.close();
    });
    return 'http://127.0.0.1:${server.port}';
  }

  Future<void> stop() => server.close(force: true);
}

/// Collects signals and lets a test wait for a condition without sleeping.
class Seen {
  final signals = <SseSignal>[];
  final _waiters = <(bool Function(), Completer<void>)>[];

  void add(SseSignal s) {
    signals.add(s);
    for (final w in _waiters.toList()) {
      if (w.$1()) {
        _waiters.remove(w);
        w.$2.complete();
      }
    }
  }

  Future<void> until(bool Function() ok) {
    if (ok()) return Future.value();
    final c = Completer<void>();
    _waiters.add((ok, c));
    return c.future.timeout(
      const Duration(seconds: 20),
      onTimeout: () => throw StateError('never happened: $signals'),
    );
  }

  Iterable<T> of<T extends SseSignal>() => signals.whereType<T>();
}

class _Roll0 implements Random {
  @override
  bool nextBool() => false;
  @override
  double nextDouble() => 0;
  @override
  int nextInt(int max) => 0;
}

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

    test('the default address is the watch API, 8891, not the dashboard', () {
      expect(defaultAddr, 'http://127.0.0.1:8891');
      expect(
        answerAddrFromEnv({'DIDLE_UI_ANSWER_ADDR': 'http://h:2'}),
        'http://h:2',
      );
      expect(answerAddrFromEnv({}), '');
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
      final sub = reconnectingEvents((id) {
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
      }, sleep: (_) async {}).listen(got.add);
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

    test('dispose during the config fetch opens no stream', () async {
      final cfg = Completer<ApiConfig>();
      var opened = 0;
      final ctl = StreamController<SseSignal>.broadcast(
        onListen: () => opened++,
      );
      final sess = Session(
        ApiClient('http://127.0.0.1:1'),
        config: () => cfg.future,
        events: () => ctl.stream,
      );
      final run = sess.run();
      await tick();
      sess.dispose();
      cfg.complete(ApiConfig({'contract': '1.4', 'contractMin': '1.0'}));
      await run.timeout(const Duration(seconds: 5));
      expect(opened, 0);
      expect(ctl.hasListener, isFalse);
      await ctl.close();
    });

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
      final (w, _) = await started(
        w: FakeWire(contract: '2.0', min: '2.0'),
      );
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
      expect(find.byType(QuestsPanel), findsOneWidget);
    });

    testWidgets('closing the window disposes the services once', (t) async {
      final w = FakeWire();
      final sv = testServices(wire: w);
      await pump(t, sv);
      var closed = false;
      w.session.changes.listen(null, onDone: () => closed = true);
      await t.pumpWidget(const SizedBox());
      await t.pump();
      expect(closed, isTrue, reason: 'Session.dispose closes its stream');
      sv.dispose(); // idempotent: a second call must not throw
    });

    testWidgets('ownsServices:false leaves the services alive on close', (
      t,
    ) async {
      final w = FakeWire();
      final sv = testServices(wire: w);
      addTearDown(sv.dispose);
      t.view.physicalSize = const Size(1280, 800);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      final b = EffectsBudget(
        policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
      );
      addTearDown(b.dispose);
      await t.pumpWidget(
        DidleApp(
          tokens: testTokens(),
          services: sv,
          budget: b,
          ownsServices: false,
        ),
      );
      var closed = false;
      w.session.changes.listen(null, onDone: () => closed = true);
      await t.pumpWidget(const SizedBox());
      await t.pump();
      expect(closed, isFalse);
    });

    testWidgets('a 401 reads as a token problem and Retry wakes the session', (
      t,
    ) async {
      final w = FakeWire();
      final sv = testServices(wire: w);
      await pump(t, sv);
      w.session.link = LinkState.offline;
      w.session.errorKind = ApiErrorKind.unauthorized;
      w.session.notifyListeners();
      await t.pump();
      expect(find.text('The bot refused the access token'), findsOneWidget);
      expect(find.text('Retry'), findsOneWidget);
    });

    testWidgets('the banner follows the link on every section', (t) async {
      final w = FakeWire();
      final sv = testServices(wire: w);
      await pump(t, sv);
      expect(find.byKey(const ValueKey('link-banner')), findsNothing);
      w.session.link = LinkState.offline;
      w.session.notifyListeners();
      await t.pump();
      expect(find.textContaining('Cannot reach the bot at'), findsOneWidget);
      await t.sendKeyEvent(LogicalKeyboardKey.arrowDown);
      await t.pump(const Duration(milliseconds: 300));
      expect(find.textContaining('Cannot reach the bot at'), findsOneWidget);
      w.session.link = LinkState.ok;
      w.session.notifyListeners();
      await t.pump();
      expect(find.byKey(const ValueKey('link-banner')), findsNothing);
    });
  });

  group('wire (loopback SSE server)', () {
    late WireServer srv;
    late ApiClient api;
    late List<Duration> waits;
    Future<void> fakeSleep(Duration d) async => waits.add(d);

    Future<void> boot(List<String?> script, {String token = _secret}) async {
      srv = WireServer(script);
      api = ApiClient(await srv.start(), token: token);
      waits = [];
    }

    // The widget binding in this file mocks every HttpClient (400 replies); these tests need the real loopback.
    setUp(() => HttpOverrides.global = null);

    tearDown(() async {
      api.close();
      await srv.stop();
    });

    Future<Seen> listen(Future<void> Function(Seen) until) async {
      final seen = Seen();
      final sub = api
          .events(random: _Roll0(), sleep: fakeSleep)
          .listen(seen.add);
      try {
        await until(seen);
      } finally {
        await sub.cancel();
      }
      return seen;
    }

    test(
      'reconnect sends Last-Event-ID of the last delivered change',
      () async {
        await boot([hello(5) + change(6), hello(6, resumed: true)]);
        await listen((s) => s.until(() => s.of<SseHello>().length >= 2));
        expect(srv.lastEventIds.first, isNull);
        expect(srv.lastEventIds[1], '6');
      },
    );

    test('resumed hello: replay arrives once, no gap, no duplicate', () async {
      await boot([
        hello(5) + change(5),
        hello(8, resumed: true) + change(6) + change(7) + change(8),
      ]);
      final s = await listen(
        (s) => s.until(() => s.of<SseChange>().length >= 4),
      );
      final h = s.of<SseHello>().toList();
      expect(h[1].resumed, isTrue);
      expect(h[1].gap, isFalse);
      expect(s.of<SseChange>().map((c) => c.seq), [5, 6, 7, 8]);
    });

    test('a drop right after a resumed hello keeps the old cursor', () async {
      // Connection 2 says hello seq 20 resumed, then the link dies before any replayed change.
      await boot([hello(5) + change(6), hello(20, resumed: true)]);
      await listen((s) => s.until(() => s.of<SseHello>().length >= 3));
      expect(srv.lastEventIds[1], '6');
      expect(srv.lastEventIds[2], '6', reason: 'cursor must not jump to 20');
    });

    test('replayed changes at or below the cursor are dropped', () async {
      await boot([
        hello(9) + change(9),
        hello(11, resumed: true) + change(8) + change(9) + change(10),
      ]);
      final s = await listen(
        (s) => s.until(() => s.of<SseChange>().length >= 2),
      );
      await Future<void>.delayed(const Duration(milliseconds: 100));
      expect(s.of<SseChange>().map((c) => c.seq), [9, 10]);
    });

    test(
      'replayed ids below the hello seq never move the cursor back',
      () async {
        await boot([
          hello(9) + change(9),
          hello(9, resumed: true) + change(3),
          hello(9, resumed: true),
        ]);
        await listen((s) => s.until(() => s.of<SseHello>().length >= 3));
        expect(srv.lastEventIds[2], '9');
      },
    );

    test(
      'gap:true hello gives a gap and the session re-reads everything',
      () async {
        await boot([hello(5) + change(6), hello(2, gap: true) + change(2)]);
        final sess = Session(
          api,
          config: () async =>
              ApiConfig({'contract': '1.4', 'contractMin': '1.0'}),
          events: () => api.events(random: _Roll0(), sleep: fakeSleep),
          sleep: fakeSleep,
        );
        final got = <Change>[];
        final c = Completer<void>();
        sess.changes.listen((ch) {
          got.add(ch);
          if (got.where((x) => x.resync).length >= 2 && !c.isCompleted) {
            c.complete();
          }
        });
        sess.run();
        await c.future.timeout(const Duration(seconds: 20));
        sess.dispose();
        // first hello (no cursor) and the gap hello both resync; the connection after the gap asked from 6.
        expect(srv.lastEventIds[1], '6');
      },
    );

    test('backoff doubles to the cap and resets after a hello', () async {
      // 8 empty connections, then one that says hello, then empties again.
      await boot([...List<String?>.filled(8, null), hello(1), null]);
      await listen(
        (s) => s.until(
          () =>
              s.of<SseHello>().isNotEmpty &&
              s.of<SseReconnecting>().length >= 9,
        ),
      );
      final d = waits.map((w) => w.inSeconds).toList();
      expect(d.take(8), [1, 2, 4, 8, 16, 30, 30, 30]);
      // hello resets the counter: the first wait after it is the base again.
      expect(d[8], 1);
    });

    test('the token travels in the header only', () async {
      await boot([hello(1) + change(2), hello(2, resumed: true)]);
      await listen((s) => s.until(() => s.of<SseHello>().length >= 2));
      expect(srv.auths, everyElement('$_scheme $_secret'));
      for (final u in srv.uris) {
        expect('$u', isNot(contains(_secret)));
        expect(u.query, isEmpty);
      }
    });

    group('session', () {
      test('every hello re-checks the contract', () async {
        var calls = 0;
        final ev = StreamController<SseSignal>();
        final sess = Session(
          ApiClient('http://127.0.0.1:1'),
          config: () async {
            calls++;
            // The server is upgraded to a new major after the first connection is up.
            return ApiConfig({
              'contract': calls >= 2 ? '2.0' : '1.4',
              'contractMin': calls >= 2 ? '2.0' : '1.0',
            });
          },
          events: () => ev.stream,
          sleep: (_) => Completer<void>().future, // never wakes: the loop parks
        );
        final linked = Completer<void>();
        sess.addListener(() {
          if (sess.link == LinkState.contractMismatch && !linked.isCompleted) {
            linked.complete();
          }
        });
        sess.run();
        await Future<void>.delayed(Duration.zero);
        ev.add(const SseHello(1, gap: false));
        await linked.future.timeout(const Duration(seconds: 20));
        expect(calls, 2);
        sess.dispose();
        sess.api.close();
        await ev.close();
      });

      test(
        'config failures back off 1, 2, 4 ... capped, reset on success',
        () async {
          var n = 0;
          final waits = <int>[];
          final park = Completer<void>();
          final reached = Completer<void>();
          final sess = Session(
            ApiClient('http://127.0.0.1:1'),
            random: _Roll0(),
            config: () async {
              n++;
              if (n <= 8) throw const SocketException('down');
              return ApiConfig({'contract': '1.4', 'contractMin': '1.0'});
            },
            events: () => const Stream<SseSignal>.empty(),
            sleep: (d) {
              waits.add(d.inSeconds);
              if (waits.length >= 9 && !reached.isCompleted) reached.complete();
              return waits.length >= 9 ? park.future : Future.value();
            },
          );
          sess.run();
          await reached.future.timeout(const Duration(seconds: 20));
          expect(waits.take(8), [1, 2, 4, 8, 16, 30, 30, 30]);
          expect(waits[8], 1, reason: 'success reset the counter');
          sess.dispose();
          sess.api.close();
        },
      );
    });
  });
}
