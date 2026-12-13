// Progress sparkline (experience over the bot's recent history) and the hero's attributes with the points to spend.
// Read-only and static: no animation, one paint per data change. The sparkline is also spelled in words for a screen
// reader. Colours from tokens (xp, line, textDim, gold).
import 'package:flutter/widgets.dart';

import '../state/live_model.dart';
import '../state/progress_model.dart';
import '../theme/tokens.dart';

class ProgressPanel extends StatelessWidget {
  const ProgressPanel({super.key, required this.model, required this.live});
  final ProgressModel model;

  /// The hero reply (attributes) comes from the Live model.
  final LiveModel live;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: Listenable.merge([model, live]),
    builder: (c, _) => _body(c),
  );

  static String summary(ProgressView v) => !v.hasSeries
      ? 'Progress: not enough history yet'
      : 'Progress: ${v.gained} experience'
            '${v.levelsGained > 0 ? ', ${v.levelsGained} level${v.levelsGained == 1 ? '' : 's'}' : ''}'
            ' in the last ${v.spanMinutes.round()} minutes';

  static String _eta(int sec) {
    final m = (sec / 60).round();
    return m < 60 ? '$m min' : '${m ~/ 60} h ${m % 60} min';
  }

  /// "Level 17 to 18: 16% done, about 1 h 33 min to go. 37138 experience per hour. 0 gold per hour." Unknown parts are
  /// left out or said as "building up", never written as 0.
  static String levelLine(LevelProgress p, {bool rate = true}) {
    final parts = <String>[
      if (p.from != null && p.to != null)
        'Level ${p.from} to ${p.to}${p.pct == null ? '' : ': ${p.pct!.toStringAsFixed(p.pct! < 10 ? 1 : 0)}% done'}'
            '${p.etaSeconds == null ? '' : ', about ${_eta(p.etaSeconds!)} to go'}'
      else if (p.pct != null)
        'This level: ${p.pct!.toStringAsFixed(0)}% done',
      if (rate)
        p.xpPerHour == null
            ? 'experience rate building up'
            : '${p.xpPerHour!.round()} experience per hour',
      if (p.goldPerHour != null) '${p.goldPerHour!.round()} gold per hour',
    ];
    return '${parts.join('. ')}.';
  }

  Widget _body(BuildContext c) {
    final t = TokenScope.of(c);
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    final v = model.view;
    // No history yet (the senses lock, or a bot without the ring): the hero reply still carries experience per hour.
    final lp = LevelProgress.from(live.glance?.raw, live.hero?.raw);
    final perHour = lp.xpPerHour;
    final attrs = (live.hero?.raw['stats'] as Map?)?['attrs'];
    final a = attrs is Map ? attrs : null;
    String n(String k) => a?[k] is num ? '${(a![k] as num).toInt()}' : '-';
    final line = v == null || v.hasSeries || perHour == null
        ? (v == null ? '' : summary(v))
        : '${summary(v)}; ${perHour.round()} experience per hour';
    // The rate already sits in the summary line when there is no history.
    final showRate = !(v != null && !v.hasSeries && perHour != null);
    final spend = v == null || (v.statPoints == null && v.skillPoints == null)
        ? ''
        : 'To spend: ${v.statPoints ?? 0} stat, ${v.skillPoints ?? 0} skill';
    final statsLine =
        'Str ${n('str')}   Dex ${n('dex')}   Vit ${n('vit')}   Energy ${n('energy')}';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (v == null)
          Text(
            model.error.isEmpty
                ? 'Loading progress...'
                : 'Progress: not available',
            style: dim,
          )
        else ...[
          Semantics(
            container: true,
            label: line,
            child: ExcludeSemantics(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(line, style: dim),
                  SizedBox(height: t.space('x1')),
                  SizedBox(
                    key: const ValueKey('sparkline'),
                    height: 40,
                    width: double.infinity,
                    child: v.hasSeries
                        ? CustomPaint(
                            painter: SparklinePainter(
                              v.points,
                              line: t.color('xp'),
                              base: t.color('line'),
                            ),
                          )
                        : null,
                  ),
                ],
              ),
            ),
          ),
        ],
        if (!lp.isEmpty && levelLine(lp, rate: showRate).length > 1) ...[
          SizedBox(height: t.space('x2')),
          Semantics(
            container: true,
            label: levelLine(lp, rate: showRate),
            child: ExcludeSemantics(
              child: Text(
                levelLine(lp, rate: showRate),
                key: const ValueKey('level-progress'),
                style: dim,
              ),
            ),
          ),
        ],
        if (a != null || spend.isNotEmpty) ...[
          SizedBox(height: t.space('x2')),
          Semantics(
            container: true,
            label: '$statsLine. $spend',
            child: ExcludeSemantics(
              child: Text(
                [
                  if (a != null) statsLine,
                  if (spend.isNotEmpty) spend,
                ].join('   '),
                key: const ValueKey('hero-stats'),
                style: dim,
              ),
            ),
          ),
        ],
      ],
    );
  }
}

/// Experience against time, scaled to its own min and max; a flat series draws a flat line.
class SparklinePainter extends CustomPainter {
  SparklinePainter(this.points, {required this.line, required this.base});
  final List<ProgressPoint> points;
  final Color line, base;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.drawLine(
      Offset(0, size.height - 0.5),
      Offset(size.width, size.height - 0.5),
      Paint()..color = base,
    );
    if (points.length < 2) return;
    final t0 = points.first.t, span = points.last.t - t0;
    var lo = points.first.xp, hi = points.first.xp;
    for (final p in points) {
      if (p.xp < lo) lo = p.xp;
      if (p.xp > hi) hi = p.xp;
    }
    final range = (hi - lo).toDouble();
    final path = Path();
    for (var i = 0; i < points.length; i++) {
      final p = points[i];
      final x = span <= 0 ? 0.0 : (p.t - t0) / span * size.width;
      final y = range <= 0
          ? size.height / 2
          : size.height - 2 - (p.xp - lo) / range * (size.height - 4);
      i == 0 ? path.moveTo(x, y) : path.lineTo(x, y);
    }
    canvas.drawPath(
      path,
      Paint()
        ..color = line
        ..style = PaintingStyle.stroke
        ..strokeWidth = 1.5,
    );
  }

  @override
  bool shouldRepaint(SparklinePainter o) =>
      o.points != points || o.line != line || o.base != base;
}
