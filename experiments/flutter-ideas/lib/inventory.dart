// IDEA 1: the inventory grid of the web UI (internal/watch/web/inventory.js): backpack 10x4 and stash 6x8, items placed by x,y,w,h,
// icons from the bot's art route GET /watch/art/item-<art>.png (decoded from the user's own install at runtime, never shipped),
// tooltips with a rarity glow.
import 'dart:async';
import 'dart:io';
import 'dart:math' as math;

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';

import 'api.dart';
import 'pacer.dart';
import 'theme.dart';

const cell = 44.0;

class InvItem {
  InvItem(this.j);
  final Map<String, dynamic> j;
  String get code => j['code'] as String;
  String get name => (j['name'] ?? code) as String;
  String get quality => (j['quality'] ?? 'normal') as String;
  int get x => j['x'] as int;
  int get y => j['y'] as int;
  int get w => (j['w'] ?? 1) as int;
  int get h => (j['h'] ?? 1) as int;
  List<String> get props => [for (final p in (j['props'] as List? ?? const [])) '$p'];
  double ox = 24; // left edge of the grid the item sits in (for the tooltip)
  String? art; // invfile name, from the item's "art" field when the server sets it
}

class Inventory extends StatefulWidget {
  const Inventory({super.key, required this.api, this.noArt = false});
  final Api api;
  final bool noArt;
  @override
  State<Inventory> createState() => _InventoryState();
}

class _InventoryState extends State<Inventory> with SingleTickerProviderStateMixin {
  List<InvItem> pack = [], stash = [];
  InvItem? hover;
  Offset hoverAt = Offset.zero;
  late final Pacer pacer = Pacer(this, idleFps: 30, sleepAfter: const Duration(seconds: 5));
  ValueNotifier<double> get phase => pacer.t;

  @override
  void initState() {
    super.initState();
    _load();
    // one 30 fps clock for every glow; it sleeps 5 s after the last pointer move and whenever the app is not in front
    pacer.start();
  }

  Future<void> _load() async {
    final j = await widget.api.getJson('/api/inventory');
    List<InvItem> mk(String k) => [for (final e in (j[k] as List? ?? const [])) InvItem(e as Map<String, dynamic>)];
    final p = mk('backpack'), s = mk('stash');
    final all = [...p, ...s];
    // The bot puts the invfile name in "art" (inventory.js artKey). The fixture does not; ask the helper that reads the install.
    final need = {for (final i in all) if (i.j['art'] == null) i.code};
    var map = <String, dynamic>{};
    var helper = false;
    if (need.isNotEmpty && !widget.noArt) {
      try {
        map = await widget.api.getJson('/ideas/invfile?codes=${need.join(",")}');
        helper = true;
      } catch (_) {}
    }
    for (final i in all) {
      // without the helper (placeholder art) use the fixture's own naming, "inv" + code
      i.art = (i.j['art'] ?? map[i.code] ?? (helper || widget.noArt ? null : 'inv${i.code}')) as String?;
    }
    for (final i in s) {
      i.ox = 24 + 10 * cell + 2 + 32;
    }
    final hv = Platform.environment['HOVER']; // test aid: start with the tooltip of the first item with this code open
    if (mounted) {
      setState(() {
        pack = p;
        stash = s;
        if (hv != null) hover = all.where((i) => i.code == hv).firstOrNull;
      });
    }
  }

  @override
  void dispose() {
    pacer.dispose();
    super.dispose();
  }

  Widget _grid(String title, int cols, int rows, List<InvItem> items) {
    return Column(crossAxisAlignment: CrossAxisAlignment.start, children: [
      Text(title, style: ts(13, color: text2, w: FontWeight.w600)),
      const SizedBox(height: 6),
      Container(
        width: cols * cell + 2,
        height: rows * cell + 2,
        decoration: BoxDecoration(color: const Color(0xFF0E0C0A), border: Border.all(color: line)),
        child: Stack(clipBehavior: Clip.none, children: [
          CustomPaint(size: Size(cols * cell, rows * cell), painter: _GridLines(cols, rows)),
          for (final it in items) _cellFor(it),
        ]),
      ),
    ]);
  }

