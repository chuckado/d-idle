import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:didle_ui/layout/panel_zoom.dart';

void main() {
  const half = Size(halfPanelWidth, halfPanelHeight);
  test('largest step that fits, never below 1x', () {
    expect(zoomStepFor(half, const Size(400, 537)), 1);
    expect(zoomStepFor(half, const Size(100, 100)), 1);
    expect(zoomStepFor(half, const Size(500, 700)), 1.25);
    expect(zoomStepFor(half, const Size(800, 1074)), 2);
    expect(zoomStepFor(half, const Size(799, 1074)), 1.5);
    expect(zoomStepFor(half, const Size(5000, 5000)), 3);
  });
  test('the limiting axis decides', () {
    expect(zoomStepFor(half, const Size(2000, 540)), 1);
    expect(zoomStepFor(half, const Size(420, 2000)), 1);
  });
  test('monotone in width and height; deterministic', () {
    for (final h in [500.0, 600.0, 800.0, 1000.0, 1200.0]) {
      var prev = 0.0;
      for (var w = 300.0; w <= 2000; w += 7) {
        final z = zoomStepFor(half, Size(w, h));
        expect(z, greaterThanOrEqualTo(prev));
        expect(z, zoomStepFor(half, Size(w, h)));
        prev = z;
      }
    }
    for (final w in [700.0, 900.0, 1300.0, 1800.0]) {
      var prev = 0.0;
      for (var h = 300.0; h <= 2000; h += 7) {
        final z = zoomStepFor(half, Size(w, h));
        expect(z, greaterThanOrEqualTo(prev));
        prev = z;
      }
    }
  });
  test('defined at the reference widths and heights', () {
    for (final w in [700.0, 900.0, 1300.0, 1800.0]) {
      for (final h in [500.0, 700.0, 900.0, 1100.0]) {
        final z = zoomStepFor(half, Size(w, h));
        expect(defaultZoomSteps, contains(z));
        if (fitsAtOne(half, Size(w, h))) {
          expect(half.width * z, lessThanOrEqualTo(w));
          expect(half.height * z, lessThanOrEqualTo(h));
        }
      }
    }
  });
  test('unbounded free area and bad design', () {
    expect(zoomStepFor(half, const Size(double.infinity, 900)), 1);
    expect(
      () => zoomStepFor(Size.zero, const Size(10, 10)),
      throwsArgumentError,
    );
  });
  testWidgets('widget lays the child out at the step size', (t) async {
    await t.binding.setSurfaceSize(const Size(1000, 1200));
    addTearDown(() => t.binding.setSurfaceSize(null));
    Future<Size> sized(Size free) async {
      await t.pumpWidget(
        Directionality(
          textDirection: TextDirection.ltr,
          child: Center(
            child: SizedBox.fromSize(
              size: free,
              child: const PanelZoom(
                design: half,
                child: SizedBox.expand(key: Key('p')),
              ),
            ),
          ),
        ),
      );
      final f = find.byKey(const Key('p'));
      final d = t.getBottomRight(f) - t.getTopLeft(f);
      return Size(d.dx, d.dy);
    }

    expect(await sized(const Size(820, 1100)), const Size(800, 1074));
    expect(await sized(const Size(500, 700)), const Size(500, 671.25));
    // Below 1x the panel scales down to fit instead of clipping.
    final small = await sized(const Size(200, 400));
    expect(small.width, lessThanOrEqualTo(200));
    expect(small.height, lessThanOrEqualTo(400));
  });
}
