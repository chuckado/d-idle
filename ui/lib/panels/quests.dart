// Quests section: the accepted quests with state, progress and the hand-in hint, then what could be started, then a count of
// the locked rest. Data: GET /api/quests (`quests[]`, `strip`, `awaiting`, `words`), re-read on the SSE topic `quests`.
// Buttons: each chunk carries the one button the bot offers (`chunks[].action`: verb, label, disabled, why, confirm, risk); a
// tap POSTs /api/quests/<id>/<verb> {chunk} (plus confirm:true on the second tap of a confirm verb) through the answer
// listener, then the board is re-read: nothing is shown as done before the bot says so. The `choose` verb (an item pick with
// a nonce) is the small item-pick card below the board bar (V internal/watch/questsapi.go, internal/questboard/choice.go): pick, then a
// second confirm that sends the nonce of the list the player looked at; Decide later and Cancel pick are their own routes.
import 'dart:async';

import 'package:flutter/widgets.dart';

import '../data/client.dart';
import '../data/session.dart';
import '../live/action_api.dart';
import '../layout/window_class.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';
import 'quest_strip.dart' show humanStep, stateWord;

/// The button a chunk row offers, as the bot wrote it.
class QAction {
  QAction(Map<String, dynamic> j)
    : verb = j['verb'] as String? ?? '',
      label = j['label'] as String? ?? '',
      disabled = j['disabled'] as bool? ?? false,
      confirm = j['confirm'] as bool? ?? false,
      why = j['why'] as String? ?? '',
      confirmLabel = j['confirmLabel'] as String? ?? '',
      risk = j['risk'] as String? ?? '';
  final String verb, label, why, confirmLabel, risk;
  final bool disabled, confirm;

  /// Verbs the panel sends. `choose` needs the item list and its nonce, which this panel does not show.
  bool get drawn =>
      const {'start', 'handin', 'cancel', 'retry', 'try'}.contains(verb);
}

/// One item the reward can go on (V questboard.Candidate).
class QCandidate {
  QCandidate(Map<String, dynamic> j)
    : item = (j['item'] as num?)?.toInt() ?? 0,
      name = j['name'] as String? ?? '',
      where = j['where'] as String? ?? '',
      adds = ((j['adds'] as Map?)?['text']) as String? ?? '',
      stats = [for (final x in (j['stats'] as List?) ?? const []) '$x'],
      warns = [for (final x in (j['warns'] as List?) ?? const []) '$x'];
  final int item;
  final String name, where, adds;
  final List<String> stats, warns;
}

/// The item choice that waits for the player (V questboard.ChoiceView, `choice` of /api/quests).
class QChoice {
  QChoice(Map<String, dynamic> j)
    : quest = j['quest'] as String? ?? '',
      title = j['questTitle'] as String? ?? '',
      chunk = j['chunk'] as String? ?? '',
      npc = j['npc'] as String? ?? '',
      prompt = j['prompt'] as String? ?? '',
      hintNote = j['hintNote'] as String? ?? '',
      nonce = j['nonce'] as String? ?? '',
      empty = j['empty'] as String? ?? '',
      error = j['error'] as String? ?? '',
      deferred = j['deferred'] as bool? ?? false,
      stale = j['stale'] as bool? ?? false,
      chosenPhase = ((j['chosen'] as Map?)?['phase']) as String? ?? '',
      candidates = [
        for (final c in (j['candidates'] as List?) ?? const [])
          QCandidate((c as Map).cast<String, dynamic>()),
      ];
  final String quest, title, chunk, npc, prompt, hintNote, nonce, empty, error;
  final bool deferred, stale;

  /// queued or sent when the desk holds a pick; empty when none.
  final String chosenPhase;
  final List<QCandidate> candidates;
}

