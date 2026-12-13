// The parts of /api/hero the Hero section shows beside the loadout: state, why, queue, zone coverage, ether and the build plan.
// Every key is optional on the wire; a missing part is simply absent here (never made up).
class HeroPlanView {
  HeroPlanView(Map<String, dynamic> j)
    : difficulty = _s(j['difficulty']),
      state = _s(j['stateLabel']),
      now = _s((j['why'] as Map?)?['now']),
      change = _s((j['why'] as Map?)?['change']),
      next = _s((j['why'] as Map?)?['next']),
      queue = [for (final q in (j['queue'] as List?) ?? const []) '$q'],
      ether = _s(j['ether']),
      explored = _explored(j['explored']),
      planName = _s((j['plan'] as Map?)?['name']),
      style = _s((j['plan'] as Map?)?['style']),
      milestones = [
        for (final m
            in (((j['plan'] as Map?)?['facts'] as Map?)?['youWillSee']
                    as List?) ??
                const [])
          if (m is Map && _s(m['text']).isNotEmpty)
            (clvl: (m['clvl'] as num?)?.toInt() ?? 0, text: _s(m['text'])),
      ];

  final String difficulty, state, now, change, next, ether, planName, style;
  final List<String> queue;

  /// "Explored 40% (moves on at 70%)"; empty when the bot sends no coverage.
  final String explored;
  final List<({int clvl, String text})> milestones;

  bool get hasWhy => now.isNotEmpty || change.isNotEmpty || next.isNotEmpty;
  bool get hasPlan => planName.isNotEmpty;

  static String _s(Object? v) => v is String ? v : '';

  static String _explored(Object? e) {
    if (e is! Map || e['pct'] is! num) return '';
    final th = (e['threshold'] as num?)?.toInt() ?? 0;
    return 'Explored ${(e['pct'] as num).toInt()}%'
        '${th > 0 ? ' (moves on at $th%)' : ''}';
  }
}
