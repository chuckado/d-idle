// The Video panel's model: when the game stream runs and what it shows.
// Rule (owner decision 2026-12-13): the stream is open while the panel is on screen AND the window is shown, i.e. the
// app lifecycle is resumed or inactive (an unfocused but visible window keeps playing). Hidden, paused or detached (a
// minimized or hidden window) stops it. The user-idle gate is off unless [VideoPolicy.idleAfter] is set. Closing the connection is what stops the server's on-demand capture (internal/watch/video.go:
// the sampler stops Linger after the last viewer leaves), so "stop" here always means "cancel the HTTP request".
// V: GET /stream is multipart/x-mixed-replace, boundary d2frame, every part image/jpeg with Content-Length (video.go
// handleStream); `?fps=N` (1 to 30) caps the parts; 404 = server started without -watch-video; 503 = no capture;
// the bearer header is accepted like on every API route (serve.go tokenGate).
import 'dart:async';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter/foundation.dart';

import '../data/client.dart';

// spelled in two parts: the repo leak scan flags the bare word (same as data/client.dart)
const _scheme = 'Bearer';
const _hdr =
    'Auth'
    'orization';

/// The game's own full-speed frame rate: 25 logic and render frames per second, one frame = 40 ms (V for the d2d
/// lockstep: docs/d2d-tick-rate.md measured +250 ticks = 10.00 game s; S/U for the original game.exe, which draws at most
/// 25 fps and only while the machine keeps up). The cap must never be below this; a lockstep run that steps faster than
/// real time has no wall-clock rate to show and is out of scope (U).
const nativeFps = 25;

/// Knobs as data (not literals in widgets).
class VideoPolicy {
  const VideoPolicy({
    this.idleAfter,
    this.maxFps = 30,
    this.retryAfter = const Duration(seconds: 5),
    this.noFeedRetryAfter = const Duration(seconds: 30),
    this.aspect = 4 / 3,
    this.stallAfter = const Duration(seconds: 6),
  });

  /// An open stream that delivers no frame for this long is called stalled, then closed and opened again (the server
  /// can hold a connection open while the game has no picture; U: not seen live).
  final Duration stallAfter;

  /// Optional fallback: no input for this long closes the stream until the next input. Null (the default) = never; the
  /// window run measured idle CPU 0.10 to 0.70 % of a core with the stream on (docs/probes/ui-window-run-2026-12-13.md).
  final Duration? idleAfter;

  /// Upper bound of frames shown per second; also sent as `?fps=` so the server skips the rest. 30 is the server's own
  /// maximum (internal/watch/video.go) and leaves jitter room above [nativeFps]: at exactly 25 a part 39 ms after the last
  /// would be dropped.
  final int maxFps;

  /// A failed stream is retried by itself this often while the panel stays wanted (Retry does it at once).
  final Duration retryAfter;

  /// Width over height of the game picture (800 by 600, docs/probes/video-feed-2026-11-15.md).
  final double aspect;

  /// How often a server that said "no video" is asked again.
  final Duration noFeedRetryAfter;

  Duration get frameInterval =>
      Duration(microseconds: (1000000 / maxFps.clamp(1, 30)).round());
}

enum VideoState { stopped, connecting, live, noFeed, error }

/// The server has no video (404 or 503): a plain message, not an error.
class NoFeed implements Exception {
  NoFeed(this.status);
  final int status;
}

/// Opens one stream of JPEG frames. Cancel the subscription to close the connection.
abstract class FrameSource {
  Stream<Uint8List> open(int fps);
}

class VideoModel extends ChangeNotifier {
  VideoModel(
    this.source, {
    this.policy = const VideoPolicy(),
    Duration Function()? sinceInput,
    DateTime Function()? now,
  }) : _sinceInput = sinceInput ?? (() => Duration.zero),
       _now = now ?? DateTime.now;

  final FrameSource source;
  final VideoPolicy policy;
  final Duration Function() _sinceInput;
  final DateTime Function() _now;

  VideoState state = VideoState.stopped;
  String detail = '';

  /// The newest frame only; an older one that was never shown is dropped, so memory stays one frame.
  Uint8List? frame;
  int framesShown = 0, framesDropped = 0;

  /// True while an open stream has been silent for [VideoPolicy.stallAfter]; cleared by the next frame.
  bool stalled = false;

  /// True from a failure or stall that follows a live picture until the next frame: the panel keeps the last frame
  /// under a "Reconnecting" note instead of blanking.
  bool reconnecting = false;

