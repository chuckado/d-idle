// Tripwire probe 2, layout half (card tripprobe): the shell at three window sizes and device pixel ratios 1, 1.5, 2.
// Logical layout must be identical across ratios, no overflow error, and the 1 px divider must land on whole physical
// pixels or the test reports how it does not (printed, not asserted: this is a measurement).
import 'dart:io';
import 'dart:ui' as ui;

import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/probe/probe_app.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  final sizes = [
    const Size(800, 560),
    const Size(1000, 640),
    const Size(1280, 800),
    const Size(1600, 900),
  ];
  final ratios = [1.0, 1.5, 2.0];
  final layout = <Size, Map<double, List<String>>>{};

  for (final sz in sizes) {
    for (final r in ratios) {
      testWidgets('shell ${sz.width.toInt()}x${sz.height.toInt()} @${r}x', (
        t,
      ) async {
        t.view.devicePixelRatio = r;
        t.view.physicalSize = sz * r;
        addTearDown(t.view.reset);
        final b = EffectsBudget(
          policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
        );
        addTearDown(b.dispose);
        final key = GlobalKey();
        await t.pumpWidget(
          RepaintBoundary(
            key: key,
            child: ProbeApp(
              tokens: Tokens.parse(
                File('assets/tokens.json').readAsStringSync(),
              ),
              budget: b,
            ),
          ),
        );
        await t.pump(const Duration(milliseconds: 400));
        expect(t.takeException(), isNull, reason: 'overflow or layout error');
        // every Text and the field: logical rect, rounded to 1/1000
        final rects = <String>[];
        for (final e in find.byType(RichText).evaluate()) {
          final ro = e.renderObject as RenderBox;
          final o = ro.localToGlobal(Offset.zero);
          rects.add(
            '${o.dx.toStringAsFixed(3)},${o.dy.toStringAsFixed(3)},${ro.size.width.toStringAsFixed(3)},${ro.size.height.toStringAsFixed(3)}',
          );
        }
        layout.putIfAbsent(sz, () => {})[r] = rects;
        // divider pixels at this ratio (the test binding renders on the CPU raster, so this is geometry, not GPU)
        final rb =
            key.currentContext!.findRenderObject() as RenderRepaintBoundary;
        final img = await t.runAsync(() => rb.toImage(pixelRatio: r));
        final raw = (await t.runAsync(
          () => img!.toByteData(format: ui.ImageByteFormat.rawRgba),
        ))!;
        final sbw = sz.width < 1100 ? 56.0 : 200.0;
        final x0 = (sbw * r).floor() - 2, y = (img!.height * 0.75).floor();
        final run = [
          for (var x = x0; x < x0 + 6; x++)
            [
              for (var k = 0; k < 3; k++)
                raw
                    .getUint8((y * img.width + x) * 4 + k)
                    .toRadixString(16)
                    .padLeft(2, '0'),
            ].join(),
        ];
        // ignore: avoid_print
        print(
          'PROBE scale ${sz.width.toInt()}x${sz.height.toInt()} @$r divider-run $run',
        );
      });
    }
  }

  tearDownAll(() {
    for (final sz in sizes) {
      final m = layout[sz]!;
      final same = ratios.every((r) => m[r]!.join('|') == m[1.0]!.join('|'));
      // ignore: avoid_print
      print(
        'PROBE layout ${sz.width.toInt()}x${sz.height.toInt()} identical-across-ratios=$same',
      );
    }
  });
}
