// The real H.264 player: media_kit (libmpv + FFmpeg, LGPL builds) behind [H264Backend]. The only file besides main.dart that
// imports media_kit. Measured on the lab Mac with the prototype (docs/research/h264-prototype-2026-12-13.md): 12 to 13 % of a
// core at 25 fps with VideoToolbox, against 38 to 50 % for MJPEG.
import 'dart:async';
import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:media_kit/media_kit.dart';
import 'package:media_kit_video/media_kit_video.dart';

import 'video_source.dart';

/// Call once from main() before the first [MediaKitBackend].
void initVideoPlayer() => MediaKit.ensureInitialized();

/// mpv options for a live, low-latency, hardware-decoded stream. Data, so the table is documented and tested in one place.
/// V = the prototype ran these on the lab Mac; the rest is mpv's manual (S) and not separately measured (U).
Map<String, String> mpvOptions({required bool macos}) => {
  // lowest latency preset: no demuxer/decoder buffering, drops late frames
  'profile': 'low-latency',
  // never buffer ahead: a live picture is worth nothing later
  'cache': 'no',
  // show frames as they arrive instead of pacing to timestamps; the encoder already paces at the game's 25 fps
  'untimed': 'yes',
  // a short probe: the stream starts with an init segment and a keyframe
  'demuxer-lavf-probesize': '32768',
  'demuxer-lavf-analyzeduration': '0.1',
  // VideoToolbox on macOS; elsewhere only a hardware decoder mpv itself calls safe, else software
  'hwdec': macos ? 'videotoolbox' : 'auto-safe',
  // no audio track is wanted, and none is decoded
  'aid': 'no',
  // a dead server must not hang the open for mpv's default minute
  'network-timeout': '4',
  // ffmpeg's HTTP layer otherwise probes with `Range: bytes=0-` and reopens, so the server sees two viewers per open (V: lab Mac,
  // 2 GETs 0.1 s apart without this option); a live stream cannot seek anyway
  'stream-lavf-o': 'seekable=0',
};

class MediaKitBackend implements H264Backend {
  MediaKitBackend() {
    _player = Player(
      configuration: const PlayerConfiguration(
        muted: true,
        osc: false,
        libass: false,
        logLevel: MPVLogLevel.error,
        bufferSize: 2 * 1024 * 1024,
      ),
    );
    _controller = VideoController(_player);
    _wire();
  }

  late final Player _player;
  late final VideoController _controller;
  final _picture = StreamController<int>.broadcast();
  final _alive = StreamController<void>.broadcast();
  final _errors = StreamController<String>.broadcast();
  final _ended = StreamController<void>.broadcast();
  final _subs = <StreamSubscription<Object?>>[];

  void _wire() {
    final s = _player.stream;
    _subs.add(
      s.width.listen((w) {
        if (w != null && w > 0) _picture.add(w);
      }),
    );
    _subs.add(s.position.listen((_) => _alive.add(null)));
    _subs.add(s.error.listen(_errors.add));
    _subs.add(s.completed.listen((c) => c ? _ended.add(null) : null));
  }

  @override
  Future<void> open(Uri url, Map<String, String> headers) async {
    final np = _player.platform;
    if (np is NativePlayer) {
      for (final e in mpvOptions(macos: Platform.isMacOS).entries) {
        await np.setProperty(e.key, e.value);
      }
    }
    // media_kit sets mpv's http-header-fields from Media.httpHeaders when the file loads (V: media_kit 1.2.6
    // native/player/real.dart). The token travels in that in-process property only: not in the URL, not in argv.
    await _player.open(
      Media(url.toString(), httpHeaders: headers.isEmpty ? null : headers),
    );
  }

  @override
  Stream<int> get picture => _picture.stream;
  @override
  Stream<void> get alive => _alive.stream;
  @override
  Stream<String> get errors => _errors.stream;
  @override
  Stream<void> get ended => _ended.stream;

  @override
  Widget surface({required bool fill}) => Video(
    controller: _controller,
    controls: NoVideoControls,
    fit: fill ? BoxFit.cover : BoxFit.contain,
    // the model owns play/stop with the window state; the widget must not pause by itself or keep the display awake
    pauseUponEnteringBackgroundMode: false,
    wakelock: false,
    filterQuality: FilterQuality.low,
  );

  @override
  Future<void> dispose() async {
    for (final s in _subs) {
      await s.cancel();
    }
    for (final c in [_picture, _alive, _errors, _ended]) {
      await c.close();
    }
    await _player.dispose();
  }
}
