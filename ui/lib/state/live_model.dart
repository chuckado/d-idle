// The live state of the hero status panel: connect, check the contract, load, re-load on every SSE change.
import 'dart:async';

import 'package:flutter/foundation.dart';

import '../data/client.dart';
import '../data/models.dart';
import '../data/session.dart';

export '../data/session.dart' show LinkState;

class LiveModel extends ChangeNotifier {
  LiveModel(
    this.api, {
    this.retry = const Duration(seconds: 2),
    this.fallbackPoll = const Duration(seconds: 30),
    this.session,
  });
  final ApiClient api;

  /// The window's shared connection. When given, this model opens no stream of its own: link state comes from the session
  /// and every change re-loads (the session closes the client).
  final Session? session;
  final Duration retry, fallbackPoll;

  LinkState link = LinkState.connecting;
  String error = '';
  HeroStatus? hero;
  Glance? glance;
  Uptime? uptime;
  bool _stop = false;
  Timer? _debounce;
  bool _wantHero = false, _wantGlance = false;
  final _out = StreamController<Change>.broadcast();

  /// Every change event the model saw, before its own re-read: views that read other endpoints (quests, needs, feed)
  /// pick their topics from it.
  Stream<Change> get changes => _out.stream;

  /// Re-reads only what [c] names: `hero` fetches the hero, `glance` the glance and the uptime (U: the server announces
  /// uptime changes under `glance`); a vault, quests, alerts or orders change costs this model no request.
  void _onChange(Change c) {
    if (!_out.isClosed) _out.add(c);
    _wantHero |= c.has('hero');
    _wantGlance |= c.has('glance');
    if (!_wantHero && !_wantGlance) return;
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 150), () {
      final h = _wantHero, g = _wantGlance;
      _wantHero = _wantGlance = false;
      _load(hero: h, glance: g).catchError((_) {});
    });
  }

  /// Runs until [dispose]. Never throws.
  Future<void> run() async {
    final sess = session;
    if (sess != null) return _attach(sess);
    while (!_stop) {
      try {
        checkContract(await api.config());
        await _load();
        _set(LinkState.ok, '');
        // The server only pings; each change re-fetches. A stalled stream is covered by the fallback poll.
        await for (final _ in api.changes().timeout(
          fallbackPoll,
          onTimeout: (s) => s.close(),
        )) {
          _onChange(const Change.all()); // no topics on this path
        }
      } on ContractMismatch catch (e) {
        _set(LinkState.contractMismatch, e.toString());
      } catch (e) {
        _set(LinkState.offline, e.toString());
      }
      if (!_stop) await Future<void>.delayed(retry);
    }
  }

  StreamSubscription<Change>? _sub;

  void _attach(Session s) {
    void mirror() {
      _set(s.link, s.error);
    }

    s.addListener(mirror);
    _detach = () => s.removeListener(mirror);
    mirror();
    _sub = s.changes.listen(_onChange);
    if (s.link == LinkState.ok) _load().catchError((_) {});
  }

  void Function()? _detach;

  @visibleForTesting
  void seed(HeroStatus h, Glance g, Uptime u) {
    hero = h;
    glance = g;
    uptime = u;
    link = LinkState.ok;
    notifyListeners();
  }

  Future<void> _load({bool hero = true, bool glance = true}) async {
    final h = hero ? api.hero() : null;
    final g = glance ? api.glance() : null;
    final u = glance ? api.uptime() : null;
    final r = await Future.wait([?h, ?g, ?u]);
    var i = 0;
    if (hero) this.hero = r[i++] as HeroStatus;
    if (glance) {
      this.glance = r[i++] as Glance;
      uptime = r[i++] as Uptime;
    }
    notifyListeners();
  }

  void _set(LinkState s, String err) {
    if (link == s && error == err) return;
    link = s;
    error = err;
    notifyListeners();
  }

  @override
  void dispose() {
    _stop = true;
    _debounce?.cancel();
    _sub?.cancel();
    _out.close();
    _detach?.call();
    if (session == null) api.close();
    super.dispose();
  }
}
