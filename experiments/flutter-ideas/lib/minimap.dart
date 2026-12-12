// IDEA 2: the area map of the web UI (internal/watch/web/panels/map/panel.js) drawn with CustomPainter: ground, heat, coverage, trail, events,
// units, waypoints and exits, objective, hero; pan, zoom, layer toggles. Data shapes are /api/senses (watch.senses/1) and the heat block of
// /api/history (HeatBlock); the large area is generated here in the same shapes (the fixture area is 48x32 cells).
import 'dart:async';
import 'dart:io';
import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/foundation.dart';
import 'package:flutter/gestures.dart';
import 'package:flutter/widgets.dart';

import 'api.dart';
import 'pacer.dart';
import 'theme.dart';

const actColors = [Color(0xFF7AB0E8), Color(0xFFEC7D6C), Color(0xFFC7A44A), Color(0xFF6FBF73), Color(0xFFE0A030), Color(0xFFA89D8A), Color(0xFF6FBF73)];

class Pt {
  const Pt(this.x, this.y);
  final double x, y;
}

class Unit {
  Unit(this.id, this.kind, this.x, this.y, {this.elite = '', this.name = ''});
  final int id;
  final String kind, elite, name;
  double x, y;
}

class TrailPt {
  const TrailPt(this.x, this.y, this.ago, this.act);
  final double x, y;
  final int ago, act;
}

class Ev {
  const Ev(this.x, this.y, this.k, {this.big = false});
  final double x, y;
  final String k;
  final bool big;
}

/// One area, every layer, in subtile coordinates (the map's cells are step subtiles wide).
class AreaModel {
  String name = '';
  int x0 = 0, y0 = 0, step = 1, w = 0, h = 0;
  Uint8List cells = Uint8List(0); // 0 void, 1 floor, 2 wall
  List<Pt> exits = [], waypoints = [], shrines = [];
  List<List<int>> heat = []; // [x, y, kills, dwell s, damage] in subtiles, heatCell wide
  int heatCell = 7;
  List<List<int>> coverage = []; // [x, y, state]
  int covCell = 8;
  List<TrailPt> trail = [];
  List<Ev> events = [];
  List<Unit> units = [];
  Pt hero = const Pt(0, 0);
  Pt? objective;
  Rect get world => Rect.fromLTWH(x0.toDouble(), y0.toDouble(), (w * step).toDouble(), (h * step).toDouble());

  static AreaModel fromSenses(Map<String, dynamic> j) {
    final m = j['map'] as Map<String, dynamic>;
    final a = AreaModel()
      ..name = (m['area'] ?? '') as String
      ..x0 = m['x0'] as int
      ..y0 = m['y0'] as int
      ..step = m['step'] as int
      ..w = m['w'] as int
      ..h = m['h'] as int;
    final rle = (m['rle'] as List).cast<int>();
    a.cells = Uint8List(a.w * a.h);
    var i = 0;
    for (var k = 0; k + 1 < rle.length; k += 2) {
      a.cells.fillRange(i, i + rle[k + 1], rle[k]);
      i += rle[k + 1];
    }
    Pt pt(dynamic e) => Pt((e['x'] as num).toDouble(), (e['y'] as num).toDouble());
    a.exits = [for (final e in (m['exits'] as List? ?? const [])) pt(e)];
    a.waypoints = [for (final e in (m['waypoints'] as List? ?? const [])) pt(e)];
    a.hero = pt(j['hero']);
    a.trail = [for (final e in (j['trail'] as List? ?? const [])) TrailPt((e['x'] as num).toDouble(), (e['y'] as num).toDouble(), e['ago'] as int, (e['a'] ?? 0) as int)];
    a.events = [for (final e in (j['events'] as List? ?? const [])) Ev((e['x'] as num).toDouble(), (e['y'] as num).toDouble(), e['k'] as String, big: e['big'] == true)];
    a.units = [for (final e in (j['units'] as List? ?? const [])) Unit(e['id'] as int, e['kind'] as String, (e['x'] as num).toDouble(), (e['y'] as num).toDouble(), elite: (e['elite'] ?? '') as String, name: (e['name'] ?? '') as String)];
    final c = j['coverage'] as Map<String, dynamic>?;
    if (c != null) {
      a.covCell = c['cell'] as int;
      a.coverage = [for (final e in (c['cells'] as List)) (e as List).cast<int>()];
    }
    // the heat block rides in history when the caller asked ?hist=1&heat=1 (HeatBlock: cells [x, y, kills, dwell s, damage]); U: not seen from a real bot
    final hb = (j['history'] as Map?)?['heat'] as Map?;
    if (hb != null) {
      a.heatCell = (hb['cell'] ?? 7) as int;
      a.heat = [for (final e in (hb['cells'] as List)) (e as List).cast<int>()];
    }
    final o = j['objective'] as Map<String, dynamic>?;
    if (o != null) a.objective = pt(o);
    return a;
  }

