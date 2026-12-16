// Video sizing: height first, never above 2x the source, fits at the four window widths (card uiresp5).
import 'package:didle_ui/panels/video_panel.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  const a = 4 / 3;
  test('height first: a short window shrinks the box, aspect kept', () {
    final s = videoBoxSize(
      maxWidth: 1000,
      freeHeight: 300,
      aspect: a,
      sourceWidth: 800,
    );
    expect(s.height, closeTo(300, 0.01));
    expect(s.width / s.height, closeTo(a, 0.001));
  });
  test('never above 2x the source width', () {
    final s = videoBoxSize(
      maxWidth: 3000,
      freeHeight: 3000,
      aspect: a,
      sourceWidth: 800,
    );
    expect(s.width, 1600);
    expect(s.height, closeTo(1200, 0.01));
  });
  for (final w in [700.0, 900.0, 1300.0, 1800.0]) {
    test('fits at window width $w', () {
      final s = videoBoxSize(
        maxWidth: w - 220,
        freeHeight: 700,
        aspect: a,
        sourceWidth: 800,
      );
      expect(s.width, lessThanOrEqualTo(w - 220));
      expect(s.height, lessThanOrEqualTo(700));
      expect(s.width, lessThanOrEqualTo(1600));
    });
  }
}
