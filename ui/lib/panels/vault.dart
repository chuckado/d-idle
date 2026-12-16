// Vault grid: every vaulted item as a cell (virtualised), a keyboard cursor, an item tooltip after 400 ms on the cursor and a
// rarity glow on the cell under it. Data: GET /api/vault (pages of 200) and GET /api/vault/item/<id> `tipView`
// (docs/watch.md "First Flutter slice map"). Cells show the game art from /watch/art/<key>.png (lib/art) with the first
// letter of the name as the fallback while it loads or when the bot has no art.
import 'dart:async';
import 'dart:io' show Platform;
import 'dart:math' as math;

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../art/art_cache.dart' as art_;
import '../art/art_cache.dart' show ArtCache, ArtImage, HttpArtSource;
import '../data/client.dart';
import '../data/session.dart';
import '../effects/glow.dart';
import '../live/action_api.dart';
import '../theme/rarity_cue.dart';
import '../theme/tokens.dart';
import '../theme/typography.dart';
import 'section_bits.dart';
import 'vault_actions.dart';

class VaultItem {
  VaultItem(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      code = j['code'] as String? ?? '',
      name = j['name'] as String? ?? '',
      quality = j['quality'] as String? ?? 'normal',
      ilvl = (j['ilvl'] as num?)?.toInt() ?? 0,
      // Same default as data/models.dart: a reply without the flag is not claimed identified. The bot always sends it.
      identified = j['identified'] as bool? ?? false,
      art = j['art'] as String? ?? '',
      tint = j['tint'] as String? ?? '',
      baseName = ((j['base'] as Map?)?['name']) as String? ?? '',
      props = [for (final p in (j['props'] as List?) ?? const []) '$p'],
      sockets = (j['sockets'] as num?)?.toInt() ?? 0,
      kind = j['kind'] as String? ?? '',
      pin = j['pin'] as bool? ?? false,
      sellPrice = (j['sellPrice'] as num?)?.toInt() ?? 0,
      at = j['at'] is Map && (j['at'] as Map)['slot'] == null
          ? VaultAt(
              (j['at'] as Map)['tab'] as String? ?? '',
              (((j['at'] as Map)['x']) as num?)?.toInt() ?? 0,
              (((j['at'] as Map)['y']) as num?)?.toInt() ?? 0,
              (j['w'] as num?)?.toInt() ??
                  (((j['at'] as Map)['w']) as num?)?.toInt() ??
                  1,
              (j['h'] as num?)?.toInt() ??
                  (((j['at'] as Map)['h']) as num?)?.toInt() ??
                  1,
            )
          : null;
  final String id, code, name, quality, baseName, art, tint, kind;

  /// Pinned records stay out of the automatic trim (V internal/watch/vaultapi.go VaultItem.Pin).
  final bool pin;
  final int ilvl, sockets, sellPrice;

  /// Grid position and footprint (server: loot.vaultTabs on); null on the shelf, a currency slot, or with tabs off.
  final VaultAt? at;
  final bool identified;
  final List<String> props;
  Rarity get rarity => rarityOf(quality);

  /// Key for `/watch/art/KEY.png`, empty without an icon name.
  String get artKey => art_.artKey(art, tint);

  /// A ring goes on the left or the right hand; the player picks (U: `kind` is "ring" or the code "rin" for rings).
  bool get isRing => kind == 'ring' || code == 'rin';
  String get glyph => (name.isEmpty ? code : name).characters.first;
}

/// A cell position on a tab grid with the item's footprint in cells (w by h).
class VaultAt {
  const VaultAt(this.tab, this.x, this.y, this.w, this.h);
  final String tab;
  final int x, y, w, h;
}

/// One tab of the `tabs` block of GET /api/vault (web: vault-logic.js tabTitle, tabUsage).
class VaultTab {
  VaultTab(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      kind = j['kind'] as String? ?? '',
      name = j['name'] as String? ?? '',
      grid = j['grid'] as bool? ?? false,
      cols = (j['cols'] as num?)?.toInt() ?? 0,
      rows = (j['rows'] as num?)?.toInt() ?? 0,
      used = (j['used'] as num?)?.toInt() ?? 0,
      cells = (j['cells'] as num?)?.toInt() ?? 0;
  final String id, kind, name;
  final bool grid;
  final int cols, rows, used, cells;

  String title(int i) {
    if (name.isNotEmpty) return name;
    const kinds = {'main': 'Main', 'gems': 'Gems', 'runes': 'Runes'};
    final k = kinds[kind];
    if (k != null) return k;
    final m = RegExp(r'^t(\d{1,4})$').firstMatch(id);
    return 'Tab ${m != null ? m.group(1) : i + 1}';
  }

  String get usage => grid ? '$used/$cells' : '$used';
  bool get full => grid && cells > 0 && used >= cells;
}

class TipLine {
  const TipLine(this.k, this.t);
  final String k, t;
}

/// The finished tooltip: `tipView` of the item reply, or [VaultTip.fromItem] when the server has none.
class VaultTip {
  const VaultTip(this.rarity, this.title, this.lines, this.badges);
  factory VaultTip.fromJson(Map<String, dynamic> j) => VaultTip(
    rarityOf(((j['cls'] as String?) ?? '').replaceFirst('q-', '')),
    j['title'] as String? ?? '',
    [
      for (final l in (j['lines'] as List?) ?? const [])
        TipLine((l as Map)['k'] as String? ?? '', l['t'] as String? ?? ''),
    ],
    [for (final b in (j['badges'] as List?) ?? const []) '$b'],
  );