class QChunk {
  QChunk(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      action = j['action'] is Map
          ? QAction((j['action'] as Map).cast<String, dynamic>())
          : null,
      title = j['title'] as String? ?? '',
      state = j['state'] as String? ?? '',
      why = j['why'] as String? ?? '',
      hint = ((j['reason'] as Map?)?['text']) as String? ?? '';
  final String id, title, state, why, hint;
  final QAction? action;
}

class QItem {
  QItem(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      title = j['title'] as String? ?? '',
      act = (j['act'] as num?)?.toInt() ?? 0,
      state = j['state'] as String? ?? '',
      auto = j['auto'] as bool? ?? false,
      autoOk = j['autoOk'] as bool? ?? false,
      chunks = [
        for (final c in (j['chunks'] as List?) ?? const [])
          QChunk(c as Map<String, dynamic>),
      ];
  final String id, title, state;
  final int act;

  /// The player's opt-in to have the board start this quest by itself when safe, and whether the data allows it (V
  /// questboard.QuestRow Auto, AutoOK).
  final bool auto, autoOk;
  final List<QChunk> chunks;
  int get done => chunks.where((c) => c.state == 'done').length;

  /// Accepted: the board has taken the tap and the chunk is running, waiting at the NPC, checking or stuck.
  bool get accepted => const {
    'accepted',
    'in_progress',
    'awaiting_handin',
    'confirming',
    'blocked',
  }.contains(state);
  bool get open => !accepted && const {'ready', 'available'}.contains(state);
  bool get finished => state == 'done';
}

class QuestsView {
  QuestsView(Map<String, dynamic> j)
    : enabled = j['enabled'] as bool? ?? false,
      reason = j['reason'] as String? ?? '',
      caption = ((j['words'] as Map?)?['caption']) as String? ?? '',
      quests = [
        for (final q in (j['quests'] as List?) ?? const [])
          QItem(q as Map<String, dynamic>),
      ],
      choice = j['choice'] is Map
          ? QChoice((j['choice'] as Map).cast<String, dynamic>())
          : null,
      mode = j['mode'] as String? ?? '',
      awayLines = [
        for (final e
            in ((j['whileAway'] as Map?)?['events'] as List?) ?? const [])
          (e as Map)['text'] as String? ?? '',
      ],
      stripQuest = ((j['strip'] as Map?)?['quest']) as String? ?? '',
      stepNo = (((j['strip'] as Map?)?['stepNo']) as num?)?.toInt() ?? 0,
      stepCount = (((j['strip'] as Map?)?['stepCount']) as num?)?.toInt() ?? 0,
      npc = ((j['strip'] as Map?)?['npc']) as String? ?? '';
  final bool enabled;

  /// The item pick waiting for the player, if any.
  final QChoice? choice;

  /// The between-chunks mode (train, idle, farm) and the lines of the "while you were away" card (V questboard.View).
  final String mode;
  final List<String> awayLines;
  final String reason, caption, stripQuest, npc;
  final int stepNo, stepCount;
  final List<QItem> quests;
}

enum QuestsState { loading, ok, error }

class QuestsModel extends ChangeNotifier {
  QuestsModel(this.api, {this.session, this.actions, this.reader});
  final ApiClient? api;

  /// Test seam: where the board is read from instead of [api].
  final Future<Map<String, dynamic>> Function()? reader;
  final Session? session;

  /// Where the buttons post; null (or no token) leaves them answering with a note, never sending.
  final ActionApi? actions;

  /// The chunk whose POST is in flight (`quest/chunk`); one at a time.
  String? busy;

  /// The bot's last words per quest id (a reply or a failure), cleared by the next tap on that quest.
  final Map<String, String> notes = {};
  QuestsState state = QuestsState.loading;
  String error = '';
  QuestsView? view;
  StreamSubscription<Change>? _sub;
  Timer? _debounce;

  @visibleForTesting
  void seed(QuestsView v) {
    view = v;
    state = QuestsState.ok;
    notifyListeners();
  }

  /// Loads, then re-loads when the stream names `quests`. Never throws.
  Future<void> run() async {
    _sub = session?.changes.listen((c) {
      if (!c.has('quests')) return;
      _debounce?.cancel();
      _debounce = Timer(const Duration(milliseconds: 300), _load);
    });
    await _load();
  }

  Future<void> _load() async {
    try {
      seed(QuestsView(await (reader?.call() ?? api!.getJson('/api/quests'))));
    } catch (e) {
      if (view == null) {
        error = '$e';
        state = QuestsState.error;
        notifyListeners();
      }
    }
  }

