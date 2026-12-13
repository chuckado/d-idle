// State of the Live view: wraps the first-slice LiveModel (hero, glance, link, SSE re-load) and adds the quest board, the
// log feed with its per-tab seq cursor and the Needs-you action rows. A press posts only when the player presses.
import 'dart:async';

import 'package:flutter/foundation.dart';

import '../data/session.dart' show Change;
import '../state/live_model.dart';
import 'live_api.dart';

enum LiveStatus { loading, ready, empty, error, disconnected }

const feedTab = 'now';
const feedKeep = 40;

class LiveViewModel extends ChangeNotifier {
  LiveViewModel(this.base, this.api) {
    base.addListener(_onBase);
    _sub = base.changes.listen(_onChange);
  }
  StreamSubscription<Change>? _sub;
  final LiveModel base;
  final LiveApi api;

  QuestBoard? board;
  String boardError = '';
  List<LogRow> feed = const [];
  String feedError = '', feedNote = '';
  List<NeedRow> needs = const [];
  String actionMsg = '';
  int cursor = 0; // newest log seq seen (0: none, ask for everything)

  Object? _lastHero;
  LinkState _lastLink = LinkState.connecting;
  bool _busy = false, _posting = false, _dead = false;
  bool _pq = false, _pf = false, _pn = false; // parts asked for while a pass runs

  LiveStatus get status {
    switch (base.link) {
      case LinkState.contractMismatch:
        return LiveStatus.error;
      case LinkState.offline:
        return LiveStatus.disconnected;
      case LinkState.connecting:
      case LinkState.ok:
        break;
    }
    final h = base.hero;
    if (h == null) return LiveStatus.loading;
    return h.known ? LiveStatus.ready : LiveStatus.empty;
  }

  /// True while a drop is shown over data that is already on screen.
  bool get stale => base.link == LinkState.offline && base.hero != null;

  void _onBase() {
    final l = base.link;
    // A reconnect may have skipped events (SSE gap): reload everything and drop the cursor instead of trusting it.
    final reconnected = l == LinkState.ok && _lastLink != LinkState.ok;
    final fresh = !identical(base.hero, _lastHero);
    _lastLink = l;
    _lastHero = base.hero;
    if (l == LinkState.ok && (reconnected || fresh)) {
      refresh(resync: reconnected);
    }
    notifyListeners();
  }

  /// A change that names the hero is followed by a hero re-read, which refreshes everything through [_onBase]; the other
  /// topics refresh their own part: quests -> board, glance -> feed and needs (the needs probe announces `glance`),
  /// orders and alerts -> needs. A vault change touches none of them.
  void _onChange(Change c) {
    if (c.has('hero')) return;
    final q = c.has('quests'), f = c.has('glance');
    final n = f || c.has('orders') || c.has('alerts');
    if (q || f || n) refresh(quests: q, feed: f, needs: n);
  }

  /// Loads the asked parts (all by default). Coalesces: a call while a pass runs adds its parts to one more pass.
  Future<void> refresh({
    bool resync = false,
    bool quests = true,
    bool feed = true,
    bool needs = true,
  }) async {
    if (resync) cursor = 0;
    _pq |= quests;
    _pf |= feed;
    _pn |= needs;
    if (_busy) return;
    _busy = true;
    try {
      while ((_pq || _pf || _pn) && !_dead) {
        final q = _pq, f = _pf, n = _pn;
        _pq = _pf = _pn = false;
        await Future.wait([
          if (q) _quests(),
          if (f) _feed(),
          if (n) _needs(),
        ]);
        if (!_dead) notifyListeners();
      }
    } finally {
      _busy = false;
    }
  }

  Future<void> _quests() async {
    try {
      board = await api.quests();
      boardError = '';
    } catch (e) {
      boardError = e.toString();
    }
  }

  Future<void> _feed() async {
    try {
      final p = await api.log(feedTab, since: cursor);
      feed = mergeFeed(feed, p, cursor);
      if (p.seq > 0) cursor = p.seq;
      feedNote = p.note;
      feedError = '';
    } catch (e) {
      feedError = e.toString();
    }
  }

  Future<void> _needs() async {
    try {
      needs = await api.needs();
    } catch (_) {
      // keep the last list: a failed read must not make a question look answered
    }
  }

  /// Rows are newest first. A reply with a seq below the cursor means the engine restarted: start over.
  @visibleForTesting
  static List<LogRow> mergeFeed(List<LogRow> old, LogPage p, int cursor) {
    if (cursor == 0 || (p.seq > 0 && p.seq < cursor)) {
      return p.rows.take(feedKeep).toList();
    }
    final have = {for (final r in old) r.id};
    final add = [
      for (final r in p.rows)
        if (!have.contains(r.id)) r,
    ];
    return [...add, ...old].take(feedKeep).toList();
  }

  /// True while a press is in flight: the needs buttons draw disabled.
  bool get posting => _posting;

  /// The player pressed [v]. Without a token nothing is sent. Returns after the post settles.
  Future<void> press(Verb v) async {
    if (_posting) return;
    if (!api.hasToken) {
      actionMsg = 'Needs the access token before an action can be sent.';
      notifyListeners();
      return;
    }
    _posting = true;
    notifyListeners();
    try {
      await api.post(v);
      actionMsg = '${v.label}: sent';
    } on PostRefused catch (e) {
      actionMsg = '${v.label}: $e';
    } catch (e) {
      actionMsg = '${v.label}: failed ($e)';
    } finally {
      _posting = false;
    }
    notifyListeners();
    refresh();
  }

  @override
  void dispose() {
    _dead = true;
    base.removeListener(_onBase);
    _sub?.cancel();
    super.dispose();
  }
}
