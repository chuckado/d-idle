import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/errors.dart';
import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/live/live_api.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'live_support.dart';

Future<void> settle() => Future<void>.delayed(const Duration(milliseconds: 20));

LogPage page(int seq, List<String> ids) => LogPage({
  'seq': seq,
  'rows': [
    for (final i in ids) {'id': i, 'text': 't$i'},
  ],
});

void main() {
  group('models from the frozen replies', () {
    test('quest strip words come from strip and running steps', () {
      final b = QuestBoard(fixture('quests_running'));
      expect(b.enabled, isTrue);
      expect(b.strip!.quest, 'Den of Evil');
      expect(b.strip!.stepNo, 2);
      expect(b.strip!.stepCount, 4);
      expect(b.steps.map((s) => s.state), ['done', 'now', 'todo', 'todo']);
      expect(b.offerTitle, "Sisters' Burial Grounds");
    });

    test('needs keep the server action rows verbatim', () {
      final n = NeedRow(
        (fixture('glance')['needs'] as List).first as Map<String, dynamic>,
      );
      expect(n.actions.single.post, '/api/repair');
      expect(n.actions.single.body, {'why': 'gear'});
    });
  });

  group('feed cursor', () {
    test('first load keeps everything, later loads only add new ids', () {
      final a = LiveViewModel.mergeFeed(const [], page(3, ['c', 'b', 'a']), 0);
      expect(a.map((r) => r.id), ['c', 'b', 'a']);
      final b = LiveViewModel.mergeFeed(a, page(5, ['e', 'd']), 3);
      expect(b.map((r) => r.id), ['e', 'd', 'c', 'b', 'a']);
      final dup = LiveViewModel.mergeFeed(b, page(5, ['e']), 5);
      expect(dup.map((r) => r.id), ['e', 'd', 'c', 'b', 'a']);
    });

    test('a seq below the cursor means the engine restarted: start over', () {
      final old = LiveViewModel.mergeFeed(const [], page(9, ['z', 'y']), 0);
      final r = LiveViewModel.mergeFeed(old, page(2, ['b', 'a']), 9);
      expect(r.map((x) => x.id), ['b', 'a']);
    });

    test('the list is capped', () {
      final ids = [for (var i = 0; i < 60; i++) 'r$i'];
      expect(
        LiveViewModel.mergeFeed(const [], page(60, ids), 0),
        hasLength(feedKeep),
      );
    });
  });

  group('view model', () {
    test('status follows the link and the hero', () async {
      final base = TestBase();
      final vm = LiveViewModel(base, FakeLiveApi());
      expect(vm.status, LiveStatus.loading);
      base.load();
      await settle();
      expect(vm.status, LiveStatus.ready);
      expect(vm.board!.strip!.quest, 'Den of Evil');
      expect(vm.feed, isNotEmpty);
      expect(vm.needs, hasLength(2));
      base.set(LinkState.offline, err: 'gone');
      expect(vm.status, LiveStatus.disconnected);
      expect(vm.stale, isTrue);
      base.set(LinkState.contractMismatch, err: 'old');
      expect(vm.status, LiveStatus.error);
    });

    test('a reconnect drops the cursor and reloads (SSE gap)', () async {
      final base = TestBase();
      final api = FakeLiveApi(logSeq: 7);
      final vm = LiveViewModel(base, api);
      base.load();
      await settle();
      expect(vm.cursor, 7);
      base.set(LinkState.offline, err: 'x');
      base.set(LinkState.ok);
      await settle();
      expect(api.logSince, [0, 0]); // the second load did not ask "since 7"
    });

    test('a failing quest read shows an error, the rest still loads', () async {
      final base = TestBase();
      final api = FakeLiveApi()..questsFail = true;
      final vm = LiveViewModel(base, api);
      base.load();
      await settle();
      expect(vm.boardError, contains('quests down'));
      expect(vm.feed, isNotEmpty);
    });

    test('a press without the token posts nothing', () async {
      final base = TestBase();
      final api = FakeLiveApi(token: false);
      final vm = LiveViewModel(base, api);
      base.load();
      await settle();
      await vm.press(vm.needs.first.actions.first);
      expect(api.posted, isEmpty);
      expect(vm.actionMsg, contains('token'));
    });

    test('nothing posts by itself; a press posts the row once', () async {
      final base = TestBase();
      final api = FakeLiveApi();
      final vm = LiveViewModel(base, api);
      base.load();
      await settle();
      expect(api.posted, isEmpty);
      final v = vm.needs.first.actions.first;
      await vm.press(v);
      expect(api.posted.single, same(v));
    });
  });

  group('HttpLiveApi on the wire', () {
    late HttpServer srv;
    final seen = <Map<String, Object?>>[];
    int status = 200;

    setUp(() async {
      seen.clear();
      status = 200;
      srv = await HttpServer.bind('127.0.0.1', 0);
      srv.listen((rq) async {
        seen.add({
          'method': rq.method,
          'path': rq.uri.toString(),
          'auth': rq.headers.value(
            'Auth'
            'orization',
          ),
          'ctype': rq.headers.contentType?.mimeType,
          'body': await utf8.decoder.bind(rq).join(),
        });
        rq.response.statusCode = status;
        await rq.response.close();
      });
    });
    tearDown(() => srv.close(force: true));

    HttpLiveApi api(String token) => HttpLiveApi(
      ApiClient('http://127.0.0.1:${srv.port}', token: token),
      answerAddr: 'http://127.0.0.1:${srv.port}',
    );

    test('the body is the row body, the route is the row route', () async {
      await api('tok').post(
        Verb({
          'label': 'x',
          'post': '/api/repair',
          'body': {'why': 'gear'},
        }),
      );
      expect(seen.single['method'], 'POST');
      expect(seen.single['path'], '/api/repair');
      expect(seen.single['body'], '{"why":"gear"}');
      expect(seen.single['ctype'], 'application/json');
      expect(seen.single['auth'], '${'Bearer'} tok');
    });

    test('posts go to the answer port the server advertises', () async {
      final view = await HttpServer.bind('127.0.0.1', 0);
      addTearDown(() => view.close(force: true));
      final viewSeen = <String>[];
      view.listen((rq) async {
        viewSeen.add('${rq.method} ${rq.uri}');
        rq.response.statusCode = 200;
        if (rq.uri.path == '/api/config') {
          rq.response.write('{"answerPort":${srv.port}}');
        }
        await rq.response.close();
      });
      final a = HttpLiveApi(
        ApiClient('http://127.0.0.1:${view.port}', token: 'tok'),
        answerAddr: '',
      );
      await a.post(Verb({'label': 'x', 'post': '/api/answer'}));
      await a.post(Verb({'label': 'x', 'post': '/api/orders'}));
      expect(viewSeen, ['GET /api/config']);
      expect(seen.map((e) => e['path']), ['/api/answer', '/api/orders']);
    });

    test('the answer address override wins over the server', () async {
      final view = await HttpServer.bind('127.0.0.1', 0);
      addTearDown(() => view.close(force: true));
      var viewHits = 0;
      view.listen((rq) async {
        viewHits++;
        await rq.response.close();
      });
      final a = HttpLiveApi(
        ApiClient('http://127.0.0.1:${view.port}', token: 'tok'),
        answerAddr: 'http://127.0.0.1:${srv.port}/',
      );
      await a.post(Verb({'label': 'x', 'post': '/api/confirm'}));
      expect(viewHits, 0);
      expect(seen.single['path'], '/api/confirm');
    });

    test('a row without a body sends none', () async {
      await api('tok').post(Verb({'label': 'x', 'post': '/api/journey/hold'}));
      expect(seen.single['body'], '');
    });

    test('a refusal throws PostRefused', () async {
      status = 401;
      expect(
        api('bad').post(Verb({'label': 'x', 'post': '/api/orders'})),
        throwsA(isA<PostRefused>()),
      );
    });

    test('the feed asks since the cursor', () async {
      status = 200;
      try {
        await api('').log('now', since: 12);
      } catch (_) {}
      expect(seen.single['path'], '/api/log?tab=now&since=12');
    });
  });

  test('the offline card repeats the token advice for a wrong token', () {
    expect(
      LivePanel.offlineLine(ApiErrorKind.unauthorized, 'http://x', true),
      contains('refused the access token'),
    );
    expect(
      LivePanel.offlineLine(ApiErrorKind.offline, 'http://x', true),
      'Bot not reachable. Retrying...',
    );
  });

  test('action errors read as words, not status codes', () {
    expect(ActionReply(404).line('Sell'), isNot(contains('404')));
    expect(ActionReply(405).line('Sell'), contains('does not know'));
    expect(ActionReply(500).line('Sell'), isNot(contains('500')));
  });
}
