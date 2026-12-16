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

class ArchiveRow {
  ArchiveRow(Map<String, dynamic> j)
    : id = _s(j['id']),
      name = _s(j['name']),
      className = _s(j['class']),
      level = _i(j['level']);
  final String id, name, className;
  final int level;
}

class CharactersView {
  CharactersView(Map<String, dynamic> j)
    : active = _s(j['active']),
      rows = _l(j['characters']).map(CharacterRow.new).toList(),
      switching = _switching(j['switch'] as Map<String, dynamic>?),
      deleted = _l(j['deleted']).map(ArchiveRow.new).toList(),
      // caps is absent on older bots: then every verb is offered and the bot refuses in its own words.
      canCreate = _cap(j, 'create'),
      canSwitch = _cap(j, 'switch'),
      canDelete = _cap(j, 'delete'),
      canRestore = _cap(j, 'restore'),
      why = _s((j['caps'] as Map?)?['why']);
  final String active, switching, why;
  final List<CharacterRow> rows;

  /// Deleted characters, restorable by their archive id.
  final List<ArchiveRow> deleted;
  final bool canCreate, canSwitch, canDelete, canRestore;
  int get archived => deleted.length;

  static bool _cap(Map<String, dynamic> j, String k) =>
      (j['caps'] as Map?)?[k] != false;

  static String _switching(Map<String, dynamic>? m) =>
      m == null ? '' : 'Switching from ${_s(m['from'])} to ${_s(m['to'])}';
}

/// GET /api/characters/rules: the class chips and the name rule (V charsel.RulesView).
class CharacterRules {
  CharacterRules(Map<String, dynamic> j)
    : classes = [
        for (final c in _l(j['classes']))
          (id: _s(c['id']), name: _s(c['name'])),
      ],
      minLen = _i((j['name'] as Map?)?['min']),
      maxLen = _i((j['name'] as Map?)?['max']),
      separators = _s((j['name'] as Map?)?['separators']),
      hardcore = j['hardcore'] == true;
  final List<({String id, String name})> classes;
  final int minLen, maxLen;
  final String separators;

  /// False while the bot has no hardcore support: the toggle is not offered.
  final bool hardcore;

  /// One line of the name rule; '' when the bot sent none.
  String get nameRule => maxLen == 0
      ? ''
      : '$minLen to $maxLen characters'
            '${separators.isEmpty ? '' : ', letters and ${separators.split('').join(' ')}'}';
}

/// One plan of GET /api/plans?class=X (V setupapi.go PlansView).
typedef PlanChoice = ({String id, String name, bool isDefault});

/// The Characters verbs: switch, create, delete (the bot archives first) and restore (V charactersapi.go). Shows the
/// bot's own words; a refusal is shown verbatim and nothing is drawn as done before the bot says ok. Never throws.
class CharactersDesk extends ChangeNotifier {
  CharactersDesk(this.actions, this.readJson, this.onChanged);
  final ActionApi actions;
  final Future<Map<String, dynamic>> Function(String path) readJson;

  /// Re-reads the list after a successful change.
  final Future<void> Function() onChanged;

  CharacterRules? rules;
  List<PlanChoice> plans = const [];
  bool busy = false;
  String note = '';
  bool _disposed = false;

  void _poke() {
    if (!_disposed) notifyListeners();
  }

  Future<void> loadRules() async {
    try {
      rules = CharacterRules(await readJson('/api/characters/rules'));
    } catch (_) {}
    _poke();
  }

  /// The plans of [className] (the class NAME, as GET /api/plans takes it); empty when the bot has none.
  Future<void> loadPlans(String className) async {
    plans = const [];
    _poke();
    if (className.isEmpty) return;
    try {
      final j = await readJson(
        '/api/plans?class=${Uri.encodeQueryComponent(className)}',
      );
      final def = _s(j['default']);
      plans = [
        for (final p in _l(j['plans']))
          (
            id: _s(p['id']),
            name: _s(p['name']).isEmpty ? _s(p['id']) : _s(p['name']),
            isDefault: _s(p['id']) == def,
          ),
      ];
    } catch (_) {}
    _poke();
  }

