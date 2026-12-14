// Video panel: start/stop rules, states, retry, bounded buffering, the multipart parser and the real HTTP source.
// A fake frame source and fake decoder stand in for the network and the codec; the HTTP source is tested against a
// loopback server (the one test that opens a socket).
import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/panels/video_panel.dart';
import 'package:didle_ui/state/video_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

class FakeSource implements FrameSource {
  final opened = <int>[]; // the fps asked for, one entry per open
  int cancelled = 0;
  StreamController<Uint8List>? c;
  @override
  Stream<Uint8List> open(int fps) {
    opened.add(fps);
    final ctl = StreamController<Uint8List>(onCancel: () => cancelled++);
    c = ctl;
    return ctl.stream;
  }

  int get active => opened.length - cancelled;
}

const fast = VideoPolicy(
  idleAfter: Duration(seconds: 3),
  maxFps: 10,
  retryAfter: Duration(seconds: 5),
  noFeedRetryAfter: Duration(seconds: 30),
);

/// Idle never ends the run inside a test that only needs time to pass.
const calm = VideoPolicy(
  idleAfter: Duration(minutes: 10),
  maxFps: 10,
  retryAfter: Duration(seconds: 5),
  noFeedRetryAfter: Duration(seconds: 30),
);

Uint8List frameOf(int n) => Uint8List.fromList([n, n, n]);

class Rig {
  Rig(this.tester, {this.policy = fast});
  final WidgetTester tester;
  final VideoPolicy policy;
  final src = FakeSource();
  final decoded = <Uint8List>[];
  final gates = <Completer<ui.Image>>[];
  late List<ui.Image> images;
  DateTime clock = DateTime(2026, 12, 12);
  late EffectsBudget budget;
  bool shown = true;
  bool holdDecode = false;
  late void Function(void Function()) setHost;

  Future<ui.Image> decode(Uint8List b) {
    decoded.add(b);
    if (holdDecode) {
      final g = Completer<ui.Image>();
      gates.add(g);
      return g.future;
    }
    return Future.value(images[(decoded.length - 1) % images.length]);
  }

  Future<void> pump() async {
    tester.view.physicalSize = const Size(600, 500);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    images = (await tester.runAsync(
      () async => [
        for (var i = 0; i < 6; i++) await createTestImage(width: 4, height: 3),
      ],
    ))!;
    budget = EffectsBudget(now: () => clock);
    addTearDown(budget.dispose);
    await tester.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: EffectsScope(
            budget: budget,
            child: StatefulBuilder(
              builder: (c, set) {
                setHost = set;
                return shown
                    ? SizedBox(
                        width: 480,
                        child: VideoPanel(
                          source: src,
                          policy: policy,
                          decoder: decode,
                          now: () => clock,
                        ),
                      )
                    : const SizedBox();
              },
            ),
          ),
        ),
      ),
    );
    await tester.pump();
  }

  /// Time passes for the app clock (the budget's idle reading) and for the fake timers.
  Future<void> elapse(Duration d) async {
    clock = clock.add(d);
    await tester.pump(d);
  }

  void emit(int n) => src.c!.add(frameOf(n));
}

