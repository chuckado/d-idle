// Parsed replies and models of the Hero (loadout, codex), Characters and Orders sections. All read-only.
// Wire shapes (V, struct tags): internal/watch/loadoutapi.go LoadoutView, codex.go CodexView + decide.CodexSummary,
// charactersapi.go + charsel.CharactersView/Entry, commands.go CommandsView.
import '../data/client.dart';
import '../data/session.dart';
import 'read_model.dart';

String _s(Object? v) => v as String? ?? '';
int _i(Object? v) => (v as num?)?.toInt() ?? 0;
List<Map<String, dynamic>> _l(Object? v) => [
  for (final e in (v as List?) ?? const []) e as Map<String, dynamic>,
];

class LoadoutSlot {
  LoadoutSlot(Map<String, dynamic> j)
    : skill = _s(j['skill']),
      label = _s(j['label']),
      lane = _s(j['lane']),
      when = _s(j['when']);
  final String skill, label, lane, when;
}

class LoadoutView {
  LoadoutView(Map<String, dynamic> j)
    : hero = _s(j['hero']),
      cls = _s(j['class']),
      level = _i(j['level']),
      origin = _s(j['origin']),
      ceiling = _s(j['ceiling']),
      problem = _s(j['problem']),
      survival = _s(j['survival']),
      summary = [for (final x in (j['summary'] as List?) ?? const []) '$x'],
      slots = _l(j['slots']).map(LoadoutSlot.new).toList(),
      weapon = _s((j['gear'] as Map?)?['weapon']),
      armor = _s((j['gear'] as Map?)?['armor']),
      tier = _s((j['gear'] as Map?)?['tier']),
      merc = _merc(j['merc'] as Map<String, dynamic>?);
  final String hero, cls, origin, ceiling, problem, survival;
  final int level;
  final List<String> summary;
  final List<LoadoutSlot> slots;
  final String weapon, armor, tier;

  /// One plain line, '' when the desk has not read the mercenary.
  final String merc;

  static String _merc(Map<String, dynamic>? m) {
    if (m == null) return '';
    if (m['none'] == true) return 'No mercenary hired';
    final alive = m['alive'];
    return [
      _s(m['name']),
      _s(m['type']),
      if (_i(m['level']) > 0) 'level ${_i(m['level'])}',
      if (alive == false) 'dead',
    ].where((x) => x.isNotEmpty).join(', ');
  }
}

class CodexEntry {
  CodexEntry(Map<String, dynamic> j)
    : title = _s(j['title']),
      area = _s(j['area']),
      label = _s(j['label']),
      source = _s(j['source']),
      tip = _s(j['tip']);
  final String title, area, label, source, tip;
}

class CodexView {
  CodexView(Map<String, dynamic> j)
    : total = _i(j['total']),
      filled = _i(j['filled']),
      line = _s(j['line']),
      recent = _l(j['recent']).map(CodexEntry.new).toList();
  final int total, filled;
  final String line;
  final List<CodexEntry> recent;
}

class CharacterRow {
  CharacterRow(Map<String, dynamic> j)
    : name = _s(j['name']),
      className = _s(j['className']),
      level = _i(j['level']),
      hardcore = j['hardcore'] == true,
      died = j['died'] == true,
      active = j['active'] == true,
      lastPlayed = _s(j['lastPlayed']),
      damaged = _s(j['damaged']);
  final String name, className, lastPlayed, damaged;
  final int level;
  final bool hardcore, died, active;
}

class CharactersView {
  CharactersView(Map<String, dynamic> j)
    : active = _s(j['active']),
      rows = _l(j['characters']).map(CharacterRow.new).toList(),
      switching = _switching(j['switch'] as Map<String, dynamic>?),
      archived = ((j['deleted'] as List?) ?? const []).length;
  final String active, switching;
  final List<CharacterRow> rows;

  /// Characters deleted but restorable (count only: restoring is not a read).
  final int archived;

  static String _switching(Map<String, dynamic>? m) =>
      m == null ? '' : 'Switching from ${_s(m['from'])} to ${_s(m['to'])}';
}

class CommandRow {
  CommandRow(Map<String, dynamic> j)
    : id = _s(j['id']),
      text = _s(j['text']),
      source = _s(j['source']),
      state = _s(j['state']),
      phase = _s(j['phase']),
      why = _s((j['why'] as Map?)?['text']),
      pct = ((j['progress'] as Map?)?['pct'] as num?)?.toDouble(),
      progressLabel = _s((j['progress'] as Map?)?['label']),
      eta = (j['etaSeconds'] as num?)?.toInt();
  final String id, text, source, state, phase, why, progressLabel;
  final double? pct;
  final int? eta;
}

class CommandsView {
  CommandsView(Map<String, dynamic> j)
    : paused = j['paused'] == true,
      safety = (j['safety'] as Map?)?['active'] == true
          ? _s((j['safety'] as Map)['text'])
          : '',
      rows = _l(j['rows']).map(CommandRow.new).toList(),
      blocked = [for (final b in _l(j['blocked'])) _s(b['text'])],
      plan = _s((j['plan'] as Map?)?['text']);
  final bool paused;

  /// The safety banner text, '' when safety is not holding anything back.
  final String safety;
  final List<CommandRow> rows;
  final List<String> blocked;

  /// What the hero does when the list is empty.
  final String plan;
}

typedef LoadoutModel = ReadModel<LoadoutView>;
typedef CodexModel = ReadModel<CodexView>;
typedef CharactersModel = ReadModel<CharactersView>;
typedef CommandsModel = ReadModel<CommandsView>;

LoadoutModel loadoutModel(ApiClient? api, Session? s) => ReadModel(
  api,
  session: s,
  path: '/api/loadout',
  topics: {'glance', 'hero'},
  parse: LoadoutView.new,
);
CodexModel codexModel(ApiClient? api, Session? s) => ReadModel(
  api,
  session: s,
  path: '/api/codex',
  topics: {'glance'},
  parse: CodexView.new,
);
CharactersModel charactersModel(ApiClient? api, Session? s) => ReadModel(
  api,
  session: s,
  path: '/api/characters',
  topics: {'glance', 'hero'},
  parse: CharactersView.new,
);
CommandsModel commandsModel(ApiClient? api, Session? s) => ReadModel(
  api,
  session: s,
  path: '/api/commands',
  topics: {'orders', 'glance'},
  parse: CommandsView.new,
);
