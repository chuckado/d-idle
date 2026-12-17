// The Characters section against ui/tools/replay.py (the fixture viewer's stateful desk), over real loopback HTTP:
// scenario ok (create, switch, delete, restore change the list) and scenario refuse (the 409 words show verbatim).
// Card uicharsui box 2; the replay desk answers like internal/watch/charactersapi.go (U: the words are copied, not generated).
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/live/live_api.dart';
import 'package:didle_ui/panels/characters.dart';
import 'package:didle_ui/panels/section_bits.dart';
import 'package:didle_ui/state/panel_models.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

const tok = 'test-token';

Future<(Process, String)> replay(String scenario) async {
  final probe = await ServerSocket.bind('127.0.0.1', 0);
  final port = probe.port;
  await probe.close();
  final p = await Process.start('python3', [
    '-I',
    'tools/replay.py',
    'test/fixtures',
    '$port',
    '--scenario',
    scenario,
    '--token',
    tok,
  ]);
  p.stdout.drain<void>();
  p.stderr.drain<void>();
  final base = 'http://127.0.0.1:$port';
  for (var i = 0; i < 100; i++) {
    try {
      final c = HttpClient();
      final r = await (await c.getUrl(Uri.parse('$base/api/characters')))
          .close(); // 401 still means up
      await r.drain<void>();
      c.close();
      return (p, base);
    } catch (_) {
      await Future<void>.delayed(const Duration(milliseconds: 50));
    }
  }
  p.kill();
  throw StateError('replay.py did not start');
}

Finder btn(String label) => find.byWidgetPredicate(
  (w) => w is PanelButton && (w.semanticLabel ?? w.label) == label,
);

// Real IO inside a widget test: pump while the loopback answers.
Future<void> settle(WidgetTester t) async {
  for (var i = 0; i < 20; i++) {
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 40)),
    );
    await t.pump();
  }
}

void main() {
  test('replay.py reads a chunked and a Content-Length POST body', () async {
    HttpOverrides.global = null;
    final (p, base) = await replay('ok');
    addTearDown(p.kill);
    Future<String> post(bool chunked) async {
      final c = HttpClient();
      try {
        final bytes = utf8.encode(
          jsonEncode({
            'name': chunked ? 'Chunky' : 'Lengthy',
            'class': 'sorceress',
          }),
        );
        final rq = await c.postUrl(Uri.parse('$base/api/characters'));
        rq.headers.contentType = ContentType.json;
        rq.headers.set('Authorization', 'Bearer $tok');
        if (chunked) {
          rq.headers.chunkedTransferEncoding = true;
        } else {
          rq.contentLength = bytes.length;
        }
        rq.add(bytes);
        final rs = await rq.close();
        return utf8.decoder.bind(rs).join();
      } finally {
        c.close();
      }
    }

    // An empty body would answer 400 bad_name; a decoded one creates the character.
    for (final chunked in [false, true]) {
      final text = await post(chunked);
      expect(
        text,
        contains('watch.characters.result/1'),
        reason: 'chunked=$chunked: $text',
      );
    }
  });

  for (final scenario in ['ok', 'refuse']) {
    group('replay.py scenario $scenario', () {
      late Process proc;
      late ApiClient api;
      late CharactersReadModel model;

      Future<void> boot(WidgetTester tester) async {
        tester.view.physicalSize = const Size(900, 3000);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        HttpOverrides.global = null;
        late String base;
        await tester.runAsync(
          () async => (proc, base) = await replay(scenario),
        );
        addTearDown(() => proc.kill());
        api = ApiClient(base, token: tok);
        addTearDown(api.close);
        final live = HttpLiveApi(api, answerAddr: base);
        addTearDown(
          live.close,
        ); // its keep-alive socket holds a 15 s idle timer
        model =
            charactersModel(api, null, actions: live) as CharactersReadModel;
        await tester.pumpWidget(
          TokenScope(
            tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
            child: Directionality(
              textDirection: TextDirection.ltr,
              child: CharactersPanel(model: model),
            ),
          ),
        );
        await tester.runAsync(model.load);
        await settle(tester);
        if (scenario == 'refuse') {
          // Under refuse the desk says caps false with a why note and offers no buttons. A bot that sends no caps (an older one)
          // gets every verb offered and refuses in its own words, which is the path this test drives.
          final j = Map<String, dynamic>.from(
            await tester.runAsync(() => api.getJson('/api/characters')) as Map,
          );
          expect(
            find.text((j['caps'] as Map)['why'] as String),
            findsOneWidget,
          );
          j.remove('caps');
          model.seed(CharactersView(j));
          await settle(tester);
        }
        await settle(tester);
      }

      if (scenario == 'ok') {
        testWidgets('switch, delete, restore and create change the list', (
          tester,
        ) async {
          await boot(tester);
          expect(model.view!.active, 'Holy');
          await tester.tap(btn('Switch to Zapp'));
          await settle(tester);
          expect(model.view!.active, 'Zapp');
          expect(btn('Switch to Zapp'), findsNothing);
          expect(btn('Switch to Holy'), findsOneWidget);

          await tester.tap(btn('Delete Arrow'));
          await tester.pump();
          await tester.tap(btn('Yes, delete Arrow'));
          await settle(tester);
          expect(btn('Switch to Arrow'), findsNothing);
          expect(btn('Restore Arrow'), findsOneWidget);

          await tester.tap(btn('Restore Arrow'));
          await settle(tester);
          expect(btn('Switch to Arrow'), findsOneWidget);
          expect(btn('Restore Arrow'), findsNothing);

          await tester.enterText(
            find.byKey(const ValueKey('new-name')),
            'Bolt',
          );
          await tester.tap(btn('Class Sorceress'));
          await settle(tester);
          await tester.tap(btn('Create the character'));
          await settle(tester);
          expect(model.view!.active, 'Bolt');
          expect(find.textContaining('Bolt'), findsWidgets);
        });
      } else {
        testWidgets('the 409 words show verbatim', (tester) async {
          await boot(tester);
          // The words the bot sends, read from the replay itself so the test cannot drift from it.
          late String want;
          await tester.runAsync(() async {
            final c = HttpClient();
            final rq = await c.postUrl(
              Uri.parse('${api.base}/api/characters/switch'),
            );
            rq.headers.contentType = ContentType.json;
            rq.headers.set('Authorization', 'Bearer $tok');
            rq.write(jsonEncode({'name': 'Zapp'}));
            final rs = await rq.close();
            expect(rs.statusCode, 409);
            final j = jsonDecode(await utf8.decoder.bind(rs).join()) as Map;
            expect(j['code'], 'measured_run');
            want = j['error'] as String;
            c.close();
          });
          expect(want, isNotEmpty);
          await tester.tap(btn('Switch to Zapp'));
          await settle(tester);
          expect(find.text(want), findsOneWidget);
          expect(model.view!.active, 'Holy');
        });
      }
    });
  }
}
