import 'package:didle_ui/shot.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  main2();
  test('shotDelay reads SHOT_DELAY_MS, bad or negative is zero', () {
    expect(
      shotDelay({'SHOT_DELAY_MS': '2500'}),
      const Duration(milliseconds: 2500),
    );
    expect(shotDelay({'SHOT_DELAY_MS': 'x'}), Duration.zero);
    expect(shotDelay({'SHOT_DELAY_MS': '-5'}), Duration.zero);
    expect(shotDelay({}), Duration.zero);
  });

  test('isLoadingText matches the section placeholders only', () {
    expect(isLoadingText('Loading builds...'), isTrue);
    expect(isLoadingText('Loading the vault...'), isTrue);
    expect(isLoadingText('Builds'), isFalse);
    expect(isLoadingText('Builds unavailable'), isFalse);
  });

  testWidgets(
    'settleForShot waits until the loading text is gone, then times out',
    (t) async {
      var loading = true;
      await t.pumpWidget(
        RepaintBoundary(key: shotKey, child: const SizedBox()),
      );
      var done = false;
      final f = settleForShot(
        env: {},
        frames: false,
        loading: (_) => loading,
      ).then((_) => done = true);
      await t.pump(const Duration(milliseconds: 300));
      expect(done, isFalse);
      loading = false;
      await t.pump(const Duration(milliseconds: 300));
      await f;
      expect(done, isTrue);
    },
  );

  testWidgets('settleForShot shoots anyway after the timeout', (t) async {
    await t.pumpWidget(RepaintBoundary(key: shotKey, child: const SizedBox()));
    final f = settleForShot(
      env: {},
      frames: false,
      timeout: const Duration(milliseconds: 250),
      loading: (_) => true,
    );
    for (var i = 0; i < 8; i++) {
      await t.pump(const Duration(milliseconds: 100));
    }
    await f;
  });
}

void main2() {
  testWidgets('default detector sees a Loading Text in the tree', (t) async {
    await t.pumpWidget(
      Directionality(
        textDirection: TextDirection.ltr,
        child: RepaintBoundary(
          key: shotKey,
          child: Column(
            children: [
              ListenableBuilder(
                listenable: ValueNotifier(0),
                builder: (c, _) => const Text('Loading builds...'),
              ),
            ],
          ),
        ),
      ),
    );
    var done = false;
    final f = settleForShot(env: {}, frames: false).then((_) => done = true);
    await t.pump(const Duration(milliseconds: 1000));
    expect(done, isFalse);
    await t.pumpWidget(const SizedBox());
    await t.pump(const Duration(seconds: 20));
    await f;
  });
}