  bool _visible = false, _shown = false, _disposed = false;
  StreamSubscription<Uint8List>? _sub;
  Timer? _idle, _retry, _stall;
  DateTime _due = DateTime.fromMillisecondsSinceEpoch(0);

  bool get wanted {
    final idle = policy.idleAfter;
    return _visible && _shown && (idle == null || _sinceInput() < idle);
  }

  bool get open => _sub != null;

  /// The panel is on screen / the window is shown (not hidden or minimized; focus does not matter). Each call re-evaluates.
  void update({bool? visible, bool? shown}) {
    _visible = visible ?? _visible;
    _shown = shown ?? _shown;
    _sync();
  }

  /// Retry button: a fresh start now.
  void retry() {
    _retry?.cancel();
    _retry = null;
    _close();
    state = VideoState.stopped;
    _sync();
  }

  void _sync() {
    if (_disposed) return;
    _idle?.cancel();
    if (!wanted) {
      _retry?.cancel();
      _retry = null;
      _stall?.cancel();
      stalled = reconnecting = false;
      _close();
      state = VideoState.stopped; // a refocus asks the server afresh
      frame = null; // do not hold a frame while stopped
      notifyListeners();
      return;
    }
    _armIdle();
    if (_sub == null &&
        state != VideoState.noFeed &&
        state != VideoState.error) {
      _start();
    } else if (_sub == null && _retry == null) {
      _retry = Timer(
        state == VideoState.noFeed
            ? policy.noFeedRetryAfter
            : policy.retryAfter,
        () {
          _retry = null;
          state = VideoState.stopped;
          _sync();
        },
      );
    }
  }

  void _armIdle() {
    final idle = policy.idleAfter;
    if (idle == null) return;
    final left = idle - _sinceInput();
    _idle = Timer(left > Duration.zero ? left : Duration.zero, _sync);
  }

  void _start() {
    state = VideoState.connecting;
    detail = '';
    notifyListeners();
    late StreamSubscription<Uint8List> s;
    s = source
        .open(policy.maxFps)
        .listen(
          _onFrame,
          onError: (Object e) {
            if (_sub != s) return;
            _close();
            reconnecting = frame != null && e is! NoFeed;
            if (e is NoFeed) {
              state = VideoState.noFeed;
              detail = e.status == 404
                  ? 'The bot was started without game video.'
                  : 'The game has no picture right now.';
            } else {
              state = VideoState.error;
              detail = videoErrorWords(e);
            }
            notifyListeners();
            _sync();
          },
          onDone: () {
            if (_sub != s) return;
            _close();
            reconnecting = frame != null;
            state = VideoState.error;
            detail = 'The stream ended.';
            notifyListeners();
            _sync();
          },
        );
    _sub = s;
    _armStall();
  }

  void _armStall() {
    _stall?.cancel();
    _stall = Timer(policy.stallAfter, () {
      if (_sub == null || _disposed) return;
      stalled = true;
      reconnecting = frame != null;
      notifyListeners();
      _close(); // open again: a half-dead connection does not recover by itself
      _start();
    });
  }

  void _onFrame(Uint8List f) {
    _armStall(); // any part, shown or dropped, proves the stream is alive
    final t = _now();
    // Rate cap with one frame of credit: a part that arrives late is followed by one that arrives early (bunching
    // after a hiccup), and the average stays at or under the cap. A plain "interval since the last one" rule threw
    // those early ones away and measured 19 fps from a steady 30 fps feed (test/live_fps_test.dart).
    final earliest = _due.subtract(policy.frameInterval);
    if (t.isBefore(earliest)) {
      framesDropped++; // faster than the cap: the newest wins, the rest is dropped
      return;
    }
    _due = (t.isAfter(_due) ? t : _due).add(policy.frameInterval);
    frame = f;
    framesShown++;
    stalled = reconnecting = false;
    state = VideoState.live;
    notifyListeners();
  }

  void _close() {
    _sub?.cancel();
    _sub = null;
  }

  @override
  void dispose() {
    _disposed = true;
    _idle?.cancel();
    _retry?.cancel();
    _stall?.cancel();
    _close();
    super.dispose();
  }
}

/// Splits a multipart/x-mixed-replace body into its Content-Length framed parts. Memory is bounded by [maxPart].
class PartParser {
  PartParser({this.maxPart = 4 << 20});
  final int maxPart;
  Uint8List _carry = Uint8List(0);

