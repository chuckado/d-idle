// Rarity glow (a FragmentProgram on one cell or tooltip) and the effects budget that throttles it. Ported from the flashy
// slice spike (docs/research/flutter-flashy-slice-2026-12-10.md): the pulse runs at glowFps frames a second only while the
// window is focused, the user touched it in the last 5 s and "reduced effects" is off; otherwise no frame is scheduled and
// the last one stays. Rarity colours come from tokens.json. Placeholder look, no game art.
import 'dart:async';
import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';

import '../theme/tokens.dart';
import 'budget.dart' as app show EffectsScope;

enum Rarity { normal, low, superior, magic, rare, set, unique, crafted }

Rarity rarityOf(String quality) => Rarity.values.firstWhere(
  (r) => r.name == quality,
  orElse: () => Rarity.normal,
);

/// Colour token of a rarity (data in tokens.json).
Color rarityColor(Tokens t, Rarity r) => switch (r) {
  Rarity.magic => t.color('rarityMagic'),
  Rarity.rare => t.color('rarityRare'),
  Rarity.set => t.color('raritySet'),
  Rarity.unique => t.color('rarityUnique'),
  Rarity.crafted => t.color('rarityCrafted'),
  Rarity.low => t.color('textMute'),
  _ => t.color('text'),
};

/// Strength of the halo and rim per rarity (data); a rarity not listed gets no glow and a plain border.
const _strength = {
  Rarity.magic: 0.62,
  Rarity.rare: 0.8,
  Rarity.set: 0.9,
  Rarity.unique: 1.0,
  Rarity.crafted: 0.9,
};

bool hasGlow(Rarity r) => _strength.containsKey(r);

/// Frame rate of the pulse (flashy slice: 19 % of one core at 30 fps while the pointer is active, 47 % every vsync).
const glowFps = 30;
const _breathMs = 3927;

class EffectsBudget extends ChangeNotifier with WidgetsBindingObserver {
  EffectsBudget({
    this.idleAfter = const Duration(seconds: 5),
    bool reduced = false,
  }) : _manual = reduced {
    WidgetsBinding.instance.addObserver(this);
    _timer = Timer(idleAfter, _goIdle);
  }
  final Duration idleAfter;
  bool _manual, _os = false, _focused = true, _idle = false;
  Timer? _timer;

  bool get animating => _focused && !_idle && !(_manual || _os);
  String get why => animating
      ? 'on'
      : (_manual || _os ? 'reduced' : (!_focused ? 'unfocused' : 'idle'));

  set reduced(bool v) => _flip(() => _manual = v);
  void setOsReduced(bool v) => _flip(() => _os = v);

  /// Pointer or key input: restart the idle countdown (notifies only when the idle flag flips).
  void poke() {
    _timer?.cancel();
    _timer = Timer(idleAfter, _goIdle);
    if (_idle) _flip(() => _idle = false);
  }

  void _goIdle() => _flip(() => _idle = true);

  void _flip(VoidCallback f) {
    final before = animating;
    f();
    if (before != animating) notifyListeners();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final f = state == AppLifecycleState.resumed;
    if (f == _focused) return;
    _flip(() {
      _focused = f;
      if (f) {
        _idle = false;
        _timer?.cancel();
        _timer = Timer(idleAfter, _goIdle);
      }
    });
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _timer?.cancel();
    super.dispose();
  }
}

class BudgetScope extends InheritedNotifier<EffectsBudget> {
  const BudgetScope({
    super.key,
    required EffectsBudget budget,
    required super.child,
  }) : super(notifier: budget);
  static EffectsBudget of(BuildContext c) =>
      c.dependOnInheritedWidgetOfExactType<BudgetScope>()!.notifier!;
}

/// The pulse may run: the standalone [BudgetScope] when there is one (the vault-only window, goldens), else the window's
/// app-wide effects budget (idle, unfocused and reduce-motion pause it there). Depends on whichever scope answers.
bool glowAllowed(BuildContext c) {
  final own = c.dependOnInheritedWidgetOfExactType<BudgetScope>();
  if (own != null) return own.notifier!.animating;
  return app.EffectsScope.maybeOf(c)?.glowActive ?? false;
}

/// Key or pointer input that the focused widget handled itself (so the scope's own listener did not see it).
void budgetPoke(BuildContext c) {
  final own = c.dependOnInheritedWidgetOfExactType<BudgetScope>();
  if (own != null) {
    own.notifier!.poke();
  } else {
    app.EffectsScope.maybeOf(c)?.noteInput();
  }
}

/// Paints a rarity glow behind [child], outside its box by [pad]. A rarity without glow, a shader that cannot load, or a
/// reduced budget all end in the same plain rim, never an error.
class RarityGlow extends StatefulWidget {
  const RarityGlow({
    super.key,
    required this.rarity,
    required this.child,
    this.pad = 22,
    this.frozenAt,
    this.useShader = true,
  });
  final Rarity rarity;
  final Widget child;
  final double pad;

  /// Fixed phase 0..1 for goldens; null runs on the budget.
  final double? frozenAt;
  final bool useShader;

  static ui.FragmentProgram? _program;
  static Future<ui.FragmentProgram?>? _loading;
  static Future<ui.FragmentProgram?> load() =>
      _loading ??= ui.FragmentProgram.fromAsset('assets/shaders/glow.frag')
          .then<ui.FragmentProgram?>((p) => _program = p)
          .catchError((Object e) {
            debugPrint('glow shader unavailable ($e): plain rim');
            return null;
          });

  @override
  State<RarityGlow> createState() => _RarityGlowState();
}

class _RarityGlowState extends State<RarityGlow> {
  late final _phase = ValueNotifier<double>(widget.frozenAt ?? 0.3);
  Timer? _timer;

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
    final run =
        widget.frozenAt == null &&
        hasGlow(widget.rarity) &&
        glowAllowed(context);
    if (run && _timer == null) {
      const step = 1000 ~/ glowFps;
      _timer = Timer.periodic(
        const Duration(milliseconds: step),
        (_) => _phase.value = (_phase.value + step / _breathMs) % 1,
      );
    } else if (!run) {
      _timer?.cancel();
      _timer = null;
    }
  }

  @override
  void dispose() {
    _timer?.cancel();
    _phase.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final color = rarityColor(TokenScope.of(context), widget.rarity);
    final prog = widget.useShader ? RarityGlow._program : null;
    return Stack(
      clipBehavior: Clip.none,
      children: [
        if (hasGlow(widget.rarity))
          Positioned(
            left: -widget.pad,
            top: -widget.pad,
            right: -widget.pad,
            bottom: -widget.pad,
            child: IgnorePointer(
              child: RepaintBoundary(
                child: CustomPaint(
                  painter: _GlowPainter(
                    _phase,
                    color,
                    _strength[widget.rarity]!,
                    widget.pad,
                    prog,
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
  final ValueListenable<double> c;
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
      s.dispose();
      return;
    }
    // Fallback: a plain 1.5 px rim, no animation.
    final box = RRect.fromRectAndRadius(
      Rect.fromLTWH(pad, pad, size.width - 2 * pad, size.height - 2 * pad),
      const Radius.circular(8),
    );
    canvas.drawRRect(
      box,
      Paint()
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.5
        ..color = color.withValues(alpha: 0.85 * k),
    );
  }

  @override
  bool shouldRepaint(_GlowPainter o) =>
      o.color != color || o.k != k || o.prog != prog || o.pad != pad;
}
