// One shared connection to the bot for the whole window: the contract check, one SSE stream (contract 1.4 hello with
// resumed/gap) and the link state the shell shows as a banner. Models subscribe to [changes] instead of opening their own
// stream; a [Change] with `resync` set means "re-read everything" (first connect, a gap, or a hello without resume).
import 'dart:async';
import 'dart:math';

import 'package:flutter/foundation.dart';

import 'client.dart';
import 'errors.dart';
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
    this.retry = sseBackoffBase,
    this.retryCap = sseBackoffCap,
    Random? random,
    Future<ApiConfig> Function()? config,
    Stream<SseSignal> Function()? events,
    this.sleep,
  }) : _config = config ?? api.config,
       _events = events ?? api.events,
       _random = random ?? Random();
  final ApiClient api;

  /// The wait after a failed config check: [retry] doubling per failure up to [retryCap], with jitter.
  final Duration retry, retryCap;
  final Random _random;

  /// Replaces the retry timer (tests inject a fake delay).
  final Future<void> Function(Duration)? sleep;
  final Future<ApiConfig> Function() _config;
  final Stream<SseSignal> Function() _events;

  LinkState link = LinkState.connecting;
  String error = '';

  /// What kind of failure [error] is (a 401 is `unauthorized`, not "offline"); null while connected.
  ApiErrorKind? errorKind;

  /// serverNewer: the server speaks a newer minor; the app works but an update exists.
  ContractStatus contract = ContractStatus.ok;
  final _ctl = StreamController<Change>.broadcast();
  Stream<Change> get changes => _ctl.stream;
  bool _stop = false;
  StreamSubscription<SseSignal>? _sub;
  Completer<void>? _wake, _nap;
  Timer? _napTimer;

  Future<void> _wait(Duration d) {
    final c = _nap = Completer<void>();
    final s = sleep;
    if (s != null) {
      s(d).then((_) {
        if (!c.isCompleted) c.complete();
      });
    } else {
      _napTimer = Timer(d, () {
        if (!c.isCompleted) c.complete();
      });
    }
    return c.future;
  }

  /// Runs until [dispose]. Never throws.
  Future<void> run() async {
    var failures = 0;
    while (!_stop) {
      try {
        final cfg = await _config();
        if (_stop) break; // disposed during the fetch: never open the stream
        contract = contractStatus(cfg);
        failures = 0;
        final done = _wake = Completer<void>();
        _sub = _events().listen(
          _onSignal,
          onError: (Object e) {
            _set(LinkState.offline, '$e', _kindOf(e));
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
        _set(
          LinkState.contractMismatch,
          e.toString(),
          ApiErrorKind.schemaTooNew,
        );
      } catch (e) {
        _set(LinkState.offline, e.toString(), _kindOf(e));
      }
      if (_stop) break;
      failures++;
      await _wait(
        backoff(
          failures,
          base: retry,
          cap: retryCap,
          roll: _random.nextDouble(),
        ),
      );
    }
  }

  /// A server can be upgraded while we stay connected: every hello re-checks the contract. A mismatch drops the stream and
  /// the run loop falls back to the config retry; a failed check alone changes nothing (the stream is alive).
  Future<void> _recheck() async {
    try {
      contract = contractStatus(await _config());
    } on ContractMismatch catch (e) {
      if (_stop) return;
      _set(LinkState.contractMismatch, e.toString(), ApiErrorKind.schemaTooNew);
      final w = _wake;
      if (w != null && !w.isCompleted) w.complete();
    } catch (_) {}
  }

  void _onSignal(SseSignal s) {
    switch (s) {
      case SseHello h:
        _set(LinkState.ok, '', null);
        unawaited(_recheck());
        // A resumed hello is followed by the missed changes; anything else (first connect, a gap, an older server) re-reads.
        if (h.gap || !h.resumed) _emit(const Change.all());
      case SseChange c:
        _emit(Change(c.topics.toSet()));
      case SseReconnecting r:
        _set(LinkState.offline, '${r.error}', _kindOf(r.error));
    }
  }

  void _emit(Change c) {
    if (!_ctl.isClosed) _ctl.add(c);
  }

  static ApiErrorKind _kindOf(Object e) =>
      e is ApiError ? e.kind : ApiErrorKind.offline;

  /// Retry now instead of waiting out the backoff (the banner's Retry button). The token is read again by the client.
  void retryNow() {
    final n = _nap;
    if (n != null && !n.isCompleted) n.complete();
  }

  void _set(LinkState s, String err, ApiErrorKind? kind) {
    if (link == s && error == err && errorKind == kind) return;
    link = s;
    error = err;
    errorKind = kind;
    notifyListeners();
  }

  @override
  void dispose() {
    _stop = true;
    final w = _wake;
    if (w != null && !w.isCompleted) w.complete();
    _napTimer?.cancel();
    final n = _nap;
    if (n != null && !n.isCompleted) n.complete();
    _sub?.cancel();
    _ctl.close();
    api.close();
    super.dispose();
  }
}
