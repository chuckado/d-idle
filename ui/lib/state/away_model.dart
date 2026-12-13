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
      gaps = _strs(j['gaps']);
  static List<String> _strs(Object? v) => [
    for (final s in (v as List?) ?? const [])
      if (s is String) s,
  ];
  final String headline;
  final int levels;
  final List<String> deaths, deathNotes, waiting, gaps;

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
      headline.isEmpty && deaths.isEmpty && waiting.isEmpty && trips.isEmpty;
}

/// Not topic-driven: the window is "since the last look", so the panel loads once and on the Refresh tap.
ScopedLoader<AwayView> awayModel(ApiClient api, Session? session) =>
    ScopedLoader(
      () async => AwayView(await api.getJson('/api/return')),
      session: session,
      minGap: const Duration(seconds: 30),
    );