  Widget _cellFor(InvItem it) {
    final r = Rect.fromLTWH(it.x * cell, it.y * cell, it.w * cell, it.h * cell);
    final c = rarityColor(it.quality);
    return Positioned(
      left: r.left,
      top: r.top,
      width: r.width,
      height: r.height,
      child: MouseRegion(
        onEnter: (_) => setState(() => hover = it),
        onHover: (e) => hoverAt = e.position,
        onExit: (_) => setState(() => hover = null),
        child: RepaintBoundary(
          child: CustomPaint(
            painter: _CellGlow(phase, c, glowStrength(it.quality), hover == it),
            child: Container(
              margin: const EdgeInsets.all(1),
              decoration: BoxDecoration(color: c.withValues(alpha: 0.10), border: Border.all(color: c.withValues(alpha: 0.55))),
              child: it.art == null
                  ? Center(child: Text(it.code, style: ts(11, color: c)))
                  : Padding(
                      padding: const EdgeInsets.all(2),
                      child: Image.network('$apiBase/watch/art/item-${it.art}.png',
                          fit: BoxFit.contain,
                          filterQuality: FilterQuality.medium,
                          errorBuilder: (_, _, _) => Center(child: Text(it.code, style: ts(11, color: c)))),
                    ),
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Listener(
      onPointerHover: (_) => pacer.poke(),
      onPointerDown: (_) => pacer.poke(),
      child: Stack(children: [
      Padding(
        padding: const EdgeInsets.all(24),
        child: Row(crossAxisAlignment: CrossAxisAlignment.start, children: [
          _grid('Backpack', 10, 4, pack),
          const SizedBox(width: 32),
          _grid('Stash', 6, 8, stash),
        ]),
      ),
      if (hover != null)
        Positioned(
          left: hover!.ox + (hover!.x + hover!.w) * cell + 12,
          top: 24 + 20 + hover!.y * cell,
          child: IgnorePointer(child: GlowTooltip(item: hover!, phase: phase)),
        ),
    ]));
  }
}

class _GridLines extends CustomPainter {
  _GridLines(this.cols, this.rows);
  final int cols, rows;
  @override
  void paint(Canvas c, Size s) {
    final p = Paint()..color = line.withValues(alpha: 0.5)..strokeWidth = 1;
    for (var i = 1; i < cols; i++) {
      c.drawLine(Offset(i * cell, 0), Offset(i * cell, s.height), p);
    }
    for (var j = 1; j < rows; j++) {
      c.drawLine(Offset(0, j * cell), Offset(s.width, j * cell), p);
    }
  }

  @override
  bool shouldRepaint(_GridLines o) => false;
}

/// A breathing halo round a cell: blur layers, no shader (the flashy spike has the shader variant).
class _CellGlow extends CustomPainter {
  _CellGlow(this.phase, this.color, this.strength, this.hot) : super(repaint: strength > 0 ? phase : null);
  final ValueListenable<double> phase;
  final Color color;
  final double strength;
  final bool hot;
  @override
  void paint(Canvas c, Size s) {
    if (strength <= 0) return;
    final pulse = 0.5 + 0.5 * math.sin(phase.value * 2.2);
    final a = strength * (0.18 + 0.22 * pulse) * (hot ? 1.8 : 1.0);
    final r = Offset.zero & s;
    c.drawRRect(RRect.fromRectAndRadius(r.inflate(3), const Radius.circular(3)),
        Paint()..color = color.withValues(alpha: a.clamp(0, 1))..maskFilter = const MaskFilter.blur(BlurStyle.outer, 7));
  }

  @override
  bool shouldRepaint(_CellGlow o) => o.color != color || o.hot != hot || o.strength != strength;
}

class GlowTooltip extends StatelessWidget {
  const GlowTooltip({super.key, required this.item, required this.phase});
  final InvItem item;
  final ValueNotifier<double> phase;
  @override
  Widget build(BuildContext context) {
    final c = rarityColor(item.quality);
    return CustomPaint(
      painter: _TipGlow(phase, c, glowStrength(item.quality)),
      child: Container(
        width: 250,
        padding: const EdgeInsets.fromLTRB(12, 10, 12, 10),
        decoration: BoxDecoration(color: const Color(0xFF17130F), border: Border.all(color: c, width: 1.2), borderRadius: BorderRadius.circular(4)),
        child: Column(crossAxisAlignment: CrossAxisAlignment.start, mainAxisSize: MainAxisSize.min, children: [
          Text(item.name, style: ts(15, color: c, w: FontWeight.w700)),
          const SizedBox(height: 2),
          Text('${item.quality}${item.j['level'] != null ? '  ilvl ${item.j['level']}' : ''}${item.j['identified'] == false ? '  (unidentified)' : ''}',
              style: ts(11, color: text2)),
          if (item.props.isNotEmpty) const SizedBox(height: 6),
          for (final p in item.props) Text(p, style: ts(12.5, color: p.startsWith('Requires') ? text2 : info)),
        ]),
      ),
    );
  }
}

class _TipGlow extends CustomPainter {
  _TipGlow(this.phase, this.color, this.strength) : super(repaint: phase);
  final ValueNotifier<double> phase;
  final Color color;
  final double strength;
  @override
  void paint(Canvas c, Size s) {
    final pulse = 0.5 + 0.5 * math.sin(phase.value * 2.2);
    final r = RRect.fromRectAndRadius((Offset.zero & s).inflate(2), const Radius.circular(6));
    for (final (blur, a) in [(18.0, 0.35), (9.0, 0.5)]) {
      c.drawRRect(r, Paint()..color = color.withValues(alpha: (a * strength * (0.6 + 0.4 * pulse)).clamp(0, 1))..maskFilter = MaskFilter.blur(BlurStyle.outer, blur));
    }
  }

  @override
  bool shouldRepaint(_TipGlow o) => o.color != color;
}
