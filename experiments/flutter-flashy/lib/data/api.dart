// Read-only client of the bot's local watch API (docs/research/native-client-api-inventory-2026-12-10.md section 1):
// GET /api/hero, GET /api/vault, and the SSE stream GET /api/events (a bare "change" ping, then we re-fetch).
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'fixture.dart';

const apiBase = String.fromEnvironment(
  'API',
  defaultValue: 'http://127.0.0.1:18941',
);

class Api {
  Api(this.base);
  final String base;
  final _http = HttpClient()..connectionTimeout = const Duration(seconds: 3);

  Future<Map<String, dynamic>> getJson(String path) async {
    final rq = await _http.getUrl(Uri.parse('$base$path'));
    final rs = await rq.close();
    final body = await rs.transform(utf8.decoder).join();
    if (rs.statusCode != 200)
      throw HttpException('GET $path: ${rs.statusCode}');
    return jsonDecode(body) as Map<String, dynamic>;
  }

  /// The slice's text (quests, orders, log, tooltip) is not served by the fixture API: it stays the bake-off fixture.
  /// The hero and the vault grid come from the real endpoints.
  Future<Fixture> load(Fixture base) async {
    final hero = await getJson('/api/hero');
    final vault = await getJson('/api/vault?limit=200');
    return base.withLive(hero, vault);
  }

  /// Calls [onEvent] with the name of every SSE `change` and `level` event; reconnects after 2 s (the server sends `retry: 2000`).
  Future<void> watch(void Function(String name) onEvent) async {
    while (true) {
      try {
        final rq = await _http.getUrl(Uri.parse('$base/api/events'));
        rq.headers.set('Accept', 'text/event-stream');
        final rs = await rq.close();
        String ev = '';
        await for (final line
            in rs.transform(utf8.decoder).transform(const LineSplitter())) {
          if (line.startsWith('event:')) ev = line.substring(6).trim();
          if (line.isEmpty) {
            if (ev == 'change' || ev == 'level') onEvent(ev);
            ev = '';
          }
        }
      } catch (_) {}
      await Future<void>.delayed(const Duration(seconds: 2));
    }
  }
}
