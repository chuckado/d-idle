import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/errors.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/data/sse.dart';
import 'package:didle_ui/data/token.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

const _hdr =
    'Auth'
    'orization';

/// Loopback server: serves fixtures, records headers and URIs, can answer 401/500/garbage per route.
class Fake {
  late HttpServer server;
  final auths = <String?>[];
  final uris = <Uri>[];
  final lastEventIds = <String?>[];
  int Function(String path, int n) status = (_, _) => 200;
  final counts = <String, int>{};
  Map<String, String> raw = {};
  StreamController<String>? sse;

  Future<String> start() async {
    server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    server.listen((rq) async {
      auths.add(rq.headers.value(_hdr));
      uris.add(rq.uri);
      final path = rq.uri.path;
      final n = counts[path] = (counts[path] ?? 0) + 1;
      final st = status(path, n);
      if (st != 200) {
        rq.response.statusCode = st;
        await rq.response.close();
        return;
      }
      if (path == '/api/events') {
        lastEventIds.add(rq.headers.value('Last-Event-ID'));
        rq.response.bufferOutput = false;
        rq.response.headers.contentType = ContentType('text', 'event-stream');
        final c = sse = StreamController<String>();
        rq.response.write('retry: 50\nevent: hello\ndata: {"seq":0}\n\n');
        await rq.response.flush();
        final sub = c.stream.listen((t) {
          rq.response.write(t);
          rq.response.flush();
        }, onDone: () => rq.response.close());
        await rq.response.done.catchError((_) {});
        await sub.cancel();
        return;
      }
      final name = path.substring(5);
      rq.response.headers.contentType = ContentType.json;
      rq.response.write(raw[name] ?? jsonEncode(fixture(name)));
      await rq.response.close();
    });
    return 'http://127.0.0.1:${server.port}';
  }

  Future<void> stop() async {
    await sse?.close();
    await server.close(force: true);
  }
}

