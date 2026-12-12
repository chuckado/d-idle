// Read-only client of the bot's local watch API (the same routes the web UI calls). Loopback only.
import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

final apiBase = Platform.environment['D2_API'] ?? 'http://127.0.0.1:18962';

class Api {
  Api(this.base);
  final String base;
  final _http = HttpClient()..connectionTimeout = const Duration(seconds: 3);

  Future<Map<String, dynamic>> getJson(String path) async {
    final rs = await (await _http.getUrl(Uri.parse('$base$path'))).close();
    final body = await rs.transform(utf8.decoder).join();
    if (rs.statusCode != 200) throw HttpException('GET $path: ${rs.statusCode}');
    return jsonDecode(body) as Map<String, dynamic>;
  }

  Future<Uint8List> getBytes(String path) async {
    final rs = await (await _http.getUrl(Uri.parse('$base$path'))).close();
    final b = BytesBuilder(copy: false);
    await for (final c in rs) {
      b.add(c);
    }
    if (rs.statusCode != 200) throw HttpException('GET $path: ${rs.statusCode}');
    return b.takeBytes();
  }

  /// Calls [onEvent] for every SSE `change`; reconnects after 2 s (the server sends `retry: 2000`).
  Future<void> watch(void Function() onEvent) async {
    while (true) {
      try {
        final rq = await _http.getUrl(Uri.parse('$base/api/events'));
        rq.headers.set('Accept', 'text/event-stream');
        final rs = await rq.close();
        var ev = '';
        await for (final line in rs.transform(utf8.decoder).transform(const LineSplitter())) {
          if (line.startsWith('event:')) ev = line.substring(6).trim();
          if (line.isEmpty) {
            if (ev == 'change') onEvent();
            ev = '';
          }
        }
      } catch (_) {}
      await Future<void>.delayed(const Duration(seconds: 2));
    }
  }
}
