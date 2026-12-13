// Parsed replies and models of the Hero (loadout, codex), Characters and Orders sections. All read-only.
// Wire shapes (V, struct tags): internal/watch/loadoutapi.go LoadoutView, codex.go CodexView + decide.CodexSummary,
// charactersapi.go + charsel.CharactersView/Entry, commands.go CommandsView.
import 'package:flutter/foundation.dart';

import '../data/client.dart';
import '../data/session.dart';
import '../live/action_api.dart';
import '../live/live_api.dart';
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
      state = _s(j['state']);

  /// [label] is the role of the slot ("Attack", "Keep up", "Aura"), [state] "usable" or "not-learned" (V, real reply).
  final String skill, label, state;
}

/// The Fighting summary already carries survival, gear and the mercenary as sentences (V, real reply), so only it and
/// the slot order are shown.
class LoadoutView {
  LoadoutView(Map<String, dynamic> j)
    : ceiling = _s(j['ceiling']),
      problem = _s(j['problem']),
      summary = [for (final x in (j['summary'] as List?) ?? const []) '$x'],
      slots = _l(j['slots']).map(LoadoutSlot.new).toList();
  final String ceiling, problem;
  final List<String> summary;
  final List<LoadoutSlot> slots;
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
      eta = (j['etaSeconds'] as num?)?.toInt(),
      cancelPath = (j['can'] as Map?)?['cancel'] == true
          ? _s((j['cancel'] as Map?)?['path'])
          : '',
      cancelBody = ((j['cancel'] as Map?)?['body'] as Map?)
          ?.cast<String, dynamic>();
  final String id, text, source, state, phase, why, progressLabel;

  /// The server's own cancel route for this row ('' when it cannot be cancelled) and its body (V commands.go CommandCancel).
  final String cancelPath;
  final Map<String, dynamic>? cancelBody;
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

/// The Orders list that also carries the desk its buttons post through; a plain ReadModel (tests, no token) is read-only.
class CommandsReadModel extends ReadModel<CommandsView> {
  CommandsReadModel(super.api, {super.session, this.desk})
    : super(
        path: '/api/commands',
        topics: {'orders', 'glance'},
        parse: CommandsView.new,
      );
  final OrdersDesk? desk;
}

/// What the new-order form may offer (GET /api/orders: areas, kinds, maxMinutes; V views.go OrdersView).
class OrdersOptions {
  OrdersOptions(Map<String, dynamic> j)
    : areas = [for (final a in (j['areas'] as List?) ?? const []) '$a'],
      maxMinutes = _i(j['maxMinutes']);
  final List<String> areas;
  final int maxMinutes;
}

/// The player's order verbs: place (POST /api/orders), pay a charter (same route, approve), cancel (the row's own route).
/// Shows the server's words; nothing is drawn as done before the server says ok. Never throws.
class OrdersDesk extends ChangeNotifier {
  OrdersDesk(this.actions, this.readOptions, this.onChanged);
  final ActionApi actions;
  final Future<Map<String, dynamic>> Function() readOptions;

  /// Re-reads the Orders list after a successful change.
  final Future<void> Function() onChanged;

  OrdersOptions? options;
  bool busy = false;
  String note = '';

  /// A charter the server asked for: the request waits here for the player's explicit yes.
  Map<String, dynamic>? pendingBody;
  String charterText = '';
  int charterPrice = 0;
  bool _disposed = false;

  Future<void> loadOptions() async {
    try {
      options = OrdersOptions(await readOptions());
    } catch (_) {}
    _poke();
  }

  void _poke() {
    if (!_disposed) notifyListeners();
  }

  /// [until]: 'minutes' (with [minutes]), 'forever' or 'level' (with [level]); kind go, fight or home (V postOrder).
  Future<void> place({
    required String kind,
    String area = '',
    String until = 'minutes',
    int minutes = 0,
    int level = 0,
    bool replace = false,
  }) => _post({
    'kind': kind,
    if (area.isNotEmpty) 'area': area,
    if (kind != 'home') 'until': until,
    if (kind != 'home' && until == 'minutes') 'minutes': minutes,
    if (until == 'level') 'level': level,
    if (replace) 'replace': true,
  }, 'Order');

  Future<void> payCharter() async {
    final b = pendingBody;
    if (b == null) return;
    await _post({...b, 'approve': true}, 'Order');
  }

  void declineCharter() {
    pendingBody = null;
    note = 'Order not placed.';
    _poke();
  }

  Future<void> cancel(CommandRow r) async {
    if (r.cancelPath.isEmpty) return;
    await _post(r.cancelBody ?? const {}, 'Cancel', path: r.cancelPath);
  }

  Future<void> _post(
    Map<String, dynamic> body,
    String label, {
    String path = '/api/orders',
  }) async {
    if (busy) return;
    if (!actions.hasToken) {
      note = 'Needs the access token before an action can be sent.';
      _poke();
      return;
    }
    busy = true;
    note = '';
    pendingBody = null;
    _poke();
    var ok = false;
    try {
      final r = await actions.send(path, body);
      if (r.charterNeeded) {
        pendingBody = {...body}..remove('approve');
        charterPrice = r.charterPrice;
        charterText = r.charterText.isEmpty
            ? 'This order is above the zone range and costs gold.'
            : r.charterText;
      } else {
        note = r.line(label);
        ok = r.ok;
      }
    } catch (_) {
      note = '$label: failed, the bot did not answer';
    } finally {
      busy = false;
    }
    _poke();
    if (ok) await onChanged();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}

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
CommandsModel commandsModel(ApiClient? api, Session? s, {ActionApi? actions}) {
  if (api == null) return CommandsReadModel(null, session: s);
  late final CommandsReadModel m;
  final desk = OrdersDesk(
    actions ?? HttpLiveApi(api),
    () => api.getJson('/api/orders'),
    () => m.load(),
  );
  m = CommandsReadModel(api, session: s, desk: desk);
  return m;
}
