// The effects budget: the one place that decides whether glow, transitions and tickers may run.
// Policy is a pure function of (focused, visible, reduce-motion, time since input); the controller feeds it from the
// window lifecycle and input events and tells widgets through [TickerMode] and [glowActive]. Owner gates (2026-12-11):
// idle and unfocused CPU <= 10 %, so nothing ticks unless the window is focused AND the user touched it recently.
import 'dart:async';

import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';

enum MotionLevel { off, reduced, full }

/// What the budget knows about the window right now.
class BudgetInput {
  const BudgetInput({
    this.focused = true,
    this.visible = true,
    this.reduceMotion = false,
    this.sinceInput = Duration.zero,
  });
  final bool focused, visible, reduceMotion;
  final Duration sinceInput;
}

class EffectsPolicy {
  const EffectsPolicy({
    this.glowIdleAfter = const Duration(seconds: 5),
    this.maxGlowFps = 30,
  });

  /// Knob: how long after the last input the glow keeps running (owner: about 5 s).
  final Duration glowIdleAfter;

  /// Knob: upper bound for glow repaints per second.
  final int maxGlowFps;

  /// Reads D2_GLOW_IDLE_S, D2_MAX_FPS; a bad value falls back to the default.
  factory EffectsPolicy.fromEnv(Map<String, String> env) {
    final idle = double.tryParse(env['D2_GLOW_IDLE_S'] ?? '');
    final fps = int.tryParse(env['D2_MAX_FPS'] ?? '');
    return EffectsPolicy(
      glowIdleAfter: idle != null && idle >= 0
          ? Duration(milliseconds: (idle * 1000).round())
          : const Duration(seconds: 5),
      maxGlowFps: fps != null && fps > 0 ? fps.clamp(1, 60) : 30,
    );
  }

  /// off: window hidden or not focused (nothing animates). reduced: reduce-motion (state changes are instant, no
  /// glow). full: focused and visible.
  MotionLevel level(BudgetInput i) {
    if (!i.visible || !i.focused) return MotionLevel.off;
    if (i.reduceMotion) return MotionLevel.reduced;
    return MotionLevel.full;
  }

  /// Tickers (transitions, glow) may run at all.
  bool tickersEnabled(BudgetInput i) => level(i) == MotionLevel.full;

  /// The glow runs only at full level and until [glowIdleAfter] after the last input.
  bool glowActive(BudgetInput i) =>
      level(i) == MotionLevel.full && i.sinceInput < glowIdleAfter;

  Duration get glowFrameInterval =>
      Duration(microseconds: (1000000 / maxGlowFps).round());

  /// Transition length for a token duration: zero unless full.
  Duration transition(BudgetInput i, Duration base) =>
      level(i) == MotionLevel.full ? base : Duration.zero;
}

/// Live state for one window. [now] is injectable for tests.
class EffectsBudget extends ChangeNotifier with WidgetsBindingObserver {
  EffectsBudget({
    this.policy = const EffectsPolicy(),
    DateTime Function()? now,
    bool reduceMotion = false,
  }) : _now = now ?? DateTime.now,
       _reduce = reduceMotion {
    _lastInput = _now();
    WidgetsBinding.instance.addObserver(this);
    _arm();
  }

  final EffectsPolicy policy;
  final DateTime Function() _now;
  late DateTime _lastInput;
  bool _focused = true, _visible = true, _reduce;
  Timer? _glowOff;

  BudgetInput get input => BudgetInput(
    focused: _focused,
    visible: _visible,
    reduceMotion: _reduce,
    sinceInput: _now().difference(_lastInput),
  );
  bool get tickersEnabled => policy.tickersEnabled(input);
  bool get glowActive => policy.glowActive(input);
  MotionLevel get level => policy.level(input);

  /// Call for any pointer or key event. Rebuilds listeners only when the glow was off.
  void noteInput() {
    final was = glowActive;
    _lastInput = _now();
    _arm();
    if (!was) notifyListeners();
  }

  set reduceMotion(bool v) {
    if (v == _reduce) return;
    _reduce = v;
    _arm();
    notifyListeners();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final f = state == AppLifecycleState.resumed;
    final v =
        state != AppLifecycleState.hidden && state != AppLifecycleState.paused;
    if (f == _focused && v == _visible) return;
    _focused = f;
    _visible = v;
    if (f) _lastInput = _now(); // coming back counts as input
    _arm();
    notifyListeners();
  }

