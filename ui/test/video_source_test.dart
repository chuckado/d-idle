// H.264 video (card h264prod-app): capability parsing, the fallback table of H264Model, and the panel that negotiates.
// A fake backend and the test clock stand in for libmpv; nothing here loads media_kit.
import 'dart:async';
import 'dart:io';

import 'package:didle_ui/panels/h264_panel.dart';
import 'package:didle_ui/state/media_kit_backend.dart' show mpvOptions;
import 'package:didle_ui/state/video_model.dart';
import 'package:didle_ui/state/video_source.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

class FakeBackend implements H264Backend {
  final pic = StreamController<int>.broadcast();
  final live = StreamController<void>.broadcast();
  final err = StreamController<String>.broadcast();
  final end = StreamController<void>.broadcast();
  Uri? openedUrl;
  Map<String, String>? openedHeaders;
  bool disposed = false;
  Object? openThrows;

  @override
  Future<void> open(Uri url, Map<String, String> headers) async {
    openedUrl = url;
    openedHeaders = headers;
    if (openThrows != null) throw openThrows!;
  }

  @override
  Stream<int> get picture => pic.stream;
  @override
  Stream<void> get alive => live.stream;
  @override
  Stream<String> get errors => err.stream;
  @override
  Stream<void> get ended => end.stream;
  @override
  Widget surface({required bool fill}) =>
      SizedBox(key: const ValueKey('fake-surface'), width: fill ? 2 : 1);
  @override
  Future<void> dispose() async => disposed = true;
}

class Rig {
  final made = <FakeBackend>[];
  final fell = <VideoFallback>[];
  bool makeThrows = false;
  FakeBackend get cur => made.last;
  late final H264Model m = H264Model(
    makeBackend: () {
      if (makeThrows) throw StateError('libmpv missing');
      return FakeBackend().._ensure(made);
    },
    url: Uri.parse('http://127.0.0.1:1/stream.h264'),
    headers: () => const {'Authorization': 'Bearer t0k'},
    onFallback: fell.add,
  );
}

extension on FakeBackend {
  void _ensure(List<FakeBackend> l) => l.add(this);
}

const sec = Duration(seconds: 1);