  /// Fallback from the list row (name, base, sockets, properties, level, price); a short port of the server's builder.
  factory VaultTip.fromItem(VaultItem it) => VaultTip(
    it.rarity,
    it.name.isEmpty ? it.code : it.name,
    [
      if (it.baseName.isNotEmpty && it.baseName != it.name)
        TipLine('type', it.baseName),
      if (it.sockets > 0) TipLine('sock', 'Socketed (0/${it.sockets})'),
      for (final p in it.props) TipLine('prop', p),
      if (!it.identified) const TipLine('bad', 'Unidentified'),
      if (it.ilvl > 0) TipLine('meta', 'Item level: ${it.ilvl}'),
      if (it.sellPrice > 0) TipLine('meta', 'Base price ${it.sellPrice} gold'),
    ],
    const [],
  );
  final Rarity rarity;
  final String title;
  final List<TipLine> lines;
  final List<String> badges;
}

enum VaultState { loading, ok, empty, error }

class VaultModel extends ChangeNotifier {
  VaultModel(
    this.api, {
    this.retry = const Duration(seconds: 2),
    this.initialCursor,
    this.session,
    this.actions,
    ArtCache? art,
  }) : art = art ?? (api == null ? null : ArtCache(HttpArtSource(api)));
  final ApiClient? api;

  /// Item icons; null (no api) leaves the glyph cells.
  final ArtCache? art;

  /// The answer-listener seam of the item verbs (Sell, Equip, Identify); null leaves the grid read-only.
  final ActionApi? actions;

  /// The window's shared connection: when given, no stream of its own and the client is not closed here.
  final Session? session;

  /// Cell to put the cursor on at first paint (screenshot and measurement harness, env D2_HOVER).
  final int? initialCursor;
  final Duration retry;
  VaultState state = VaultState.loading;
  String error = '';
  List<VaultItem> items = const [];
  int total = 0;

  /// The vault's tabs (empty with loot.vaultTabs off: the list view) and the open one.
  List<VaultTab> tabs = const [];
  String tab = '';
  VaultTab? get openTab {
    for (final t in tabs) {
      if (t.id == tab) return t;
    }
    return null;
  }

  /// True when the open tab is drawn as the game's grid.
  bool get gridMode => openTab?.grid ?? false;
  final _tips = <String, VaultTip>{};
  bool _stop = false;
  Timer? _debounce;
  StreamSubscription<Change>? _sub;

  @visibleForTesting
  void seed(
    List<VaultItem> its, {
    int? total,
    List<VaultTab>? tabs,
    String? tab,
  }) {
    if (tabs != null) this.tabs = tabs;
    if (tab != null) this.tab = tab;
    items = its;
    this.total = total ?? its.length;
    state = its.isEmpty ? VaultState.empty : VaultState.ok;
    notifyListeners();
  }

  @visibleForTesting
  void fail(String e) {
    error = e;
    state = VaultState.error;
    notifyListeners();
  }

  /// Loads, then re-loads on every SSE change; reconnects after [retry]. Never throws.
  Future<void> run() async {
    final sess = session;
    if (sess != null) {
      _sub = sess.changes.listen((c) {
        if (!c.has('vault')) return;
        _debounce?.cancel();
        _debounce = Timer(const Duration(milliseconds: 300), () async {
          try {
            await load();
          } catch (e) {
            if (items.isEmpty) fail('$e');
          }
        });
      });
      try {
        await load();
      } catch (e) {
        if (items.isEmpty) fail('$e');
      }
      return;
    }
    while (!_stop) {
      try {
        await load();
        await for (final _ in api!.changes()) {
          _debounce?.cancel();
          _debounce = Timer(
            const Duration(milliseconds: 300),
            () => load().catchError((_) {}),
          );
        }
      } catch (e) {
        if (items.isEmpty) fail('$e');
      }
      if (!_stop) await Future<void>.delayed(retry);
    }
  }

  /// Opens a tab and loads its items.
  Future<void> setTab(String id) async {
    if (id == tab) return;
    tab = id;
    notifyListeners();
    await load();
  }

  /// The tab to open: the remembered one while it exists, else the main tab, else the first (web: pickTab).
  static String pickTab(List<VaultTab> tabs, String want) {
    if (tabs.isEmpty) return '';
    if (tabs.any((t) => t.id == want)) return want;
    return (tabs.where((t) => t.kind == 'main').firstOrNull ?? tabs.first).id;
  }

  Future<void> load() async {
    final out = <VaultItem>[];
    var total = 0;
    var tabs = this.tabs;
    var want = tab;
    // 2000 cells is the planned ceiling of the grid (card 69116): stop paging there.
    while (out.length < 2000) {
      final q = want.isEmpty ? '' : '&tab=${Uri.encodeQueryComponent(want)}';
      final j = await api!.getJson(
        '/api/vault?limit=200&offset=${out.length}$q',
      );
      total = (j['total'] as num?)?.toInt() ?? 0;
      if (out.isEmpty && j['tabs'] is Map) {
        tabs = [
          for (final t in ((j['tabs'] as Map)['tabs'] as List?) ?? const [])
            VaultTab(t as Map<String, dynamic>),
        ];
        final pick = pickTab(tabs, want);
        if (pick != want) {
          // First load, or the tab went away: this page held every tab's items, ask again for the one that opens.
          want = pick;
          continue;
        }
      }
      final page = [
        for (final m in (j['items'] as List?) ?? const [])
          VaultItem(m as Map<String, dynamic>),
      ];
      out.addAll(page);
      if (page.isEmpty || out.length >= total) break;
    }
    seed(out, total: total, tabs: tabs, tab: want);
  }

  Future<VaultTip> tip(VaultItem it) async {
    final c = _tips[it.id];
    if (c != null) return c;
    var t = VaultTip.fromItem(it);
    try {
      final j = await api?.getJson('/api/vault/item/${it.id}');
      final tv = j?['tipView'];
      if (tv is Map<String, dynamic>) t = VaultTip.fromJson(tv);
    } catch (_) {}
    return _tips[it.id] = t;
  }

