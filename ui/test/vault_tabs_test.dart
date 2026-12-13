// Vault tab grid (card uivaultart): the reply with the `tabs` block, art over a real local server with the token header,
// items drawn at their w x h footprint, the no-art look, the art retry and a golden. The art here is generated PNGs,
// not game art. Regenerate goldens: flutter test --update-goldens test/vault_tabs_test.dart
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:didle_ui/art/art_cache.dart';
import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/effects/glow.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'vault_actions_test.dart' show FakeActions;

int _crc(List<int> b) {
  var c = 0xFFFFFFFF;
  for (final x in b) {
    c ^= x;
    for (var k = 0; k < 8; k++) {
      c = (c & 1) != 0 ? (c >> 1) ^ 0xEDB88320 : c >> 1;
    }
  }
  return c ^ 0xFFFFFFFF;
}

/// A solid 8x8 PNG whose colour comes from [key] (a lighter top half so a scaled picture has some detail).
Uint8List pngFor(String key) {
  final h = key.codeUnits.fold<int>(7, (a, c) => (a * 31 + c) & 0xFFFFFF);
  final r = 70 + (h & 0x7F),
      g = 70 + ((h >> 8) & 0x7F),
      b = 70 + ((h >> 16) & 0x7F);
  final raw = BytesBuilder();
  for (var y = 0; y < 8; y++) {
    raw.addByte(0);
    for (var x = 0; x < 8; x++) {
      final d = y < 4 ? 40 : 0;
      raw.add([
        r + d > 255 ? 255 : r + d,
        g + d > 255 ? 255 : g + d,
        b + d > 255 ? 255 : b + d,
      ]);
    }
  }
  Uint8List chunk(String t, List<int> d) {
    final body = [...t.codeUnits, ...d];
    final o = BytesBuilder()
      ..add((ByteData(4)..setUint32(0, d.length)).buffer.asUint8List())
      ..add(body)
      ..add((ByteData(4)..setUint32(0, _crc(body))).buffer.asUint8List());
    return o.toBytes();
  }

  final ihdr = ByteData(13)
    ..setUint32(0, 8)
    ..setUint32(4, 8)
    ..setUint8(8, 8)
    ..setUint8(9, 2);
  return Uint8List.fromList([
    137, 80, 78, 71, 13, 10, 26, 10, //
    ...chunk('IHDR', ihdr.buffer.asUint8List()),
    ...chunk('IDAT', zlib.encode(raw.toBytes())),
    ...chunk('IEND', const []),
  ]);
}

class _MapArt implements ArtSource {
  _MapArt(this.have);
  final Set<String> have;
  final calls = <String>[];
  @override
  Future<Uint8List?> fetch(String key) async {
    calls.add(key);
    return have.contains(key) ? pngFor(key) : null;
  }
}

/// A bot stand-in: GET /api/vault (the fixture, the `tab` filter applied) and GET /watch/art/KEY.png behind a token check.
class _FakeBot {
  late final HttpServer srv;
  final seen = <String>[];
  final artHeaders = <String?>[];
  bool artReady = true;
  Future<void> start() async {
    srv = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    srv.listen((rq) async {
      seen.add(rq.uri.toString());
      final p = rq.uri.path;
      if (p == '/api/vault') {
        final j = Map<String, dynamic>.from(fixture('vault_tabs'));
        final tab = rq.uri.queryParameters['tab'];
        if (tab != null) {
          final its = (j['items'] as List)
              .where((i) => (i as Map)['at']['tab'] == tab)
              .toList();
          j['items'] = its;
          j['total'] = its.length;
        }
        rq.response
          ..headers.contentType = ContentType.json
          ..write(jsonEncode(j));
      } else if (p.startsWith('/watch/art/')) {
        artHeaders.add(rq.headers.value('Authorization'));
        final key = p.substring('/watch/art/'.length).replaceAll('.png', '');
        if (!artReady ||
            key == 'item-zzzmissing' ||
            rq.headers.value('Authorization') != 'Bearer tok') {
          rq.response.statusCode = 404;
        } else {
          rq.response
            ..headers.contentType = ContentType('image', 'png')
            ..add(pngFor(key));
        }
      } else {
        rq.response.statusCode = 404;
      }
      await rq.response.close();
    });
  }

