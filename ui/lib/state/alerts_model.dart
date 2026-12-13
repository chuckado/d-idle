// The Alerts section's state. Data: GET /api/alerts (top-level `alerts[]`, `seq`; internal/watch/unlockalerts.go AlertsView, V),
// re-read when the SSE stream names the `alerts` topic (watch.TopicAlerts). Read-only: no mute or ack, the bot has no route for it.
import 'dart:async';

import 'package:flutter/foundation.dart';

import '../data/client.dart';
import '../data/session.dart';

class AlertRow {
  AlertRow(Map<String, dynamic> j)
    : seq = (j['seq'] as num?)?.toInt() ?? 0,
      t = (j['t'] as num?)?.toDouble() ?? 0,
      kind = j['kind'] as String? ?? '',
      severity = j['severity'] as String? ?? '',
      text = j['text'] as String? ?? '',
      rule = j['rule'] as String? ?? '',
      free = j['free'] == true;
  final int seq;

  /// Seconds into the run, as the bot stamps it (Alert.T).
  final double t;
  final String kind, severity, text, rule;

  /// A free alert stays visible while the alerts unlock is locked (V: unlockalerts.go Alert.Free).
  final bool free;
}

class AlertsView {
  AlertsView(Map<String, dynamic> j)
    : seq = (j['seq'] as num?)?.toInt() ?? 0,
      open = j['open'] as bool? ?? false,
      title = j['title'] as String? ?? '',
      teaser = j['teaser'] as String? ?? '',
      consent = ((j['outbound'] as Map?)?['consent']) as String? ?? '',
      outboundOn = ((j['outbound'] as Map?)?['enabled']) == true,
      rows = [
        for (final a in (j['alerts'] as List?) ?? const [])
          AlertRow(a as Map<String, dynamic>),
      ];
  final int seq;

  /// False while the alerts unlock is still locked: the list then holds only the free alerts and `teaser` says what is behind it.
  final bool open;
  final String title, teaser, consent;

  /// Outbound alerts (leave this machine) are on; false or absent is off (V: AlertsView.outbound).
  final bool outboundOn;
  final List<AlertRow> rows;
}

enum AlertsState { loading, ok, error }

class AlertsModel extends ChangeNotifier {
  AlertsModel(this.api, {this.session});
  final ApiClient? api;
  final Session? session;
  AlertsState state = AlertsState.loading;
  String error = '';
  AlertsView? view;
  StreamSubscription<Change>? _sub;
  Timer? _debounce;

  @visibleForTesting
  void seed(AlertsView v) {
    view = v;
    state = AlertsState.ok;
    notifyListeners();
  }

  /// Loads, then re-loads when the stream names `alerts`. Never throws.
  Future<void> run() async {
    _sub = session?.changes.listen((c) {
      if (!c.has('alerts')) return;
      _debounce?.cancel();
      _debounce = Timer(const Duration(milliseconds: 300), _load);
    });
    await _load();
  }

  Future<void> _load() async {
    try {
      seed(AlertsView(await api!.getJson('/api/alerts')));
    } catch (e) {
      if (view == null) {
        error = '$e';
        state = AlertsState.error;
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
