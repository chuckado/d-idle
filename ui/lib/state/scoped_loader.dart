// One read-only reply, re-read only when the SSE stream names one of [topics] (scoped state: other panels' topics cost
// nothing), at most once per [minGap]. A failed read keeps the last good value and sets [error]. Never throws.
import 'dart:async';

import 'package:flutter/foundation.dart';

import '../data/session.dart';

class ScopedLoader<T> extends ChangeNotifier {
  ScopedLoader(
    this.fetch, {
    this.session,
    this.topics = const {},
    this.minGap = const Duration(seconds: 5),
    this.peek,
  });
  final Future<T> Function() fetch;

  /// Used instead of [fetch] when a topic or resync (not a first load or [reload] call) triggers the read.
  final Future<T> Function()? peek;
  final Session? session;

  /// Topics that trigger a re-read; empty: only [reload] and a full resync do.
  final Set<String> topics;
  final Duration minGap;

  T? value;
  String error = '';
  StreamSubscription<Change>? _sub;
  Timer? _timer;
  DateTime? _last;
  bool _dead = false;

  @visibleForTesting
  void seed(T v) {
    value = v;
    error = '';
    notifyListeners();
  }

  Future<void> run() async {
    _sub = session?.changes.listen((c) {
      if (c.resync || topics.any(c.topics.contains)) _later();
    });
    await reload();
  }

  void _later() {
    if (_timer != null) return;
    final wait = _last == null
        ? Duration.zero
        : minGap - DateTime.now().difference(_last!);
    _timer = Timer(wait.isNegative ? Duration.zero : wait, () {
      _timer = null;
      reload(passive: true);
    });
  }

  Future<void> reload({bool passive = false}) async {
    _last = DateTime.now();
    try {
      final v = await (passive && peek != null ? peek!() : fetch());
      if (_dead) return;
      value = v;
      error = '';
    } catch (e) {
      if (_dead) return;
      error = '$e';
    }
    notifyListeners();
  }

  @override
  void dispose() {
    _dead = true;
    _timer?.cancel();
    _sub?.cancel();
    super.dispose();
  }
}