  String get base => 'http://127.0.0.1:${srv.port}';
  Future<void> stop() => srv.close(force: true);
}

Widget _app(VaultModel m, EffectsBudget b) => TokenScope(
  tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
  child: BudgetScope(
    budget: b,
    child: Directionality(
      textDirection: TextDirection.ltr,
      child: ColoredBox(
        color: const Color(0xFF0B0908),
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: VaultPanel(model: m, frozenGlow: 0.5),
        ),
      ),
    ),
  ),
);

List<VaultItem> _items() => [
  for (final j in fixture('vault_tabs')['items'] as List)
    VaultItem(j as Map<String, dynamic>),
];

List<VaultTab> _tabs() => [
  for (final j in (fixture('vault_tabs')['tabs'] as Map)['tabs'] as List)
    VaultTab(j as Map<String, dynamic>),
];

const _allArt = {
  'item-invgth',
  'item-invcr',
  'item-invjew~t3c4',
  'item-invrin',
  'item-invamu~t2c9',
  'item-invcm1',
  'item-invcm2',
  'item-invtsc',
  'item-invhp5',
  'item-invbuc',
  'item-invhla',
  'item-invlbt',
  'item-invbow',
};

void main() {
  setUp(
    () => HttpOverrides.global = null,
  ); // real loopback sockets, not the test binding's 400
  test('the fixture rows carry art, tint, position and footprint', () {
    final its = _items();
    expect(its[0].artKey, 'item-invgth');
    expect(its[2].artKey, 'item-invjew~t3c4');
    expect(its[0].at!.w, 2);
    expect(its[0].at!.h, 3);
    expect(VaultItem(const {'id': 'x'}).at, isNull);
    // a currency slot position is not a grid position
    expect(
      VaultItem(const {
        'id': 'x',
        'at': {'tab': 'gems', 'slot': 'ruby'},
      }).at,
      isNull,
    );
  });

  test('tabs: titles and usage as the web page words them', () {
    final t = _tabs();
    expect(
      [for (var i = 0; i < t.length; i++) t[i].title(i)],
      ['Main', 'Tab 2', 'Gems'],
    );
    expect(t[0].usage, '${t[0].used}/80');
    expect(t[2].grid, isFalse);
  });

  test('gridPlaces: a stack is one place with a count, reading order', () {
    final ps = gridPlaces(_items());
    final stack = ps.firstWhere((p) => p.at.x == 7 && p.at.y == 0);
    expect(stack.count, 2);
    expect(ps.length, _items().length - 1);
    expect(ps.first.at.x, 0);
    expect(ps.first.at.y, 0);
  });

  test('cause check: art over the same base and token as the API, then a miss is retried', () async {
    final bot = _FakeBot();
    await bot.start();
    addTearDown(bot.stop);
    // base from the ui-addr file (addrSource) wins over the configured one, as for the API requests
    final api = ApiClient(
      'http://127.0.0.1:1',
      token: 'tok',
      addrSource: () => bot.base,
    );
    addTearDown(api.close);
    final src = HttpArtSource(api);
    addTearDown(src.close);
    expect(await src.fetch('item-invgth'), isNotNull);
    expect(bot.artHeaders.single, 'Bearer tok');
    expect(await src.fetch('item-zzzmissing'), isNull);

    var now = DateTime(2026, 12, 13);
    final cache = ArtCache(src, now: () => now);
    bot.artReady = false; // the bot is still extracting its icons: 404
    expect(await cache.get('item-invrin'), isNull);
    expect(
      cache.known('item-invrin'),
      isTrue,
    ); // remembered for a moment, no hammering
    bot.artReady = true;
    expect(await cache.get('item-invrin'), isNull);
    now = now.add(const Duration(seconds: 16));
    expect(cache.known('item-invrin'), isFalse);
    expect(
      await cache.get('item-invrin'),
      isNotNull,
    ); // the next look finds the art
  });

  test(
    'model: the first load opens the main tab and asks for its items',
    () async {
      final bot = _FakeBot();
      await bot.start();
      addTearDown(bot.stop);
      final api = ApiClient(bot.base, token: 'tok');
      final m = VaultModel(api, art: ArtCache(_MapArt(_allArt)));
      addTearDown(m.dispose);
      await m.load();
      expect(m.tab, 'main');
      expect(m.tabs.length, 3);
      expect(m.gridMode, isTrue);
      expect(bot.seen.last, contains('tab=main'));
      await m.setTab('t2');
      expect(m.items, isEmpty);
      expect(bot.seen.last, contains('tab=t2'));
      await m.setTab('gems');
      expect(m.gridMode, isFalse); // a currency tab falls back to the list
    },
  );

  Future<void> size(WidgetTester t) async {
    t.view.physicalSize = const Size(560, 560);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
  }

  testWidgets(
    'tab grid: items at their footprint, art, no-art look, stack count',
    (t) async {
      await size(t);
      final b = EffectsBudget();
      addTearDown(b.dispose);
      final m = VaultModel(null, art: ArtCache(_MapArt(_allArt)))
        ..seed(_items(), tabs: _tabs(), tab: 'main');
      await t.pumpWidget(_app(m, b));
      await t.runAsync(
        () => Future<void>.delayed(const Duration(milliseconds: 100)),
      );
      await t.pump();

      expect(find.text('Main'), findsOneWidget);
      expect(find.text('Tab 2'), findsOneWidget);
      expect(find.text('Gems'), findsOneWidget);
      final grid = t.getSize(find.byKey(const ValueKey('vault-tab-grid')));
      final cs = grid.width / 10;
      expect(grid.height, closeTo(cs * 8, 0.01));
      // the plate is 2 x 3 cells, at the top left
      final plate = find.byKey(const ValueKey('vault-place-0'));
      expect(t.getSize(plate).width, closeTo(cs * 2, 0.01));
      expect(t.getSize(plate).height, closeTo(cs * 3, 0.01));
      expect(
        t.getTopLeft(plate) -
            t.getTopLeft(find.byKey(const ValueKey('vault-tab-grid'))),
        Offset.zero,
      );
      final cm2 = find.byKey(
        const ValueKey('vault-place-6'),
      ); // 1 x 2 charm at x 6
      expect(t.getSize(cm2).height, closeTo(cs * 2, 0.01));
      expect(
        t.getTopLeft(cm2).dx -
            t.getTopLeft(find.byKey(const ValueKey('vault-tab-grid'))).dx,
        closeTo(cs * 6, 0.01),
      );
      // art for all but the missing one, which gets the no-art look with its name
      expect(
        find.byType(Image),
        findsNWidgets(_items().length - 2),
      ); // minus the missing icon and the hidden stack twin
      // decode the pictures before the golden (the first frame shows them undecoded)
      await t.runAsync(() async {
        for (final e in find.byType(Image).evaluate()) {
          await precacheImage((e.widget as Image).image, e);
        }
      });
      await t.pump();
      expect(find.byKey(const ValueKey('no-art')), findsOneWidget);
      expect(find.text('Mystery Relic'), findsOneWidget);
      expect(find.byKey(const ValueKey('stack-7')), findsOneWidget);
      await expectLater(
        find.byType(VaultPanel),
        matchesGoldenFile(
          'goldens/${Platform.operatingSystem}/vault_tabs_grid.png',
        ),
      );
    },
  );

  testWidgets(
    'tab grid: arrow keys move over the places, the tooltip follows',
    (t) async {
      await size(t);
      final b = EffectsBudget();
      addTearDown(b.dispose);
      final m = VaultModel(null, art: ArtCache(_MapArt(_allArt)))
        ..seed(_items(), tabs: _tabs(), tab: 'main');
      await t.pumpWidget(_app(m, b));
      await t.sendKeyEvent(
        LogicalKeyboardKey.arrowRight,
      ); // nothing under the cursor yet: first place
      await t.sendKeyEvent(LogicalKeyboardKey.arrowRight); // plate -> scepter
      await t.pump(const Duration(milliseconds: 450));
      await t.pump();
      expect(find.text('Doom Scepter'), findsWidgets); // the tooltip title
      await t.sendKeyEvent(
        LogicalKeyboardKey.arrowDown,
      ); // scepter -> belt below it
      await t.pump(const Duration(milliseconds: 450));
      await t.pump();
      expect(find.text('Vampirefang Belt'), findsWidgets);
      await t.sendKeyEvent(LogicalKeyboardKey.escape);
      await t.pump();
    },
  );

  testWidgets('tab strip: a tap on a label opens that tab', (t) async {
    await size(t);
    final b = EffectsBudget();
    addTearDown(b.dispose);
    final bot = _FakeBot();
    await t.runAsync(bot.start);
    addTearDown(() => t.runAsync(bot.stop));
    final m = VaultModel(
      ApiClient(bot.base, token: 'tok'),
      art: ArtCache(_MapArt(_allArt)),
    );
    addTearDown(m.dispose);
    await t.runAsync(m.load);
    await t.pumpWidget(_app(m, b));
    await t.tap(find.text('Tab 2'));
    await t.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 100)),
    );
    await t.pump();
    expect(m.tab, 't2');
    expect(bot.seen.last, contains('tab=t2'));
  });

  group('mouse selection', () {
    testWidgets(
      'a click selects, hover only previews, the pick survives leaving the cell',
      (t) async {
        await size(t);
        final b = EffectsBudget();
        addTearDown(b.dispose);
        final m = VaultModel(
          null,
          art: ArtCache(_MapArt(_allArt)),
          actions: FakeActions(),
        )..seed(_items(), tabs: _tabs(), tab: 'main');
        await t.pumpWidget(_app(m, b));
        expect(
          find.textContaining('Click an item'),
          findsOneWidget,
          reason: 'step 1',
        );
        final cell = find.byKey(const ValueKey('vault-cell-0'));
        // hover alone selects nothing
        final g = await t.createGesture(kind: PointerDeviceKind.mouse);
        await g.addPointer(location: Offset.zero);
        await g.moveTo(t.getCenter(cell));
        await t.pump();
        expect(
          find.textContaining('Click an item'),
          findsOneWidget,
          reason: 'step 2',
        );
        // a click selects; the verbs light up and stay lit when the pointer goes to the bar
        await g.down(t.getCenter(cell));
        await g.up();
        await t.pump();
        expect(
          find.textContaining('Click an item'),
          findsNothing,
          reason: 'step 3',
        );
        await g.moveTo(const Offset(5, 5));
        await t.pump();
        expect(
          find.textContaining('Click an item'),
          findsNothing,
          reason: 'step 4',
        );
        // another click moves the pick; empty ground clears it
        await g.down(t.getCenter(find.byKey(const ValueKey('vault-cell-1'))));
        await g.up();
        await t.pump();
        expect(
          find.textContaining('Click an item'),
          findsNothing,
          reason: 'step 5',
        );
        // a point of the grid that no item covers
        final gr = t.getRect(find.byKey(const ValueKey('vault-tab-grid')));
        final places = [
          for (final e
              in find
                  .byWidgetPredicate(
                    (w) => w.key.toString().startsWith("[<'vault-place-"),
                  )
                  .evaluate())
            t.getRect(find.byElementPredicate((x) => x == e)),
        ];
        Offset? free;
        for (var y = gr.top + 3; y < gr.bottom && free == null; y += 10) {
          for (var x = gr.left + 3; x < gr.right; x += 10) {
            if (!places.any((r) => r.contains(Offset(x, y)))) {
              free = Offset(x, y);
              break;
            }
          }
        }
        expect(free, isNotNull);
        await g.down(free!);
        await g.up();
        await t.pump();
        expect(
          find.textContaining('Click an item'),
          findsOneWidget,
          reason: 'step 6',
        );
      },
    );

    testWidgets('arrow keys work with no click after the grid opens', (
      t,
    ) async {
      await size(t);
      final b = EffectsBudget();
      addTearDown(b.dispose);
      final m = VaultModel(
        null,
        art: ArtCache(_MapArt(_allArt)),
        actions: FakeActions(),
      )..seed(_items(), tabs: _tabs(), tab: 'main');
      await t.pumpWidget(_app(m, b));
      await t.pump();
      await t.sendKeyEvent(LogicalKeyboardKey.arrowRight);
      await t.pump();
      expect(
        find.textContaining('Click an item'),
        findsNothing,
        reason: 'step 7',
      );
    });
  });
}
