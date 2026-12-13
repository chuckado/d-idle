// Live gameplay view: stall and reconnect, overlay, fit, fullscreen, and the Live section at two widths.
// Fake frame source, fake decoder, fake clock; no socket, no game.
import 'dart:async';
import 'dart:ui' as ui;

import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/live_view/overlay.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/panels/video_panel.dart';
import 'package:didle_ui/state/video_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'live_support.dart';
import 'wire_support.dart';

class Src implements FrameSource {
  final opened = <int>[];
  StreamController<Uint8List>? c;
  @override
  Stream<Uint8List> open(int fps) {
    opened.add(fps);
    return (c = StreamController<Uint8List>()).stream;
  }
}

const pol = VideoPolicy(
  idleAfter: Duration(minutes: 10),
  maxFps: 30,
  stallAfter: Duration(seconds: 4),
  retryAfter: Duration(seconds: 5),
);

void main() {
  group('stall and reconnect (model)', () {
    test(
      'real timers: stall flips stalled and opens a second stream',
      () async {
        final src = Src();
        final m = VideoModel(
          src,
          policy: const VideoPolicy(
            idleAfter: Duration(minutes: 10),
            maxFps: 30,
            stallAfter: Duration(milliseconds: 40),
          ),
        )..update(visible: true, focused: true);
        addTearDown(m.dispose);
        src.c!.add(Uint8List.fromList([1]));
        await Future<void>.delayed(const Duration(milliseconds: 5));
        expect(m.frame, isNotNull);
        await Future<void>.delayed(const Duration(milliseconds: 80));
        expect(m.stalled, isTrue);
        expect(m.reconnecting, isTrue, reason: 'a frame was shown before');
        expect(src.opened.length, greaterThanOrEqualTo(2));
        expect(m.frame, isNotNull, reason: 'the last frame is kept meanwhile');
        src.c!.add(Uint8List.fromList([2]));
        await Future<void>.delayed(const Duration(milliseconds: 5));
        expect(m.stalled, isFalse);
        expect(m.reconnecting, isFalse);
      },
    );
  });

  group('panel', () {
    late ui.Image img;
    Future<ui.Image> dec(Uint8List b) async => img;

    Future<(Src, VoidCallback)> pump(
      WidgetTester tester, {
      LiveOverlayInfo? info,
      Size size = const Size(700, 600),
    }) async {
      tester.view.physicalSize = size;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      img = (await tester.runAsync(
        () => createTestImage(width: 4, height: 3),
      ))!;
      final src = Src();
      await tester.pumpWidget(
        TokenScope(
          tokens: testTokens(),
          child: Directionality(
            textDirection: TextDirection.ltr,
            child: WidgetsApp(
              color: const Color(0xFF000000),
              pageRouteBuilder: <T>(settings, builder) => PageRouteBuilder<T>(
                settings: settings,
                pageBuilder: (c, _, _) => builder(c),
              ),
              home: LiveOverlayScope(
                info: info,
                child: Center(
                  child: SizedBox(
                    width: 480,
                    child: VideoPanel(source: src, policy: pol, decoder: dec),
                  ),
                ),
              ),
            ),
          ),
        ),
      );
      await tester.pump();
      return (src, () {});
    }

    const info = LiveOverlayInfo(
      name: 'Zed',
      line: 'Level 12 Sorceress  -  Blood Moor',
      activity: 'Fighting zombies',
      lifeFrac: 0.5,
      manaFrac: 0.5,
    );

    testWidgets('overlay shows hero, area and activity; can be hidden', (
      tester,
    ) async {
      final (src, _) = await pump(tester, info: info);
      expect(find.byKey(const ValueKey('video-overlay')), findsNothing);
      src.c!.add(Uint8List.fromList([1]));
      await tester.pump();
      await tester.pump();
      expect(find.textContaining('Blood Moor'), findsOneWidget);
      expect(find.text('Fighting zombies'), findsOneWidget);
      await tester.tap(find.byKey(const ValueKey('video-info')));
      await tester.pump();
      expect(find.byKey(const ValueKey('video-overlay')), findsNothing);
    });

    testWidgets('no overlay scope: the picture alone', (tester) async {
      final (src, _) = await pump(tester);
      src.c!.add(Uint8List.fromList([1]));
      await tester.pump();
      await tester.pump();
      expect(find.byType(RawImage), findsOneWidget);
      expect(find.byKey(const ValueKey('video-overlay')), findsNothing);
    });

    testWidgets('fit toggle switches contain and cover', (tester) async {
      final (src, _) = await pump(tester);
      src.c!.add(Uint8List.fromList([1]));
      await tester.pump();
      await tester.pump();
      BoxFit fit() => tester.widget<RawImage>(find.byType(RawImage)).fit!;
      expect(fit(), BoxFit.contain);
      await tester.tap(find.byKey(const ValueKey('video-fit')));
      await tester.pump();
      expect(fit(), BoxFit.cover);
    });

    testWidgets('fullscreen opens a second picture, Escape closes it', (
      tester,
    ) async {
      final (src, _) = await pump(tester, info: info);
      src.c!.add(Uint8List.fromList([1]));
      await tester.pump();
      await tester.pump();
      await tester.tap(find.byKey(const ValueKey('video-fullscreen')));
      await tester.pumpAndSettle();
      expect(find.byKey(const ValueKey('video-full-box')), findsOneWidget);
      expect(
        src.opened.length,
        1,
        reason: 'the stream is shared, not reopened',
      );
      await tester.sendKeyEvent(LogicalKeyboardKey.escape);
      await tester.pumpAndSettle();
      expect(find.byKey(const ValueKey('video-full-box')), findsNothing);
    });

    testWidgets('a stream that ends after a frame keeps it under a note', (
      tester,
    ) async {
      final (src, _) = await pump(tester);
      src.c!.add(Uint8List.fromList([1]));
      await tester.pump();
      await tester.pump();
      await src.c!.close();
      await tester.pump();
      await tester.pump();
      expect(find.byType(RawImage), findsOneWidget);
      expect(find.text('Reconnecting...'), findsOneWidget);
    });
  });

  group('Live section layout', () {
    Future<void> pumpLive(WidgetTester tester, Size size) async {
      tester.view.physicalSize = size;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final base = TestBase()..load();
      final vm = LiveViewModel(base, FakeLiveApi());
      addTearDown(vm.dispose);
      await tester.pumpWidget(
        TokenScope(
          tokens: testTokens(),
          child: Directionality(
            textDirection: TextDirection.ltr,
            child: Align(
              alignment: Alignment.topLeft,
              child: SingleChildScrollView(
                child: LivePanel(
                  vm: vm,
                  video: const SizedBox(
                    key: ValueKey('video-stub'),
                    height: 100,
                    child: Text('video'),
                  ),
                ),
              ),
            ),
          ),
        ),
      );
      await tester.pump(const Duration(milliseconds: 50));
    }

    testWidgets('desktop: picture and hero side by side', (tester) async {
      await pumpLive(tester, const Size(1200, 900));
      final v = tester.getTopLeft(find.byKey(const ValueKey('video-stub')));
      final h = tester.getTopLeft(find.textContaining('Level').first);
      expect(h.dx, greaterThan(v.dx + 300), reason: 'hero column to the right');
      expect(tester.takeException(), isNull);
    });

    testWidgets('narrow: one column that fits the window', (tester) async {
      await pumpLive(tester, const Size(360, 900));
      final v = tester.getRect(find.byKey(const ValueKey('video-stub')));
      expect(v.right, lessThanOrEqualTo(360));
      final h = tester.getTopLeft(find.textContaining('Level').first);
      expect(h.dy, lessThan(v.top), reason: 'hero header above the picture');
      expect(tester.takeException(), isNull);
    });
  });
}
