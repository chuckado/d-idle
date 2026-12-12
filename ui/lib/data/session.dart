// One shared connection to the bot for the whole window: the contract check, one SSE stream (contract 1.4 hello with
// resumed/gap) and the link state the shell shows as a banner. Models subscribe to [changes] instead of opening their own
// stream; a [Change] with `resync` set means "re-read everything" (first connect, a gap, or a hello without resume).
import 'dart:async';

import 'package:flutter/foundation.dart';

import 'client.dart';
import 'models.dart';
import 'sse.dart';

enum LinkState { connecting, ok, offline, contractMismatch }

class Change {
  const Change(this.topics, {this.resync = false});
  const Change.all() : topics = const {}, resync = true;
  final Set<String> topics;
  final bool resync;

  /// True when a view fed by [topic] must re-read (a change with no named topic counts as every topic).
  bool has(String topic) => resync || topics.isEmpty || topics.contains(topic);
}

class Session extends ChangeNotifier {
  Session(
    this.api, {
    this.retry = const Duration(seconds: 2),
    Future<ApiConfig> Function()? config,
    Stream<SseSignal> Function()? events,
  }) : _config = config ?? api.config,
       _events = events ?? api.events;
  final ApiClient api;
  final Duration retry;
  final Future<ApiConfig> Function() _config;
  final Stream<SseSignal> Function() _events;

  LinkState link = LinkState.connecting;
  String error = '';

  /// serverNewer: the server speaks a newer minor; the app works but an update exists.
  ContractStatus contract = ContractStatus.ok;
  final _ctl = StreamController<Change>.broadcast();
  Stream<Change> get changes => _ctl.stream;
  bool _stop = false;
  StreamSubscription<SseSignal>? _sub;
  Completer<void>? _wake;

  /// Runs until [dispose]. Never throws.
  Future<void> run() async {
    while (!_stop) {
      try {
        contract = contractStatus(await _config());
        final done = _wake = Completer<void>();
        _sub = _events().listen(
          _onSignal,
          onError: (Object e) {
            _set(LinkState.offline, '$e');
            if (!done.isCompleted) done.complete();
          },
          onDone: () {
            if (!done.isCompleted) done.complete();
          },
        );
        await done.future;
        await _sub?.cancel();
        _sub = null;
      } on ContractMismatch catch (e) {
        _set(LinkState.contractMismatch, e.toString());
      } catch (e) {
        _set(LinkState.offline, e.toString());
      }
      if (!_stop) await Future<void>.delayed(retry);
    }
  }

  void _onSignal(SseSignal s) {
    switch (s) {
      case SseHello h:
        _set(LinkState.ok, '');
        // A resumed hello is followed by the missed changes; anything else (first connect, a gap, an older server) re-reads.
        if (h.gap || !h.resumed) _emit(const Change.all());
      case SseChange c:
        _emit(Change(c.topics.toSet()));
      case SseReconnecting r:
        _set(LinkState.offline, '${r.error}');
    }
  }

  void _emit(Change c) {
    if (!_ctl.isClosed) _ctl.add(c);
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
    final w = _wake;
    if (w != null && !w.isCompleted) w.complete();
    _sub?.cancel();
    _ctl.close();
    api.close();
    super.dispose();
  }
}
