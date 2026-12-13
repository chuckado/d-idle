// Feed pickups carry a quality word; a null gold reading is not 0 gold.
import 'package:didle_ui/data/models.dart' hide LogRow;
import 'package:didle_ui/live/live_api.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('log row keeps the pickup quality', () {
    final r = LogRow({
      'id': 'a',
      'kind': 'drop',
      'text': 'Found X',
      'quality': 'unique',
    });
    expect(r.quality, 'unique');
    expect(LogRow({'kind': 'kill', 'text': 'x'}).quality, '');
  });

  test('null gold is unknown, zero gold is known', () {
    final nul = HeroStatus({'gold': null, 'stashGold': null});
    expect((nul.goldKnown, nul.stashKnown, nul.gold), (false, false, 0));
    final zero = HeroStatus({'gold': 0, 'stashGold': 5});
    expect((zero.goldKnown, zero.stashKnown, zero.stashGold), (true, true, 5));
  });
}
