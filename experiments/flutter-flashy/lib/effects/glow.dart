// Rarity glow around the item tooltip: a fragment shader (halo, rim, travelling shimmer, breathing pulse) with a layered
// blur fallback when the shader cannot load. The pulse is one AnimationController that the effects budget starts and stops;
// a stopped controller schedules no frames, so a hovered tooltip on an idle window is a static picture.
import 'dart:async';
import 'dart:io' show Platform;
import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/widgets.dart';

import '../theme/tokens.dart';
import 'budget.dart';

enum GlowMode { shader, blur }

/// Frame rate of the glow pulse. 0 = every vsync (100 Hz on the lab Mac); the default is the 30 fps ambient cap of the effects budget.
final int glowFps =
    int.tryParse(Platform.environment['FLASHY_GLOW_FPS'] ?? '') ?? 30;

/// Per-rarity look: strength of the halo and rim (data, not a switch in a painter).
const _strength = {
  Rarity.magic: 0.62,
  Rarity.rare: 0.8,
  Rarity.set: 0.9,
  Rarity.unique: 1.0,
  Rarity.crafted: 0.9,
};

bool hasGlow(Rarity r) => _strength.containsKey(r);

class RarityGlow extends StatefulWidget {
  const RarityGlow({
    super.key,
    required this.rarity,
    required this.child,
    this.pad = 30,
    this.mode = GlowMode.shader,
    this.frozenAt,
  });
  final Rarity rarity;
  final Widget child;
  final double pad;
  final GlowMode mode;

  /// Fixed phase (0..1) for goldens; null runs on the budget.
  final double? frozenAt;

  static ui.FragmentProgram? _program;
  static Future<ui.FragmentProgram?>? _loading;

  static Future<ui.FragmentProgram?> load() =>
      _loading ??= ui.FragmentProgram.fromAsset('assets/shaders/glow.frag')
          .then<ui.FragmentProgram?>((p) => _program = p)
          .catchError((Object e) {
            debugPrint('glow shader unavailable ($e): layered blur fallback');
            return null;
          });

  @override
  State<RarityGlow> createState() => _RarityGlowState();
}

class _RarityGlowState extends State<RarityGlow>
    with SingleTickerProviderStateMixin {
  // One breath = one shimmer lap: the shader's time runs 0..2pi/1.6 s over the controller's 0..1.
  late final _c = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 3927),
    value: widget.frozenAt ?? 0.3,
  );

  @override
  void initState() {
    super.initState();
    RarityGlow.load().then((_) {
      if (mounted) setState(() {});
    });
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    final run = widget.frozenAt == null && BudgetScope.of(context).animating;
    if (glowFps <= 0) {
      if (run && !_c.isAnimating) _c.repeat();
      if (!run && _c.isAnimating) _c.stop();
      return;
    }
    // A timer instead of a ticker: between ticks no frame is requested, so the pulse costs glowFps frames a second.
    if (run && _timer == null) {
      final step = 1000 ~/ glowFps;
      _timer = Timer.periodic(
        Duration(milliseconds: step),
        (_) => _c.value = (_c.value + step / 3927) % 1,
      );
    }
    if (!run) {
      _timer?.cancel();
      _timer = null;
    }
  }

  Timer? _timer;

  @override
  void dispose() {
    _timer?.cancel();
    _c.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final color = t.rarity(widget.rarity);
    final prog = widget.mode == GlowMode.shader ? RarityGlow._program : null;
    final k = _strength[widget.rarity] ?? 0;
    return Stack(
      clipBehavior: Clip.none,
      children: [
        Positioned(
          left: -widget.pad,
          top: -widget.pad,
          right: -widget.pad,
          bottom: -widget.pad,
          child: IgnorePointer(
            child: RepaintBoundary(
              child: ExcludeSemantics(
                child: CustomPaint(
                  painter: _GlowPainter(_c, color, k, widget.pad, prog),
                ),
              ),
            ),
          ),
        ),
        widget.child,
      ],
    );
  }
}

class _GlowPainter extends CustomPainter {
  _GlowPainter(this.c, this.color, this.k, this.pad, this.prog)
    : super(repaint: c);
  final Animation<double> c;
  final Color color;
  final double k, pad;
  final ui.FragmentProgram? prog;

  @override
  void paint(Canvas canvas, Size size) {
    final v = c.value;
    final pulse = 0.5 - 0.5 * math.cos(v * 2 * math.pi);
    if (prog != null) {
      final s = prog!.fragmentShader()
        ..setFloat(0, size.width)
        ..setFloat(1, size.height)
        ..setFloat(2, pad)
        ..setFloat(3, color.r)
        ..setFloat(4, color.g)
        ..setFloat(5, color.b)
        ..setFloat(6, color.a)
        ..setFloat(7, v * 3.927)
        ..setFloat(8, pulse)
        ..setFloat(9, k);
      canvas.drawRect(Offset.zero & size, Paint()..shader = s);
      return;
    }
    // fallback: three blurred strokes round the box, breathing together
    final box = RRect.fromRectAndRadius(
      Rect.fromLTWH(pad, pad, size.width - 2 * pad, size.height - 2 * pad),
      const Radius.circular(Radii.md),
    );
    for (var i = 0; i < 3; i++) {
      final a = (0.5 - 0.13 * i) * (0.55 + 0.45 * pulse) * k;
      canvas.drawRRect(
        box.inflate(i * 3.0),
        Paint()
          ..style = PaintingStyle.stroke
          ..strokeWidth = 5.0 + i * 5
          ..color = color.withValues(alpha: a)
          ..maskFilter = MaskFilter.blur(BlurStyle.normal, 5.0 + i * 7),
      );
    }
    canvas.drawRRect(
      box,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.2
        ..color = color.withValues(alpha: (0.45 + 0.4 * pulse) * k),
    );
  }

  @override
  bool shouldRepaint(_GlowPainter o) =>
      o.color != color || o.k != k || o.prog != prog;
}

/// Short entrance for the tooltip: fade, rise 6 px, scale from 0.97. Plays once per [Key].
class TipEntrance extends StatelessWidget {
  const TipEntrance({super.key, required this.child, this.instant = false});
  final Widget child;
  final bool instant;

  @override
  Widget build(BuildContext context) {
    if (instant) return child;
    return TweenAnimationBuilder<double>(
      tween: Tween(begin: 0, end: 1),
      duration: const Duration(milliseconds: 220),
      curve: Curves.easeOutCubic,
      builder: (context, v, child) => Opacity(
        opacity: v,
        child: Transform.translate(
          offset: Offset(0, 6 * (1 - v)),
          child: Transform.scale(scale: 0.97 + 0.03 * v, child: child),
        ),
      ),
      child: child,
    );
  }
}