  /// A board-level or per-quest verb with no chunk: mode, auto-start, dismiss the away card. [key] is where the bot's words
  /// show (a quest id, or 'board'). Re-reads afterwards. Never throws.
  Future<void> post(
    String key,
    String path,
    Map<String, dynamic> body,
    String label,
  ) async {
    final api = actions;
    if (busy != null) return;
    if (api == null || !api.hasToken) {
      notes[key] = 'Needs the access token before an action can be sent.';
      notifyListeners();
      return;
    }
    busy = 'post:$path';
    notes.remove(key);
    notifyListeners();
    try {
      notes[key] = (await api.send(path, body)).line(label);
    } catch (_) {
      notes[key] = '$label: failed, the bot did not answer';
    } finally {
      busy = null;
    }
    notifyListeners();
    await _load();
  }

  Future<void> setMode(String mode) => post('board', '/api/quests/mode', {
    'mode': mode,
  }, 'Mode ${mode[0].toUpperCase()}${mode.substring(1)}');
  Future<void> setAuto(QItem q, bool on) =>
      post(q.id, '/api/quests/${q.id}/auto', {'on': on}, 'Auto-start');

  /// The second tap of a pick: permanent, so the nonce of the list the player saw goes with it (a changed list is refused).
  Future<void> choose(QChoice c, int item) => post(
    c.quest,
    '/api/quests/${c.quest}/choose',
    {'chunk': c.chunk, 'item': item, 'nonce': c.nonce, 'confirm': true},
    'Pick',
  );
  Future<void> chooseSkip(QChoice c) => post(
    c.quest,
    '/api/quests/${c.quest}/choose/skip',
    {'chunk': c.chunk},
    'Decide later',
  );
  Future<void> chooseCancel(QChoice c) => post(
    c.quest,
    '/api/quests/${c.quest}/choose/cancel',
    {'chunk': c.chunk},
    'Cancel pick',
  );
  Future<void> dismissAway() =>
      post('board', '/api/quests/away/dismiss', const {}, 'Dismiss');

  /// One tap. [confirm] is the second tap of a confirm verb. Always re-reads the board afterwards. Never throws.
  Future<void> act(QItem q, QChunk c, {bool confirm = false}) async {
    final a = c.action;
    if (a == null || !a.drawn || busy != null) return;
    final api = actions;
    if (api == null || !api.hasToken) {
      notes[q.id] = 'Needs the access token before an action can be sent.';
      notifyListeners();
      return;
    }
    busy = '${q.id}/${c.id}';
    notes.remove(q.id);
    notifyListeners();
    try {
      final r = await api.send('/api/quests/${q.id}/${a.verb}', {
        'chunk': c.id,
        if (confirm) 'confirm': true,
      });
      notes[q.id] = r.line(a.label);
    } catch (e) {
      notes[q.id] = '${a.label}: failed, the bot did not answer';
    } finally {
      busy = null;
    }
    notifyListeners();
    await _load();
  }

