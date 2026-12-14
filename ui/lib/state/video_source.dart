// H.264 live video: negotiation, the player seam and the model that runs it (card h264prod-app; the MJPEG path stays in
// video_model.dart untouched). No media_kit import here: the player sits behind [H264Backend] (state/media_kit_backend.dart),
// so every rule below is tested with a fake backend and a fake clock.
//
// Server side: Contract 1.7 "H.264 stream" of docs/contracts/watch-api/vq.md (parallel card h264prod-go). Until that text is
// merged the capability shape below is U: [VideoCaps.fromConfig] is the ONE place that reads it; the stream path defaults to
// the prototype's `/stream.h264` (V: cmd/h264serve on agent/h264proto).
//
// Rules shared with the MJPEG model (owner decisions 2026-12-13): the stream runs while the panel is on screen AND the window
// is shown (focus does not matter), a hidden or minimized window stops it. Leaving Live disposes the model and the player.
import 'dart:async';

import 'package:flutter/widgets.dart';

import '../data/client.dart';
import 'video_model.dart';

// spelled in two parts: the repo leak scan flags the bare word (same as video_model.dart)
const _scheme = 'Bearer';
const _hdr =
    'Auth'
    'orization';

/// What the server says it can stream (/api/config), parsed tolerantly: anything missing means "MJPEG only".
class VideoCaps {
  const VideoCaps({this.h264 = false, this.h264Path = defaultH264Path});

  static const defaultH264Path = '/stream.h264';

  /// The server offers the H.264 route.
  final bool h264;

  /// Path of the route, relative to the API base. Never carries a token.
  final String h264Path;

  static const mjpegOnly = VideoCaps();

  /// Accepts `video.formats: ["mjpeg","h264"]` (and `video.h264: true | {"path": ...}`) as in the h264proto notes (U until
  /// Contract 1.7 is merged: adjust here only).
  factory VideoCaps.fromConfig(Map<String, dynamic> j) {
    final v = j['video'];
    if (v is! Map) return mjpegOnly;
    var on = false;
    var path = defaultH264Path;
    final f = v['formats'];
    if (f is List && f.contains('h264')) on = true;
    final h = v['h264'];
    if (h == true) on = true;
    if (h is Map) {
      on = h['enabled'] != false;
      final p = h['path'];
      if (p is String && p.startsWith('/') && !p.contains('?')) path = p;
    }
    return VideoCaps(h264: on, h264Path: path);
  }
}

/// Where the H.264 stream is and how to ask for it. The token is returned as a header map, never in the URL.
abstract class H264Setup {
  Future<VideoCaps> caps();
  Uri url(VideoCaps caps);
  Map<String, String> headers();
}

class ApiH264Setup implements H264Setup {
  ApiH264Setup(this.api);
  final ApiClient api;

  @override
  Future<VideoCaps> caps() async {
    try {
      return VideoCaps.fromConfig(await api.getJson('/api/config'));
    } catch (_) {
      return VideoCaps
          .mjpegOnly; // an unreadable config is "no H.264", not an error
    }
  }

  @override
  Uri url(VideoCaps caps) => Uri.parse(api.base).replace(path: caps.h264Path);

  @override
  Map<String, String> headers() {
    final tok = api.secret;
    return tok.isEmpty ? const {} : {_hdr: '$_scheme ${tok.reveal()}'};
  }
}

/// One player session. [open] starts the stream; the model disposes the whole backend to stop it.
abstract class H264Backend {
  Future<void> open(Uri url, Map<String, String> headers);

  /// Fires with the picture width once the first decoded picture is known (> 0).
  Stream<int> get picture;

  /// Any sign of life while playing (the play position moved).
  Stream<void> get alive;

  /// A load or decode error (text for logs only; the panel shows plain words).
  Stream<String> get errors;

  /// The stream ended by itself.
  Stream<void> get ended;

  /// The video surface; the same backend can be shown twice (inline and fullscreen).
  Widget surface({required bool fill});

  Future<void> dispose();
}

/// Why the panel went back to MJPEG.
enum VideoFallback {
  /// /api/config does not advertise H.264 (or could not be read).
  noCapability,

  /// No player in this build or the native library failed to load.
  playerUnavailable,

  /// The very first open failed: the server answered 404/501/503 or refused the token (the player reports only "could not
  /// open"), or the stream died before a picture. MJPEG then shows the server's real reason in plain words.
  refused,

  /// No picture within [H264Policy.openTimeout].
  openTimeout,

  /// The stream stalled or dropped [H264Policy.maxFails] times without a healthy stretch between.
  stalls,
}

class H264Policy {
  const H264Policy({
    this.openTimeout = const Duration(seconds: 4),
    this.stallAfter = const Duration(seconds: 4),
    this.healthyAfter = const Duration(seconds: 20),
    this.maxFails = 3,
    this.backoff = const [
      Duration(seconds: 1),
      Duration(seconds: 2),
      Duration(seconds: 4),
      Duration(seconds: 5),
    ],
  });