  Future<bool> switchTo(String name) =>
      _post('/api/characters/switch', {'name': name}, 'Switching to $name');

  Future<bool> create({
    required String name,
    required String cls,
    String plan = '',
    bool hardcore = false,
  }) => _post('/api/characters', {
    'name': name,
    'class': cls,
    if (plan.isNotEmpty) 'plan': plan,
    if (hardcore) 'hardcore': true,
  }, 'Creating $name');

  /// [confirm] is the typed name; the bot refuses unless it is exact.
  Future<bool> delete(String name, String confirm) => _post(
    '/api/characters/delete',
    {'name': name, 'confirm': confirm},
    '$name deleted',
  );

  Future<bool> restore(ArchiveRow a) =>
      _post('/api/characters/restore', {'archive': a.id}, '${a.name} restored');

  Future<bool> _post(
    String path,
    Map<String, dynamic> body,
    String okLine,
  ) async {
    if (busy) return false;
    if (!actions.hasToken) {
      note = 'Needs the access token.';
      _poke();
      return false;
    }
    busy = true;
    note = '';
    _poke();
    var ok = false;
    try {
      final r = await actions.send(path, body);
      ok = r.ok;
      note = ok ? okLine : (r.reason.isNotEmpty ? r.reason : r.line('Failed'));
    } catch (_) {
      note = 'The bot did not answer.';
    } finally {
      busy = false;
    }
    _poke();
    if (ok) await onChanged();
    return ok;
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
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

/// The Characters list that also carries the desk its buttons post through; a plain ReadModel (tests, no token) is read-only.
class CharactersReadModel extends ReadModel<CharactersView> {
  CharactersReadModel(super.api, {super.session, this.desk})
    : super(
        path: '/api/characters',
        topics: {'glance', 'hero'},
        parse: CharactersView.new,
      );
  final CharactersDesk? desk;
}

CharactersModel charactersModel(
  ApiClient? api,
  Session? s, {
  ActionApi? actions,
}) {
  if (api == null) return CharactersReadModel(null, session: s);
  late final CharactersReadModel m;
  final desk = CharactersDesk(
    actions ?? HttpLiveApi(api),
    api.getJson,
    () => m.load(),
  );
  m = CharactersReadModel(api, session: s, desk: desk);
  return m;
}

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

// ---- Builds (card uibuilds). Reads GET /api/hero/points (class, unspent points, the road), GET /api/hero/build (the lock,
// the plan switch line, ?detail=<id> the variants) and GET /api/plans?class=X. Writes: POST /api/respec when a plan is
// already chosen, else POST /api/hero/build (V internal/watch/pointsapi.go, points/switch.go, points/road.go). Every field
// is optional: an older bot that lacks one just shows less.

/// One plan of the catalogue (vetted or community). [pick] is what the detail route is asked for.
class BuildPlan {
  BuildPlan(Map<String, dynamic> j)
    : id = _s(j['id']),
      buildId = _s(j['buildId']),
      name = _s(j['name']).isEmpty ? _s(j['id']) : _s(j['name']),
      identity = _s(j['identity']).isNotEmpty
          ? _s(j['identity'])
          : _s(j['description']),
      sentence = _s((j['facts'] as Map?)?['sentence']),
      community = _s(j['group']) == 'community';
  final String id, buildId, name, identity, sentence;
  final bool community;
  String get detailId => buildId.isEmpty ? id : buildId;
}

/// One skill of the plan with how many points the road has spent on it so far and in all.
class PlanSkill {
  PlanSkill(this.name);
  final String name;
  int done = 0, total = 0;
}

/// The plan switch line of GET /api/hero/build: what a change would spend, or why it cannot be done now.
class SwitchLine {
  SwitchLine(Map<String, dynamic> j)
    : on = j['on'] == true,
      legal = j['legal'] == true,
      spend = _s(j['spend']),
      sentence = _s(j['sentence']),
      why = _s(j['why']);
  final bool on, legal;
  final String spend, sentence, why;
}

/// One skill square of GET /api/skills (skilltree.Node): the points are `base` (hard) plus `bonus` (+skills) = `level`.
class SkillNode {
  SkillNode(Map<String, dynamic> j)
    : name = _s(j['name']),
      row = _i(j['row']),
      col = _i(j['col']),
      base = _i(j['base']),
      bonus = _i(j['bonus']),
      level = _i(j['level']) > 0
          ? _i(j['level'])
          : _i(j['base']) + _i(j['bonus']);
  final String name;
  final int row, col, base, bonus, level;
}

class SkillTree {
  SkillTree(Map<String, dynamic> j)
    : tab = _i(j['tab']),
      name = _s(j['name']).trim(),
      spent = _i(j['spent']),
      nodes = [for (final n in _l(j['nodes'])) SkillNode(n)]
        ..sort((a, b) => a.row != b.row ? a.row - b.row : a.col - b.col);
  final int tab, spent;

  /// The game's own tab name (e.g. Combat Skills); empty when the bot could not read it.
  final String name;
  final List<SkillNode> nodes;

  /// Heading and tab label: the game's name, 'Tree N' only when it is empty ([i] is the zero-based position).
  String title(int i) => name.isEmpty ? 'Tree ${i + 1}' : name;
}

/// The hero's class trees (skilltree.View). Empty [trees] reads as "nothing to show", not an error.
class SkillsView {
  SkillsView(Map<String, dynamic> j)
    : available = j['available'] != false,
      unspent = _i(j['unspent']),
      trees = [for (final t in _l(j['trees'])) SkillTree(t)]
        ..sort((a, b) => a.tab - b.tab);
  final bool available;
  final int unspent;
  final List<SkillTree> trees;
  bool get empty => !available || trees.every((t) => t.nodes.isEmpty);
}

class BuildsView {
  BuildsView({
    required this.hero,
    required this.cls,
    required this.level,
    required this.plan,
    required this.status,
    required this.meter,
    required this.next,
    required this.unspentSkill,
    required this.skills,
    required this.locked,
    required this.isDefault,
    required this.sw,
    required this.plans,
    required this.community,
  });
  final String hero, cls, plan, status, meter, next;
  final int level, unspentSkill;
  final List<PlanSkill> skills;

  /// A plan is chosen (a change is a respec); false while the hero follows the app's default or none.
  final bool locked, isDefault;
  final SwitchLine? sw;
  final List<BuildPlan> plans, community;
}

/// Splits "Might +2" into the skill and its points; a row without a count is one point.
(String, int) _skillPoints(String s) {
  final m = RegExp(r'^(.*?)\s*\+(\d+)$').firstMatch(s.trim());
  return m == null ? (s.trim(), 1) : (m.group(1)!, int.parse(m.group(2)!));
}

class BuildsDesk extends ChangeNotifier {
  BuildsDesk(this.actions, this.readJson);
  final ActionApi actions;
  final Future<Map<String, dynamic>> Function(String path) readJson;

  BuildsView? view;

  /// GET /api/skills; null with [skillsFailed] when the route answered an error (404, 503) or not at all.
  SkillsView? skills;
  bool skillsFailed = false;
  bool loading = false, failed = false, busy = false;

  /// The bot's last answer to a change, in its own words.
  String note = '';
  bool _disposed = false;

  void _poke() {
    if (!_disposed) notifyListeners();
  }

  Future<Map<String, dynamic>?> _try(String path) async {
    try {
      return await readJson(path);
    } catch (_) {
      return null;
    }
  }

  Future<void> load() async {
    loading = true;
    _poke();
    final sk = await _try('/api/skills');
    skills = sk == null ? null : SkillsView(sk);
    skillsFailed = sk == null;
    final pts = await _try('/api/hero/points');
    final bld = await _try('/api/hero/build');
    if (pts == null && bld == null) {
      failed = true;
      loading = false;
      _poke();
      return;
    }
    failed = false;
    final cls = _s(pts?['class']).isNotEmpty
        ? _s(pts?['class'])
        : _s(bld?['class']);
    Map<String, dynamic>? pl;
    if (cls.isNotEmpty) {
      pl = await _try(
        '/api/plans?class=${Uri.encodeQueryComponent(cls.toLowerCase())}',
      );
    }
    final road = (pts?['road'] ?? bld?['road']) as Map<String, dynamic>?;
    final planSkills = <String, PlanSkill>{};
    for (final r in _l(road?['road'])) {
      final done = _s(r['state']) == 'done';
      for (final s in (r['skills'] as List?) ?? const []) {
        final (name, n) = _skillPoints(s as String);
        final k = planSkills.putIfAbsent(name, () => PlanSkill(name));
        k.total += n;
        if (done) k.done += n;
      }
    }
    final st = (bld?['state'] as Map?)?.cast<String, dynamic>() ?? const {};
    final swj = (bld?['respec'] as Map?)?['switch'];
    view = BuildsView(
      hero: _s(pts?['hero']),
      cls: cls,
      level: _i(pts?['level'] ?? bld?['level']),
      plan: _s(road?['plan']).isNotEmpty ? _s(road?['plan']) : _s(bld?['plan']),
      status: _s((road?['status'] as Map?)?['label']),
      meter: _s((road?['meter'] as Map?)?['text']),
      next: _s((road?['next'] as Map?)?['text']),
      unspentSkill: _i(pts?['skillPoints']),
      skills: planSkills.values.toList(),
      locked: st['locked'] == true,
      isDefault: _s(st['source']) == 'default',
      sw: swj is Map ? SwitchLine(swj.cast<String, dynamic>()) : null,
      plans: [for (final p in _l(pl?['plans'])) BuildPlan(p)],
      community: [for (final p in _l(pl?['community'])) BuildPlan(p)],
    );
    loading = false;
    _poke();
  }

  /// Does [p] look like the plan the hero follows now? The road names it in words, the catalogue by name.
  bool isCurrent(BuildPlan p) {
    final v = view;
    if (v == null || v.plan.isEmpty) return false;
    return v.plan.toLowerCase() == p.name.toLowerCase();
  }

  /// Switches to [p]: the plan's default variant (a community order is its own table), then the bot decides. A chosen
  /// plan is changed by the respec route (free Akara token first, else gold: the bot says which); a hero with none or
  /// the app's default picks through the build route. A refusal stays as the bot worded it.
  Future<bool> change(BuildPlan p) async {
    if (busy) return false;
    if (!actions.hasToken) {
      note = 'Needs the access token.';
      _poke();
      return false;
    }
    busy = true;
    note = '';
    _poke();
    var ok = false;
    try {
      var table = p.community ? p.id : '';
      if (table.isEmpty) {
        final det = await _try(
          '/api/hero/build?detail=${Uri.encodeQueryComponent(p.detailId)}',
        );
        final vs = _l(det?['variants']);
        if (vs.isEmpty) {
          note = _s(det?['error']).isNotEmpty
              ? _s(det?['error'])
              : 'The plan is not available.';
          busy = false;
          _poke();
          return false;
        }
        table = _s(
          (vs.firstWhere(
            (v) => v['default'] == true,
            orElse: () => vs.first,
          ))['name'],
        );
      }
      final v = view;
      final respec = v != null && v.locked && !v.isDefault;
      var r = respec
          ? await actions.send('/api/respec', {
              'build': table,
              'confirm': true,
              'spend': v.sw?.spend ?? '',
            })
          : await actions.send('/api/hero/build', {
              'build': table,
              'confirm': false,
            });
      if (!respec && r.body['needsConfirm'] == true) {
        r = await actions.send('/api/hero/build', {
          'build': table,
          'confirm': true,
        });
      }
      ok = r.ok;
      note = ok
          ? (respec
                ? 'The respec is ordered. It runs in town.'
                : 'Plan chosen.')
          : (r.reason.isNotEmpty ? r.reason : r.line('Failed'));
    } catch (_) {
      note = 'The bot did not answer.';
    } finally {
      busy = false;
    }
    _poke();
    if (ok) await load();
    return ok;
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}

/// A desk over the real client; tests pass their own ActionApi and reader.
BuildsDesk buildsDesk(ApiClient api, {ActionApi? actions}) =>
    BuildsDesk(actions ?? HttpLiveApi(api), api.getJson);
