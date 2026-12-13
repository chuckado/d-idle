// Frame-rate requirement (owner, 2026-12-13): the view's cap and pipeline must be able to reach the game's native
// full-speed rate (nativeFps, 25). Two parts: always-on checks of the cap and of the cap logic under jitter (fake clock),
// and an opt-in measurement (LIVE_FPS_BENCH=1, needs ffmpeg) that pushes real 800x600 JPEG parts through a loopback
// server, HttpFrameSource, VideoModel and the real image decoder and prints what it achieved. No wall-clock ceiling in
// the default run (docs/process/timing-tests.md).
import 'dart:async';
import 'dart:io';
import 'dart:isolate';
import 'dart:typed_data';

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/state/video_model.dart';
import 'package:flutter/painting.dart';
import 'package:flutter_test/flutter_test.dart';

class _Src implements FrameSource {
  StreamController<Uint8List>? c;
  @override
  Stream<Uint8List> open(int fps) => (c = StreamController<Uint8List>()).stream;
}

void main() {
  test(
    'the default cap and the server ask are at or above the native rate',
    () {
      const p = VideoPolicy();
      expect(p.maxFps, greaterThanOrEqualTo(nativeFps));
      expect(
        p.maxFps,
        lessThanOrEqualTo(30),
        reason: 'the server clamps to 30',
      );
      expect(p.frameInterval, lessThan(const Duration(milliseconds: 40)));
    },
  );

  test(
    '25 fps with 6 ms of arrival jitter loses no frame to the cap',
    () async {
      final src = _Src();
      var now = DateTime(2026, 12, 13);
      final m = VideoModel(src, now: () => now)
        ..update(visible: true, focused: true);
      addTearDown(m.dispose);
      const n = 250; // ten game seconds
      for (var i = 0; i < n; i++) {
        now = now.add(Duration(milliseconds: i.isEven ? 34 : 46)); // mean 40 ms
        src.c!.add(Uint8List.fromList([i % 250]));
        await Future<void>.delayed(Duration.zero);
      }
      expect(m.framesShown, n);
      expect(m.framesDropped, 0);
    },
  );

  group('measurement (LIVE_FPS_BENCH=1)', () {
    final on = Platform.environment['LIVE_FPS_BENCH'] == '1';

    testWidgets('relay + parse + decode sustain the native rate', (t) async {
      HttpOverrides.global = null;
      await t.runAsync(() async {
        final dir = Directory.systemTemp.createTempSync('livefps');
        addTearDown(() => dir.deleteSync(recursive: true));
        final jpg = '${dir.path}/f.jpg';
        final r = await Process.run('ffmpeg', [
          '-v', 'error', '-f', 'lavfi', '-i', 'testsrc2=size=800x600:rate=1',
          '-frames:v', '1', '-q:v', '5', jpg, //
        ]);
        expect(r.exitCode, 0, reason: '${r.stderr}');
        final bytes = File(jpg).readAsBytesSync();

        // decode alone
        final sw = Stopwatch()..start();
        const dn = 100;
        for (var i = 0; i < dn; i++) {
          final img = await decodeImageFromList(bytes);
          img.dispose();
        }
        final decMs = sw.elapsedMilliseconds / dn;

        // parse alone
        final part = BytesBuilder()
          ..add(
            '--d2frame\r\nContent-Type: image/jpeg\r\nContent-Length: ${bytes.length}\r\n\r\n'
                .codeUnits,
          )
          ..add(bytes)
          ..add('\r\n'.codeUnits);
        final one = part.toBytes();
        final p = PartParser();
        sw
          ..reset()
          ..start();
        var got = 0;
        for (var i = 0; i < 500; i++) {
          got += p.add(one).length;
        }
        final parseMs = sw.elapsedMilliseconds / got;

        // whole path: a server in its own isolate, paced at 30 parts/s (its maximum), 4 s
        final rp = ReceivePort();
        await Isolate.spawn(_serve, [rp.sendPort, one]);
        final port = await rp.first as int;
        final m = VideoModel(
          HttpFrameSource(ApiClient('http://127.0.0.1:$port')),
          policy: const VideoPolicy(idleAfter: Duration(minutes: 5)),
        )..update(visible: true, focused: true);
        var decoded = 0;
        Uint8List? last;
        void on() {
          final f = m.frame;
          if (f != null && !identical(f, last)) {
            last = f;
            decodeImageFromList(f).then((i) {
              decoded++;
              i.dispose();
            });
          }
        }

        m.addListener(on);
        await Future<void>.delayed(const Duration(seconds: 4));
        final shown = m.framesShown, dropped = m.framesDropped;
        m.dispose();
        // ignore: avoid_print
        print(
          'LIVE_FPS_BENCH jpeg=${bytes.length} B decode=${decMs.toStringAsFixed(1)} ms '
          '(max ${(1000 / decMs).toStringAsFixed(0)} fps) parse=${parseMs.toStringAsFixed(2)} ms '
          'end-to-end shown=${(shown / 4).toStringAsFixed(1)} fps dropped=$dropped decoded=${(decoded / 4).toStringAsFixed(1)} fps (server 30/s)',
        );
        expect(
          shown / 4,
          greaterThanOrEqualTo(nativeFps),
          reason: 'pipeline below native',
        );
      });
    }, skip: !on);
  });
}

Future<void> _serve(List<Object> a) async {
  final one = a[1] as Uint8List;
  final srv = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
  (a[0] as SendPort).send(srv.port);
  srv.listen((rq) async {
    rq.response.bufferOutput = false;
    rq.response.headers.set(
      'Content-Type',
      'multipart/x-mixed-replace; boundary=d2frame',
    );
    final clock = Stopwatch()..start();
    try {
      for (var i = 0; clock.elapsedMilliseconds < 4500; i++) {
        rq.response.add(one);
        await rq.response.flush();
        final wait = ((i + 1) * 1000 / 30).round() - clock.elapsedMilliseconds;
        if (wait > 0) await Future<void>.delayed(Duration(milliseconds: wait));
      }
      await rq.response.close();
    } catch (_) {}
  });
}