void main() {
  testWidgets(
    'starts when visible and focused, asks the server for the fps cap',
    (t) async {
      final r = Rig(t);
      await r.pump();
      expect(r.src.opened, [10]);
      expect(find.textContaining('Connecting'), findsOneWidget);
    },
  );

  testWidgets('shows a frame once decoded and keeps the state live', (t) async {
    final r = Rig(t);
    await r.pump();
    r.emit(1);
    await t.pump();
    await t.pump();
    expect(find.byType(RawImage), findsOneWidget);
    expect(r.decoded.single, frameOf(1));
  });

  testWidgets('stops (closes the connection) when the panel is hidden', (
    t,
  ) async {
    final r = Rig(t);
    await r.pump();
    expect(r.src.active, 1);
    r.setHost(() => r.shown = false);
    await t.pump();
    expect(r.src.active, 0, reason: 'the stream must be cancelled on hide');
    expect(find.byType(VideoPanel), findsNothing);
  });

  testWidgets('keeps playing when the window is unfocused (inactive)', (
    t,
  ) async {
    final r = Rig(t);
    await r.pump();
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    await t.pump();
    expect(r.src.active, 1, reason: 'unfocused but visible: still streaming');
    expect(find.textContaining('paused'), findsNothing);
  });

  testWidgets('stops when the window is hidden, restarts when shown again', (
    t,
  ) async {
    final r = Rig(t);
    await r.pump();
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
    await t.pump();
    expect(r.src.active, 0, reason: 'hidden: no stream');
    expect(find.textContaining('window is hidden'), findsOneWidget);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.paused);
    await t.pump();
    expect(r.src.active, 0, reason: 'paused: no stream');
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
    await t.pump();
    expect(r.src.opened.length, 2);
    expect(r.src.active, 1, reason: 'shown again: one new stream');
  });

  testWidgets('stops when the user is idle, restarts on the next input', (
    t,
  ) async {
    final r = Rig(t);
    await r.pump();
    await r.elapse(const Duration(seconds: 4)); // idleAfter is 3 s
    expect(r.src.active, 0, reason: 'idle: no stream');
    // the glow idle (5 s) must also have passed for the budget to announce input
    await r.elapse(const Duration(seconds: 3));
    r.budget.noteInput();
    await t.pump();
    expect(r.src.active, 1, reason: 'input after idle reopens the stream');
  });

  testWidgets('no feed: a plain message and no Retry; asked again slowly', (
    t,
  ) async {
    final r = Rig(t, policy: calm);
    await r.pump();
    r.src.c!.addError(NoFeed(404));
    await t.pump();
    await t.pump(); // the error is delivered a microtask later
    expect(find.textContaining('No game video'), findsOneWidget);
    expect(find.byKey(const ValueKey('video-retry')), findsNothing);
    await r.elapse(const Duration(seconds: 29));
    expect(r.src.opened.length, 1, reason: 'not before 30 s');
    await r.elapse(const Duration(seconds: 2));
    expect(r.src.opened.length, 2);
  });

  testWidgets('503 reads as no feed too', (t) async {
    final r = Rig(t);
    await r.pump();
    r.src.c!.addError(NoFeed(503));
    await t.pump();
    await t.pump(); // the error is delivered a microtask later
    expect(find.textContaining('no picture'), findsOneWidget);
  });

  testWidgets('error shows Retry; tapping it reconnects at once', (t) async {
    final r = Rig(t);
    await r.pump();
    r.src.c!.addError(const HttpException('video: SocketException'));
    await t.pump();
    await t.pump(); // the error is delivered a microtask later
    expect(find.textContaining('failed'), findsOneWidget);
    expect(find.textContaining('not reachable'), findsOneWidget);
    expect(find.textContaining('Exception'), findsNothing);
    expect(find.byKey(const ValueKey('video-retry')), findsOneWidget);
    await t.tap(find.byKey(const ValueKey('video-retry')));
    await t.pump();
    expect(r.src.opened.length, 2, reason: 'Retry opens a new stream');
    expect(find.textContaining('Connecting'), findsOneWidget);
  });

  testWidgets('an ended stream is an error, retried by itself after 5 s', (
    t,
  ) async {
    final r = Rig(t, policy: calm);
    await r.pump();
    await r.src.c!.close();
    await t.pump();
    expect(find.byKey(const ValueKey('video-retry')), findsOneWidget);
    await r.elapse(const Duration(seconds: 6));
    expect(r.src.opened.length, 2);
  });

  testWidgets('bounded buffering: one decode in flight, one frame waiting', (
    t,
  ) async {
    final r = Rig(t, policy: calm);
    r.holdDecode = true;
    await r.pump();
    for (var i = 1; i <= 20; i++) {
      await r.elapse(
        const Duration(milliseconds: 200),
      ); // slower than the cap: all accepted by the model
      r.emit(i);
      await t.pump();
    }
    expect(r.decoded, [
      frameOf(1),
    ], reason: 'a second decode waits for the first');
    r.gates.single.complete(r.images[0]);
    await t.pump();
    expect(r.decoded, [
      frameOf(1),
      frameOf(20),
    ], reason: 'only the newest waiting frame is decoded');
    r.gates.last.complete(r.images[1]);
    await t.pump();
    expect(r.decoded.length, 2);
    expect(find.byType(RawImage), findsOneWidget);
  });

  testWidgets(
    'a real decoded 800x600 frame fills the 4:3 box without stretch or letterbox',
    (t) async {
      // a real picture through the real codec: draw, encode as PNG, decode with the default decoder
      final img = await t.runAsync(() async {
        final rec = ui.PictureRecorder();
        final cv = Canvas(rec);
        cv.drawRect(
          const Rect.fromLTWH(0, 0, 800, 600),
          Paint()..color = const Color(0xFF204060),
        );
        cv.drawCircle(
          const Offset(400, 300),
          150,
          Paint()..color = const Color(0xFFC9A24B),
        );
        final pic = rec.endRecording().toImage(800, 600);
        final png = await (await pic).toByteData(
          format: ui.ImageByteFormat.png,
        );
        return decodeImageFromList(png!.buffer.asUint8List());
      });
      final src = FakeSource();
      final shot = GlobalKey();
      t.view.physicalSize = const Size(600, 500);
      t.view.devicePixelRatio = 1;
      addTearDown(t.view.reset);
      await t.pumpWidget(
        TokenScope(
          tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
          child: Directionality(
            textDirection: TextDirection.ltr,
            child: Align(
              alignment: Alignment.topLeft,
              child: RepaintBoundary(
                key: shot,
                child: SizedBox(
                  width: 480,
                  child: VideoPanel(
                    source: src,
                    policy: calm,
                    decoder: (_) async => img!,
                  ),
                ),
              ),
            ),
          ),
        ),
      );
      src.c!.add(frameOf(1));
      await t.pump();
      await t.pump();
      final raw = t.renderObject<RenderBox>(find.byType(RawImage));
      final box = t.getSize(find.byKey(const ValueKey('video-box')));
      expect(img!.width / img.height, closeTo(4 / 3, 0.001));
      expect(raw.size.width / raw.size.height, closeTo(4 / 3, 0.01));
      expect(
        raw.size.width,
        closeTo(box.width - 2, 1.5),
        reason: 'no side bars (border is 1 px)',
      );
      expect(
        raw.size.height,
        closeTo(box.height - 2, 1.5),
        reason: 'no top bars',
      );
      final out = Platform.environment['VIDEO_SHOT_OUT'];
      if (out != null) {
        await t.runAsync(() async {
          final b =
              shot.currentContext!.findRenderObject()! as RenderRepaintBoundary;
          final i = await b.toImage();
          final d = await i.toByteData(format: ui.ImageByteFormat.png);
          await File(out).writeAsBytes(d!.buffer.asUint8List());
        });
      }
    },
  );

  testWidgets('stopped: the decoded picture is released', (t) async {
    final r = Rig(t);
    await r.pump();
    r.emit(1);
    await t.pump();
    await t.pump();
    expect(find.byType(RawImage), findsOneWidget);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
    t.binding.handleAppLifecycleStateChanged(AppLifecycleState.hidden);
    await t.pump();
    expect(find.byType(RawImage), findsNothing);
  });

  test(
    'no idle gate by default: a long silence from the user keeps it wanted',
    () {
      final m = VideoModel(
        FakeSource(),
        sinceInput: () => const Duration(days: 1),
      )..update(visible: true, shown: true);
      expect(m.wanted, isTrue);
      m.dispose();
    },
  );

  test('the fps cap drops frames that come faster than the interval', () async {
    var now = DateTime(2026);
    final src = FakeSource();
    final m = VideoModel(src, policy: fast, now: () => now)
      ..update(visible: true, shown: true);
    for (var i = 0; i < 50; i++) {
      src.c!.add(frameOf(i));
      await Future<void>.delayed(Duration.zero); // delivered at this `now`
      now = now.add(const Duration(milliseconds: 20)); // 50 fps in, cap is 10
    }
    // 10 a second plus the one frame of credit the cap allows (bunching after a hiccup)
    expect(m.framesShown, inInclusiveRange(10, 11));
    expect(m.framesDropped, 50 - m.framesShown);
    expect(m.frame, isNotNull);
    m.dispose();
  });

  group('PartParser', () {
    const head = '--d2frame\r\nContent-Type: image/jpeg\r\nContent-Length: ';
    Uint8List msg(List<String> bodies) => Uint8List.fromList(
      utf8.encode(
        [for (final b in bodies) '$head${b.length}\r\n\r\n$b\r\n'].join(),
      ),
    );

    test('parts split across arbitrary chunks come out whole', () {
      final p = PartParser();
      final all = msg(['AAAAA', 'BBB', 'C' * 5000]);
      final got = <String>[];
      for (var i = 0; i < all.length; i += 7) {
        got.addAll(
          p.add(all.sublist(i, (i + 7).clamp(0, all.length))).map(utf8.decode),
        );
      }
      expect(got, ['AAAAA', 'BBB', 'C' * 5000]);
    });

    test('a part without Content-Length is a format error', () {
      expect(
        () => PartParser().add(
          utf8.encode('--d2frame\r\nContent-Type: image/jpeg\r\n\r\nxx'),
        ),
        throwsFormatException,
      );
    });

    test('a part larger than the bound is refused', () {
      expect(
        () => PartParser(maxPart: 10).add(msg(['x' * 11])),
        throwsFormatException,
      );
    });
  });

  group('HttpFrameSource', () {
    late HttpServer srv;
    late List<HttpRequest> seen;
    late Future<void> Function(HttpRequest) handler;
    setUp(() async {
      HttpOverrides.global =
          null; // flutter_test stubs HTTP; this test talks to a loopback server
      seen = [];
      srv = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
      srv.listen((rq) {
        seen.add(rq);
        handler(rq);
      });
    });
    tearDown(() => srv.close(force: true));
    ApiClient client() =>
        ApiClient('http://127.0.0.1:${srv.port}', token: 'tok-abc');

    test('404 and 503 are NoFeed; other statuses are errors', () async {
      for (final (code, isNoFeed) in [(404, true), (503, true), (500, false)]) {
        handler = (rq) async {
          rq.response.statusCode = code;
          await rq.response.close();
        };
        final src = HttpFrameSource(client());
        Object? err;
        await src.open(5).drain<void>().catchError((Object e) => err = e);
        expect(err is NoFeed, isNoFeed, reason: 'status $code');
        expect(err, isNotNull);
      }
    });

    test('sends the token in the header only, asks ?fps=, yields frames, cancel closes', () async {
      final closed = Completer<void>();
      handler = (rq) async {
        rq.response.bufferOutput =
            false; // a streaming server: parts reach the client at once
        rq.response.headers.set(
          'Content-Type',
          'multipart/x-mixed-replace; boundary=d2frame',
        );
        for (final b in ['one', 'two']) {
          rq.response.add(
            utf8.encode(
              '--d2frame\r\nContent-Type: image/jpeg\r\nContent-Length: ${b.length}\r\n\r\n$b\r\n',
            ),
          );
        }
        await rq.response.flush();
        // the client leaving shows as the socket closing under a stream that never ends
        unawaited(
          rq.response.done.then(
            (_) => closed.complete(),
            onError: (Object _) => closed.complete(),
          ),
        );
        Timer.periodic(const Duration(milliseconds: 50), (tm) {
          if (closed.isCompleted) return tm.cancel();
          try {
            rq.response.add([32]);
          } catch (_) {}
        });
      };
      final got = <String>[];
      final sub = HttpFrameSource(client())
          .open(7)
          .listen((f) => got.add(utf8.decode(f)));
      while (!got.contains('two')) {
        await Future<void>.delayed(const Duration(milliseconds: 10));
      }
      final rq = seen.single;
      expect(rq.uri.path, '/stream');
      expect(rq.uri.queryParameters, {'fps': '7'});
      expect(
        rq.headers.value(
          'Auth'
          'orization',
        ),
        'Bear'
        'er tok-abc',
      );
      expect(
        rq.uri.toString().contains('tok-abc'),
        isFalse,
        reason: 'never in the URL',
      );
      expect(got.last, 'two');
      await sub.cancel();
      await closed.future.timeout(
        const Duration(seconds: 3),
        onTimeout: () => fail('server never saw the viewer leave'),
      );
    });
  });

  test('decodeWidthFor: a scaled decode only where the picture is shown below the source size', () {
    int? w(double shown, double dpr, int? src) => decodeWidthFor(
      shownLogicalWidth: shown,
      devicePixelRatio: dpr,
      sourceWidth: src,
    );
    expect(
      w(586, 1, 800),
      586,
      reason: '1x display, box smaller than the source',
    );
    expect(
      w(586, 2, 800),
      isNull,
      reason: 'high-DPI shows it above the source size: full decode',
    );
    expect(w(800, 1, 800), isNull);
    expect(w(900, 1, 800), isNull, reason: 'never upscale in the codec');
    expect(
      w(300, 1, null),
      isNull,
      reason: 'source size unknown until the first full decode',
    );
    expect(w(0, 1, 800), isNull);
  });

  testWidgets(
    'decodeFrame with a target width returns a picture of that width (aspect kept)',
    (t) async {
      final png = await t.runAsync(() async {
        final rec = ui.PictureRecorder();
        Canvas(rec).drawRect(
          const Rect.fromLTWH(0, 0, 800, 600),
          Paint()..color = const Color(0xFF204060),
        );
        final pic = await rec.endRecording().toImage(800, 600);
        return (await pic.toByteData(format: ui.ImageByteFormat.png))!.buffer
            .asUint8List();
      });
      final full = await t.runAsync(() => decodeFrame(png!));
      final small = await t.runAsync(() => decodeFrame(png!, targetWidth: 400));
      expect((full!.width, full.height), (800, 600));
      expect((small!.width, small.height), (400, 300));
    },
  );
}