void main() {
  group('VideoCaps.fromConfig', () {
    Map<String, dynamic> v(Map<String, dynamic> m) => {'video': m};
    const ok = {
      'h264': true,
      'encoder': 'videotoolbox',
      'container': 'fmp4',
      'url': '/stream.h264',
      'fps': 25,
      'keyint': 12,
    };
    final table = <String, (Map<String, dynamic>, bool, String)>{
      'absent (a 1.6 server)': ({'contract': '1.6'}, false, '/stream.h264'),
      'contract 1.7 example': (v(ok), true, '/stream.h264'),
      'h264 false': (v({...ok, 'h264': false}), false, '/stream.h264'),
      'h264 as a string is not true': (
        v({...ok, 'h264': 'true'}),
        false,
        '/stream.h264',
      ),
      'other container': (v({...ok, 'container': 'ts'}), false, '/stream.h264'),
      'no container field': (
        v({'h264': true, 'url': '/s.h264'}),
        true,
        '/s.h264',
      ),
      'url with a query is refused, default used': (
        v({...ok, 'url': '/stream.h264?token=x'}),
        true,
        '/stream.h264',
      ),
      'relative url is refused, default used': (
        v({...ok, 'url': 'http://elsewhere/x'}),
        true,
        '/stream.h264',
      ),
      'video is not an object': ({'video': 'yes'}, false, '/stream.h264'),
    };
    table.forEach((name, row) {
      test(name, () {
        final c = VideoCaps.fromConfig(row.$1);
        expect((c.h264, c.h264Path), (row.$2, row.$3));
      });
    });
  });

  test(
    'mpv options: low latency, hardware decode on macOS, safe elsewhere',
    () {
      final mac = mpvOptions(macos: true);
      expect(mac['profile'], 'low-latency');
      expect(mac['cache'], 'no');
      expect(mac['untimed'], 'yes');
      expect(mac['hwdec'], 'videotoolbox');
      expect(mpvOptions(macos: false)['hwdec'], 'auto-safe');
      // no option may carry the token
      expect(mac.values.join(' '), isNot(contains('Bearer')));
    },
  );

  group('H264Model fallback table', () {
    testWidgets(
      'first picture: live, header goes to the player, url has no token',
      (t) async {
        final r = Rig()..m.update(visible: true, shown: true);
        expect(r.m.state, VideoState.connecting);
        r.cur.pic.add(586);
        await t.pump();
        expect(r.m.state, VideoState.live);
        expect(r.cur.openedHeaders, {'Authorization': 'Bearer t0k'});
        expect(r.cur.openedUrl.toString(), isNot(contains('t0k')));
        expect(r.cur.openedUrl!.hasQuery, isFalse);
        expect(r.fell, isEmpty);
        r.m.dispose();
      },
    );

    testWidgets('player cannot be created -> playerUnavailable', (t) async {
      final r = Rig()..makeThrows = true;
      r.m.update(visible: true, shown: true);
      expect(r.fell, [VideoFallback.playerUnavailable]);
      r.m.dispose();
    });

    testWidgets(
      'error before any picture (404/501/503/401 reach us as one) -> refused',
      (t) async {
        final r = Rig()..m.update(visible: true, shown: true);
        r.cur.err.add('Failed to open');
        await t.pump();
        expect(r.fell, [VideoFallback.refused]);
        expect(r.cur.disposed, isTrue);
        r.m.dispose();
      },
    );

    testWidgets('no picture within 4 s -> openTimeout', (t) async {
      final r = Rig()..m.update(visible: true, shown: true);
      await t.pump(const Duration(milliseconds: 3900));
      expect(r.fell, isEmpty);
      await t.pump(const Duration(milliseconds: 200));
      expect(r.fell, [VideoFallback.openTimeout]);
      r.m.dispose();
    });

    testWidgets(
      'a stall after a picture reconnects with backoff, then falls back after 3',
      (t) async {
        final r = Rig()..m.update(visible: true, shown: true);
        r.cur.pic.add(586);
        await t.pump();
        for (var i = 1; i <= 2; i++) {
          await t.pump(const Duration(seconds: 4)); // stallAfter
          expect(r.fell, isEmpty, reason: 'failure $i reconnects');
          expect(r.m.reconnecting, isTrue);
          expect(r.made.length, i);
          await t.pump(Duration(seconds: i == 1 ? 1 : 2)); // backoff 1 s, 2 s
          expect(r.made.length, i + 1);
          r.cur.pic.add(586);
          await t.pump();
          expect(r.m.state, VideoState.live);
          expect(r.m.reconnecting, isFalse);
        }
        await t.pump(const Duration(seconds: 4));
        expect(r.fell, [VideoFallback.stalls]);
        r.m.dispose();
      },
    );

    testWidgets('a healthy stretch resets the failure count', (t) async {
      final r = Rig()..m.update(visible: true, shown: true);
      r.cur.pic.add(586);
      await t.pump();
      Future<void> stallAndReconnect(int n, int backoffS) async {
        await t.pump(const Duration(seconds: 4)); // stall
        await t.pump(
          Duration(seconds: backoffS),
        ); // the backoff of that failure
        expect(r.made.length, n + 1);
        r.cur.pic.add(586);
        await t.pump();
      }

      await stallAndReconnect(1, 1); // fails = 1
      for (var i = 0; i < 21; i++) {
        r.cur.live.add(null); // 21 s alive: healthy, fails back to 0
        await t.pump(sec);
      }
      await stallAndReconnect(2, 1); // fails = 1 again
      await stallAndReconnect(3, 2); // fails = 2
      expect(
        r.fell,
        isEmpty,
        reason: 'without the reset this would be the third failure',
      );
      r.m.dispose();
    });

    testWidgets('ended by the server after a picture reconnects', (t) async {
      final r = Rig()..m.update(visible: true, shown: true);
      r.cur.pic.add(586);
      await t.pump();
      r.cur.end.add(null);
      await t.pump();
      expect(r.m.reconnecting, isTrue);
      expect(r.fell, isEmpty);
      r.m.dispose();
    });

    testWidgets(
      'hidden or minimized stops the player, shown starts a new one',
      (t) async {
        final r = Rig()..m.update(visible: true, shown: true);
        r.cur.pic.add(586);
        await t.pump();
        final first = r.cur;
        r.m.update(shown: false);
        await t.pump(const Duration(milliseconds: 400));
        expect(
          first.disposed,
          isFalse,
          reason: 'a flap inside the grace stops nothing',
        );
        r.m.update(shown: true);
        await t.pump(const Duration(seconds: 1));
        expect(r.made.length, 1);
        r.m.update(shown: false);
        await t.pump(const Duration(milliseconds: 600));
        expect(first.disposed, isTrue);
        expect(r.m.state, VideoState.stopped);
        expect(r.m.backend, isNull);
        r.m.update(shown: true);
        expect(r.made.length, 2);
        r.m.dispose();
        expect(r.cur.disposed, isTrue);
      },
    );

    testWidgets(
      'unfocused but visible keeps playing (only shown/visible gate it)',
      (t) async {
        final r = Rig()..m.update(visible: true, shown: true);
        r.cur.pic.add(586);
        await t.pump();
        r.m.update(); // re-evaluate: nothing changed, focus is not an input
        expect(r.m.state, VideoState.live);
        expect(r.made.length, 1);
        r.m.dispose();
      },
    );
  });

  group('AutoVideoPanel', () {
    Future<void> pump(
      WidgetTester t, {
      H264Setup? setup,
      H264Backend Function()? make,
    }) async {
      t.view.physicalSize = const Size(600, 500);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      await t.pumpWidget(
        TokenScope(
          tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
          child: Directionality(
            textDirection: TextDirection.ltr,
            child: SizedBox(
              width: 480,
              child: AutoVideoPanel(
                mjpeg: _NoSource(),
                h264: setup,
                makeBackend: make,
                // the MJPEG panel stays quiet in these tests
                policy: const VideoPolicy(stallAfter: Duration(hours: 1)),
              ),
            ),
          ),
        ),
      );
      await t.pump();
    }

    testWidgets('no H.264 build -> MJPEG panel', (t) async {
      await pump(t);
      expect(find.byKey(const ValueKey('video-mjpeg')), findsOneWidget);
      expect(find.byKey(const ValueKey('video-h264')), findsNothing);
    });

    testWidgets('capability absent -> MJPEG panel, no player created', (
      t,
    ) async {
      var made = 0;
      await pump(
        t,
        setup: _Setup(VideoCaps.mjpegOnly),
        make: () {
          made++;
          return FakeBackend();
        },
      );
      expect(find.byKey(const ValueKey('video-mjpeg')), findsOneWidget);
      expect(made, 0);
    });

    testWidgets(
      'capability present -> H.264 panel with the surface; leaving disposes the player',
      (t) async {
        final made = <FakeBackend>[];
        await pump(
          t,
          setup: _Setup(const VideoCaps(h264: true)),
          make: () => FakeBackend().._ensure(made),
        );
        expect(find.byKey(const ValueKey('video-h264')), findsOneWidget);
        expect(made, hasLength(1));
        made.single.pic.add(586);
        await t.pump();
        await t.pump(); // the event is a microtask: the rebuild it asks for needs a second frame
        expect(find.byKey(const ValueKey('fake-surface')), findsOneWidget);
        expect(
          find.byKey(const ValueKey('video-fullscreen')),
          findsNothing,
          reason: 'no Navigator above the test host: the button stays hidden',
        );
        expect(find.byKey(const ValueKey('video-fit')), findsOneWidget);
        await t.pumpWidget(const SizedBox());
        expect(made.single.disposed, isTrue);
      },
    );

    testWidgets('H.264 refused at open -> the panel becomes the MJPEG panel', (
      t,
    ) async {
      final made = <FakeBackend>[];
      await pump(
        t,
        setup: _Setup(const VideoCaps(h264: true)),
        make: () => FakeBackend().._ensure(made),
      );
      made.single.err.add('Failed to open');
      for (var i = 0; i < 3; i++) {
        await t.pump(); // event, then the fallback microtask, then the frame
      }
      expect(find.byKey(const ValueKey('video-mjpeg')), findsOneWidget);
      expect(find.byKey(const ValueKey('video-h264')), findsNothing);
      expect(made.single.disposed, isTrue);
    });

    testWidgets('player creation throws -> MJPEG panel', (t) async {
      await pump(
        t,
        setup: _Setup(const VideoCaps(h264: true)),
        make: () => throw StateError('no libmpv'),
      );
      await t.pump();
      await t.pump();
      expect(find.byKey(const ValueKey('video-mjpeg')), findsOneWidget);
    });
  });
}

class _Setup implements H264Setup {
  _Setup(this.c);
  final VideoCaps c;
  @override
  Future<VideoCaps> caps() async => c;
  @override
  Uri url(VideoCaps caps) => Uri.parse('http://127.0.0.1:1${caps.h264Path}');
  @override
  Map<String, String> headers() => const {};
}

class _NoSource implements FrameSource {
  @override
  Stream<Never> open(int fps) => const Stream.empty();
}
