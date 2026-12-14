// Typed views of the watch API replies the first slice uses (docs/watch-api.md). Unknown keys are ignored (additive contract).
import 'errors.dart';

class ApiConfig {
  ApiConfig(Map<String, dynamic> j)
    : contract = j['contract'] as String? ?? '',
      contractMin = j['contractMin'] as String? ?? '';
  final String contract, contractMin;
}

class HeroStatus {
  HeroStatus(Map<String, dynamic> j)
    : raw = j,
      known = j['known'] as bool? ?? false,
      name = j['name'] as String? ?? '',
      cls = j['class'] as String? ?? '',
      level = (j['level'] as num?)?.toInt() ?? 0,
      area = j['area'] as String? ?? '',
      life = (j['life'] as num?)?.toInt() ?? 0,
      maxLife = (j['maxLife'] as num?)?.toInt() ?? 0,
      mana = (j['mana'] as num?)?.toInt() ?? 0,
      maxMana = (j['maxMana'] as num?)?.toInt() ?? 0,
      xp = (j['xp'] as num?)?.toInt() ?? 0,
      xpLevel = (j['xpLevel'] as num?)?.toInt() ?? 0,
      xpNext = (j['xpNext'] as num?)?.toInt() ?? 0,
      gold = (j['gold'] as num?)?.toInt() ?? 0,
      stashGold = (j['stashGold'] as num?)?.toInt() ?? 0,
      goldKnown = j['gold'] != null,
      stashKnown = j['stashGold'] != null,
      activity = j['activity'] as String? ?? '',
      goal = ((j['goal'] as Map?)?['text']) as String? ?? '',
      hasGoal = j['goal'] is Map,
      kills = (((j['goal'] as Map?)?['kills']) as num?)?.toInt() ?? 0;

  /// The reply as sent: later panels (health strip) read their own keys from it.
  final Map<String, dynamic> raw;
  final bool known;

  /// `gold`/`stashGold` are null when the bot has no reading; the ints are then 0 and these are false.
  final bool goldKnown, stashKnown;

  /// The reply carries an order (`goal`); `kills` counts that order's kills and is 0 without one (a real bot sends `goal: null`).
  final bool hasGoal;
  final String name, cls, area, activity, goal;
  final int level,
      life,
      maxLife,
      mana,
      maxMana,
      xp,
      xpLevel,
      xpNext,
      gold,
      stashGold,
      kills;

  double get lifeFrac => maxLife > 0 ? (life / maxLife).clamp(0.0, 1.0) : 0;
  double get manaFrac => maxMana > 0 ? (mana / maxMana).clamp(0.0, 1.0) : 0;
  double get xpFrac => xpNext > xpLevel
      ? ((xp - xpLevel) / (xpNext - xpLevel)).clamp(0.0, 1.0)
      : 0;
}

class Glance {
  Glance(Map<String, dynamic> j)
    : raw = j,
      seq = (j['seq'] as num?)?.toInt() ?? 0,
      tone = ((j['sentence'] as Map?)?['tone']) as String? ?? '',
      word = ((j['sentence'] as Map?)?['word']) as String? ?? '',
      reason = ((j['sentence'] as Map?)?['reason']) as String? ?? '',
      verdict = j['verdict'] as String? ?? '',
      verdictReason = j['verdictReason'] as String? ?? '',
      needs = [
        for (final n in (j['needs'] as List? ?? const []))
          Need(n as Map<String, dynamic>),
      ];
  final Map<String, dynamic> raw;

  /// Contract 1.6: going_well, check, needs_you or unknown; empty on a 1.5 server (the panel then derives it).
  final String verdict, verdictReason;
  final int seq;
  final String tone, word, reason;
  final List<Need> needs;
}

class Need {
  Need(Map<String, dynamic> j)
    : text = j['text'] as String? ?? '',
      sev = j['sev'] as String? ?? '';
  final String text, sev;
}

class Uptime {
  Uptime(Map<String, dynamic> j)
    : deaths = (j['deaths'] as num?)?.toInt() ?? 0,
      text = j['text'] as String? ?? '';
  final int deaths;
  final String text;
}

/// Throws [ApiError] (schemaTooNew) when a reply's `schema` ("watch.vault/1") has a higher major than [known].
/// A reply without a schema key passes (older replies, tolerant client).
void checkSchema(Map<String, dynamic> j, String name, int known) {
  final s = j['schema'];
  if (s is! String) return;
  final i = s.lastIndexOf('/');
  if (i < 0 || s.substring(0, i) != name) return;
  final n = int.tryParse(s.substring(i + 1));
  if (n != null && n > known) {
    throw ApiError(
      ApiErrorKind.schemaTooNew,
      '$s is newer than this app understands ($name/$known)',
    );
  }
}

