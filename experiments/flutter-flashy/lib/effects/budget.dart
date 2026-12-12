// The effects budget (decision pack 5c): one object every effect reads. Effects animate only while the window is focused,
// the user touched the app in the last [idleAfter], and "reduced effects" is off (the switch, or the OS reduce-motion flag).
// When it says no, tickers are stopped, so no frame is scheduled and the last frame stays on screen.
import 'dart:async';

import 'package:flutter/widgets.dart';

class EffectsBudget extends ChangeNotifier with WidgetsBindingObserver {
  EffectsBudget({
    this.idleAfter = const Duration(seconds: 5),
    bool reduced = false,
  }) : _manual = reduced {
    WidgetsBinding.instance.addObserver(this);
    _idleTimer = Timer(idleAfter, _goIdle);
  }

  final Duration idleAfter;
  bool _manual;
  bool _os = false;
  bool _focused = true;
  bool _idle = false;
  Timer? _idleTimer;

  /// Debug counter: how often a state flip happened (tests).
  int flips = 0;

  bool get reduced => _manual || _os;
  bool get manualReduced => _manual;
  bool get osReduced => _os;
  bool get focused => _focused;
  bool get idle => _idle;

  /// True while continuous effects (pulse, particles, shimmer) may run.
  bool get animating => _focused && !_idle && !reduced;

  String get why => animating
      ? 'on'
      : (reduced ? 'reduced' : (!_focused ? 'unfocused' : 'idle'));

  set manualReduced(bool v) {
    if (v == _manual) return;
    final before = animating;
    _manual = v;
    _changed(before);
  }

  /// Called by the app's pointer and key listeners. Cheap: notifies only when the idle flag flips.
  void poke() {
    _idleTimer?.cancel();
    _idleTimer = Timer(idleAfter, _goIdle);
    if (!_idle) return;
    final before = animating;
    _idle = false;
    _changed(before);
  }

  void _goIdle() {
    if (_idle) return;
    final before = animating;
    _idle = true;
    _changed(before);
  }

  /// The OS flag (MediaQuery.disableAnimations), pushed from the widget tree.
  void setOsReduced(bool v) {
    if (v == _os) return;
    final before = animating;
    _os = v;
    _changed(before);
  }

  void _changed(bool before) {
    flips++;
    if (before != animating) notifyListeners();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final f = state == AppLifecycleState.resumed;
    if (f == _focused) return;
    final before = animating;
    _focused = f;
    if (f) {
      _idle = false;
      _idleTimer?.cancel();
      _idleTimer = Timer(idleAfter, _goIdle);
    }
    _changed(before);
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _idleTimer?.cancel();
    super.dispose();
  }
}

class BudgetScope extends InheritedNotifier<EffectsBudget> {
  const BudgetScope({
    super.key,
    required EffectsBudget budget,
    required super.child,
  }) : super(notifier: budget);

  static EffectsBudget of(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<BudgetScope>()!.notifier!;

  /// Without registering a dependency (for handlers).
  static EffectsBudget read(BuildContext context) =>
      (context.getElementForInheritedWidgetOfExactType<BudgetScope>()!.widget
              as BudgetScope)
          .notifier!;
}