  // One timer, not a poll: it fires once when the glow is due to stop.
  void _arm() {
    _glowOff?.cancel();
    if (!(policy.level(input) == MotionLevel.full)) return;
    final left = policy.glowIdleAfter - _now().difference(_lastInput);
    _glowOff = Timer(left > Duration.zero ? left : Duration.zero, () {
      _glowOff = null;
      notifyListeners();
    });
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _glowOff?.cancel();
    super.dispose();
  }
}

/// Provides the budget, gates every descendant ticker with [TickerMode] and feeds input events to it.
class EffectsScope extends StatefulWidget {
  const EffectsScope({super.key, required this.budget, required this.child});
  final EffectsBudget budget;
  final Widget child;

  static EffectsBudget of(BuildContext c) =>
      c.dependOnInheritedWidgetOfExactType<_Inherited>()!.budget;
  static EffectsBudget? maybeOf(BuildContext c) =>
      c.dependOnInheritedWidgetOfExactType<_Inherited>()?.budget;

  @override
  State<EffectsScope> createState() => _EffectsScopeState();
}

class _EffectsScopeState extends State<EffectsScope> {
  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    widget.budget.reduceMotion =
        MediaQuery.maybeDisableAnimationsOf(context) ?? false;
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: widget.budget,
      builder: (c, child) => _Inherited(
        budget: widget.budget,
        stamp: widget.budget.glowActive,
        child: TickerMode(enabled: widget.budget.tickersEnabled, child: child!),
      ),
      child: Listener(
        behavior: HitTestBehavior.translucent,
        onPointerDown: (_) => widget.budget.noteInput(),
        onPointerHover: (_) => widget.budget.noteInput(),
        onPointerSignal: (_) => widget.budget.noteInput(),
        child: Focus(
          canRequestFocus: false,
          skipTraversal: true,
          onKeyEvent: (_, _) {
            widget.budget.noteInput();
            return KeyEventResult.ignored;
          },
          child: widget.child,
        ),
      ),
    );
  }
}

class _Inherited extends InheritedWidget {
  const _Inherited({
    required this.budget,
    required this.stamp,
    required super.child,
  });
  final EffectsBudget budget;
  final bool stamp;
  @override
  bool updateShouldNotify(_Inherited old) =>
      old.stamp != stamp || old.budget != budget;
}

/// A glow that pulses at most [EffectsPolicy.maxGlowFps] times a second, only while the budget allows, and sits still
/// (one static frame) otherwise. The painter is wrapped in Semantics as the card requires.
class Glow extends StatefulWidget {
  const Glow({
    super.key,
    required this.color,
    required this.radius,
    this.label = 'Selected',
  });
  final Color color;
  final double radius;
  final String label;
  @override
  State<Glow> createState() => _GlowState();
}

class _GlowState extends State<Glow> with TickerProviderStateMixin {
  Ticker? _ticker;
  Duration _last = Duration.zero;
  double _phase = 0;

  void _sync(EffectsBudget b) {
    final want = b.glowActive;
    if (want && _ticker == null) {
      _ticker = createTicker((t) {
        if (t - _last < b.policy.glowFrameInterval) return;
        _last = t;
        setState(() => _phase = (t.inMilliseconds % 2400) / 2400);
      })..start();
    } else if (!want && _ticker != null) {
      _ticker!.dispose();
      _ticker = null;
      setState(() => _phase = 0.5); // rest state
    }
  }

  @override
  void dispose() {
    _ticker?.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final b = EffectsScope.of(context);
    // Ticker start/stop must not happen during build of this frame's setState: do it after.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) _sync(b);
    });
    return Semantics(
      label: widget.label,
      container: true,
      child: CustomPaint(
        painter: _GlowPainter(widget.color, widget.radius, _phase),
        size: Size.infinite,
      ),
    );
  }
}

class _GlowPainter extends CustomPainter {
  _GlowPainter(this.color, this.radius, this.phase);
  final Color color;
  final double radius, phase;
  @override
  void paint(Canvas canvas, Size size) {
    final a = 0.25 + 0.2 * (0.5 - (phase - 0.5).abs()) * 2;
    final r = RRect.fromRectAndRadius(
      Offset.zero & size,
      Radius.circular(radius),
    );
    canvas.drawRRect(
      r,
      Paint()
        ..color = color.withValues(alpha: a)
        ..maskFilter = const MaskFilter.blur(BlurStyle.normal, 6),
    );
  }

  @override
  bool shouldRepaint(_GlowPainter o) => o.phase != phase || o.color != color;
}