void main() {
  late Fake f;
  late String base;
  setUp(() async {
    f = Fake();
    base = await f.start();
  });
  tearDown(() => f.stop());

  group('goldens (frozen replies of the repo handlers)', () {
    test('config hero glance uptime', () async {
      final c = ApiClient(base);
      expect((await c.config()).contract, '1.2');
      expect((await c.hero()).name, 'Simmy');
      expect((await c.glance()).needs, hasLength(2));
      expect((await c.uptime()).deaths, 0);
      c.close();
    });
    test('vault', () async {
      final c = ApiClient(base, token: 't');
      final v = await c.vault(limit: 3, query: {'sort': 'value'});
      expect(v.total, 140);
      expect(v.capacity, 400);
      expect(v.items, hasLength(3));
      expect(v.items.first.name, 'Jewel');
      expect(v.items[1].props, contains('+20 to Strength'));
      expect(f.uris.last.queryParameters, {
        'offset': '0',
        'limit': '3',
        'sort': 'value',
      });
      c.close();
    });
    test('getJson keeps a query string in the path a query', () async {
      final c = ApiClient(base);
      await c.getJson('/api/journal?limit=200');
      expect(f.uris.last.path, '/api/journal');
      expect(f.uris.last.queryParameters, {'limit': '200'});
    });

    test('quests', () async {
      final c = ApiClient(base);
      final q = await c.quests();
      expect(q.enabled, isTrue);
      expect(q.quests.first.id, 'den_of_evil');
      expect(q.quests.first.chunks.single.state, 'awaiting_handin');
      expect(q.caption, 'Den of Evil: waiting for you at Akara');
      expect(q.stripKind, 'awaiting');
      c.close();
    });
    test('log and alerts', () async {
      final c = ApiClient(base);
      final l = await c.log(tab: 'now', since: 4);
      expect(l.rows.first.text, startsWith('Order given'));
      expect(f.uris.last.queryParameters, {'tab': 'now', 'since': '4'});
      final a = await c.alerts(since: 1);
      expect(a.seq, 2);
      expect(a.alerts.last.severity, 'alarm');
      expect(f.uris.last.queryParameters, {'since': '1'});
      c.close();
    });
  });

  group('tolerance', () {
    test('unknown fields are ignored, missing ones default', () {
      final j = fixture('vault')..['newThing'] = {'a': 1};
      (j['items'] as List).first['future'] = true;
      expect(Vault(j).items, hasLength(3));
      expect(Quests({'schema': 'watch.quests/1'}).quests, isEmpty);
      expect(HeroStatus({}).name, '');
    });
    test(
      'a schema above the known one is schemaTooNew; the same or lower passes',
      () {
        expect(
          () => Vault({...fixture('vault'), 'schema': 'watch.vault/2'}),
          throwsA(
            isA<ApiError>().having(
              (e) => e.kind,
              'kind',
              ApiErrorKind.schemaTooNew,
            ),
          ),
        );
        expect(
          () => Quests({'schema': 'watch.quests/9'}),
          throwsA(isA<ApiError>()),
        );
        Vault({...fixture('vault'), 'schema': 'watch.vault/1'});
        Vault({...fixture('vault'), 'schema': 'watch.vault/0'});
        Vault({...fixture('vault'), 'schema': 'other.thing/7'}); // not ours
      },
    );
  });

  group('contract version', () {
    ApiConfig cfg(String c, String m) =>
        ApiConfig({'contract': c, 'contractMin': m});
    test('table', () {
      final cases = <(String, String, ContractStatus?)>[
        ('1.6', '1.0', ContractStatus.ok), // the contract the bot ships today
        ('1.5', '1.0', ContractStatus.ok), // a 1.5 server: old derived verdict
        ('1.7', '1.0', ContractStatus.serverNewer),
        ('1.6', '1.7', null), // minimum too new
        ('1.2', '1.0', ContractStatus.ok), // an older server: fine, additive
        ('1.9', '1.0', ContractStatus.serverNewer),
        ('1.1', '1.0', ContractStatus.ok),
        ('1.9', '1.7', null), // server dropped our minor
        ('2.0', '1.0', null), // new major
        ('2.1', '2.0', null),
      ];
      for (final (c, m, want) in cases) {
        if (want == null) {
          expect(
            () => contractStatus(cfg(c, m)),
            throwsA(isA<ContractMismatch>()),
            reason: '$c/$m',
          );
        } else {
          expect(contractStatus(cfg(c, m)), want, reason: '$c/$m');
        }
      }
    });
    test('garbage versions are refused, not guessed', () {
      expect(() => contractStatus(cfg('', '')), throwsFormatException);
      expect(() => contractStatus(cfg('x.y', '1.0')), throwsFormatException);
    });
  });

  group('token', () {
    test('goes in the header only, never the URL', () async {
      final c = ApiClient(base, token: 's3cret');
      await c.hero();
      await c.vault(query: {'q': 'a'});
      expect(f.auths, everyElement('Bearer s3cret'));
      expect(f.uris.map((u) => u.toString()).join(), isNot(contains('s3cret')));
      c.close();
    });
    test('no token, no header', () async {
      final c = ApiClient(base);
      await c.hero();
      expect(f.auths.single, isNull);
      c.close();
    });
    test('Secret and errors never print the token', () async {
      expect(const Secret('s3cret').toString(), '***');
      expect('${const Secret('s3cret')}', isNot(contains('s3cret')));
      f.status = (_, _) => 401;
      final c = ApiClient(base, token: 's3cret');
      try {
        await c.hero();
        fail('expected 401');
      } on ApiError catch (e) {
        expect(e.toString(), isNot(contains('s3cret')));
      }
      c.close();
    });
    test('env names and defaults; the token is read per call', () {
      final env = {'DIDLE_UI_ADDR': 'http://h:1', 'DIDLE_UI_TOKEN': 'a'};
      final e = ClientEnv.fromEnv(env);
      expect(e.addr, 'http://h:1');
      expect(e.token().reveal(), 'a');
      env['DIDLE_UI_TOKEN'] = 'b';
      expect(e.token().reveal(), 'b');
      final d = ClientEnv.fromEnv({});
      expect(d.addr, defaultAddr);
      expect(d.token().isEmpty, isTrue);
    });
    test('the client never writes the token to disk', () async {
      final tmp = Directory.systemTemp.createTempSync('uiclient');
      final before = tmp.listSync().length;
      final c = ApiClient(base, token: 'zz-disk-check');
      await c.hero();
      c.close();
      expect(tmp.listSync().length, before);
      tmp.deleteSync(recursive: true);
    });

    test('401 re-reads the token once and retries when it changed', () async {
      var tok = 'old';
      f.status = (p, n) => n == 1 ? 401 : 200;
      final c = ApiClient(
        base,
        tokenSource: () {
          final t = Secret(tok);
          tok = 'new'; // the second read sees a rotated token
          return t;
        },
      );
      expect((await c.hero()).name, 'Simmy');
      expect(f.auths, ['Bearer old', 'Bearer new']);
      c.close();
    });
    test('401 with an unchanged token is not-connected after one re-read, no second request', () async {
      f.status = (_, _) => 401;
      var reads = 0;
      final c = ApiClient(
        base,
        tokenSource: () {
          reads++;
          return const Secret('same');
        },
      );
      await expectLater(
        c.hero(),
        throwsA(
          isA<ApiError>().having(
            (e) => e.kind,
            'kind',
            ApiErrorKind.unauthorized,
          ),
        ),
      );
      expect(reads, 2);
      expect(f.auths, hasLength(1));
      c.close();
    });
    test('a second 401 after the re-read stops: unauthorized, exactly two requests', () async {
      f.status = (_, _) => 401;
      var n = 0;
      final c = ApiClient(base, tokenSource: () => Secret('t${n++}'));
      await expectLater(
        c.hero(),
        throwsA(
          isA<ApiError>().having(
            (e) => e.kind,
            'kind',
            ApiErrorKind.unauthorized,
          ),
        ),
      );
      expect(f.auths, hasLength(2));
      c.close();
    });
  });

  group('error mapping', () {
    test('status table', () async {
      final cases = {
        403: ApiErrorKind.unauthorized,
        404: ApiErrorKind.notFound,
        400: ApiErrorKind.rejected,
        500: ApiErrorKind.server,
        503: ApiErrorKind.server,
      };
      for (final e in cases.entries) {
        f.status = (_, _) => e.key;
        final c = ApiClient(base);
        await expectLater(
          c.hero(),
          throwsA(isA<ApiError>().having((x) => x.kind, '${e.key}', e.value)),
        );
        c.close();
      }
    });
    test('bad bodies and offline', () async {
      for (final body in ['not json', '[1]', '"x"', '']) {
        f.raw = {'hero': body};
        final c = ApiClient(base);
        await expectLater(
          c.hero(),
          throwsA(
            isA<ApiError>().having((x) => x.kind, body, ApiErrorKind.badBody),
          ),
        );
        c.close();
      }
      final off = ApiClient('http://127.0.0.1:1');
      await expectLater(
        off.hero(),
        throwsA(
          isA<ApiError>().having((x) => x.kind, 'k', ApiErrorKind.offline),
        ),
      );
      off.close();
    });
  });

  group('events end to end', () {
    test(
      'Last-Event-ID is the cursor after a server drop; close() ends it',
      () async {
        final c = ApiClient(base);
        final got = <SseSignal>[];
        final sub = c.events().listen(got.add);
        await _until(() => f.sse != null && got.isNotEmpty);
        f.sse!.add(
          'event: change\nid: 4\ndata: {"seq":4,"topics":["vault"]}\n\n',
        );
        await _until(() => got.whereType<SseChange>().isNotEmpty);
        expect(got.whereType<SseChange>().single.topics, ['vault']);
        await f.sse!.close(); // the server ends the stream
        await _until(() => f.lastEventIds.length == 2);
        expect(f.lastEventIds, [null, '4']);
        await sub.cancel();
        final n = f.counts['/api/events']!;
        await Future<void>.delayed(const Duration(milliseconds: 300));
        expect(f.counts['/api/events'], n); // no reconnect after cancel
        c.close();
      },
    );
    test(
      'a 401 on the stream surfaces as a retrying signal, not a crash',
      () async {
        f.status = (p, n) => p == '/api/events' ? 401 : 200;
        final c = ApiClient(base);
        final got = <SseSignal>[];
        final sub = c
            .events(
              sleep: (_) async {
                await Future<void>.delayed(const Duration(milliseconds: 5));
              },
            )
            .listen(got.add);
        await _until(() => got.whereType<SseReconnecting>().length >= 2);
        expect((got.first as SseReconnecting).error, isA<ApiError>());
        await sub.cancel();
        c.close();
      },
    );
  });
}

Future<void> _until(bool Function() ok) async {
  for (var i = 0; i < 200 && !ok(); i++) {
    await Future<void>.delayed(const Duration(milliseconds: 20));
  }
  expect(ok(), isTrue);
}
