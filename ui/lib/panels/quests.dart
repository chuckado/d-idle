// Quests section (read-only): the accepted quests with state, progress and the hand-in hint, then what could be started, then
// a count of the locked rest. Data: GET /api/quests (`quests[]`, `strip`, `awaiting`, `words`), re-read on the SSE topic `quests`.
// No buttons: starting, stopping and handing in stay on the Live quest strip and the web page. Placeholder text only.
import 'dart:async';

import 'package:flutter/widgets.dart';

import '../data/client.dart';
import '../data/session.dart';
import '../theme/tokens.dart';
import 'quest_strip.dart' show humanStep, stateWord;

class QChunk {
  QChunk(Map<String, dynamic> j)
    : title = j['title'] as String? ?? '',
      state = j['state'] as String? ?? '',
      why = j['why'] as String? ?? '',
      hint = ((j['reason'] as Map?)?['text']) as String? ?? '';
  final String title, state, why, hint;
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
  QuestsModel(this.api, {this.session});
  final ApiClient? api;
  final Session? session;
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
      seed(QuestsView(await api!.getJson('/api/quests')));
    } catch (e) {
      if (view == null) {
        error = '$e';
        state = QuestsState.error;
        notifyListeners();
      }
    }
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
                    'Nothing accepted. Start one from the Live view.',
                  ),
                for (final q in accepted) _AcceptedCard(q: q, v: v),
                if (open.isNotEmpty) _Head('Can be started', open.length),
                for (final q in open) _OpenRow(q: q),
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
  const _AcceptedCard({required this.q, required this.v});
  final QItem q;
  final QuestsView v;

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
                      ? 'Waiting at ${v.npc.isEmpty ? 'the NPC' : v.npc}: tap Hand in on the Live view.'
                      : '$hint Tap Hand in on the Live view.',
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
          ],
        ),
      ),
    );
  }
}

class _OpenRow extends StatelessWidget {
  const _OpenRow({required this.q});
  final QItem q;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final c = q.chunks.firstOrNull;
    final why = c == null
        ? ''
        : (c.why.isNotEmpty ? c.why : stateWord(c.state));
    return Padding(
      padding: EdgeInsets.only(bottom: t.space('x2')),
      child: Row(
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
    );
  }
}
