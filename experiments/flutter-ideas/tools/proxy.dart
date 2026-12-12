// Spike helper (lab Mac only): puts the pieces the fixture viewer lacks in front of it, in the real wire formats.
//   /api/events      SSE: retry, hello, then a `change` every PERIOD seconds (like internal/watch http_view.go)
//   /stream          multipart/x-mixed-replace MJPEG, `?fps=N` (1..30) like internal/watch/video.go; frames are the JPEGs in FRAMES
//   /shot.jpg        one frame
//   /watch/art/*, /api/art, /ideas/invfile   the bot's own art route, served from a game install on another host (tunnel on ART_UP)
//                    ART_UP unset: the fixture viewer's placeholder art (not game art) is used instead
//   everything else  forwarded to the fixture viewer (`uishots serve`) on UP
// usage: dart run tools/proxy.dart PORT   env: UP (http://127.0.0.1:18961), ART_UP, FRAMES (dir), PERIOD (2)
import 'dart:async';
import 'dart:convert';
import 'dart:io';

Future<void> main(List<String> args) async {
  final env = Platform.environment;
  final port = int.parse(args.isNotEmpty ? args[0] : '18962');
  final up = env['UP'] ?? 'http://127.0.0.1:18961';
  final artUp = env['ART_UP'];
  final period = Duration(milliseconds: (double.parse(env['PERIOD'] ?? '2') * 1000).round());
  final dir = Directory(env['FRAMES'] ?? 'frames');
  final frames = [for (final f in dir.listSync().whereType<File>().toList()..sort((a, b) => a.path.compareTo(b.path))) f.readAsBytesSync()];
  stdout.writeln('proxy: port $port, ${frames.length} frames, art ${artUp ?? "placeholder"}');
  final client = HttpClient();
  final server = await HttpServer.bind('127.0.0.1', port);
  var streams = 0;
  await for (final rq in server) {
    final p = rq.uri.path;
    if (p == '/api/events') {
      unawaited(_events(rq, period));
    } else if (p == '/stream') {
      unawaited(_mjpeg(rq, frames, () => streams++, () => streams--));
    } else if (p == '/shot.jpg') {
      rq.response
        ..headers.contentType = ContentType('image', 'jpeg')
        ..add(frames[0]);
      await rq.response.close();
    } else if (p == '/ideas/streams') {
      rq.response.write('$streams');
      await rq.response.close();
    } else {
      final art = p.startsWith('/watch/art/') || p == '/api/art' || p == '/ideas/invfile';
      unawaited(_forward(client, rq, art && artUp != null ? artUp : up, art && artUp == null));
    }
  }
}

Future<void> _events(HttpRequest rq, Duration period) async {
  final r = rq.response;
  r.headers.contentType = ContentType('text', 'event-stream');
  r.headers.set('Cache-Control', 'no-store');
  try {
    r.write('retry: 2000\nid: 0\nevent: hello\ndata: {"schema":"watch.event/1","seq":0}\n\n');
    await r.flush();
    for (var seq = 1;; seq++) {
      await Future<void>.delayed(period);
      r.write('id: $seq\nevent: change\ndata: {"schema":"watch.event/1","seq":$seq}\n\n');
      await r.flush();
    }
  } catch (_) {}
}

Future<void> _mjpeg(HttpRequest rq, List<List<int>> frames, void Function() join, void Function() leave) async {
  final fps = (int.tryParse(rq.uri.queryParameters['fps'] ?? '') ?? 30).clamp(1, 30);
  final r = rq.response;
  r.bufferOutput = false;
  r.headers.set('Content-Type', 'multipart/x-mixed-replace; boundary=d2frame');
  r.headers.set('Cache-Control', 'no-store');
  join();
  final sw = Stopwatch()..start();
  var n = 0;
  try {
    while (true) {
      final f = frames[n++ % frames.length];
      r.add(utf8.encode('--d2frame\r\nContent-Type: image/jpeg\r\nContent-Length: ${f.length}\r\n\r\n'));
      r.add(f);
      r.add(utf8.encode('\r\n'));
      await r.flush();
      final due = Duration(microseconds: n * 1000000 ~/ fps) - sw.elapsed;
      if (due > Duration.zero) await Future<void>.delayed(due);
    }
  } catch (_) {
  } finally {
    leave();
  }
}

Future<void> _forward(HttpClient c, HttpRequest rq, String base, bool placeholderRef) async {
  try {
    final o = await c.getUrl(Uri.parse('$base${rq.uri}'));
    if (placeholderRef) o.headers.set('Referer', 'http://x/watch/vault?vault=tabs-art&fx=vaultart');
    final i = await o.close();
    rq.response.statusCode = i.statusCode;
    i.headers.forEach((k, v) {
      if (!const {'transfer-encoding', 'connection', 'content-length'}.contains(k)) rq.response.headers.set(k, v);
    });
    await i.pipe(rq.response);
  } catch (e) {
    rq.response.statusCode = 502;
    await rq.response.close();
  }
}
