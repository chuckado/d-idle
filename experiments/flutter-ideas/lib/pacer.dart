// What drives repaints. A Flutter [Ticker] asks for a frame at EVERY vsync for as long as it runs, and every frame is composited and handed
// to the GPU even when no pixel changed (measured: an always-on ticker held the inventory at 101 fps and 28 % of a core for a glow that
// only needed 30). So: a vsync ticker only while the user is moving something, otherwise a plain Timer at a low rate, and nothing at all
// when the app is not in front or (optionally) when nobody has touched it for a while.
import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';

class Pacer with WidgetsBindingObserver {
  Pacer(TickerProvider vsync, {required this.idleFps, this.sleepAfter}) {
    _ticker = vsync.createTicker(_onTick);
  }
  final int idleFps;
  final Duration? sleepAfter; // null: keep the idle rate while the app is in front
  final t = ValueNotifier<double>(0);
  late final Ticker _ticker;
  Timer? _timer, _poker;
  final _clock = Stopwatch()..start();
  Duration _poked = Duration.zero, _hotUntil = Duration.zero;
  bool _resumed = true;
  String mode = 'idle'; // for the logs: hot (vsync), idle (timer), asleep

  void start() {
    // test aid: ACTIVE=1 pokes once a second, standing in for a user who keeps the pointer moving
    if (Platform.environment['ACTIVE'] == '1') _poker = Timer.periodic(const Duration(seconds: 1), (_) => poke());
    WidgetsBinding.instance.addObserver(this);
    _resumed = WidgetsBinding.instance.lifecycleState != AppLifecycleState.inactive && WidgetsBinding.instance.lifecycleState != AppLifecycleState.paused;
    poke();
  }

  /// Input happened. [hot]: run at vsync for 1.5 s (a drag, a zoom, a scripted camera).
  void poke({bool hot = false, bool forever = false}) {
    final n = _clock.elapsed;
    _poked = n;
    if (hot) _hotUntil = forever ? const Duration(days: 1) : n + const Duration(milliseconds: 1500);
    _update();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState s) {
    _resumed = s == AppLifecycleState.resumed;
    _update();
  }

  void _onTick(Duration _) {
    t.value = _clock.elapsed.inMicroseconds / 1e6;
    if (_clock.elapsed > _hotUntil) _update();
  }

  void _update() {
    final n = _clock.elapsed;
    if (!_resumed || (sleepAfter != null && n - _poked > sleepAfter! && n > _hotUntil)) {
      mode = 'asleep';
      _ticker.stop();
      _timer?.cancel();
      _timer = null;
    } else if (n < _hotUntil) {
      mode = 'hot';
      _timer?.cancel();
      _timer = null;
      if (!_ticker.isActive) _ticker.start();
    } else {
      mode = 'idle';
      _ticker.stop();
      _timer ??= Timer.periodic(Duration(milliseconds: 1000 ~/ idleFps), (_) {
        t.value = _clock.elapsed.inMicroseconds / 1e6;
        _update();
      });
    }
  }

  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _ticker.dispose();
    _timer?.cancel();
    _poker?.cancel();
    t.dispose();
  }
}