  @override
  void dispose() {
    _debounce?.cancel();
    _sub?.cancel();
    super.dispose();
  }
}

class QuestsPanel extends StatelessWidget {
  const QuestsPanel({super.key, required this.model});
  final QuestsModel model;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return ListenableBuilder(
      listenable: model,
      builder: (c, _) {
        final v = model.view;
        if (v == null) {
          return _Note(
            model.state == QuestsState.error
                ? 'Quests unavailable'
                : 'Loading quests...',
          );
        }
        if (!v.enabled) {
          return _Note(v.reason.isEmpty ? 'The quest board is off.' : v.reason);
        }
        final accepted = [
          for (final q in v.quests)
            if (q.accepted) q,
        ];
        final open = [
          for (final q in v.quests)
            if (q.open) q,
        ];
        final locked = v.quests
            .where((q) => !q.accepted && !q.open && !q.finished)
            .length;
        final finished = v.quests.where((q) => q.finished).length;
        return SingleChildScrollView(
          child: _Capped(
            child: (_) => Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Quests',
                  style: TextStyle(
                    color: t.color('text'),
                    fontSize: t.type('title'),
                    fontWeight: FontWeight.w600,
                  ),
                ),
                if (v.caption.isNotEmpty)
                  Padding(
                    padding: EdgeInsets.only(top: t.space('x1')),
                    child: Text(
                      v.caption,
                      style: TextStyle(
                        color: t.color('textDim'),
                        fontSize: t.type('body'),
                      ),
                    ),
                  ),
                _BoardBar(model: model, v: v),
                if (v.choice != null)
                  _ChoiceCard(
                    key: ValueKey('choice-${v.choice!.nonce}'),
                    c: v.choice!,
                    model: model,
                  ),
                _Head('Accepted', accepted.length),
                if (accepted.isEmpty)
                  const _Note(
                    'Nothing accepted. Start one from the list below.',
                  ),
                for (final q in accepted)
                  _AcceptedCard(q: q, v: v, model: model),
                if (open.isNotEmpty) _Head('Can be started', open.length),
                for (final q in open) _OpenRow(q: q, model: model),
                Padding(
                  padding: EdgeInsets.only(top: t.space('x4')),
                  child: Text(
                    '$locked locked, $finished done',
                    style: TextStyle(
                      color: t.color('textMute'),
                      fontSize: t.type('small'),
                    ),
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _Note extends StatelessWidget {
  const _Note(this.text);
  final String text;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Padding(
      padding: EdgeInsets.only(top: t.space('x2')),
      child: Text(
        text,
        style: TextStyle(color: t.color('textDim'), fontSize: t.type('body')),
      ),
    );
  }
}

class _Head extends StatelessWidget {
  const _Head(this.text, this.n);
  final String text;
  final int n;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Padding(
      padding: EdgeInsets.only(top: t.space('x6'), bottom: t.space('x2')),
      child: Text(
        '$text ($n)',
        style: TextStyle(
          color: t.color('textDim'),
          fontSize: t.type('small'),
          fontWeight: FontWeight.w600,
        ),
      ),
    );
  }
}

class _AcceptedCard extends StatelessWidget {
  const _AcceptedCard({required this.q, required this.v, required this.model});
  final QItem q;
  final QuestsView v;
  final QuestsModel model;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final cur =
        q.chunks.where((c) => c.state == q.state).firstOrNull ??
        q.chunks
            .where((c) => !{'done', 'locked'}.contains(c.state))
            .firstOrNull;
    final waiting = q.state == 'awaiting_handin';
    final onStrip = v.stripQuest == q.id && v.stepCount > 0;
    final progress = onStrip
        ? 'Step ${v.stepNo} of ${v.stepCount}'
        : 'Part ${q.done + 1} of ${q.chunks.length}';
    final hint = cur?.hint ?? '';
    return Semantics(
      container: true,
      label: '${q.title}: ${stateWord(q.state)}. $progress',
      child: Container(
        margin: EdgeInsets.only(bottom: t.space('x2')),
        padding: EdgeInsets.all(t.space('x3')),
        decoration: BoxDecoration(
          color: t.color('panel'),
          borderRadius: BorderRadius.circular(t.radius('md')),
          border: Border.all(color: t.color(waiting ? 'gold' : 'line')),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    q.title,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      color: t.color('text'),
                      fontSize: t.type('body'),
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                Text(
                  'Act ${q.act}  -  ${stateWord(q.state)}',
                  style: TextStyle(
                    color: t.color(waiting ? 'gold' : 'textDim'),
                    fontSize: t.type('small'),
                  ),
                ),
              ],
            ),
            if (cur != null)
              Padding(
                padding: EdgeInsets.only(top: t.space('x1')),
                child: Text(
                  cur.title,
                  style: TextStyle(
                    color: t.color('textDim'),
                    fontSize: t.type('small'),
                  ),
                ),
              ),
            Padding(
              padding: EdgeInsets.only(top: t.space('x1')),
              child: Text(
                progress,
                style: TextStyle(
                  color: t.color('textDim'),
                  fontSize: t.type('small'),
                ),
              ),
            ),
            if (waiting)
              Padding(
                padding: EdgeInsets.only(top: t.space('x2')),
                child: Text(
                  hint.isEmpty
                      ? 'Waiting at ${v.npc.isEmpty ? 'the NPC' : v.npc}: tap Hand in.'
                      : '$hint Tap Hand in.',
                  style: TextStyle(
                    color: t.color('gold'),
                    fontSize: t.type('small'),
                  ),
                ),
              )
            else if (hint.isNotEmpty)
              Padding(
                padding: EdgeInsets.only(top: t.space('x2')),
                child: Text(
                  humanStep(hint),
                  style: TextStyle(
                    color: t.color('warn'),
                    fontSize: t.type('small'),
                  ),
                ),
              ),
            if (cur != null) _ActionBar(model: model, q: q, c: cur),
          ],
        ),
      ),
    );
  }
}

class _OpenRow extends StatelessWidget {
  const _OpenRow({required this.q, required this.model});
  final QItem q;
  final QuestsModel model;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final c = q.chunks.firstOrNull;
    final why = c == null
        ? ''
        : (c.why.isNotEmpty ? c.why : stateWord(c.state));
    return Padding(
      padding: EdgeInsets.only(bottom: t.space('x2')),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  q.title,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    color: t.color('text'),
                    fontSize: t.type('body'),
                  ),
                ),
              ),
              Text(
                'Act ${q.act}${why.isEmpty ? '' : '  -  $why'}',
                style: TextStyle(
                  color: t.color('textDim'),
                  fontSize: t.type('small'),
                ),
              ),
            ],
          ),
          if (c != null) _ActionBar(model: model, q: q, c: c),
          if (q.autoOk) _AutoToggle(model: model, q: q),
        ],
      ),
    );
  }
}

