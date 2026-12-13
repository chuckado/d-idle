// Every POST (Needs-you rows through post, buttons through send) goes to the answer listener, never the viewer.
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/live/live_api.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  late HttpServer view, answer;
  final viewSeen = <String>[], answerSeen = <String>[];
  late String config;

  setUp(() async {
    viewSeen.clear();
    answerSeen.clear();
    answer = await HttpServer.bind('127.0.0.1', 0);
    answer.listen((rq) async {
      answerSeen.add('${rq.method} ${rq.uri.path}');
      rq.response.headers.contentType = ContentType.json;
      rq.response.write('{"ok":true}');
      await rq.response.close();
    });
    view = await HttpServer.bind('127.0.0.1', 0);
    view.listen((rq) async {
      viewSeen.add('${rq.method} ${rq.uri.path}');
      if (rq.uri.path == '/api/config') rq.response.write(config);
      await rq.response.close();
    });
  });
  tearDown(() async {
    await view.close(force: true);
    await answer.close(force: true);
  });

  HttpLiveApi make() => HttpLiveApi(
    ApiClient('http://127.0.0.1:${view.port}', token: 'tok'),
    answerAddr: '',
  );

  test('send uses the advertised answerPort', () async {
    config = '{"answerPort":${answer.port}}';
    final r = await make().send('/api/quests/x/start', {'chunk': 'c'});
    expect(r.ok, isTrue);
    expect(answerSeen, ['POST /api/quests/x/start']);
    expect(viewSeen, ['GET /api/config']);
  });

  test('send prefers answerBase over answerPort', () async {
    config = '{"answerBase":"http://127.0.0.1:${answer.port}/","answerPort":1}';
    await make().send('/api/pause', {'on': true});
    expect(answerSeen, ['POST /api/pause']);
  });

  test('an unknown answer address never posts to the viewer', () async {
    config = '{}';
    final a = make();
    final r = await a.send('/api/pause', {'on': true});
    expect(r.ok, isFalse);
    expect(r.line('Pause'), contains('not known'));
    expect(viewSeen.where((s) => s.startsWith('POST')), isEmpty);
  });
}