  @override
  void dispose() {
    _stop = true;
    _debounce?.cancel();
    _sub?.cancel();
    if (session == null) api?.close();
    super.dispose();
  }
}

const _cell = 60.0,
    _gap = 6.0,
    _gridCell = 40.0,
        // Card uiresp4 (docs/research/ui-responsive-layout-2026-12-16.md 8.6): the tab-grid cell grows to 64 px and moves in 4 px
        // steps (opinion, tried against screenshots later); tokens.json keeps 24 as the floor. tokens.json is outside this card's owns.
        vaultCellCap =
        64.0,
    vaultCellStep = 4.0,
    _tipDelay = Duration(milliseconds: 400);

class VaultPanel extends StatefulWidget {
  const VaultPanel({
    super.key,
    required this.model,
    this.frozenGlow,
    this.scroll,
  });
  final VaultModel model;

  /// Optional outside controller (the scroll bench drives it).
  final ScrollController? scroll;

  /// Fixed glow phase for goldens.
  final double? frozenGlow;
  @override
  State<VaultPanel> createState() => _VaultPanelState();
}

class _VaultPanelState extends State<VaultPanel> {
  final _focus = FocusNode(debugLabel: 'vault grid');
  late final _scroll = widget.scroll ?? ScrollController();
  final _cursor = ValueNotifier<int?>(null);
  final _wear = WearSet();
  int _cols = 1;
  double _cs = _gridCell; // cell size of the tab grid at the current width
  double _cx =
      0; // left edge of the centered grid inside the panel (tooltip anchor)
  double _lc = _cell; // cell size of the list grid at the current width
  int? _tipIndex;
  int? _hovered;
  bool _focusTaken = false;
  bool _initDone = false;
  VaultTip? _tip;
  Timer? _timer;

  VaultModel get m => widget.model;

  /// Id of the selected item: the detail pane and the selection follow the item through a data refresh, not its index.
  String? _selId;

  @override
  void initState() {
    super.initState();
    _cursor.addListener(_cursorMoved);
    m.addListener(_resync);
  }

  @override
  void didUpdateWidget(VaultPanel old) {
    super.didUpdateWidget(old);
    if (old.model != m) {
      old.model.removeListener(_resync);
      m.addListener(_resync);
    }
  }

  void _cursorMoved() {
    final i = _cursor.value;
    _selId = i != null && i < m.items.length ? m.items[i].id : null;
  }

  /// After a re-read the same item may sit at another index (or be gone): keep the selection on its id.
  void _resync() {
    final id = _selId;
    if (id == null || m.state != VaultState.ok) return;
    final i = m.items.indexWhere((e) => e.id == id);
    _cursor.value = i < 0 ? null : i;
  }

  @override
  void dispose() {
    m.removeListener(_resync);
    _cursor.removeListener(_cursorMoved);
    _timer?.cancel();
    _focus.dispose();
    if (widget.scroll == null) _scroll.dispose();
    _cursor.dispose();
    super.dispose();
  }

  /// Moves the selection (keyboard or click). It stays until another item is picked or it is cleared; the verb bar acts on it.
  void _setCursor(int? i) {
    if (_cursor.value == i) return;
    _cursor.value = i;
    _showTipFor(i);
  }

  bool _cellDown = false;

  /// A press on an item selects it (the cell runs first, the grid after); a press on empty ground clears the selection.
  void _gridDown(PointerDownEvent _) {
    _focus.requestFocus();
    if (!_cellDown) _setCursor(null);
    _cellDown = false;
  }

  void _select(int? i) {
    _cellDown = true;
    // A second click on the selected item closes its detail pane.
    _setCursor(i != null && _cursor.value == i ? null : i);
  }

  /// Pointer hover only previews the tooltip; it never changes the selection.
  void _hover(int? i) => _showTipFor(i ?? _cursor.value);

  /// The tooltip follows 400 ms later and goes away at once on a move.
  void _showTipFor(int? i) {
    _timer?.cancel();
    _hovered = i;
    if (_tipIndex != null) setState(() => _tipIndex = _tip = null);
    if (i == null || i >= m.items.length) return;
    _timer = Timer(_tipDelay, () async {
      final t = await m.tip(m.items[i]);
      if (mounted && _hovered == i) {
        setState(() {
          _tipIndex = i;
          _tip = t;
        });
      }
    });
  }

  KeyEventResult _key(FocusNode n, KeyEvent e) {
    if (e is KeyUpEvent) return KeyEventResult.ignored;
    budgetPoke(context);
    final count = m.items.length;
    if (count == 0) return KeyEventResult.ignored;
    final cur = _cursor.value ?? -1;
    final k = e.logicalKey;
    int? next;
    if (m.gridMode) {
      if (k == LogicalKeyboardKey.escape) {
        _setCursor(null);
        return KeyEventResult.handled;
      }
      final to = _gridStep(cur, k);
      if (to == null) return KeyEventResult.ignored;
      _setCursor(to);
      return KeyEventResult.handled;
    }
    if (k == LogicalKeyboardKey.arrowRight) next = cur + 1;
    if (k == LogicalKeyboardKey.arrowLeft) next = cur - 1;
    if (k == LogicalKeyboardKey.arrowDown) next = cur < 0 ? 0 : cur + _cols;
    if (k == LogicalKeyboardKey.arrowUp) next = cur - _cols;
    if (k == LogicalKeyboardKey.home) next = 0;
    if (k == LogicalKeyboardKey.end) next = count - 1;
    if (k == LogicalKeyboardKey.escape) {
      _setCursor(null);
      return KeyEventResult.handled;
    }
    if (next == null) return KeyEventResult.ignored;
    next = next.clamp(0, count - 1);
    _setCursor(next);
    _reveal(next);
    return KeyEventResult.handled;
  }