  /// The fixture area has no heat (the fixture server has no HeatSource): give it a synthetic heat block in the real shape.
  void synthHeat(int seed, int count) {
    final r = math.Random(seed);
    final floor = <int>[for (var i = 0; i < cells.length; i++) if (cells[i] == 1) i];
    if (floor.isEmpty) return;
    heat = [];
    final spots = [for (var s = 0; s < 6; s++) floor[r.nextInt(floor.length)]];
    for (var n = 0; n < count; n++) {
      final base = spots[r.nextInt(spots.length)];
      final cx = (base % w) * step + x0 + (r.nextDouble() - 0.5) * 70, cy = (base ~/ w) * step + y0 + (r.nextDouble() - 0.5) * 70;
      final gx = ((cx - x0) / step).floor(), gy = ((cy - y0) / step).floor();
      if (gx < 0 || gy < 0 || gx >= w || gy >= h || cells[gy * w + gx] != 1) continue;
      heat.add([(cx / heatCell).floor() * heatCell, (cy / heatCell).floor() * heatCell, 1 + r.nextInt(12), 1 + r.nextInt(90), r.nextInt(300)]);
    }
  }

  /// A cave area of w x h grid cells at 4 subtiles per cell, with every layer filled to the sizes the real caps allow.
  static AreaModel large(int w, int h, {int seed = 3}) {
    final r = math.Random(seed);
    final a = AreaModel()
      ..name = 'Cave (generated)'
      ..step = 4
      ..w = w
      ..h = h
      ..cells = Uint8List(w * h);
    // cave by cellular automaton: 52 % random floor, five smoothing passes (a cell is floor when 5+ of its 9 neighbours are)
    var g = Uint8List(w * h);
    for (var i = 0; i < g.length; i++) {
      g[i] = r.nextDouble() < 0.52 ? 1 : 0;
    }
    for (var pass = 0; pass < 5; pass++) {
      final n = Uint8List(w * h);
      for (var y = 0; y < h; y++) {
        for (var x = 0; x < w; x++) {
          var c = 0;
          for (var dy = -1; dy <= 1; dy++) {
            for (var dx = -1; dx <= 1; dx++) {
              final nx = x + dx, ny = y + dy;
              if (nx >= 0 && ny >= 0 && nx < w && ny < h) c += g[ny * w + nx];
            }
          }
          n[y * w + x] = c >= 5 ? 1 : 0;
        }
      }
      g = n;
    }
    a.cells = g;
    for (var y = 0; y < h; y++) {
      for (var x = 0; x < w; x++) {
        if (a.cells[y * w + x] != 0) continue;
        for (final d in const [(1, 0), (-1, 0), (0, 1), (0, -1)]) {
          final nx = x + d.$1, ny = y + d.$2;
          if (nx >= 0 && ny >= 0 && nx < w && ny < h && a.cells[ny * w + nx] == 1) {
            a.cells[y * w + x] = 2;
            break;
          }
        }
      }
    }
    final floor = <int>[for (var i = 0; i < a.cells.length; i++) if (a.cells[i] == 1) i];
    Pt at(int i) => Pt((i % w) * 4.0 + 2, (i ~/ w) * 4.0 + 2);
    Pt any() => at(floor[r.nextInt(floor.length)]);
    a.waypoints = [any(), any()];
    a.exits = [any(), any(), any()];
    a.shrines = [for (var i = 0; i < 4; i++) any()];
    a.hero = any();
    a.objective = any();
    // a 900-point trail with momentum, kept on floor, activity coded
    var p = a.hero;
    var ang = r.nextDouble() * 6.28;
    for (var i = 0; i < 900; i++) {
      ang += (r.nextDouble() - 0.5) * 0.6;
      var nx = p.x + math.cos(ang) * 6, ny = p.y + math.sin(ang) * 6;
      final gx = nx ~/ 4, gy = ny ~/ 4;
      if (gx < 0 || gy < 0 || gx >= w || gy >= h || a.cells[gy * w + gx] != 1) {
        ang += 2.4;
        nx = p.x;
        ny = p.y;
      }
      p = Pt(nx, ny);
      a.trail.add(TrailPt(p.x, p.y, (900 - i) * 2000, i % 97 < 12 ? 1 : (i % 53 < 6 ? 3 : 0)));
    }
    // coverage: the roam grid, only where the hero has been (within 24 subtiles of the trail)
    final seen = <int>{};
    for (final t in a.trail) {
      for (var dy = -24; dy <= 24; dy += 8) {
        for (var dx = -24; dx <= 24; dx += 8) {
          final cx = ((t.x + dx) / 8).floor() * 8, cy = ((t.y + dy) / 8).floor() * 8;
          final gx = cx ~/ 4, gy = cy ~/ 4;
          if (gx >= 0 && gy >= 0 && gx < w && gy < h && a.cells[gy * w + gx] == 1 && seen.add(cy * 4096 + cx)) {
            a.coverage.add([cx, cy, r.nextInt(14) == 0 ? 2 : (r.nextInt(5) == 0 ? 0 : 1)]);
          }
        }
      }
    }
    a.hero = p;
    // heat follows the trail (kills, dwell seconds, damage), at most MaxHeatCells = 3000 cells
    final hm = <int, List<int>>{};
    for (var n = 0; n < 9000 && hm.length < 3000; n++) {
      final t = a.trail[r.nextInt(a.trail.length)];
      final cx = ((t.x + (r.nextDouble() - 0.5) * 60) / a.heatCell).floor() * a.heatCell, cy = ((t.y + (r.nextDouble() - 0.5) * 60) / a.heatCell).floor() * a.heatCell;
      final gx = cx ~/ 4, gy = cy ~/ 4;
      if (gx < 0 || gy < 0 || gx >= w || gy >= h || a.cells[gy * w + gx] != 1) continue;
      final c = hm.putIfAbsent(cy * 4096 + cx, () => [cx, cy, 0, 0, 0]);
      c[2] += r.nextInt(3);
      c[3] += 1 + r.nextInt(20);
      c[4] += r.nextInt(80);
    }
    a.heat = hm.values.toList();
    const kinds = ['kill', 'kill', 'loot', 'potion', 'damage', 'death', 'portal'];
    for (var i = 0; i < 60; i++) {
      final t = a.trail[r.nextInt(a.trail.length)];
      a.events.add(Ev(t.x, t.y, kinds[r.nextInt(kinds.length)], big: r.nextInt(10) == 0));
    }
    for (var i = 0; i < 60; i++) {
      final q = any();
      a.units.add(Unit(i, i == 0 ? 'merc' : 'monster', q.x, q.y, elite: i % 11 == 1 ? 'champion' : '', name: i % 11 == 1 ? 'Fallen Shaman' : ''));
    }
    return a;
  }
}

