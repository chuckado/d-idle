// Probe runner (card tripprobe). Env: PROBE_OUT (output dir, required), PROBE_MODE=glow|scale, PROBE_BUDGET=on|off.
//  glow:  ACTIVE_S of synthetic input (noteInput every 100 ms), then IDLE_S of none; logs frame timings per phase and the
//         wall time of every glowActive flip. "off" = glowIdleAfter of a day and 60 fps cap (no budget).
//  scale: waits for the runner's D2_RESIZE=1 steps and at each size captures the window at pixel ratios 1, 1.5, 2 and native,
//         and logs the pixel run across the 1 px sidebar divider.
// Wall times are epoch ms so an outside CPU sampler can be aligned with the phases.
import 'dart:convert';
import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/rendering.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../effects/budget.dart';
import '../panels/shell.dart';
import '../theme/tokens.dart';
import 'probe_app.dart';

const activeS = 20, idleS = 15;
final _key = GlobalKey();
int _now() => DateTime.now().millisecondsSinceEpoch;

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final out = Platform.environment['PROBE_OUT'] ?? '';
  if (out.isEmpty) {
    stderr.writeln('PROBE_OUT required');
    exit(2);
  }
  Directory(out).createSync(recursive: true);
  final mode = envOr('PROBE_MODE', 'glow');
  final off = envOr('PROBE_BUDGET', 'on') == 'off';
  final tokens = Tokens.parse(
    await rootBundle.loadString('assets/tokens.json'),
  );
  final budget = EffectsBudget(
    policy: off
        ? const EffectsPolicy(glowIdleAfter: Duration(days: 1), maxGlowFps: 60)
        : const EffectsPolicy(),
  );
  runApp(
    RepaintBoundary(
      key: _key,
      child: ProbeApp(tokens: tokens, budget: budget),
    ),
  );
  if (mode == 'glow') {
    await _glow(budget, out, off);
  } else {
    await _scale(out);
  }
  exit(0);
}

Future<void> _glow(EffectsBudget b, String out, bool off) async {
  var phase = 'warm';
  final frames = <List<Object>>[]; // phase, build us, raster us, total us
  SchedulerBinding.instance.addTimingsCallback((l) {
    for (final t in l) {
      frames.add([
        phase,
        t.buildDuration.inMicroseconds,
        t.rasterDuration.inMicroseconds,
        t.totalSpan.inMicroseconds,
      ]);
    }
  });
  final flips = <List<Object>>[];
  var last = b.glowActive;
  final poll = Stream<void>.periodic(const Duration(milliseconds: 50))
      .listen((_) {
        if (b.glowActive != last) {
          last = b.glowActive;
          flips.add([_now(), last, phase]);
        }
      });
  await Future<void>.delayed(
    const Duration(seconds: 4),
  ); // window creation and resize
  final marks = <String, int>{};
  phase = 'active';
  marks['active_start'] = _now();
  final until = DateTime.now().add(const Duration(seconds: activeS));
  while (DateTime.now().isBefore(until)) {
    b.noteInput();
    await Future<void>.delayed(const Duration(milliseconds: 100));
  }
  phase = 'idle';
  marks['idle_start'] = _now();
  await Future<void>.delayed(const Duration(seconds: idleS));
  marks['end'] = _now();
  await poll.cancel();
  final size = ui.PlatformDispatcher.instance.views.first;
  File('$out/glow_${off ? 'off' : 'on'}.json').writeAsStringSync(
    jsonEncode({
      'budget': off ? 'off' : 'on',
      'marks': marks,
      'flips': flips,
      'frames': frames,
      'dpr': size.devicePixelRatio,
      'physical': [size.physicalSize.width, size.physicalSize.height],
    }),
  );
}

// Pixel run (hex RGB) across the divider at logical x = sidebar width, on a row inside the empty content area.
Future<Map<String, Object>> _capture(double ratio, String? png) async {
  final b = _key.currentContext!.findRenderObject() as RenderRepaintBoundary;
  final img = await b.toImage(pixelRatio: ratio);
  final raw = (await img.toByteData(format: ui.ImageByteFormat.rawRgba))!;
  final logicalW = b.size.width;
  final sbw = logicalW < collapseBelow ? sidebarRail : sidebarWide;
  final y = (img.height * 0.75).floor();
  final x0 = (sbw * ratio).floor() - 2;
  final run = <String>[];
  for (var x = x0; x < x0 + 6; x++) {
    final o = (y * img.width + x) * 4;
    run.add(
      [
        for (var k = 0; k < 3; k++)
          raw.getUint8(o + k).toRadixString(16).padLeft(2, '0'),
      ].join(),
    );
  }
  if (png != null) {
    final p = await img.toByteData(format: ui.ImageByteFormat.png);
    File(png).writeAsBytesSync(p!.buffer.asUint8List());
  }
  return {
    'ratio': ratio,
    'img': [img.width, img.height],
    'divider_x0': x0,
    'run': run,
  };
}

Future<void> _scale(String out) async {
  final res = <Map<String, Object>>[];
  final view = ui.PlatformDispatcher.instance.views.first;
  for (final at in [3, 5, 6.5, 8.2]) {
    // seconds after start: initial 1280x800, then D2_RESIZE steps
    await Future<void>.delayed(
      Duration(milliseconds: (at * 1000).round()) -
          Duration(milliseconds: _sinceStart()),
    );
    final b = _key.currentContext!.findRenderObject() as RenderRepaintBoundary;
    final w = b.size.width.round(), h = b.size.height.round();
    final entry = <String, Object>{
      'logical': [w, h],
      'native_dpr': view.devicePixelRatio,
      'captures': [],
    };
    for (final r in [1.0, 1.5, 2.0, view.devicePixelRatio]) {
      (entry['captures'] as List).add(
        await _capture(r, r == 2.0 ? '$out/win_${w}x${h}_2x.png' : null),
      );
    }
    res.add(entry);
  }
  File('$out/scale.json').writeAsStringSync(jsonEncode(res));
}

final _t0 = DateTime.now();
int _sinceStart() => DateTime.now().difference(_t0).inMilliseconds;
