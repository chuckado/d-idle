// IDEA 3: the live game feed. The web UI shows GET /stream (multipart/x-mixed-replace MJPEG, `?fps=N` 1..30, internal/watch/video.go) in an <img>.
// Flutter has no widget for that, so this reads the stream with dart:io, splits the parts, decodes each JPEG in the engine and paints the
// newest decoded frame. No engine change is needed for MJPEG; the lossless /stream.pfeed (palfeed) would need its own decoder (not built).
import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' as ui;

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';

import 'theme.dart';

class FeedStats {
  int parts = 0, decoded = 0, dropped = 0, bytes = 0;
  double get mb => bytes / 1048576;
}

class MjpegFeed {
  MjpegFeed(this.url, {this.fps = 30, this.decodeWidth});
  final String url;
  final int fps;
  final int? decodeWidth; // decode at about the size it is shown at (JPEG scaled decode is cheaper than full size)
  final frame = ValueNotifier<ui.Image?>(null);
  final stats = FeedStats();
  HttpClient? _http;
  bool _run = false, _busy = false;

  Future<void> start() async {
    if (_run) return;
    _run = true;
    while (_run) {
      try {
        _http = HttpClient()..connectionTimeout = const Duration(seconds: 3);
        final rq = await _http!.getUrl(Uri.parse('$url/stream?fps=$fps'));
        final rs = await rq.close();
        _len = 0;
        _need = -1;
        await for (final chunk in rs) {
          if (!_run) break;
          stats.bytes += chunk.length;
          _push(chunk);
        }
      } catch (_) {}
      _http?.close(force: true);
      if (_run) await Future<void>.delayed(const Duration(seconds: 1));
    }
  }

  // One growing buffer: bytes are copied in once, a frame is handed on as a view (no per-chunk concatenation), the tail moves to the front.
  Uint8List _buf = Uint8List(1 << 18);
  int _len = 0, _need = -1, _start = 0;
  static final _cl = RegExp(r'Content-Length:\s*(\d+)', caseSensitive: false);

  void _push(List<int> chunk) {
    if (_len + chunk.length > _buf.length) {
      final nb = Uint8List((_len + chunk.length) * 2)..setRange(0, _len, _buf);
      _buf = nb;
    }
    _buf.setRange(_len, _len + chunk.length, chunk);
    _len += chunk.length;
    var at = 0;
    while (true) {
      if (_need < 0) {
        final h = _headerEnd(at);
        if (h < 0) break;
        final m = _cl.firstMatch(latin1.decode(_buf.sublist(at, h)));
        if (m == null) {
          at = h + 4;
          continue;
        }
        _need = int.parse(m.group(1)!);
        _start = h + 4;
      }
      if (_len < _start + _need) break;
      _frame(Uint8List.sublistView(_buf, _start, _start + _need));
      at = _start + _need;
      _need = -1;
    }
    if (at > 0) {
      _buf.setRange(0, _len - at, _buf, at);
      _len -= at;
      if (_need >= 0) _start -= at;
    }
  }

  int _headerEnd(int from) {
    for (var i = from; i + 3 < _len; i++) {
      if (_buf[i] == 13 && _buf[i + 1] == 10 && _buf[i + 2] == 13 && _buf[i + 3] == 10) return i;
    }
    return -1;
  }

  void _frame(Uint8List jpeg) {
    stats.parts++;
    if (_busy) {
      stats.dropped++; // newest wins: a frame that arrives while one is decoding is skipped
      return;
    }
    _busy = true;
    if (Platform.environment['FEED_DECODE'] == '0') {
      _busy = false;
      return; // test aid: parse and copy only, to price the decode separately
    }
    unawaited(_decode(jpeg));
  }

  Future<void> _decode(Uint8List jpeg) async {
    try {
      final buf = await ui.ImmutableBuffer.fromUint8List(jpeg);
      final desc = await ui.ImageDescriptor.encoded(buf);
      final codec = await desc.instantiateCodec(targetWidth: decodeWidth);
      final img = (await codec.getNextFrame()).image;
      // only now: the engine decodes on its own thread and still reads the descriptor and the buffer until the frame is out
      // (disposing them earlier segfaulted the release app: a native crash, not a Dart exception)
      codec.dispose();
      desc.dispose();
      buf.dispose();
      stats.decoded++;
      final old = frame.value;
      frame.value = img;
      old?.dispose();
    } catch (_) {
      stats.dropped++;
    } finally {
      _busy = false;
    }
  }

  void stop() {
    _run = false;
    _http?.close(force: true);
    frame.value?.dispose();
    frame.value = null;
  }
}

class FeedView extends StatelessWidget {
  const FeedView({super.key, required this.feed, this.hud = true});
  final MjpegFeed feed;
  final bool hud;
  @override
  Widget build(BuildContext context) {
    return ClipRect(
      child: Stack(fit: StackFit.expand, children: [
        ValueListenableBuilder<ui.Image?>(
          valueListenable: feed.frame,
          builder: (_, img, _) => RepaintBoundary(child: CustomPaint(painter: _FramePainter(img))),
        ),
        if (hud)
          Positioned(
            left: 8,
            bottom: 8,
            child: _Hud(feed),
          ),
      ]),
    );
  }
}

class _FramePainter extends CustomPainter {
  _FramePainter(this.img);
  final ui.Image? img;
  @override
  void paint(Canvas c, Size s) {
    c.drawRect(Offset.zero & s, Paint()..color = const Color(0xFF000000));
    final i = img;
    if (i == null) return;
    final src = Rect.fromLTWH(0, 0, i.width.toDouble(), i.height.toDouble());
    final k = (s.width / src.width) < (s.height / src.height) ? s.width / src.width : s.height / src.height;
    final dst = Rect.fromCenter(center: s.center(Offset.zero), width: src.width * k, height: src.height * k);
    c.drawImageRect(i, src, dst, Paint()..filterQuality = FilterQuality.medium);
  }

  @override
  bool shouldRepaint(_FramePainter o) => o.img != img;
}

/// Frames per second as the app sees them: received parts, decoded frames, MB/s over the last second.
class _Hud extends StatefulWidget {
  const _Hud(this.feed);
  final MjpegFeed feed;
  @override
  State<_Hud> createState() => _HudState();
}

class _HudState extends State<_Hud> {
  Timer? _t;
  String s = '';
  int _p = 0, _d = 0, _b = 0;
  @override
  void initState() {
    super.initState();
    _t = Timer.periodic(const Duration(seconds: 1), (_) {
      final st = widget.feed.stats;
      setState(() => s = 'feed ${st.parts - _p} parts/s  ${st.decoded - _d} decoded/s  ${((st.bytes - _b) / 1048576).toStringAsFixed(1)} MB/s  dropped ${st.dropped}');
      _p = st.parts;
      _d = st.decoded;
      _b = st.bytes;
    });
  }

  @override
  void dispose() {
    _t?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => Container(
        padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 3),
        color: const Color(0xAA000000),
        child: Text(s, style: ts(11, color: text)),
      );
}