enum HeatMode { off, kills, time, damage }

class MapLayers extends ChangeNotifier {
  bool ground = true, coverage = true, trail = true, events = true, units = true, features = true;
  HeatMode heat = HeatMode.kills;
  void toggle(String k) {
    switch (k) {
      case 'coverage': coverage = !coverage;
      case 'trail': trail = !trail;
      case 'events': events = !events;
      case 'units': units = !units;
      case 'features': features = !features;
      case 'heat': heat = HeatMode.values[(heat.index + 1) % HeatMode.values.length];
    }
    notifyListeners();
  }
}

class MiniMap extends StatefulWidget {
  const MiniMap({super.key, required this.api, this.auto = false, this.large = false});
  final Api api;
  final bool auto; // scripted pan and zoom for the frame-time bench
  final bool large;
  @override
  State<MiniMap> createState() => _MiniMapState();
}

class _MiniMapState extends State<MiniMap> with SingleTickerProviderStateMixin {
  AreaModel? area;
  late bool large = widget.large;
  final layers = MapLayers();
  late final Pacer pacer = Pacer(this, idleFps: 15, sleepAfter: const Duration(seconds: 10));
  ValueNotifier<double> get clock => pacer.t;
  double k = 1;
  Offset pan = Offset.zero;
  Size size = Size.zero;
  bool fitted = false, touched = false;
  Size _fitSize = Size.zero; // the window grows after the first frame: refit until the user has moved the camera
  ui.Image? ground;
  double _k0 = 1;
  Offset _pan0 = Offset.zero, _f0 = Offset.zero;