  /// Next place of the tab grid in the pressed direction (indexes into m.items, the first item of a place); the place whose
  /// centre is nearest on the other axis wins. Home and End go to the first and last place in reading order.
  int? _gridStep(int cur, LogicalKeyboardKey k) {
    final ps = gridPlaces(m.items);
    if (ps.isEmpty) return null;
    if (k == LogicalKeyboardKey.home) return ps.first.index;
    if (k == LogicalKeyboardKey.end) return ps.last.index;
    final at = cur < 0 || cur >= m.items.length ? null : m.items[cur].at;
    if (at == null) return ps.first.index;
    final dx = k == LogicalKeyboardKey.arrowRight
        ? 1
        : k == LogicalKeyboardKey.arrowLeft
        ? -1
        : 0;
    final dy = k == LogicalKeyboardKey.arrowDown
        ? 1
        : k == LogicalKeyboardKey.arrowUp
        ? -1
        : 0;
    if (dx == 0 && dy == 0) return null;
    final cx = at.x + at.w / 2, cy = at.y + at.h / 2;
    GridPlace? best;
    var bestD = double.infinity;
    for (final p in ps) {
      final a = p.at;
      final px = a.x + a.w / 2, py = a.y + a.h / 2;
      final along = dx != 0 ? (px - cx) * dx : (py - cy) * dy;
      if (along <= 0.01) continue;
      final across = dx != 0 ? (py - cy).abs() : (px - cx).abs();
      final d = along + across * 3;
      if (d < bestD) {
        bestD = d;
        best = p;
      }
    }
    final b = best;
    if (b == null) return null;
    if (_scroll.hasClients) {
      final top = b.at.y * _cs, view = _scroll.position.viewportDimension;
      final bottom = (b.at.y + b.at.h) * _cs;
      if (top < _scroll.offset) {
        _scroll.jumpTo(top);
      } else if (bottom > _scroll.offset + view) {
        _scroll.jumpTo(bottom - view);
      }
    }
    return b.index;
  }

  void _reveal(int i) {
    if (!_scroll.hasClients) return;
    final top = (i ~/ _cols) * (_lc + _gap);
    final view = _scroll.position.viewportDimension;
    final off = _scroll.offset;
    if (top < off) {
      _scroll.jumpTo(top);
    } else if (top + _lc > off + view) {
      _scroll.jumpTo(top + _lc - view);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return DefaultTextStyle(
      style: bodyStyle(t),
      child: Container(
        padding: EdgeInsets.all(t.space('x4')),
        decoration: BoxDecoration(
          color: t.color('panel'),
          borderRadius: BorderRadius.circular(t.radius('lg')),
          border: Border.all(color: t.color('line')),
        ),
        child: ListenableBuilder(
          listenable: m,
          builder: (c, _) => Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              _header(t),
              if (m.actions != null && m.state == VaultState.ok)
                ValueListenableBuilder<int?>(
                  valueListenable: _cursor,
                  builder: (c, i, _) => VaultActionBar(
                    key: ValueKey('vault-actions-${i ?? -1}'),
                    api: m.actions!,
                    wear: _wear,
                    item: i != null && i < m.items.length ? m.items[i] : null,
                    onChanged: () => m.load().catchError((_) {}),
                  ),
                ),
              if (m.tabs.isNotEmpty) _tabStrip(t),
              SizedBox(height: t.space('x3')),
              Expanded(child: _bodyWithPane(t)),
            ],
          ),
        ),
      ),
    );
  }

