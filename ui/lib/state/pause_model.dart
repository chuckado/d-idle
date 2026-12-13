// The pause control of the Live header. GET /api/pause (viewer) reads {state: running|going_home|paused, frozen, can_freeze,
// error, monsters_near}; POST /api/pause {on} (answer listener) sets it (docs/pause.md). A 503 `off` (no desk, or a measured
// run) hides the control. After a press the view is re-read; nothing is shown as paused before the bot says so.
import 'dart:async';

import 'package:flutter/foundation.dart';

import '../data/client.dart';
import '../data/errors.dart';
import '../live/action_api.dart';

class PauseView {
  PauseView(Map<String, dynamic> j)
    : state = j['state'] as String? ?? 'running',
      frozen = j['frozen'] as bool? ?? false,
      monstersNear = j['monsters_near'] as bool? ?? false,
      error = j['error'] as String? ?? '';
  final String state, error;
  final bool frozen, monstersNear;
  bool get paused => state == 'paused';
  bool get goingHome => state == 'going_home';
}

class PauseModel extends ChangeNotifier {
  PauseModel(this.api, this.actions, {this.poll = const Duration(seconds: 5)});
  final ApiClient api;
  final ActionApi actions;
  final Duration poll;

  PauseView? view;

  /// False once the bot answered that it has no pause desk: the header draws nothing.
  bool available = true;
  bool busy = false;
  String note = '';
  Timer? _timer;
  bool _disposed = false;

  void run() {
    refresh();
    if (poll > Duration.zero) _timer = Timer.periodic(poll, (_) => refresh());
  }

  Future<void> refresh() async {
    try {
      final j = await api.getJson('/api/pause');
      view = PauseView(j);
      available = true;
    } on ApiError catch (e) {
      if (e.kind == ApiErrorKind.notFound || e.status == 503) {
        available = false;
      }
    } catch (_) {}
    if (!_disposed) notifyListeners();
  }

  /// The button: pause when running, resume otherwise. Never throws.
  Future<void> toggle() async {
    final v = view;
    if (busy || v == null) return;
    if (!actions.hasToken) {
      note = 'Needs the access token before an action can be sent.';
      notifyListeners();
      return;
    }
    final on = !(v.paused || v.goingHome);
    busy = true;
    note = '';
    notifyListeners();
    try {
      final r = await actions.send('/api/pause', {'on': on});
      note = r.ok ? '' : r.line(on ? 'Pause' : 'Resume');
    } catch (_) {
      note = '${on ? 'Pause' : 'Resume'}: failed, the bot did not answer';
    } finally {
      busy = false;
    }
    if (!_disposed) notifyListeners();
    await refresh();
  }

  @override
  void dispose() {
    _disposed = true;
    _timer?.cancel();
    super.dispose();
  }
}
