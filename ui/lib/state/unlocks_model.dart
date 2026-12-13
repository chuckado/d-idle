// Earned automation, visible. Sources (V: internal/watch/automationapi.go, internal/automation/gate.go Status,
// internal/watch/unlock.go UnlocksNext, read 2026-12-13):
//   GET /api/automation       {automations:[{id,title,text,unlockText,unlocked,on,have,need,active,scope}]}
//   GET /api/unlocks/next     {schema, next:{id,title,teaser,price,how}|null}  the first locked ladder entry
// /api/unlocks itself was removed from the viewer on 2026-11-23 (V: routes_removed_test.go); the two routes above replace it.
// Either route may be missing on an older or smaller bot: the loader keeps what it got.
import '../data/client.dart';
import '../data/session.dart';
import 'scoped_loader.dart';

class AutoRow {
  AutoRow(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      title = j['title'] as String? ?? '',
      text = j['text'] as String? ?? '',
      unlockText = j['unlockText'] as String? ?? '',
      unlocked = j['unlocked'] == true,
      on = j['on'] == true,
      active = j['active'] == true,
      have = (j['have'] as num?)?.toInt() ?? 0,
      need = (j['need'] as num?)?.toInt() ?? 0;
  final String id, title, text, unlockText;
  final bool unlocked, on, active;
  final int have, need;
  double get frac => need <= 0 ? 0 : (have / need).clamp(0, 1).toDouble();
}

class NextUnlock {
  NextUnlock(Map<String, dynamic> j)
    : title = j['title'] as String? ?? '',
      teaser = j['teaser'] as String? ?? '',
      price = (j['price'] as num?)?.toInt() ?? 0;
  final String title, teaser;
  final int price;
}

class UnlocksView {
  UnlocksView(Map<String, dynamic>? auto, Map<String, dynamic>? next)
    : rows = [
        for (final a in (auto?['automations'] as List?) ?? const [])
          if (a is Map<String, dynamic>) AutoRow(a),
      ],
      next = next?['next'] is Map<String, dynamic>
          ? NextUnlock(next!['next'] as Map<String, dynamic>)
          : null;
  final List<AutoRow> rows;
  final NextUnlock? next;
  bool get isEmpty => rows.isEmpty && next == null;
}

Future<UnlocksView> loadUnlocks(ApiClient api) async {
  Future<Map<String, dynamic>?> opt(String p) => api
      .getJson(p)
      .then<Map<String, dynamic>?>((j) => j)
      .catchError((_) => null);
  final r = await Future.wait([
    opt('/api/automation'),
    opt('/api/unlocks/next'),
  ]);
  if (r[0] == null && r[1] == null) throw StateError('no unlock routes');
  return UnlocksView(r[0], r[1]);
}

ScopedLoader<UnlocksView> unlocksModel(ApiClient api, Session? session) =>
    ScopedLoader(
      () => loadUnlocks(api),
      session: session,
      topics: const {'automation', 'unlocks', 'tally'},
      minGap: const Duration(seconds: 20),
    );
