// Quests section: the accepted quests with state, progress and the hand-in hint, then what could be started, then a count of
// the locked rest. Data: GET /api/quests (`quests[]`, `strip`, `awaiting`, `words`), re-read on the SSE topic `quests`.
// Buttons: each chunk carries the one button the bot offers (`chunks[].action`: verb, label, disabled, why, confirm, risk); a
// tap POSTs /api/quests/<id>/<verb> {chunk} (plus confirm:true on the second tap of a confirm verb) through the answer
// listener, then the board is re-read: nothing is shown as done before the bot says so. The `choose` verb (an item pick with
// a nonce) is not drawn: it stays on the web page.
import 'dart:async';

import 'package:flutter/widgets.dart';

import '../data/client.dart';
import '../data/session.dart';
import '../live/action_api.dart';
import '../theme/tokens.dart';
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
      chunks = [
        for (final c in (j['chunks'] as List?) ?? const [])
          QChunk(c as Map<String, dynamic>),
      ];
  final String id, title, state;
  final int act;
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
      stripQuest = ((j['strip'] as Map?)?['quest']) as String? ?? '',
      stepNo = (((j['strip'] as Map?)?['stepNo']) as num?)?.toInt() ?? 0,
      stepCount = (((j['strip'] as Map?)?['stepCount']) as num?)?.toInt() ?? 0,
      npc = ((j['strip'] as Map?)?['npc']) as String? ?? '';
  final bool enabled;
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
      seed(
        QuestsView(
          await (reader?.call() ?? api!.getJson('/api/quests')),
        ),
      );
    } catch (e) {
      if (view == null) {
        error = '$e';
        state = QuestsState.error;
        notifyListeners();
      }
    }
  }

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
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 760),
            child: Column(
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
        ],
      ),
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
  Widget build(BuildContext context) {
    final on = onTap != null;
    final col = t.color(!on ? 'textMute' : (danger ? 'bad' : 'gold'));
    return Semantics(
      button: true,
      enabled: on,
      label: label,
      onTap: onTap,
      child: ExcludeSemantics(
        child: MouseRegion(
          cursor: on ? SystemMouseCursors.click : MouseCursor.defer,
          child: GestureDetector(
            behavior: HitTestBehavior.opaque,
            onTap: onTap,
            child: Container(
              padding: EdgeInsets.symmetric(
                horizontal: t.space('x3'),
                vertical: t.space('x1'),
              ),
              decoration: BoxDecoration(
                border: Border.all(color: col),
                borderRadius: BorderRadius.circular(t.radius('sm')),
              ),
              child: Text(
                label,
                style: TextStyle(color: col, fontSize: t.type('small')),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