  /// The grid, plus the detail pane of the selected item: beside the grid when the panel is wide, over its bottom edge when
  /// narrow so the grid is never squeezed. Read-only: it shows the tooltip card and offers no verb.
  Widget _bodyWithPane(Tokens t) => LayoutBuilder(
    builder: (c, box) => ValueListenableBuilder<int?>(
      valueListenable: _cursor,
      builder: (c, i, _) {
        final it = i != null && i < m.items.length && m.state == VaultState.ok
            ? m.items[i]
            : null;
        if (it == null) return _body(t);
        final pane = _DetailPane(
          key: ValueKey('vault-detail-${it.id}'),
          model: m,
          item: it,
          frozen: widget.frozenGlow,
          onClose: () => _setCursor(null),
        );
        if (box.maxWidth >= 720) {
          return Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(child: _body(t)),
              SizedBox(width: t.space('x4')),
              SizedBox(width: 300, child: pane),
            ],
          );
        }
        return Stack(
          children: [
            Positioned.fill(child: _body(t)),
            Positioned(
              left: 0,
              right: 0,
              bottom: 0,
              child: ConstrainedBox(
                constraints: BoxConstraints(maxHeight: box.maxHeight * 0.5),
                child: pane,
              ),
            ),
          ],
        );
      },
    ),
  );

  Widget _tabStrip(Tokens t) => Padding(
    padding: EdgeInsets.only(top: t.space('x3')),
    child: SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Row(
        children: [
          for (var i = 0; i < m.tabs.length; i++)
            _TabChip(
              key: ValueKey('vault-tab-${m.tabs[i].id}'),
              tab: m.tabs[i],
              title: m.tabs[i].title(i),
              on: m.tabs[i].id == m.tab,
              onTap: () {
                _setCursor(null);
                m.setTab(m.tabs[i].id).catchError((_) {});
              },
            ),
        ],
      ),
    ),
  );

  Widget _header(Tokens t) => Row(
    children: [
      Text(
        'Vault',
        style: TextStyle(
          color: t.color('gold'),
          fontSize: t.type('title'),
          fontWeight: FontWeight.w600,
        ),
      ),
      const Spacer(),
      if (m.state == VaultState.ok)
        Flexible(
          child: Text(
            m.tabs.length > 1
                ? '${m.total} items in this tab'
                : '${m.total} items',
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: TextStyle(
              color: t.color('textDim'),
              fontSize: t.type('small'),
            ),
          ),
        ),
    ],
  );

  Widget _note(Tokens t, String s, {Color? color, bool retry = false}) =>
      Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              s,
              textAlign: TextAlign.center,
              style: TextStyle(
                color: color ?? t.color('textDim'),
                fontSize: t.type('body'),
              ),
            ),
            if (retry) ...[
              SizedBox(height: t.space('x3')),
              _RetryButton(onTap: () => m.load().catchError((_) {})),
            ],
          ],
        ),
      );

  Widget _body(Tokens t) => switch (m.state) {
    VaultState.loading => _note(t, 'Loading the vault...'),
    VaultState.empty => _note(t, 'The vault is empty.'),
    VaultState.error => _note(
      t,
      'Could not read the vault: ${m.error}',
      color: t.color('bad'),
      retry: true,
    ),
    VaultState.ok => _grabFocus(m.gridMode ? _tabGrid(t) : _grid(t)),
  };

  /// Opening the section from the sidebar leaves the key focus there; take it once the grid is on screen so the arrows work at once.
  Widget _grabFocus(Widget grid) {
    if (!_focusTaken) {
      _focusTaken = true;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) _focus.requestFocus();
      });
    }
    return grid;
  }

  Widget _grid(Tokens t) {
    return LayoutBuilder(
      builder: (c, box) {
        // Reflow at the minimum extent: a pane narrower than one cell shrinks the cell instead of overflowing.
        _lc = math.min(_cell, math.max(1.0, box.maxWidth));
        _cols = math.max(1, ((box.maxWidth + _gap) / (_lc + _gap)).floor());
        final w = _cols * (_lc + _gap) - _gap;
        _cx = math.max(0.0, (box.maxWidth - w) / 2);
        if (!_initDone && m.initialCursor != null) {
          _initDone = true;
          WidgetsBinding.instance.addPostFrameCallback(
            (_) => _setCursor(m.initialCursor),
          );
        }
        return Focus(
          focusNode: _focus,
          autofocus: true,
          onKeyEvent: _key,
          child: Listener(
            onPointerHover: (_) => budgetPoke(c),
            onPointerDown: _gridDown,
            child: Stack(
              clipBehavior: Clip.none,
              children: [
                Align(
                  alignment: Alignment.topCenter,
                  child: SizedBox(
                    width: w,
                    child: ListenableBuilder(
                      listenable: _focus,
                      builder: (c, _) => GridView.builder(
                        controller: _scroll,
                        padding: EdgeInsets.zero,
                        itemCount: m.items.length,
                        gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
                          crossAxisCount: _cols,
                          mainAxisExtent: _lc,
                          mainAxisSpacing: _gap,
                          crossAxisSpacing: _gap,
                        ),
                        itemBuilder: (c, i) => _CellView(
                          item: m.items[i],
                          index: i,
                          cursor: _cursor,
                          art: m.art,
                          focused: _focus.hasFocus,
                          frozen: widget.frozenGlow,
                          onHover: _hover,
                          onSelect: _select,
                        ),
                      ),
                    ),
                  ),
                ),
                if (_tip != null) _tooltip(t, box, _tipIndex!, _tip!),
              ],
            ),
          ),
        );
      },
    );
  }

  /// The open tab as the game draws a stash: cols by rows squares, each item at its position over its w by h footprint.
  Widget _tabGrid(Tokens t) {
    final tab = m.openTab!;
    return LayoutBuilder(
      builder: (c, box) {
        // Square cells that use the width; the range is a token (the game's own cells are square, so the aspect stays).
        // Fit the width and, when the height is bounded, the height too, so a typical tab shows whole; a taller tab scrolls.
        var fit = box.maxWidth / math.max(1, tab.cols);
        if (box.maxHeight.isFinite) {
          fit = math.min(fit, box.maxHeight / math.max(1, tab.rows));
        }
        final lo = t.size('vaultCellMin');
        _cs = ((fit / vaultCellStep).floor() * vaultCellStep).clamp(
          lo,
          math.max(lo, vaultCellCap),
        );
        if (fit < lo) _cs = math.max(1.0, fit); // below the floor the grid scrolls only when it must; never wider than the pane
        final places = gridPlaces(m.items);
        final w = tab.cols * _cs, h = tab.rows * _cs;
        _cx = math.max(0.0, (box.maxWidth - w) / 2);
        return Focus(
          focusNode: _focus,
          autofocus: true,
          onKeyEvent: _key,
          child: Listener(
            onPointerHover: (_) => budgetPoke(c),
            onPointerDown: _gridDown,
            child: Stack(
              clipBehavior: Clip.none,
              children: [
                Align(
                  alignment: Alignment.topCenter,
                  child: SingleChildScrollView(
                    controller: _scroll,
                    child: SizedBox(
                      key: const ValueKey('vault-tab-grid'),
                      width: w,
                      height: h,
                      child: ListenableBuilder(
                        listenable: _focus,
                        builder: (c, _) => Stack(
                          children: [
                            Positioned.fill(
                              child: CustomPaint(
                                painter: _GridLines(
                                  tab.cols,
                                  tab.rows,
                                  t.color('inset'),
                                  t.color('line'),
                                ),
                              ),
                            ),
                            for (final p in places)
                              Positioned(
                                key: ValueKey('vault-place-${p.index}'),
                                left: p.at.x * _cs,
                                top: p.at.y * _cs,
                                width: p.at.w * _cs,
                                height: p.at.h * _cs,
                                child: _PlaceView(
                                  item: m.items[p.index],
                                  count: p.count,
                                  index: p.index,
                                  cursor: _cursor,
                                  art: m.art,
                                  focused: _focus.hasFocus,
                                  frozen: widget.frozenGlow,
                                  onHover: _hover,
                                  onSelect: _select,
                                ),
                              ),
                          ],
                        ),
                      ),
                    ),
                  ),
                ),
                if (_tip != null) _tooltip(t, box, _tipIndex!, _tip!),
              ],
            ),
          ),
        );
      },
    );
  }

  Widget _tooltip(Tokens t, BoxConstraints box, int i, VaultTip tip) {
    const tw = 270.0;
    final off = _scroll.hasClients ? _scroll.offset : 0.0;
    double x = _cx + (i % _cols) * (_lc + _gap),
        y = (i ~/ _cols) * (_lc + _gap) - off,
        cw = _lc;
    final at = m.gridMode && i < m.items.length ? m.items[i].at : null;
    if (at != null) {
      x = _cx + at.x * _cs;
      y = at.y * _cs - off;
      cw = at.w * _cs;
    }
    final right = x + cw + 12 + tw <= box.maxWidth;
    final left = right ? x + cw + 12 : math.max(0.0, x - 12 - tw);
    return Positioned(
      left: left,
      top: y.clamp(0.0, math.max(0.0, box.maxHeight - 40)),
      width: tw,
      child: IgnorePointer(
        child: VaultTipCard(tip: tip, frozen: widget.frozenGlow),
      ),
    );
  }
}

