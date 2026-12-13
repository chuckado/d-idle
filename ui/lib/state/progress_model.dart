// Progress over time and the hero's points, read-only. Sources (V: internal/watch/senses.go HistoryReply, internal/points/sheet.go Sheet):
//   GET /api/history      {"samples":[{"ago":ms,"lv":level,"xp":experience,...}],...}; newest last, `ago` is ms before `ts`;
//                         lv and xp are omitted when 0; the list is empty while the senses lock does not allow it.
//   GET /api/hero/points  {"statPoints":n,"skillPoints":n,...}; only those two keys are read.
// The attributes come from /api/hero stats.attrs (read by the panel). /api/hero carries no skill list, so none is shown.
import 'dart:async';

import 'package:flutter/foundation.dart';

import '../data/client.dart';
import '../data/session.dart';

/// One timeline point: seconds before the newest sample (<= 0), level and total experience.
class ProgressPoint {
  const ProgressPoint(this.t, this.level, this.xp);
  final double t;
  final int level, xp;
}

/// The progress block of /api/glance and the experience fields of /api/hero (V: internal/watch/glance.go GlanceProgress,
/// hero.go Hero). Every number is nullable: null means "not known yet" and is never shown as 0.
class LevelProgress {
  LevelProgress.from(Map<String, dynamic>? glance, Map<String, dynamic>? hero)
    : _g = _m(glance?['progress']),
      _h = hero;
  final Map<String, dynamic>? _g;
  final Map<String, dynamic>? _h;

  static Map<String, dynamic>? _m(Object? v) =>
      v is Map ? v.cast<String, dynamic>() : null;
  static double? _d(Object? v) => v is num ? v.toDouble() : null;

  Map<String, dynamic>? get _lv => _m(_g?['level']);
  int? get from => (_lv?['from'] as num?)?.toInt();
  int? get to => (_lv?['to'] as num?)?.toInt();

  /// Percent through the level; the glance value first, then the hero's.
  double? get pct => _d(_lv?['pct']) ?? _d(_h?['xpPct']);
  int? get etaSeconds => (_lv?['etaSeconds'] as num?)?.toInt();
  double? get xpPerHour => _d(_h?['xpPerHour']) ?? _d(_g?['xpPerHour']);
  double? get goldPerHour => _d(_g?['goldPerHour']);

  /// Experience per bucket, oldest first (not used as a sparkline: the bucket width is not in the reply, U).
  List<double> get xpSeries => [
    for (final x in (_g?['xpSeries'] as List?) ?? const [])
      if (x is num) x.toDouble(),
  ];

  bool get isEmpty =>
      pct == null && xpPerHour == null && goldPerHour == null && from == null;
}

class ProgressView {
  ProgressView._(this.points, this.statPoints, this.skillPoints);

  factory ProgressView.from(
    Map<String, dynamic>? history,
    Map<String, dynamic>? points,
  ) {
    final rows = <ProgressPoint>[];
    for (final s in (history?['samples'] as List? ?? const [])) {
      if (s is! Map) continue;
      final xp = (s['xp'] as num?)?.toInt() ?? 0;
      final lv = (s['lv'] as num?)?.toInt() ?? 0;
      // The bot did not read them in that sample.
      if (xp <= 0 && lv <= 0) continue;
      rows.add(
        ProgressPoint(-((s['ago'] as num?)?.toDouble() ?? 0) / 1000, lv, xp),
      );
    }
    rows.sort((a, b) => a.t.compareTo(b.t));
    return ProgressView._(
      rows,
      (points?['statPoints'] as num?)?.toInt(),
      (points?['skillPoints'] as num?)?.toInt(),
    );
  }

  /// Oldest first.
  final List<ProgressPoint> points;

  /// Unspent points; null when /api/hero/points was not available.
  final int? statPoints, skillPoints;

  bool get hasSeries => points.length >= 2;

  int get gained => hasSeries ? points.last.xp - points.first.xp : 0;
  int get levelsGained =>
      hasSeries ? points.last.level - points.first.level : 0;
  double get spanMinutes =>
      hasSeries ? (points.last.t - points.first.t) / 60 : 0;
}

class ProgressModel extends ChangeNotifier {
  ProgressModel(
    this.api, {
    this.session,
    this.minGap = const Duration(seconds: 15),
  });
  final ApiClient? api;
  final Session? session;

  /// The history reply is a whole ring: a burst of changes reloads at most this often.
  final Duration minGap;
  ProgressView? view;
  String error = '';
  StreamSubscription<Change>? _sub;
  Timer? _timer;
  bool _dead = false;

  @visibleForTesting
  void seed(ProgressView v) {
    view = v;
    error = '';
    notifyListeners();
  }

  /// Loads, then re-loads on stream changes, at most once per [minGap]. Never throws.
  Future<void> run() async {
    _sub = session?.changes.listen((_) => _timer ??= Timer(minGap, _later));
    await _load();
  }

  void _later() {
    _timer = null;
    _load();
  }

  Future<void> _load() async {
    final a = api;
    if (a == null) return;
    try {
      final r = await Future.wait([
        a.getJson('/api/history').then<Map<String, dynamic>?>((j) => j),
        // The points sheet is optional: a bot without it still shows the sparkline.
        a
            .getJson('/api/hero/points')
            .then<Map<String, dynamic>?>((j) => j)
            .catchError((_) => null),
      ]);
      if (_dead) return;
      seed(ProgressView.from(r[0], r[1]));
    } catch (e) {
      if (_dead) return;
      error = '$e';
      notifyListeners();
    }
  }

  @override
  void dispose() {
    _dead = true;
    _timer?.cancel();
    _sub?.cancel();
    super.dispose();
  }
}