  @override
  void initState() {
    super.initState();
    _load();
    pacer.start();
    if (widget.auto) pacer.poke(hot: true, forever: true);
  }

  Future<void> _load() async {
    AreaModel a;
    if (large) {
      a = AreaModel.large(320, 240);
    } else {
      a = AreaModel.fromSenses(await widget.api.getJson('/api/senses?hist=1&heat=1'));
      if (a.heat.isEmpty) a.synthHeat(5, 220);
    }
    final old = ground;
    ground = await _bake(a);
    old?.dispose();
    if (!mounted) return;
    setState(() {
      area = a;
      fitted = false;
    });
  }

  /// The ground as a 1 px per cell image: one draw call per frame however large the area.
  Future<ui.Image> _bake(AreaModel a) {
    final px = Uint8List(a.w * a.h * 4);
    for (var i = 0; i < a.cells.length; i++) {
      final c = switch (a.cells[i]) { 1 => 0xFF2D2720, 2 => 0xFF4A4036, _ => 0x00000000 };
      px[i * 4] = (c >> 16) & 0xFF;
      px[i * 4 + 1] = (c >> 8) & 0xFF;
      px[i * 4 + 2] = c & 0xFF;
      px[i * 4 + 3] = (c >> 24) & 0xFF;
    }
    final c = Completer<ui.Image>();
    ui.decodeImageFromPixels(px, a.w, a.h, ui.PixelFormat.rgba8888, c.complete);
    return c.future;
  }

  void _fit() {
    final a = area!;
    final wr = a.world;
    k = math.min(size.width / wr.width, size.height / wr.height) * 0.95;
    pan = Offset((size.width - wr.width * k) / 2 - wr.left * k, (size.height - wr.height * k) / 2 - wr.top * k);
    fitted = true;
    _fitSize = size;
    touched = false;
    final z = double.tryParse(Platform.environment['ZOOM_HERO'] ?? ''); // test aid: start zoomed on the hero (for the pictures)
    if (z != null) {
      k *= z;
      pan = Offset(size.width / 2 - a.hero.x * k, size.height / 2 - a.hero.y * k);
    }
  }

  void _zoomAt(Offset p, double f) {
    final nk = (k * f).clamp(0.2, 80.0);
    pan = p - (p - pan) * (nk / k);
    k = nk;
    touched = true;
    pacer.poke(hot: true);
    setState(() {});
  }

