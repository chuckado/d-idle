// Server-Sent Events: a chunk-safe parser and a reconnecting stream with a resume cursor.
// The server (internal/watch/http_view.go events) sends `retry: 2000`, a `hello` event with the current seq, `change`
// events with `id: <seq>` and `: keepalive` comments every 15 s. From contract 1.4 it replays the missed changes after a
// `Last-Event-ID` (hello `resumed:true`) or says `gap:true` (docs/watch.md); an older server ignores the header, so the
// cursor also DETECTS a gap: a `hello` seq that differs from the last seq seen means the caller must re-fetch everything.
// The cursor moves only after a signal was handed to the listener, and a resumed hello does not move it (the replay does).
import 'dart:async';
import 'dart:convert';
import 'dart:math';

class SseEvent {
  const SseEvent(this.event, this.data, this.id);
  final String event, data, id;
  @override
  String toString() => 'SseEvent($event, id=$id)';
}

/// Incremental SSE parser. Feed text in any chunking; lines end in LF, CRLF or a lone CR.
class SseParser {
  String _buf = '';
  bool _sawCr = false;
  String _event = '', _id = '';
  final _data = <String>[];
  bool _hasData = false;
  bool _first = true;

  /// The last `retry:` value the server announced, or null.
  Duration? retry;

  /// The last `id:` seen (kept across events, as the spec's "last event ID").
  String lastId = '';

  List<SseEvent> add(String chunk) {
    if (_first && chunk.isNotEmpty) {
      _first = false;
      if (chunk.codeUnitAt(0) == 0xFEFF) chunk = chunk.substring(1);
    }
    // A CR at the end of the previous chunk may be the first half of a CRLF.
    if (chunk.isNotEmpty) {
      if (_sawCr && chunk.startsWith('\n')) chunk = chunk.substring(1);
      _sawCr = false;
    }
    _buf += chunk;
    final out = <SseEvent>[];
    var start = 0;
    for (var i = 0; i < _buf.length; i++) {
      final c = _buf.codeUnitAt(i);
      if (c != 0x0A && c != 0x0D) continue;
      if (c == 0x0D) {
        if (i + 1 == _buf.length) {
          // Cannot tell CR from CRLF yet: treat as a line end and swallow a leading LF of the next chunk.
          _sawCr = true;
        } else if (_buf.codeUnitAt(i + 1) == 0x0A) {
          _line(_buf.substring(start, i), out);
          i++;
          start = i + 1;
          continue;
        }
      }
      _line(_buf.substring(start, i), out);
      start = i + 1;
    }
    _buf = _buf.substring(start);
    return out;
  }

  void _line(String l, List<SseEvent> out) {
    if (l.isEmpty) {
      if (_hasData) {
        out.add(
          SseEvent(_event.isEmpty ? 'message' : _event, _data.join('\n'), _id),
        );
      }
      _event = '';
      _data.clear();
      _hasData = false;
      return;
    }
    if (l.startsWith(':')) return;
    final i = l.indexOf(':');
    final f = i < 0 ? l : l.substring(0, i);
    var v = i < 0 ? '' : l.substring(i + 1);
    if (v.startsWith(' ')) v = v.substring(1);
    switch (f) {
      case 'event':
        _event = v;
      case 'data':
        _data.add(v);
        _hasData = true;
      case 'id':
        if (!v.contains('\u0000')) {
          _id = v;
          lastId = v;
        }
      case 'retry':
        final ms = int.tryParse(v);
        if (ms != null && ms >= 0) retry = Duration(milliseconds: ms);
    }
  }
}

/// What the reconnecting stream reports to the model.
sealed class SseSignal {
  const SseSignal();
}

/// A `change` event: the new seq and the topics that moved (empty when the server named none).
class SseChange extends SseSignal {
  const SseChange(this.seq, this.topics);
  final int seq;
  final List<String> topics;
}

/// The stream (re)connected. [gap] is true when the hello seq is above the last seq seen, or below it (the engine
/// restarted and its counter began again): either way the caller re-fetches every view.
///
/// Contract 1.4 servers say it themselves: `resumed:true` (the missed changes follow as `change` events, no gap) or
/// `gap:true` (the cursor is out of the ring or ahead of the head). Without those keys (a first connect, an older
/// server) the seq comparison above decides.
class SseHello extends SseSignal {
  const SseHello(this.seq, {required this.gap, this.resumed = false});
  final int seq;
  final bool gap, resumed;
}

/// The connection broke; a retry is scheduled after [wait].
class SseReconnecting extends SseSignal {
  const SseReconnecting(this.wait, this.attempt, this.error);
  final Duration wait;
  final int attempt;
  final Object error;
}

/// Opens one connection. [lastEventId] is the cursor to send as `Last-Event-ID` (null on the first connect). The
/// returned stream ends or errors when the connection breaks; cancelling its subscription must close the connection.
typedef SseConnect = Stream<List<int>> Function(String? lastEventId);

/// Reconnect schedule shared by the SSE loop and the session's config retry (data, not literals at the call sites).
const sseBackoffBase = Duration(seconds: 1);
const sseBackoffCap = Duration(seconds: 30);
const sseBackoffJitter = 0.5;