class _CellView extends StatelessWidget {
  const _CellView({
    required this.item,
    required this.index,
    required this.cursor,
    required this.art,
    required this.focused,
    required this.onHover,
    required this.onSelect,
    this.frozen,
  });
  final VaultItem item;
  final int index;
  final ValueNotifier<int?> cursor;
  final ArtCache? art;
  final bool focused;
  final void Function(int?) onHover;
  final void Function(int?) onSelect;
  final double? frozen;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final r = item.rarity;
    final col = rarityColor(t, r);
    return MouseRegion(
      onEnter: (_) => onHover(index),
      onExit: (_) => onHover(null),
      child: Listener(
        key: ValueKey('vault-cell-$index'),
        behavior: HitTestBehavior.opaque,
        onPointerDown: (_) => onSelect(index),
        child: ValueListenableBuilder<int?>(
          valueListenable: cursor,
          builder: (c, cur, _) {
            final on = cur == index;
            final cell = Container(
              decoration: BoxDecoration(
                color: t.color('cell'),
                borderRadius: BorderRadius.circular(t.radius('md')),
                border: Border.all(
                  color: on && focused
                      ? t.color('focus')
                      : (hasGlow(r)
                            ? col.withValues(alpha: 0.7)
                            : t.color('line')),
                  width: on && focused ? 2 : rarityEdge(r),
                ),
              ),
              alignment: Alignment.center,
              padding: const EdgeInsets.all(4),
              child: ArtImage(
                cache: art,
                artKey: item.artKey,
                fallback: NoArt(name: item.name, glyph: item.glyph, color: col),
              ),
            );
            final mark = rarityMark(r);
            final marked = mark == null
                ? cell
                : Stack(
                    children: [
                      Positioned.fill(child: cell),
                      Positioned(
                        top: 3,
                        right: 5,
                        child: Text(
                          mark,
                          key: ValueKey('rarity-mark-$index'),
                          style: TextStyle(
                            color: col,
                            fontSize: 10,
                            fontWeight: FontWeight.w700,
                            height: 1,
                          ),
                        ),
                      ),
                    ],
                  );
            // Only the cell under the cursor gets the shader; every other cell is a plain border.
            return on
                ? RarityGlow(
                    rarity: r,
                    frozenAt: frozen,
                    pad: 16,
                    child: marked,
                  )
                : marked;
          },
        ),
      ),
    );
  }
}

/// Public only so a widget test can pump it.
@visibleForTesting
class VaultTipCard extends StatelessWidget {
  const VaultTipCard({super.key, required this.tip, this.frozen});
  final VaultTip tip;
  final double? frozen;