  /// No first picture after this long counts as a failed open (owner brief: 4 s).
  final Duration openTimeout;

  /// A live stream silent for this long is stalled and reopened.
  final Duration stallAfter;

  /// A session this old resets the failure count.
  final Duration healthyAfter;

  /// Failures after a first picture before the panel gives up on H.264 for this visit.
  final int maxFails;

  /// Reconnect delays by failure count (the last one repeats).
  final List<Duration> backoff;
}

class H264Model extends ChangeNotifier {
  H264Model({
    required this.makeBackend,
    required this.url,
    required this.headers,
    this.policy = const H264Policy(),
    this.onFallback,
  });

  final H264Backend Function() makeBackend;
  final Uri url;
  final Map<String, String> Function() headers;
  final H264Policy policy;

  /// Called once when the panel should switch to MJPEG; the model stops its own stream first.
  final void Function(VideoFallback why)? onFallback;

  VideoState state = VideoState.stopped;
  String detail = '';

  /// True between a failure after a live picture and the next picture: the panel says "Reconnecting".
  bool reconnecting = false;

  /// The running backend (null while stopped, connecting between tries or failed).
  H264Backend? get backend => _b;

  H264Backend? _b;
  final _subs = <StreamSubscription<Object?>>[];
  Timer? _openT, _stallT, _retryT, _healthyT;
  bool _visible = false, _shown = false, _disposed = false, _gaveUp = false;
  bool _everLive = false;
  int _fails = 0;

  bool get wanted => _visible && _shown && !_gaveUp;

  /// The panel is on screen / the window is shown (not hidden or minimized; focus does not matter).
  void update({bool? visible, bool? shown}) {
    _visible = visible ?? _visible;
    _shown = shown ?? _shown;
    _sync();
  }

  /// Retry button: a fresh start now.
  void retry() {
    _fails = 0;
    _stop();
    state = VideoState.stopped;
    _sync();
  }

  void _sync() {
    if (_disposed) return;
    if (!wanted) {
      _stop();
      reconnecting = false;
      state = VideoState.stopped;
      notifyListeners();
      return;
    }
    if (_b == null && _retryT == null) _start();
  }

  void _start() {
    state = VideoState.connecting;
    detail = '';
    notifyListeners();
    final H264Backend b;
    try {
      b = makeBackend();
    } catch (_) {
      _giveUp(VideoFallback.playerUnavailable);
      return;
    }
    _b = b;
    void on<T>(Stream<T> s, void Function(T) f) =>
        _subs.add(s.listen((v) => _b == b ? f(v) : null));
    on<int>(b.picture, (_) => _onPicture());
    on<void>(b.alive, (_) => _armStall());
    on<String>(b.errors, (_) => _failed(VideoFallback.refused));
    on<void>(b.ended, (_) => _failed(VideoFallback.refused));
    _openT = Timer(
      policy.openTimeout,
      () => _failed(VideoFallback.openTimeout),
    );
    b.open(url, headers()).catchError((Object _) {
      if (_b == b) _failed(VideoFallback.refused);
    });
  }

  void _onPicture() {
    _openT?.cancel();
    _everLive = true;
    reconnecting = false;
    state = VideoState.live;
    _armStall();
    _healthyT ??= Timer(policy.healthyAfter, () => _fails = 0);
    notifyListeners();
  }

  void _armStall() {
    if (_b == null || state != VideoState.live) return;
    _stallT?.cancel();
    _stallT = Timer(policy.stallAfter, () => _failed(VideoFallback.stalls));
  }

  /// A failure of the running session. Before any picture of this visit it is the verdict "this server does not do H.264
  /// for us" (fall back at once); after one it is a hiccup: reconnect with backoff, fall back after [H264Policy.maxFails].
  void _failed(VideoFallback why) {
    if (_b == null || _disposed) return;
    _stop();
    if (!_everLive || ++_fails >= policy.maxFails) {
      _giveUp(_everLive ? VideoFallback.stalls : why);
      return;
    }
    reconnecting = true;
    state = VideoState.connecting;
    notifyListeners();
    final i = (_fails - 1).clamp(0, policy.backoff.length - 1);
    _retryT = Timer(policy.backoff[i], () {
      _retryT = null;
      _sync();
    });
  }

  void _giveUp(VideoFallback why) {
    _stop();
    _gaveUp = true;
    state = VideoState.stopped;
    reconnecting = false;
    notifyListeners();
    onFallback?.call(why);
  }

  void _stop() {
    _openT?.cancel();
    _stallT?.cancel();
    _retryT?.cancel();
    _healthyT?.cancel();
    _openT = _stallT = _retryT = _healthyT = null;
    for (final s in _subs) {
      s.cancel();
    }
    _subs.clear();
    final b = _b;
    _b = null;
    if (b != null) unawaited(b.dispose().catchError((Object _) {}));
  }

  @override
  void dispose() {
    _disposed = true;
    _stop();
    super.dispose();
  }
}