/// The opt-in to let the board start this quest by itself when it is safe; the label shows what the bot holds.
class _AutoToggle extends StatelessWidget {
  const _AutoToggle({required this.model, required this.q});
  final QuestsModel model;
  final QItem q;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Padding(
      padding: EdgeInsets.only(top: t.space('x1')),
      child: Row(
        children: [
          Text(
            q.auto ? 'Starts by itself when safe' : 'You start this one',
            style: TextStyle(
              color: t.color('textDim'),
              fontSize: t.type('small'),
            ),
          ),
          SizedBox(width: t.space('x3')),
          PanelButton(
            q.auto ? 'Stop auto-start' : 'Allow auto-start',
            model.busy != null ? null : () => model.setAuto(q, !q.auto),
            semanticLabel:
                '${q.auto ? 'Stop auto-start for' : 'Allow auto-start for'} ${q.title}',
          ),
        ],
      ),
    );
  }
}

/// What the hero does between quests (train, idle, farm) as three buttons, and the away card with its Dismiss.
class _BoardBar extends StatelessWidget {
  const _BoardBar({required this.model, required this.v});
  final QuestsModel model;
  final QuestsView v;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final note = model.notes['board'] ?? '';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (v.awayLines.isNotEmpty) ...[
          _Head('While you were away', v.awayLines.length),
          for (final l in v.awayLines) _Note(l),
          Padding(
            padding: EdgeInsets.only(top: t.space('x2')),
            child: PanelButton(
              'Dismiss',
              model.busy != null ? null : model.dismissAway,
              semanticLabel: 'Dismiss the while-you-were-away card',
            ),
          ),
        ],
        if (v.mode.isNotEmpty) ...[
          Padding(
            padding: EdgeInsets.only(top: t.space('x4'), bottom: t.space('x2')),
            child: Text(
              'Between quests',
              style: TextStyle(
                color: t.color('textDim'),
                fontSize: t.type('small'),
              ),
            ),
          ),
          Wrap(
            spacing: t.space('x2'),
            runSpacing: t.space('x2'),
            children: [
              for (final m in const ['train', 'idle', 'farm'])
                PanelButton(
                  m == v.mode
                      ? '${m[0].toUpperCase()}${m.substring(1)} (now)'
                      : '${m[0].toUpperCase()}${m.substring(1)}',
                  model.busy != null || m == v.mode
                      ? null
                      : () => model.setMode(m),
                  semanticLabel: m == v.mode
                      ? 'Mode $m, current'
                      : 'Switch to mode $m',
                ),
            ],
          ),
        ],
        if (note.isNotEmpty) _Note(note),
      ],
    );
  }
}