  Color _line(Tokens t, String k) => switch (k) {
    'prop' => t.color('rarityMagic'),
    'bad' => t.color('bad'),
    'eth' => t.color('textDim'),
    'sock' => t.color('textDim'),
    'base' || 'type' => t.color('textDim'),
    'req' || 'meta' || 'note' => t.color('textMute'),
    _ => t.color('text'),
  };

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final col = rarityColor(t, tip.rarity);
    // The caller gives this widget a tight 270 px width; without the shrink-wrapping Align the glow (a Stack) took that
    // full width while the card only needed its content width, so the halo was far wider than the card.
    return Align(
      alignment: Alignment.topLeft,
      widthFactor: 1,
      heightFactor: 1,
      child: RarityGlow(
        key: const ValueKey('tip-glow'),
        rarity: tip.rarity,
        frozenAt: frozen,
        pad: 26,
        child: Container(
          key: const ValueKey('tip-card'),
          padding: EdgeInsets.all(t.space('x3')),
          decoration: BoxDecoration(
            color: t.color('inset'),
            borderRadius: BorderRadius.circular(t.radius('md')),
            border: Border.all(
              color: hasGlow(tip.rarity) ? col : t.color('line'),
            ),
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                tip.title,
                style: TextStyle(
                  color: col,
                  fontSize: t.type('body'),
                  fontWeight: FontWeight.w600,
                ),
              ),
              if (rarityName(tip.rarity) case final name?)
                Text(
                  name,
                  key: const ValueKey('rarity-name'),
                  style: TextStyle(
                    color: t.color('textDim'),
                    fontSize: t.type('small'),
                  ),
                ),
              for (final l in tip.lines)
                Padding(
                  padding: const EdgeInsets.only(top: 2),
                  child: Text(
                    l.t,
                    style: TextStyle(
                      color: _line(t, l.k),
                      fontSize: t.type('small'),
                    ),
                  ),
                ),
              if (tip.badges.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(top: 4),
                  child: Text(
                    tip.badges.join('  '),
                    style: TextStyle(
                      color: t.color('gold'),
                      fontSize: t.type('small'),
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

/// Full details of the selected item: the tooltip card (shown at once from the list row, then from the item reply) and a
/// close button. No verbs; gear decisions stay in the game.
class _DetailPane extends StatefulWidget {
  const _DetailPane({
    super.key,
    required this.model,
    required this.item,
    required this.onClose,
    this.frozen,
  });
  final VaultModel model;
  final VaultItem item;
  final VoidCallback onClose;
  final double? frozen;
  @override
  State<_DetailPane> createState() => _DetailPaneState();
}

class _DetailPaneState extends State<_DetailPane> {
  late VaultTip _tip = VaultTip.fromItem(widget.item);

  @override
  void initState() {
    super.initState();
    widget.model.tip(widget.item).then((t) {
      if (mounted) setState(() => _tip = t);
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Container(
      key: const ValueKey('vault-detail'),
      decoration: BoxDecoration(
        color: t.color('panel'),
        borderRadius: BorderRadius.circular(t.radius('md')),
        border: Border.all(color: t.color('line')),
      ),
      child: Stack(
        children: [
          SingleChildScrollView(
            padding: EdgeInsets.fromLTRB(28, 28, 28, 28),
            child: VaultTipCard(tip: _tip, frozen: widget.frozen),
          ),
          Positioned(
            top: 4,
            right: 4,
            child: PanelButton(
              'X',
              widget.onClose,
              key: const ValueKey('vault-detail-close'),
              semanticLabel: 'Close details',
            ),
          ),
        ],
      ),
    );
  }
}

class _RetryButton extends StatelessWidget {
  const _RetryButton({required this.onTap});
  final VoidCallback onTap;
  @override
  Widget build(BuildContext context) =>
      PanelButton('Retry', onTap, large: true);
}

/// The window of the Vault view (env D2_VIEW=vault): panel over the app background, with the effects budget.
class VaultApp extends StatefulWidget {
  const VaultApp({
    super.key,
    required this.tokens,
    required this.model,
    this.scroll,
  });
  final Tokens tokens;
  final VaultModel model;
  final ScrollController? scroll;
  @override
  State<VaultApp> createState() => _VaultAppState();
}

class _VaultAppState extends State<VaultApp> {
  final budget = EffectsBudget();

  // Measurement only (env D2_POKE=1): a synthetic input every second keeps the budget "active", so the hover glow can be
  // measured as foreground use. Never set in normal runs.
  late final Timer? _poke = Platform.environment['D2_POKE'] == '1'
      ? Timer.periodic(const Duration(seconds: 1), (_) => budget.poke())
      : null;

  @override
  void initState() {
    super.initState();
    _poke;
  }

  @override
  void dispose() {
    _poke?.cancel();
    budget.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = widget.tokens;
    return TokenScope(
      tokens: t,
      child: BudgetScope(
        budget: budget,
        child: WidgetsApp(
          color: t.color('bg'),
          title: 'd.idle',
          debugShowCheckedModeBanner: false,
          pageRouteBuilder: <T>(settings, builder) => PageRouteBuilder<T>(
            settings: settings,
            pageBuilder: (c, _, _) => builder(c),
          ),
          builder: (c, _) => ColoredBox(
            color: t.color('bg'),
            child: Padding(
              padding: EdgeInsets.all(t.space('x6')),
              child: VaultPanel(model: widget.model, scroll: widget.scroll),
            ),
          ),
        ),
      ),
    );
  }
}

/// One drawn place of a tab grid: the first item at a position and how many share it (a stack).
class GridPlace {
  const GridPlace(this.index, this.at, this.count);
  final int index, count;
  final VaultAt at;
}

/// Items with a position, one place each (stacked items share a position), in reading order. Items without a position
/// (a reply with tabs off) are left out: the caller draws those in the list view.
List<GridPlace> gridPlaces(List<VaultItem> items) {
  final by = <String, int>{};
  final out = <GridPlace>[];
  for (var i = 0; i < items.length; i++) {
    final a = items[i].at;
    if (a == null) continue;
    final k = '${a.x},${a.y},${a.w},${a.h}';
    final j = by[k];
    if (j == null) {
      by[k] = out.length;
      out.add(GridPlace(i, a, 1));
    } else {
      out[j] = GridPlace(out[j].index, a, out[j].count + 1);
    }
  }
  out.sort((p, q) => p.at.y != q.at.y ? p.at.y - q.at.y : p.at.x - q.at.x);
  return out;
}

/// What a cell shows when the bot has no picture for the item (no game install on the bot, or the icon is not in the
/// archives): the item's name on a hatched ground, so it reads as "no art" and not as an empty square.
class NoArt extends StatelessWidget {
  const NoArt({
    super.key,
    required this.name,
    required this.glyph,
    required this.color,
    this.compact = true,
  });
  final String name, glyph;
  final Color color;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return CustomPaint(
      key: const ValueKey('no-art'),
      painter: _Hatch(t.color('line')),
      child: Center(
        child: Padding(
          padding: const EdgeInsets.all(2),
          // Whole words only: the font shrinks until the longest word fits the cell, so a word never breaks mid-way.
          child: LayoutBuilder(
            builder: (c, box) {
              final base = t.type('small');
              final label = name.isEmpty ? glyph : name;
              var size = base;
              if (box.maxWidth.isFinite) {
                var longest = 0.0;
                for (final w in label.split(RegExp(r'\s+'))) {
                  final p = TextPainter(
                    text: TextSpan(
                      text: w,
                      style: TextStyle(
                        fontSize: base,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    textDirection: TextDirection.ltr,
                  )..layout();
                  longest = math.max(longest, p.width);
                }
                if (longest > box.maxWidth) {
                  size = base * box.maxWidth / longest;
                }
              }
              return Text(
                label,
                textAlign: TextAlign.center,
                overflow: TextOverflow.ellipsis,
                maxLines: compact ? 3 : 2,
                style: TextStyle(
                  color: color,
                  fontSize: size,
                  fontWeight: FontWeight.w600,
                  height: 1.1,
                ),
              );
            },
          ),
        ),
      ),
    );
  }
}

class _Hatch extends CustomPainter {
  _Hatch(this.c);
  final Color c;
  @override
  void paint(Canvas canvas, Size size) {
    final p = Paint()
      ..color = c.withValues(alpha: 0.5)
      ..strokeWidth = 1;
    canvas.save();
    canvas.clipRect(Offset.zero & size);
    for (var d = -size.height; d < size.width; d += 8) {
      canvas.drawLine(Offset(d, size.height), Offset(d + size.height, 0), p);
    }
    canvas.restore();
  }

  @override
  bool shouldRepaint(_Hatch o) => o.c != c;
}

class _GridLines extends CustomPainter {
  _GridLines(this.cols, this.rows, this.bg, this.line);
  final int cols, rows;
  final Color bg, line;
  @override
  void paint(Canvas canvas, Size size) {
    canvas.drawRect(Offset.zero & size, Paint()..color = bg);
    final p = Paint()
      ..color = line
      ..strokeWidth = 1;
    final cw = size.width / cols, ch = size.height / rows;
    for (var x = 0; x <= cols; x++) {
      canvas.drawLine(Offset(x * cw, 0), Offset(x * cw, size.height), p);
    }
    for (var y = 0; y <= rows; y++) {
      canvas.drawLine(Offset(0, y * ch), Offset(size.width, y * ch), p);
    }
  }

  @override
  bool shouldRepaint(_GridLines o) =>
      o.cols != cols || o.rows != rows || o.bg != bg || o.line != line;
}

class _TabChip extends StatefulWidget {
  const _TabChip({
    super.key,
    required this.tab,
    required this.title,
    required this.on,
    required this.onTap,
  });
  final VaultTab tab;
  final String title;
  final bool on;
  final VoidCallback onTap;
  @override
  State<_TabChip> createState() => _TabChipState();
}

/// A tab label the keyboard reaches (Enter or Space opens it; the focus ring is the same 2 px outline as PanelButton).
class _TabChipState extends State<_TabChip> {
  bool _focus = false;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final tab = widget.tab, on = widget.on;
    return Semantics(
      button: true,
      selected: on,
      label: '${widget.title}, ${tab.usage}${tab.full ? ' full' : ''}',
      onTap: widget.onTap,
      excludeSemantics: true,
      child: FocusableActionDetector(
        onShowFocusHighlight: (v) => setState(() => _focus = v),
        shortcuts: const {
          SingleActivator(LogicalKeyboardKey.enter): ActivateIntent(),
          SingleActivator(LogicalKeyboardKey.space): ActivateIntent(),
        },
        actions: {
          ActivateIntent: CallbackAction<ActivateIntent>(
            onInvoke: (_) {
              widget.onTap();
              return null;
            },
          ),
        },
        mouseCursor: SystemMouseCursors.click,
        child: Listener(
          behavior: HitTestBehavior.opaque,
          onPointerUp: (_) => widget.onTap(),
          child: Container(
            margin: EdgeInsets.only(right: t.space('x2')),
            padding: EdgeInsets.symmetric(
              horizontal: t.space('x3'),
              vertical: t.space('x2'),
            ),
            decoration: BoxDecoration(
              color: on ? t.color('cell') : null,
              border: _focus
                  ? Border.all(color: t.color('gold'), width: 2)
                  : Border(
                      bottom: BorderSide(
                        color: on ? t.color('gold') : t.color('line'),
                        width: 3,
                      ),
                    ),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  widget.title,
                  style: TextStyle(
                    color: on ? t.color('text') : t.color('textDim'),
                    fontSize: t.type('body'),
                  ),
                ),
                Text(
                  tab.full ? '${tab.usage} full' : tab.usage,
                  style: TextStyle(
                    color: tab.full ? t.color('bad') : t.color('textMute'),
                    fontSize: t.type('small'),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// An item of a tab grid at its footprint: the art filling it, a rarity border, the stack count.
class _PlaceView extends StatelessWidget {
  const _PlaceView({
    required this.item,
    required this.count,
    required this.index,
    required this.cursor,
    required this.art,
    required this.focused,
    required this.onHover,
    required this.onSelect,
    this.frozen,
  });
  final VaultItem item;
  final int count, index;
  final ValueNotifier<int?> cursor;
  final ArtCache? art;
  final bool focused;
  final void Function(int?) onHover;
  final void Function(int?) onSelect;
  final double? frozen;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final r = item.rarity;
    final col = rarityColor(t, r);
    return MouseRegion(
      onEnter: (_) => onHover(index),
      onExit: (_) => onHover(null),
      child: Listener(
        key: ValueKey('vault-cell-$index'),
        behavior: HitTestBehavior.opaque,
        onPointerDown: (_) => onSelect(index),
        child: ValueListenableBuilder<int?>(
          valueListenable: cursor,
          builder: (c, cur, _) {
            final on = cur == index;
            final cell = Container(
              margin: const EdgeInsets.all(1),
              decoration: BoxDecoration(
                color: t.color('cell'),
                border: Border.all(
                  color: on && focused
                      ? t.color('focus')
                      : (hasGlow(r)
                            ? col.withValues(alpha: 0.8)
                            : t.color('line')),
                  width: on && focused ? 2 : rarityEdge(r),
                ),
              ),
              child: Stack(
                fit: StackFit.expand,
                children: [
                  Padding(
                    padding: const EdgeInsets.all(2),
                    child: ArtImage(
                      cache: art,
                      artKey: item.artKey,
                      fallback: NoArt(
                        name: item.name,
                        glyph: item.glyph,
                        color: col,
                        compact: false,
                      ),
                    ),
                  ),
                  if (count > 1)
                    Positioned(
                      right: 3,
                      bottom: 2,
                      child: Text(
                        '$count',
                        key: ValueKey('stack-$index'),
                        style: TextStyle(
                          color: t.color('text'),
                          fontSize: t.type('small'),
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                    ),
                ],
              ),
            );
            return on
                ? RarityGlow(rarity: r, frozenAt: frozen, pad: 16, child: cell)
                : cell;
          },
        ),
      ),
    );
  }
}
