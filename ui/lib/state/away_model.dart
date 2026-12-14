// The welcome-back digest. Source: GET /api/return (V: internal/watch/returnscreen.go ReturnData, read 2026-12-13). There is
// no /api/away route on the viewer (U: grep of internal/ and cmd/, 2026-12-13); /api/return is the digest of the window
// since the last look. Reading it does not count as a look (V: only /watch?live and /api/thoughts touch the visit).
// Fields read: headline, levelsGained, deaths[] (one cause per death), deathNotes[], waiting[], stats[], trips[], gaps[].
import '../data/client.dart';
import '../data/session.dart';
import 'scoped_loader.dart';

class AwayTrip {
  AwayTrip(Map<String, dynamic> j)
    : zones = [
        for (final z in (j['zones'] as List?) ?? const [])
          if (z is String) z,
      ],
      kills = (j['kills'] as num?)?.toInt() ?? 0,
      xp = (j['xp'] as num?)?.toInt() ?? 0,
      drops = [
        for (final d in (j['drops'] as List?) ?? const [])
          if (d is String) d,
      ],
      deaths = [
        for (final d in (j['deaths'] as List?) ?? const [])
          if (d is String) d,
      ];
  final List<String> zones, drops, deaths;
  final int kills, xp;
}

/// One structured death (contract 1.6 `deathRecords[]`). Everything but [cause] may be absent: unknown stays unknown.
class DeathRecord {
  DeathRecord(Map<String, dynamic> j)
    : wall = (j['wall'] as num?)?.toInt(),
      cause = j['cause'] as String? ?? '',
      monster = j['monster'] as String? ?? '',
      area = j['area'] as String? ?? '',
      level = (j['level'] as num?)?.toInt(),
      lifePct = (((j['lastFight'] as Map?)?['lifePct']) as num?)?.toInt(),
      fightPotions = (((j['lastFight'] as Map?)?['potions']) as num?)?.toInt(),
      potions = [
        for (final p in (j['potions'] as List?) ?? const [])
          if (p is String && p.isNotEmpty) p,
      ],
      decisions = [
        for (final d in (j['decisions'] as List?) ?? const [])
          if (d is Map &&
              d['text'] is String &&
              (d['text'] as String).isNotEmpty)
            d['text'] as String,
      ];

  /// Unix seconds of the death when the event carries it; null when unknown.
  final int? wall;
  final String cause, monster, area;
  final int? level, lifePct, fightPotions;
  final List<String> potions;

  /// The journal lines before the death, oldest first as sent.
  final List<String> decisions;

  /// The last (up to) five decisions, oldest first.
  List<String> get lastDecisions => decisions.length <= 5
      ? decisions
      : decisions.sublist(decisions.length - 5);

  /// "Died in Cold Plains, level 17: killed by Mephisto fire." and then what is known of the last fight.
  String get summary {
    final head = [
      'Died',
      if (area.isNotEmpty) 'in $area',
      if (level != null) 'at level $level',
    ].join(' ');
    final by = cause.isNotEmpty
        ? cause
        : monster.isNotEmpty
        ? 'killed by $monster'
        : '';
    return by.isEmpty ? '$head.' : '$head: $by.';
  }

  /// The last-fight facts that are known, in words; empty when none.
  String get lastFight => [
    if (lifePct != null) 'Life was $lifePct% in the last fight',
    if (potions.isNotEmpty)
      'drank ${potions.join(', ')}'
    else if (fightPotions != null && fightPotions! > 0)
      'drank $fightPotions potion${fightPotions == 1 ? '' : 's'}',
  ].join('; ');
}

class AwayView {
  AwayView(Map<String, dynamic> j)
    : headline = j['headline'] as String? ?? '',
      levels = (j['levelsGained'] as num?)?.toInt() ?? 0,
      deaths = _strs(j['deaths']),
      deathNotes = _strs(j['deathNotes']),
      waiting = [
        for (final w in (j['waiting'] as List?) ?? const [])
          if (w is Map && w['text'] is String) w['text'] as String,
      ],
      trips = [
        for (final t in (j['trips'] as List?) ?? const [])
          if (t is Map<String, dynamic>) AwayTrip(t),
      ],
      gaps = _strs(j['gaps']),
      records = [
        for (final r
            in (j['deathRecords'] is List
                ? j['deathRecords'] as List
                : const []))
          if (r is Map<String, dynamic>) DeathRecord(r),
      ];
  static List<String> _strs(Object? v) => [
    for (final s in (v as List?) ?? const [])
      if (s is String) s,
  ];
  final String headline;
  final int levels;
  final List<String> deaths, deathNotes, waiting, gaps;

  /// Post-mortems (contract 1.6); empty from an older server, which still sends [deaths] strings.
  final List<DeathRecord> records;

  /// Newest first, as the server sends them.
  final List<AwayTrip> trips;

  /// One to three headline sentences: deaths first (never hidden), then what waits, then the server's headline.
  List<String> get headlines => [
    if (deaths.isNotEmpty)
      deaths.length == 1
          ? 'Died once: ${deaths.first}'
          : 'Died ${deaths.length} times',
    if (waiting.isNotEmpty)
      waiting.length == 1
          ? waiting.first
          : '${waiting.length} things wait for you',
    if (headline.isNotEmpty) headline,
  ].take(3).toList();

  bool get isEmpty =>
      headline.isEmpty &&
      deaths.isEmpty &&
      records.isEmpty &&
      waiting.isEmpty &&
      trips.isEmpty;
}

/// The first load and the Refresh tap read the digest since the last look. A `return` topic (contract 1.6) re-reads
/// passively with an explicit window (`?since=`, a day), a peek that is no look and so cannot reset the digest.
/// An older server ignores the topic (never sent) and the query (unknown keys are skipped).
ScopedLoader<AwayView> awayModel(ApiClient api, Session? session) =>
    ScopedLoader(
      () async => AwayView(await api.getJson('/api/return')),
      peek: () async => AwayView(await api.getJson('/api/return?since=86400')),
      session: session,
      topics: const {'return'},
      minGap: const Duration(seconds: 30),
    );
