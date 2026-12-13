// Item art: key rule, cache (one fetch per key, misses cached, parallel limit) and the cell fallback.
import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:didle_ui/art/art_cache.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

// A 1x1 PNG.
final _png = Uint8List.fromList(const [
  137,
  80,
  78,
  71,
  13,
  10,
  26,
  10,
  0,
  0,
  0,
  13,
  73,
  72,
  68,
  82,
  0,
  0,
  0,
  1,
  0,
  0,
  0,
  1,
  8,
  6,
  0,
  0,
  0,
  31,
  21,
  196,
  137,
  0,
  0,
  0,
  13,
  73,
  68,
  65,
  84,
  120,
  218,
  99,
  252,
  207,
  192,
  80,
  15,
  0,
  4,
  133,
  1,
  128,
  132,
  169,
  140,
  33,
  0,
  0,
  0,
  0,
  73,
  69,
  78,
  68,
  174,
  66,
  96,
  130,
]);

class _Fake implements ArtSource {
  _Fake(this.have);
  final Set<String> have;
  final calls = <String>[];
  int live = 0, peak = 0;
  Completer<void>? gate;
  @override
  Future<Uint8List?> fetch(String key) async {
    calls.add(key);
    live++;
    if (live > peak) peak = live;
    await gate?.future;
    live--;
    return have.contains(key) ? _png : null;
  }
}

void main() {
  test('artKey follows the web rule', () {
    expect(artKey('invcap'), 'item-invcap');
    expect(artKey('invcap', 't3c5'), 'item-invcap~t3c5');
    expect(artKey('invcap', 'junk'), 'item-invcap');
    expect(artKey(''), '');
    expect(artKey('../x'), '');
    expect(artKey('A'), '');
  });

  test('cache: one fetch per key, a miss is remembered', () async {
    final f = _Fake({'item-a'});
    final c = ArtCache(f);
    expect(await Future.wait([c.get('item-a'), c.get('item-a')]), [_png, _png]);
    expect(await c.get('item-b'), isNull);
    expect(await c.get('item-b'), isNull);
    expect(f.calls, ['item-a', 'item-b']);
    expect(c.peek('item-a'), _png);
    expect(c.known('item-b'), isTrue);
  });

  test('cache: at most `parallel` fetches at once, all finish', () async {
    final f = _Fake({for (var i = 0; i < 10; i++) 'item-k$i'})
      ..gate = Completer<void>();
    final c = ArtCache(f, parallel: 3);
    final all = Future.wait([for (var i = 0; i < 10; i++) c.get('item-k$i')]);
    await Future<void>.delayed(Duration.zero);
    expect(f.peak, 3);
    f.gate!.complete();
    expect((await all).every((b) => b != null), isTrue);
    expect(f.peak, 3);
  });

  testWidgets('vault cell shows the glyph without art, the image with it', (
    t,
  ) async {
    t.view.physicalSize = const Size(560, 520);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final raw =
        (fixture('vault_grid')['items'] as List).first as Map<String, dynamic>;
    final withArt = VaultItem({...raw, 'art': 'invcap', 'tint': 't1c2'});
    expect(withArt.artKey, 'item-invcap~t1c2');
    final f = _Fake({'item-invcap~t1c2'});
    final m = VaultModel(null, art: ArtCache(f))..seed([withArt]);
    await t.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: SizedBox(width: 400, height: 300, child: VaultPanel(model: m)),
        ),
      ),
    );
    expect(
      find.byKey(const ValueKey('no-art')),
      findsOneWidget,
    ); // while it loads: name on a hatched ground
    expect(find.text(withArt.name), findsOneWidget);
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await t.pump();
    expect(f.calls, ['item-invcap~t1c2']);
    expect(find.byType(Image), findsOneWidget);
    expect(find.byKey(const ValueKey('no-art')), findsNothing);
  });

  test(
    'identified: absent flag reads as not identified (as data/models.dart)',
    () {
      expect(VaultItem(const {'id': 'x'}).identified, isFalse);
      expect(
        VaultItem(const {'id': 'x', 'identified': true}).identified,
        isTrue,
      );
    },
  );
}