/// The chunk's one button plus the bot's last words for the quest. A confirm verb (Stop, Try anyway) arms on the first tap
/// and posts on the second; Cancel disarms.
class _ActionBar extends StatefulWidget {
  _ActionBar({required this.model, required this.q, required this.c})
    : super(key: ValueKey('act:${q.id}/${c.id}'));
  final QuestsModel model;
  final QItem q;
  final QChunk c;
  @override
  State<_ActionBar> createState() => _ActionBarState();
}

class _ActionBarState extends State<_ActionBar> {
  bool _armed = false;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final m = widget.model, q = widget.q, c = widget.c;
    final a = c.action;
    final note = m.notes[q.id] ?? '';
    if ((a == null || !a.drawn) && note.isEmpty) return const SizedBox.shrink();
    final mine = m.busy == '${q.id}/${c.id}';
    final blocked = a != null && (a.disabled || (m.busy != null && !mine));
    Widget? buttons;
    if (a != null && a.drawn) {
      if (_armed && !blocked) {
        buttons = Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (a.risk.isNotEmpty)
              Padding(
                padding: EdgeInsets.only(bottom: t.space('x1')),
                child: Text(
                  a.risk,
                  style: TextStyle(
                    color: t.color('warn'),
                    fontSize: t.type('small'),
                  ),
                ),
              ),
            Row(
              children: [
                _Btn(
                  a.confirmLabel.isEmpty
                      ? 'Really ${a.label.toLowerCase()}?'
                      : a.confirmLabel,
                  t,
                  () {
                    setState(() => _armed = false);
                    m.act(q, c, confirm: true);
                  },
                  danger: true,
                ),
                SizedBox(width: t.space('x2')),
                _Btn('Keep going', t, () => setState(() => _armed = false)),
              ],
            ),
          ],
        );
      } else {
        buttons = Row(
          children: [
            _Btn(
              mine ? 'Working...' : a.label,
              t,
              blocked || mine
                  ? null
                  : () {
                      if (a.confirm) {
                        setState(() => _armed = true);
                      } else {
                        m.act(q, c);
                      }
                    },
            ),
            if (a.disabled && a.why.isNotEmpty)
              Expanded(
                child: Padding(
                  padding: EdgeInsets.only(left: t.space('x2')),
                  child: Text(
                    a.why,
                    style: TextStyle(
                      color: t.color('textMute'),
                      fontSize: t.type('small'),
                    ),
                  ),
                ),
              ),
          ],
        );
      }
    }
    return Padding(
      padding: EdgeInsets.only(top: t.space('x2')),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          ?buttons,
          if (note.isNotEmpty)
            Padding(
              padding: EdgeInsets.only(top: t.space('x1')),
              child: Semantics(
                liveRegion: true,
                child: Text(
                  note,
                  style: TextStyle(
                    color: t.color('textDim'),
                    fontSize: t.type('small'),
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

class _Btn extends StatelessWidget {
  const _Btn(this.label, this.t, this.onTap, {this.danger = false});
  final String label;
  final Tokens t;
  final VoidCallback? onTap;
  final bool danger;
  @override
  Widget build(BuildContext context) =>
      PanelButton(label, onTap, danger: danger);
}

/// The item pick: the bot's prompt and list, one Pick per item, then a confirm. Nothing is picked for the player; the hint note
/// says so. A pick the desk already holds shows who is on it and the Cancel pick button while it has not started.
class _ChoiceCard extends StatefulWidget {
  const _ChoiceCard({super.key, required this.c, required this.model});
  final QChoice c;
  final QuestsModel model;
  @override
  State<_ChoiceCard> createState() => _ChoiceCardState();
}

class _ChoiceCardState extends State<_ChoiceCard> {
  QCandidate? _armed;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final c = widget.c;
    final m = widget.model;
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    final busy = m.busy != null;
    final note = m.notes[c.quest] ?? '';
    return Container(
      key: const ValueKey('choice-card'),
      margin: EdgeInsets.only(top: t.space('x3')),
      padding: EdgeInsets.all(t.space('x3')),
      decoration: BoxDecoration(
        color: t.color('panel'),
        borderRadius: BorderRadius.circular(t.radius('md')),
        border: Border.all(color: t.color('line')),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            c.title.isEmpty ? 'Item choice' : 'Item choice: ${c.title}',
            style: TextStyle(
              color: t.color('text'),
              fontSize: t.type('body'),
              fontWeight: FontWeight.w600,
            ),
          ),
          if (c.prompt.isNotEmpty)
            Padding(
              padding: EdgeInsets.only(top: t.space('x1')),
              child: Text(
                c.prompt,
                style: TextStyle(
                  color: t.color('warn'),
                  fontSize: t.type('small'),
                ),
              ),
            ),
          if (c.error.isNotEmpty || c.empty.isNotEmpty)
            Text(c.error.isNotEmpty ? c.error : c.empty, style: dim),
          if (c.chosenPhase.isNotEmpty) ...[
            Text(
              '${c.npc.isEmpty ? 'The bot' : c.npc} is on it.',
              key: const ValueKey('choice-chosen'),
              style: dim,
            ),
            if (c.chosenPhase == 'queued')
              Padding(
                padding: EdgeInsets.only(top: t.space('x1')),
                child: PanelButton(
                  'Cancel pick',
                  busy ? null : () => m.chooseCancel(c),
                  key: const ValueKey('choice-cancel'),
                ),
              ),
          ] else ...[
            for (final k in c.candidates)
              Padding(
                padding: EdgeInsets.only(top: t.space('x2')),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            k.name,
                            style: TextStyle(
                              color: t.color('text'),
                              fontSize: t.type('body'),
                            ),
                          ),
                          if (k.adds.isNotEmpty) Text(k.adds, style: dim),
                          for (final w in k.warns)
                            Text(
                              w,
                              style: TextStyle(
                                color: t.color('warn'),
                                fontSize: t.type('small'),
                              ),
                            ),
                        ],
                      ),
                    ),
                    PanelButton(
                      'Pick',
                      busy ? null : () => setState(() => _armed = k),
                      key: ValueKey('choice-pick-${k.item}'),
                      semanticLabel: 'Pick ${k.name}',
                    ),
                  ],
                ),
              ),
            if (c.hintNote.isNotEmpty)
              Padding(
                padding: EdgeInsets.only(top: t.space('x2')),
                child: Text(c.hintNote, style: dim),
              ),
            if (_armed != null)
              Padding(
                padding: EdgeInsets.only(top: t.space('x2')),
                child: Wrap(
                  spacing: t.space('x2'),
                  runSpacing: t.space('x1'),
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Text(
                      'Use it on ${_armed!.name}? This is permanent and happens once.',
                      key: const ValueKey('choice-ask'),
                      style: TextStyle(
                        color: t.color('warn'),
                        fontSize: t.type('small'),
                      ),
                    ),
                    PanelButton(
                      'Confirm pick',
                      busy ? null : () => m.choose(c, _armed!.item),
                      key: const ValueKey('choice-confirm'),
                      danger: true,
                    ),
                    PanelButton(
                      'Back',
                      () => setState(() => _armed = null),
                      key: const ValueKey('choice-back'),
                    ),
                  ],
                ),
              )
            else if (!c.deferred)
              Padding(
                padding: EdgeInsets.only(top: t.space('x2')),
                child: PanelButton(
                  'Decide later',
                  busy ? null : () => m.chooseSkip(c),
                  key: const ValueKey('choice-skip'),
                ),
              ),
          ],
          if (note.isNotEmpty)
            Semantics(
              liveRegion: true,
              child: Padding(
                padding: EdgeInsets.only(top: t.space('x1')),
                child: Text(
                  note,
                  key: const ValueKey('choice-words'),
                  style: dim,
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// Centred and capped by the window class (card uirespsections), like builds.dart. A bare host with unbounded width
/// keeps the old 760 px column.
class _Capped extends StatelessWidget {
  const _Capped({required this.child});
  final Widget Function(double maxWidth) child;
  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (c, box) {
      if (!box.maxWidth.isFinite) return child(760);
      final cap =
          contentCap(WindowClassScope.of(c), ContentKind.list) ??
          double.infinity;
      final width = box.maxWidth < cap ? box.maxWidth : cap;
      return Align(
        alignment: Alignment.topCenter,
        child: SizedBox(width: width, child: child(width)),
      );
    },
  );
}
