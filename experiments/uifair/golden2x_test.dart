// Golden screenshots of the three views at 1280x800 with the bundled fonts, plus grid timing.
import 'dart:io';

import 'package:didle_ui/data/fixture.dart';
import 'package:didle_ui/main.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

Future<void> _fonts() async {
  for (final (fam, file) in [('Inter', 'assets/fonts/Inter.ttf'), ('Cinzel', 'assets/fonts/Cinzel.ttf')]) {
    final l = FontLoader(fam)..addFont(Future.value(ByteData.sublistView(File(file).readAsBytesSync())));
    await l.load();
  }
}

void main() {
  late Fixture fx;
  setUpAll(() async {
    await _fonts();
    fx = Fixture.parse(File('assets/data/fixture.json').readAsStringSync());
  });

  Future<void> sized(WidgetTester tester) async {
    tester.view.physicalSize = const Size(2560, 1600);
    tester.view.devicePixelRatio = 2;
    addTearDown(tester.view.reset);
  }

  testWidgets('live', (tester) async {
    await sized(tester);
    await tester.pumpWidget(DidleApp(fixture: fx, page: AppPage.live));
    await tester.pumpAndSettle();
    await expectLater(find.byType(DidleApp), matchesGoldenFile('goldens2x/live.png'));
  });

  testWidgets('vault with hover tooltip', (tester) async {
    await sized(tester);
    final sw = Stopwatch()..start();
    await tester.pumpWidget(DidleApp(fixture: fx, page: AppPage.vault));
    await tester.pumpAndSettle();
    final firstMs = sw.elapsedMilliseconds;
    final mouse = await tester.createGesture(kind: PointerDeviceKind.mouse);
    await mouse.addPointer(location: Offset.zero);
    addTearDown(mouse.removePointer);
    await mouse.moveTo(tester.getCenter(find.byKey(ValueKey('cell-${fx.tooltipIndex}'))));
    await tester.pumpAndSettle();
    await expectLater(find.byType(DidleApp), matchesGoldenFile('goldens2x/vault.png'));

    // Scroll timing: jump through the 200 rows and time each frame (build + layout + paint record, no raster).
    final scrollable = tester.state<ScrollableState>(find.byType(Scrollable).first);
    final frames = <int>[];
    for (var r = 0; r < 200; r += 5) {
      final f = Stopwatch()..start();
      scrollable.position.jumpTo(r * 116.0);
      await tester.pump();
      frames.add(f.elapsedMicroseconds);
    }
    frames.sort();
    final cells = find.byType(GestureDetector).evaluate().length;
    // ignore: avoid_print
    print(
      'TIMING vault first_frame_ms=$firstMs scroll_frames=${frames.length} median_us=${frames[frames.length ~/ 2]} p90_us=${frames[(frames.length * 0.9).floor()]} max_us=${frames.last} live_widgets_with_gestures=$cells',
    );
  });

  testWidgets('quests', (tester) async {
    await sized(tester);
    FocusManager.instance.highlightStrategy = FocusHighlightStrategy.alwaysTraditional;
    await tester.pumpWidget(DidleApp(fixture: fx, page: AppPage.quests));
    await tester.pumpAndSettle();
    await expectLater(find.byType(DidleApp), matchesGoldenFile('goldens2x/quests.png'));
  });

  testWidgets('semantics tree has labels', (tester) async {
    await sized(tester);
    final h = tester.ensureSemantics();
    await tester.pumpWidget(DidleApp(fixture: fx, page: AppPage.quests));
    await tester.pumpAndSettle();
    expect(find.bySemanticsLabel(RegExp('Den of Evil, ready')), findsOneWidget);
    expect(find.bySemanticsLabel('Start Den of Evil'), findsOneWidget);
    await expectLater(tester, meetsGuideline(textContrastGuideline));
    h.dispose();
  });
}