  @override
  void dispose() {
    pacer.dispose();
    ground?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return Column(children: [
      Align(
        alignment: Alignment.centerLeft,
        child: Padding(
        padding: const EdgeInsets.fromLTRB(16, 10, 16, 6),
        child: ListenableBuilder(
          listenable: layers,
          builder: (_, _) => Wrap(spacing: 8, runSpacing: 6, crossAxisAlignment: WrapCrossAlignment.center, children: [
            Text(area == null ? 'loading' : '${area!.name}  ${area!.w}x${area!.h} cells', style: ts(13, color: text2)),
            _chip('Heat: ${layers.heat.name}', layers.heat != HeatMode.off, () => layers.toggle('heat')),
            for (final (id, on) in [('coverage', layers.coverage), ('trail', layers.trail), ('events', layers.events), ('units', layers.units), ('features', layers.features)])
              _chip(id, on, () => layers.toggle(id)),
            _chip(large ? 'Large area (generated)' : 'Fixture area', large, () {
              large = !large;
              _load();
            }),
            _chip('Fit', false, () => setState(() => fitted = false)),
          ]),
        ),
      )),
      Expanded(
        child: LayoutBuilder(builder: (context, c) {
          size = c.biggest;
          if (area != null && (!fitted || (!touched && size != _fitSize))) _fit();
          return Listener(
            onPointerSignal: (e) {
              if (e is PointerScrollEvent) _zoomAt(e.localPosition, math.exp(-e.scrollDelta.dy / 300));
            },
            child: GestureDetector(
              onScaleStart: (d) {
                _k0 = k;
                _pan0 = pan;
                _f0 = d.localFocalPoint;
              },
              onScaleUpdate: (d) {
                setState(() {
                  touched = true;
                  pacer.poke(hot: true);
                  k = (_k0 * d.scale).clamp(0.2, 80.0);
                  pan = d.localFocalPoint - (_f0 - _pan0) * (k / _k0);
                });
              },
              child: ClipRect(
                child: area == null || ground == null
                    ? const SizedBox.expand()
                    : CustomPaint(
                        size: size,
                        painter: MapPainter(area!, ground!, layers, clock, () => (k, pan), widget.auto ? () => _auto(clock.value) : null),
                      ),
              ),
            ),
          );
        }),
      ),
    ]);
  }

  /// Scripted camera for the bench: a slow zoom breathing between 0.6x and 2.4x of the fit, drifting across the area.
  (double, Offset) _auto(double t) {
    final a = area!;
    final base = math.min(size.width / a.world.width, size.height / a.world.height);
    final nk = base * (1.4 + 0.9 * math.sin(t * 0.7));
    final cx = a.world.center.dx + a.world.width * 0.25 * math.sin(t * 0.43), cy = a.world.center.dy + a.world.height * 0.25 * math.cos(t * 0.31);
    return (nk, Offset(size.width / 2 - cx * nk, size.height / 2 - cy * nk));
  }

  Widget _chip(String t, bool on, VoidCallback f) => GestureDetector(
        onTap: f,
        child: Container(
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
          decoration: BoxDecoration(color: on ? accent.withValues(alpha: 0.18) : panel, border: Border.all(color: on ? accent : line), borderRadius: BorderRadius.circular(12)),
          child: Text(t, style: ts(12, color: on ? accent : text2)),
        ),
      );
}


/// All layers in one painter. The ground is one image draw; heat, coverage and the static features are recorded once into pictures
/// (world coordinates) and replayed; the trail, units, events and hero are drawn live every frame with a clock for the motion.
class MapPainter extends CustomPainter {
  MapPainter(this.a, this.ground, this.layers, this.clock, this.view, this.auto) : super(repaint: Listenable.merge([clock, layers]));
  final AreaModel a;
  final ui.Image ground;
  final MapLayers layers;
  final ValueNotifier<double> clock;
  final (double, Offset) Function() view;
  final (double, Offset) Function()? auto;

  static final _picCache = Expando<Map<String, ui.Picture>>();

