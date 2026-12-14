// Prototype player for the H.264 live video route (card h264proto). Separate project: nothing here is imported by ui/.
// Environment (so `open --env` works like ui/tools/measure.py): H264_URL (required), H264_TOKEN, H264_HWDEC (auto-safe |
// videotoolbox | no), H264_LOG (file that receives one JSON line per event), H264_QUIT_S (exit after N seconds), H264_SHOT_DIR (latency probe), H264_NOCLOCK (no Dart clock
// beside the picture: set for CPU measurements, the 25 Hz repaint of the clock costs CPU of its own).
import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:media_kit/media_kit.dart';
import 'package:media_kit_video/media_kit_video.dart';

final _env = Platform.environment;
IOSink? _log;

void log(String ev, [Map<String, Object?> extra = const {}]) {
  final line = jsonEncode({'ev': ev, 'ms': DateTime.now().millisecondsSinceEpoch, ...extra});
  _log?.writeln(line);
  debugPrint(line);
}

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  MediaKit.ensureInitialized();
  final path = _env['H264_LOG'];
  if (path != null) _log = File(path).openWrite(mode: FileMode.append);
  runApp(const _App());
}

class _App extends StatefulWidget {
  const _App();
  @override
  State<_App> createState() => _AppState();
}

class _AppState extends State<_App> {
  late final Player player = Player(configuration: const PlayerConfiguration(bufferSize: 2 * 1024 * 1024));
  late final VideoController controller = VideoController(player);
  final Stopwatch sw = Stopwatch();
  Timer? clock;

  @override
  void initState() {
    super.initState();
    unawaited(_start());
    // A Dart clock beside the picture: a screenshot shows the video's burned-in clock and this one, so the difference
    // (minus the host clock offset) is the glass-to-glass latency.
    if (_env['H264_NOCLOCK'] == null) clock = Timer.periodic(const Duration(milliseconds: 40), (_) => setState(() {}));
    final shots = _env['H264_SHOT_DIR']; // latency probe: save what mpv shows now, named by the Dart wall clock (ms)
    if (shots != null) {
      for (var i = 0; i < 5; i++) {
        Timer(Duration(seconds: 8 + 2 * i), () async {
          final ms = DateTime.now().millisecondsSinceEpoch;
          final b = await player.screenshot(format: 'image/png');
          if (b != null) File('$shots/shot_$ms.png').writeAsBytesSync(b);
        });
      }
    }
    final q = int.tryParse(_env['H264_QUIT_S'] ?? '');
    if (q != null) Timer(Duration(seconds: q), () => exit(0));
  }

  Future<void> _start() async {
    final np = player.platform as NativePlayer;
    await np.setProperty('hwdec', _env['H264_HWDEC'] ?? 'auto-safe');
    await np.setProperty('profile', 'low-latency');
    await np.setProperty('cache', 'no');
    await np.setProperty('untimed', 'yes'); // show frames as they arrive; the encoder already paces at 25 fps
    await np.setProperty('demuxer-lavf-probesize', '32768');
    await np.setProperty('demuxer-lavf-analyzeduration', '0.1');
    player.stream.width.listen((w) {
      if (w != null && w > 0) log('first-size', {'w': w, 'startupMs': sw.elapsedMilliseconds});
    });
    player.stream.error.listen((e) => log('error', {'msg': e}));
    sw.start();
    final tok = _env['H264_TOKEN'];
    await player.open(Media(_env['H264_URL']!, httpHeaders: tok == null ? null : {'Authorization': ['Bearer', tok].join(' ')}));
    log('opened', {'ms': sw.elapsedMilliseconds, 'hwdec': _env['H264_HWDEC'] ?? 'auto-safe'});
  }

  @override
  void dispose() {
    clock?.cancel();
    player.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final now = DateTime.now();
    final t = '${now.second.toString().padLeft(2, '0')}.${(now.millisecond ~/ 10).toString().padLeft(2, '0')}';
    return MaterialApp(
      home: Scaffold(
        backgroundColor: Colors.black,
        body: Row(children: [
          SizedBox(width: 586, height: 440, child: Video(controller: controller, controls: NoVideoControls)),
          Padding(
            padding: const EdgeInsets.all(12),
            child: Text(t, style: const TextStyle(fontSize: 64, color: Colors.white, fontFeatures: [FontFeature.tabularFigures()])),
          ),
        ]),
      ),
    );
  }
}