int _i(Object? v) => (v as num?)?.toInt() ?? 0;
String _s(Object? v) => v as String? ?? '';
List<Map<String, dynamic>> _rows(Object? v) => [
  for (final r in (v as List? ?? const []))
    if (r is Map<String, dynamic>) r,
];

class VaultItem {
  VaultItem(Map<String, dynamic> j)
    : id = _s(j['id']),
      code = _s(j['code']),
      name = _s(j['name']),
      quality = _s(j['quality']),
      ilvl = _i(j['ilvl']),
      identified = j['identified'] as bool? ?? false,
      sockets = _i(j['sockets']),
      state = _s(j['state']),
      value = _i(j['value']),
      sellPrice = _i(j['sellPrice']),
      props = [for (final p in (j['props'] as List? ?? const [])) '$p'];
  final String id, code, name, quality, state;
  final int ilvl, sockets, value, sellPrice;
  final bool identified;
  final List<String> props;
}

class Vault {
  Vault(Map<String, dynamic> j)
    : mode = _s(j['mode']),
      exists = j['exists'] as bool? ?? false,
      hero = _s(j['hero']),
      total = _i(j['total']),
      offset = _i(j['offset']),
      limit = _i(j['limit']),
      count = _i((j['capacity'] as Map?)?['count']),
      capacity = _i((j['capacity'] as Map?)?['capacity']),
      items = [for (final r in _rows(j['items'])) VaultItem(r)] {
    checkSchema(j, 'watch.vault', 1);
  }
  final String mode, hero;
  final bool exists;
  final int total, offset, limit, count, capacity;
  final List<VaultItem> items;
}

class QuestChunk {
  QuestChunk(Map<String, dynamic> j)
    : id = _s(j['id']),
      title = _s(j['title']),
      state = _s(j['state']);
  final String id, title, state;
}

class Quest {
  Quest(Map<String, dynamic> j)
    : id = _s(j['id']),
      title = _s(j['title']),
      act = _i(j['act']),
      state = _s(j['state']),
      chunks = [for (final r in _rows(j['chunks'])) QuestChunk(r)];
  final String id, title, state;
  final int act;
  final List<QuestChunk> chunks;
}

class Quests {
  Quests(Map<String, dynamic> j)
    : enabled = j['enabled'] as bool? ?? false,
      difficulty = _s(j['difficulty']),
      mode = _s(j['mode']),
      caption = _s((j['words'] as Map?)?['caption']),
      stripKind = _s(((j['words'] as Map?)?['strip'] as Map?)?['kind']),
      stripLabel = _s(((j['words'] as Map?)?['strip'] as Map?)?['label']),
      quests = [for (final r in _rows(j['quests'])) Quest(r)] {
    checkSchema(j, 'watch.quests', 1);
  }
  final bool enabled;
  final String difficulty, mode, caption, stripKind, stripLabel;
  final List<Quest> quests;
}

class LogRow {
  LogRow(Map<String, dynamic> j)
    : id = _s(j['id']),
      kind = _s(j['kind']),
      text = _s(j['text']),
      ago = _i(j['ago']),
      seq = _i(j['seq']);
  final String id, kind, text;
  final int ago, seq;
}

/// One tab of the game feed. [seq] is the tab's newest row number (0 when the server sent none); pass it as `since`
/// next time. A reply seq below the cursor means the engine restarted: start over ([restarted]).
class GameLog {
  GameLog(Map<String, dynamic> j)
    : tab = _s(j['tab']),
      seq = _i(j['seq']),
      rows = [for (final r in _rows(j['rows'])) LogRow(r)] {
    checkSchema(j, 'watch.log', 1);
  }
  final String tab;
  final int seq;
  final List<LogRow> rows;
  bool restarted(int cursor) => cursor > 0 && seq > 0 && seq < cursor;
}

class Alert {
  Alert(Map<String, dynamic> j)
    : seq = _i(j['seq']),
      kind = _s(j['kind']),
      severity = _s(j['severity']),
      text = _s(j['text']);
  final int seq;
  final String kind, severity, text;
}

class Alerts {
  Alerts(Map<String, dynamic> j)
    : seq = _i(j['seq']),
      alerts = [for (final r in _rows(j['alerts'])) Alert(r)] {
    checkSchema(j, 'watch.alerts', 1);
  }
  final int seq;
  final List<Alert> alerts;
}