  ui.Picture _heatPic(HeatMode m) {
    final cache = (_picCache[a] ??= {});
    return cache.putIfAbsent('heat-${m.name}', () {
      final rec = ui.PictureRecorder();
      final c = Canvas(rec);
      final col = m == HeatMode.kills ? 2 : (m == HeatMode.time ? 3 : 4);
      var mx = 1;
      for (final h in a.heat) {
        mx = math.max(mx, h[col]);
      }
      final p = Paint();
      for (final h in a.heat) {
        // the web UI's heatAlpha: sqrt ramp so a few hot cells do not wash out the rest
        final al = (math.sqrt(h[col] / mx) * 0.75).clamp(0.05, 0.75);
        p.color = Color.lerp(const Color(0xFFE0A030), bad, h[col] / mx)!.withValues(alpha: al);
        c.drawRect(Rect.fromLTWH(h[0].toDouble(), h[1].toDouble(), a.heatCell.toDouble(), a.heatCell.toDouble()), p);
      }
      return rec.endRecording();
    });
  }

  ui.Picture _covPic() {
    final cache = (_picCache[a] ??= {});
    return cache.putIfAbsent('cov', () {
      final rec = ui.PictureRecorder();
      final c = Canvas(rec);
      final seen = Paint()..color = good.withValues(alpha: 0.28);
      final fail = Paint()..color = bad..style = PaintingStyle.stroke..strokeWidth = 0.7;
      final un = Paint()..color = text2.withValues(alpha: 0.35)..style = PaintingStyle.stroke..strokeWidth = 0.5;
      for (final e in a.coverage) {
        final r = Rect.fromLTWH(e[0].toDouble(), e[1].toDouble(), a.covCell.toDouble(), a.covCell.toDouble());
        e[2] == 1 ? c.drawRect(r, seen) : c.drawRect(r, e[2] == 2 ? fail : un);
      }
      return rec.endRecording();
    });
  }

