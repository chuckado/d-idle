// The Journal section's state. Data: GET /api/journal (`lines[]` oldest first, `total`; internal/watch/views.go JournalView, V).
// The bot announces no journal topic (watch.Topic*); thoughts open and close under `glance`, so that topic triggers a re-read (S).
// Read-only: no answer or "why" link here.
import 'dart:async';

import 'package:flutter/foundation.dart';

import '../data/client.dart';
import '../data/session.dart';

class JournalLine {
  JournalLine(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      t = (j['t'] as num?)?.toDouble() ?? 0,
      kind = j['kind'] as String? ?? '',
      text = j['text'] as String? ?? '',
      why = j['why'] == true;
  final String id, kind, text;

  /// The bot offers a "why did you do that?" answer for this line; shown as a hint only, the route is not called here.
  final bool why;

  /// Seconds into the run (JournalLine.T).
  final double t;
}

class JournalView {
  JournalView(Map<String, dynamic> j)
    : total = (j['total'] as num?)?.toInt() ?? 0,
      lines = [
        for (final l in (j['lines'] as List?) ?? const [])
          JournalLine(l as Map<String, dynamic>),
      ];
  final int total;
  final List<JournalLine> lines;
}

enum JournalState { loading, ok, error }

class JournalModel extends ChangeNotifier {
  JournalModel(this.api, {this.session});
  final ApiClient? api;
  final Session? session;
  JournalState state = JournalState.loading;
  String error = '';
  JournalView? view;
  StreamSubscription<Change>? _sub;
  Timer? _debounce;

  @visibleForTesting
  void seed(JournalView v) {
    view = v;
    state = JournalState.ok;
    notifyListeners();
  }

  /// Loads, then re-loads when the stream names `glance`. Never throws.
  Future<void> run() async {
    _sub = session?.changes.listen((c) {
      if (!c.has('glance')) return;
      _debounce?.cancel();
      _debounce = Timer(const Duration(milliseconds: 300), _load);
    });
    await _load();
  }

  Future<void> _load() async {
    try {
      seed(JournalView(await api!.getJson('/api/journal?limit=200')));
    } catch (e) {
      if (view == null) {
        error = '$e';
        state = JournalState.error;
        notifyListeners();
      }
    }
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _sub?.cancel();
    super.dispose();
  }
}
