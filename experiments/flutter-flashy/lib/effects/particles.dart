// A small particle burst for the level-up: 54 sparks, one expanding ring and a flash, painted in one CustomPaint pass.
// Plays only while the effects budget allows; otherwise [play] does nothing and the header just changes its numbers.
import 'dart:math' as math;

import 'package:flutter/widgets.dart';

import 'budget.dart';

class BurstController extends ChangeNotifier {
  int plays = 0;
  void play() {
    plays++;
    notifyListeners();
  }
}

class ParticleBurst extends StatefulWidget {
  const ParticleBurst({
    super.key,
    required this.controller,
    required this.color,
    this.radius = 120,
  });
  final BurstController controller;
  final Color color;
  final double radius;

  @override
  State<ParticleBurst> createState() => _ParticleBurstState();
}

class _ParticleBurstState extends State<ParticleBurst>
    with SingleTickerProviderStateMixin {
  late final _c = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 1500),
  );
  late final List<_Spark> _sparks = _make();

  static List<_Spark> _make() {
    final r = math.Random(7); // fixed seed: the burst looks the same every time
    return [
      for (var i = 0; i < 54; i++)
        _Spark(
          angle: r.nextDouble() * 2 * math.pi,
          speed: 0.35 + r.nextDouble() * 0.65,
          size: 1.2 + r.nextDouble() * 2.6,
          delay: r.nextDouble() * 0.12,
          hot: r.nextDouble() < 0.3,
        ),
    ];
  }

  @override
  void initState() {
    super.initState();
    widget.controller.addListener(_go);
  }

  void _go() {
    if (!BudgetScope.read(context).animating) return;
    _c.forward(from: 0);
  }

  @override
  void dispose() {
    widget.controller.removeListener(_go);
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => IgnorePointer(
    child: ExcludeSemantics(
      child: RepaintBoundary(
        child: CustomPaint(
          painter: _BurstPainter(_c, _sparks, widget.color, widget.radius),
        ),
      ),
    ),
  );
}

class _Spark {
  const _Spark({
    required this.angle,
    required this.speed,
    required this.size,
    required this.delay,
    required this.hot,
  });
  final double angle, speed, size, delay;
  final bool hot;
}

class _BurstPainter extends CustomPainter {
  _BurstPainter(this.c, this.sparks, this.color, this.radius)
    : super(repaint: c);
  final Animation<double> c;
  final List<_Spark> sparks;
  final Color color;
  final double radius;

  @override
  void paint(Canvas canvas, Size size) {
    final t = c.value;
    if (t <= 0 || t >= 1) return;
    final o = size.center(Offset.zero);
    // flash and ring
    final flash = (1 - t * 4).clamp(0.0, 1.0);
    if (flash > 0)
      canvas.drawCircle(
        o,
        radius * 0.5,
        Paint()
          ..color = color.withValues(alpha: 0.35 * flash)
          ..maskFilter = const MaskFilter.blur(BlurStyle.normal, 22),
      );
    final ring = Curves.easeOutCubic.transform(t);
    canvas.drawCircle(
      o,
      radius * 0.2 + radius * 0.9 * ring,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 3 * (1 - t) + 0.5
        ..color = color.withValues(alpha: 0.7 * (1 - t)),
    );
    final p = Paint();
    for (final s in sparks) {
      final u = ((t - s.delay) / (1 - s.delay)).clamp(0.0, 1.0);
      if (u <= 0) continue;
      final e = Curves.easeOutQuart.transform(u);
      final d = radius * 1.25 * s.speed * e;
      final pos =
          o +
          Offset(
            math.cos(s.angle) * d,
            math.sin(s.angle) * d + 26 * u * u,
          ); // a little gravity
      final a = (1 - u) * (1 - u);
      p.color = (s.hot ? const Color(0xFFFFF3C4) : color).withValues(alpha: a);
      canvas.drawCircle(pos, s.size * (1 - 0.5 * u), p);
    }
  }

  @override
  bool shouldRepaint(_BurstPainter o) => o.color != color;
}