  @override
  void paint(Canvas canvas, Size size) {
    final t = clock.value;
    final (k, pan) = auto != null ? auto!() : view();
    canvas.save();
    canvas.translate(pan.dx, pan.dy);
    canvas.scale(k);
    final wr = a.world;
    canvas.drawImageRect(ground, Rect.fromLTWH(0, 0, a.w.toDouble(), a.h.toDouble()), wr, Paint()..filterQuality = FilterQuality.none);
    final px = 1 / k; // one screen pixel in world units
    if (layers.heat != HeatMode.off) canvas.drawPicture(_heatPic(layers.heat));
    if (layers.coverage) canvas.drawPicture(_covPic());
    if (layers.trail && a.trail.length > 1) {
      final p = Paint()..strokeCap = StrokeCap.round..style = PaintingStyle.stroke;
      final n = a.trail.length;
      for (var i = 1; i < n; i++) {
        final q = a.trail[i - 1], r = a.trail[i];
        final fresh = i / n; // newer is brighter
        p
          ..color = actColors[r.act.clamp(0, actColors.length - 1)].withValues(alpha: 0.25 + 0.6 * fresh)
          ..strokeWidth = (r.act == 1 ? 3.2 : 1.8) * px * 1.6;
        canvas.drawLine(Offset(q.x, q.y), Offset(r.x, r.y), p);
      }
    }
    if (layers.features) {
      final pulse = 0.5 + 0.5 * math.sin(t * 3);
      final wp = Paint()..color = accent;
      for (final w in a.waypoints) {
        final r = 5 * px * 1.6;
        canvas.drawPath(Path()..moveTo(w.x, w.y - r)..lineTo(w.x + r, w.y)..lineTo(w.x, w.y + r)..lineTo(w.x - r, w.y)..close(), wp);
        canvas.drawCircle(Offset(w.x, w.y), r * (1.6 + pulse), Paint()..color = accent.withValues(alpha: 0.5 * (1 - pulse))..style = PaintingStyle.stroke..strokeWidth = px * 1.5);
      }
      final ex = Paint()..color = info..style = PaintingStyle.stroke..strokeWidth = px * 2;
      for (final e in a.exits) {
        canvas.drawRect(Rect.fromCenter(center: Offset(e.x, e.y), width: 9 * px * 1.6, height: 9 * px * 1.6), ex);
        canvas.drawLine(Offset(e.x - 3 * px * 1.6, e.y + 2 * px), Offset(e.x + 3 * px * 1.6, e.y + 2 * px), ex);
      }
      final sh = Paint()..color = const Color(0xFFB07AE8);
      for (final s in a.shrines) {
        canvas.drawCircle(Offset(s.x, s.y), 4 * px * 1.6, sh);
      }
      final o = a.objective;
      if (o != null) {
        canvas.drawLine(Offset(a.hero.x, a.hero.y), Offset(o.x, o.y), Paint()..color = accent.withValues(alpha: 0.4)..strokeWidth = px * 1.5);
        canvas.drawCircle(Offset(o.x, o.y), 7 * px * 1.6, Paint()..color = accent..style = PaintingStyle.stroke..strokeWidth = px * 2.5);
      }
    }
    if (layers.events) {
      for (final e in a.events) {
        final r = (e.big ? 6 : 4) * px * 1.6;
        switch (e.k) {
          case 'kill':
            canvas.drawLine(Offset(e.x - r, e.y - r), Offset(e.x + r, e.y + r), Paint()..color = bad..strokeWidth = px * 2);
            canvas.drawLine(Offset(e.x + r, e.y - r), Offset(e.x - r, e.y + r), Paint()..color = bad..strokeWidth = px * 2);
          case 'loot':
            canvas.drawCircle(Offset(e.x, e.y), r * 0.8, Paint()..color = accent);
          case 'death':
            canvas.drawCircle(Offset(e.x, e.y), r, Paint()..color = bad);
            canvas.drawCircle(Offset(e.x, e.y), r, Paint()..color = text..style = PaintingStyle.stroke..strokeWidth = px * 1.5);
          case 'potion':
            canvas.drawCircle(Offset(e.x, e.y), r * 0.8, Paint()..color = info..style = PaintingStyle.stroke..strokeWidth = px * 1.8);
          case 'damage':
            canvas.drawPath(Path()..moveTo(e.x, e.y - r)..lineTo(e.x + r, e.y + r)..lineTo(e.x - r, e.y + r)..close(), Paint()..color = const Color(0xFFE0A030));
          default:
            canvas.drawCircle(Offset(e.x, e.y), r * 0.7, Paint()..color = text2);
        }
      }
    }
    if (layers.units) {
      // units drift between the 2 Hz samples the way the page would interpolate them (U: the real client smooths between polls)
      for (final u in a.units) {
        final dx = math.sin(t * 0.9 + u.id) * 1.2, dy = math.cos(t * 0.7 + u.id * 1.7) * 1.2;
        final c = Offset(u.x + dx, u.y + dy);
        final r = (u.elite.isNotEmpty ? 4.5 : 3) * px * 1.6;
        final col = switch (u.kind) { 'merc' => info, 'npc' => text2, _ => u.elite.isNotEmpty ? const Color(0xFFE0A030) : bad };
        canvas.drawCircle(c, r, Paint()..color = col);
        if (u.elite.isNotEmpty) canvas.drawCircle(c, r * 1.8, Paint()..color = col.withValues(alpha: 0.6)..style = PaintingStyle.stroke..strokeWidth = px * 1.5);
      }
    }
    // hero: pulsing ring and a diamond
    final h = Offset(a.hero.x, a.hero.y);
    final pr = 0.5 + 0.5 * math.sin(t * 4);
    final r = 6 * px * 1.6;
    canvas.drawCircle(h, r * (1.4 + pr), Paint()..color = accent.withValues(alpha: 0.35 * (1 - pr))..style = PaintingStyle.stroke..strokeWidth = px * 2);
    canvas.drawPath(Path()..moveTo(h.dx, h.dy - r)..lineTo(h.dx + r, h.dy)..lineTo(h.dx, h.dy + r)..lineTo(h.dx - r, h.dy)..close(), Paint()..color = const Color(0xFFFFFFFF));
    canvas.restore();
  }

  @override
  bool shouldRepaint(MapPainter o) => o.a != a || o.ground != ground;
}
