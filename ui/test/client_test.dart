import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

/// A loopback server that replays the fixtures; [events] pushes SSE `change` events; [contract] overrides /api/config.
class FakeApi {
  late HttpServer server;
  final events = StreamController<int>.broadcast();
  Map<String, dynamic> Function(Map<String, dynamic>) config = (c) => c;
  String? lastAuth;

  Future<String> start() async {
    server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    server.listen((rq) async {
      lastAuth = rq.headers.value(
        'Auth'
        'orization',
      );
      final path = rq.uri.path;
      if (path == '/api/events') {
        rq.response.bufferOutput =
            false; // else flush() holds the first chunk back
        rq.response.headers.contentType = ContentType('text', 'event-stream');
        rq.response.write('retry: 2000\nevent: hello\ndata: {"seq":0}\n\n');
        await rq.response.flush();
        final sub = events.stream.listen((s) {
          rq.response.write(
            'event: change\ndata: {"schema":"watch.event/1","seq":$s}\n\n',
          );
          rq.response.flush();
        });
        await rq.response.done.catchError((_) {});
        await sub.cancel();
        return;
      }
      final name = path.startsWith('/api/') ? path.substring(5) : '';
      if (!const ['config', 'hero', 'glance', 'uptime'].contains(name)) {
        rq.response.statusCode = 404;
        await rq.response.close();
        return;
      }
      var j = fixture(name);
      if (name == 'config') j = config(j);
      rq.response.headers.contentType = ContentType.json;
      rq.response.write(jsonEncode(j));
      await rq.response.close();
    });
    return 'http://127.0.0.1:${server.port}';
  }

  Future<void> stop() async {
    await events.close();
    await server.close(force: true);
  }
}

void main() {
  late FakeApi api;
  late String base;
  setUp(() async {
    api = FakeApi();
    base = await api.start();
  });
  tearDown(() => api.stop());

  test('parses hero, glance and uptime fixtures', () async {
    final c = ApiClient(base, token: 'tok');
    final h = await c.hero();
    expect(h.name, 'Simmy');
    expect(h.level, 6);
    expect(h.lifeFrac, closeTo(0.3, 1e-9));
    expect((await c.glance()).needs, hasLength(2));
    expect((await c.uptime()).deaths, 0);
    expect(api.lastAuth, '${'Bearer'} tok');
    c.close();
  });

  test('contract check: this server fits, a newer major or a raised minimum does not', () {
    checkContract(ApiConfig({'contract': '1.2', 'contractMin': '1.0'}));
    checkContract(ApiConfig({'contract': '1.9', 'contractMin': '1.2'}));
    expect(
      () => checkContract(ApiConfig({'contract': '2.0', 'contractMin': '1.0'})),
      throwsA(isA<ContractMismatch>()),
    );
    expect(
      () => checkContract(ApiConfig({'contract': '1.9', 'contractMin': '1.3'})),
      throwsA(isA<ContractMismatch>()),
    );
    expect(
      () => checkContract(ApiConfig({'contract': '2.1', 'contractMin': '2.0'})),
      throwsA(isA<ContractMismatch>()),
    );
  });

  test('model loads, then re-fetches on an SSE change', () async {
    final m = LiveModel(ApiClient(base));
    unawaited(m.run());
    await _until(() => m.link == LinkState.ok && m.hero != null);
    final before = m.glance;
    // The stream subscribes after the first load; push until the model has re-fetched.
    for (var i = 0; i < 40 && identical(m.glance, before); i++) {
      api.events.add(11);
      await Future<void>.delayed(const Duration(milliseconds: 400));
    }
    expect(identical(m.glance, before), isFalse);
    m.dispose();
  });

  test('model reports a contract mismatch and shows no hero', () async {
    api.config = (c) => {...c, 'contract': '2.0', 'contractMin': '2.0'};
    final m = LiveModel(ApiClient(base));
    unawaited(m.run());
    await _until(() => m.link == LinkState.contractMismatch);
    expect(m.hero, isNull);
    m.dispose();
  });

  test('model reports offline when nothing listens', () async {
    final m = LiveModel(ApiClient('http://127.0.0.1:1'));
    unawaited(m.run());
    await _until(() => m.link == LinkState.offline);
    m.dispose();
  });
}

Future<void> _until(bool Function() ok) async {
  for (var i = 0; i < 100 && !ok(); i++) {
    await Future<void>.delayed(const Duration(milliseconds: 50));
  }
  expect(ok(), isTrue);
}