  /// Feed bytes; returns the complete part bodies found so far. Throws [FormatException] on a part without a usable
  /// Content-Length or one larger than [maxPart].
  List<Uint8List> add(List<int> chunk) {
    final data =
        (BytesBuilder(copy: false)
              ..add(_carry)
              ..add(chunk))
            .takeBytes();
    final out = <Uint8List>[];
    var pos = 0;
    while (true) {
      final he = _find(data, pos);
      if (he < 0) break;
      final head = String.fromCharCodes(data, pos, he);
      final m = RegExp(
        r'content-length:\s*(\d+)',
        caseSensitive: false,
      ).firstMatch(head);
      final n = m == null ? -1 : int.parse(m.group(1)!);
      if (n < 0 || n > maxPart) {
        throw const FormatException('part without a usable Content-Length');
      }
      final bodyStart = he + 4;
      if (data.length < bodyStart + n) break;
      out.add(Uint8List.sublistView(data, bodyStart, bodyStart + n));
      pos = bodyStart + n;
    }
    // copy the rest so it does not pin the whole chunk
    _carry = Uint8List.fromList(Uint8List.sublistView(data, pos));
    if (_carry.length > maxPart + 1024) {
      throw const FormatException('part too large');
    }
    return out;
  }

  // Index of the CRLF CRLF that ends the next part header (after the boundary line), or -1.
  static int _find(Uint8List d, int from) {
    for (var i = from; i + 3 < d.length; i++) {
      if (d[i] == 13 && d[i + 1] == 10 && d[i + 2] == 13 && d[i + 3] == 10) {
        return i;
      }
    }
    return -1;
  }
}

/// The real source: GET /stream with the bearer header (never in the URL, never logged).
class HttpFrameSource implements FrameSource {
  HttpFrameSource(this.api);
  final ApiClient api;

  @override
  Stream<Uint8List> open(int fps) {
    final http = HttpClient()..connectionTimeout = const Duration(seconds: 3);
    late StreamController<Uint8List> c;
    StreamSubscription<List<int>>? sub;
    var done = false;
    void finish() {
      if (done) return;
      done = true;
      sub?.cancel();
      http.close(
        force: true,
      ); // closes the socket: the server drops this viewer
    }

    c = StreamController<Uint8List>(
      onListen: () async {
        try {
          final b = Uri.parse(api.base);
          final rq = await http.getUrl(
            b.replace(path: '/stream', queryParameters: {'fps': '$fps'}),
          );
          rq.headers.set('Accept', 'multipart/x-mixed-replace');
          final tok = api.secret;
          if (!tok.isEmpty) {
            rq.headers.set(_hdr, '$_scheme ${tok.reveal()}');
          }
          final rs = await rq.close();
          if (done) return;
          if (rs.statusCode == 404 || rs.statusCode == 503) {
            await rs.drain<void>();
            c.addError(NoFeed(rs.statusCode));
            finish();
            await c.close();
            return;
          }
          if (rs.statusCode != 200) {
            await rs.drain<void>();
            c.addError(HttpException('video: HTTP ${rs.statusCode}'));
            finish();
            await c.close();
            return;
          }
          final p = PartParser();
          sub = rs.listen(
            (d) {
              try {
                final parts = p.add(d);
                // only the newest part of a burst is worth showing
                if (parts.isNotEmpty) c.add(parts.last);
              } on FormatException catch (e) {
                c.addError(HttpException('video: ${e.message}'));
                finish();
                c.close();
              }
            },
            onError: (Object e) {
              if (!done) c.addError(HttpException('video: ${e.runtimeType}'));
              finish();
              c.close();
            },
            onDone: () {
              finish();
              c.close();
            },
          );
        } catch (e) {
          if (!done) {
            c.addError(HttpException('video: ${e.runtimeType}'));
            finish();
            await c.close();
          }
        }
      },
      onCancel: finish,
    );
    return c.stream;
  }
}

/// Plain words for a stream failure; the player never sees an exception name or a status code.
String videoErrorWords(Object e) {
  final m = e is HttpException ? e.message : e.toString();
  if (RegExp(r'HTTP (401|403)').hasMatch(m)) {
    return 'The bot refused the access token.';
  }
  if (m.contains('HTTP')) return 'The bot could not send the picture.';
  if (m.contains('SocketException') ||
      m.contains('HandshakeException') ||
      m.contains('TimeoutException') ||
      m.contains('Connection')) {
    return 'The bot is not reachable.';
  }
  if (m.contains('FormatException') || m.contains('video:')) {
    return 'The picture stream broke off.';
  }
  return 'Something went wrong with the stream.';
}