/// Backoff: base * 2^(attempt-1), capped, plus up to [jitter] of the step so many clients do not reconnect in step.
Duration backoff(
  int attempt, {
  required Duration base,
  required Duration cap,
  double jitter = sseBackoffJitter,
  required double roll, // 0..1, from a Random
}) {
  final exp = base.inMilliseconds * (1 << min(attempt - 1, 16));
  final step = min(exp, cap.inMilliseconds);
  return Duration(milliseconds: (step + step * jitter * roll).round());
}

/// A stream of [SseSignal]s that survives broken connections until the listener cancels. Cancelling closes the live
/// connection, stops the retry timer and ends the stream; nothing keeps running afterwards.
Stream<SseSignal> reconnectingEvents(
  SseConnect connect, {
  Duration base = sseBackoffBase,
  Duration cap = sseBackoffCap,
  Random? random,
  Duration idleTimeout = const Duration(seconds: 45),
  Future<void> Function(Duration)? sleep,
}) {
  final rnd = random ?? Random();
  late StreamController<SseSignal> ctl;
  StreamSubscription<String>? sub;
  var stopped = false;
  var lastSeq = -1;
  var attempt = 0;
  Completer<void>? wake; // completed on cancel so a sleeping loop ends at once
  Completer<Object?>?
  curDone; // likewise for a loop waiting on a live connection

  Future<void> nap(Duration d) {
    final c = wake = Completer<void>();
    final s = sleep;
    if (s != null) {
      s(d).then((_) {
        if (!c.isCompleted) c.complete();
      });
    } else {
      final t = Timer(d, () {
        if (!c.isCompleted) c.complete();
      });
      c.future.whenComplete(t.cancel);
    }
    return c.future;
  }

  Future<void> loop() async {
    while (!stopped) {
      final parser = SseParser();
      var resumedConn = false;
      final done = curDone = Completer<Object?>();
      try {
        final bytes = connect(lastSeq < 0 ? null : '$lastSeq');
        sub = bytes
            .transform(utf8.decoder)
            .timeout(
              idleTimeout,
              onTimeout: (s) {
                s.addError(TimeoutException('no data for $idleTimeout'));
                s.close();
              },
            )
            .listen(
              (t) {
                for (final e in parser.add(t)) {
                  final sig = _signal(e, lastSeq);
                  if (sig == null) continue;
                  if (sig is SseHello) resumedConn = sig.resumed;
                  // A replay may start at or below the cursor (already delivered): drop those.
                  if (sig is SseChange && resumedConn && sig.seq <= lastSeq) {
                    continue;
                  }
                  attempt = 0;
                  if (ctl.isClosed) continue;
                  ctl.add(sig);
                  // After delivery. A resumed hello leaves the cursor: the replayed changes move it, so a drop
                  // before the replay asks again from the old place. Any other hello starts a new counter (the
                  // engine may have restarted); within a connection the cursor never goes back.
                  if (sig is SseHello && !sig.resumed) lastSeq = sig.seq;
                  if (sig is SseChange) lastSeq = max(lastSeq, sig.seq);
                }
              },
              onError: (Object e) {
                if (!done.isCompleted) done.complete(e);
              },
              onDone: () {
                if (!done.isCompleted) done.complete(null);
              },
              cancelOnError: true,
            );
        final err = await done.future;
        if (stopped) return;
        throw err ?? const _Ended();
      } catch (e) {
        if (stopped) return;
        await sub?.cancel();
        sub = null;
        attempt++;
        final server = parser.retry;
        final b = server != null && server > base ? server : base;
        final wait = backoff(
          attempt,
          base: b,
          cap: cap < b ? b : cap,
          roll: rnd.nextDouble(),
        );
        if (!ctl.isClosed) ctl.add(SseReconnecting(wait, attempt, e));
        await nap(wait);
      }
    }
  }

  ctl = StreamController<SseSignal>(
    onListen: () => unawaited(loop()),
    onCancel: () async {
      stopped = true;
      if (curDone != null && !curDone!.isCompleted) curDone!.complete(null);
      if (wake != null && !wake!.isCompleted) wake!.complete();
      await sub?.cancel();
      sub = null;
    },
  );
  return ctl.stream;
}

class _Ended implements Exception {
  const _Ended();
  @override
  String toString() => 'stream ended';
}

SseSignal? _signal(SseEvent e, int lastSeq) {
  Map<String, dynamic>? j;
  try {
    final d = jsonDecode(e.data);
    if (d is Map<String, dynamic>) j = d;
  } catch (_) {}
  final seq = (j?['seq'] as num?)?.toInt() ?? int.tryParse(e.id) ?? 0;
  switch (e.event) {
    case 'hello':
      final resumed = j?['resumed'] == true;
      final gap =
          j?['gap'] == true || (!resumed && lastSeq >= 0 && seq != lastSeq);
      return SseHello(seq, gap: gap, resumed: resumed);
    case 'change':
      final t = j?['topics'];
      return SseChange(seq, [
        if (t is List)
          for (final x in t) '$x',
      ]);
  }
  return null; // an unknown event name: additive API, ignore
}
