// Release-mode measurement: first-frame time and vault scroll frame timings, printed to stdout, then exit.
// Built only when --dart-define=BENCH=vault is passed.
import 'dart:async';
import 'dart:io';

import 'dart:ui' as ui;

import 'package:flutter/gestures.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';

void runBench(Stopwatch sinceMain) {
  final timings = <FrameTiming>[];
  var first = true;
  SchedulerBinding.instance.addPostFrameCallback((_) {
    if (first) {
      first = false;
      stdout.writeln('BENCH first_frame_ms=${sinceMain.elapsedMilliseconds} epoch_ms=${DateTime.now().millisecondsSinceEpoch}');
    }
  });
  if (Platform.environment['BENCH_IDLE'] == '1') return; // steady-state runs: stay up, measured from outside
  Future<void>.delayed(const Duration(seconds: 2), () async {
    ScrollableState? grid;
    void walk(Element e) {
      if (e is StatefulElement && e.state is ScrollableState) grid ??= e.state as ScrollableState;
      e.visitChildren(walk);
    }

    WidgetsBinding.instance.rootElement!.visitChildren(walk);
    final pos = grid!.position;
    SchedulerBinding.instance.addTimingsCallback(timings.addAll);
    final sw = Stopwatch()..start();
    // scripted scroll: 5 s linear down the 2000-cell grid (about 2.3 viewport heights per second)
    await pos.animateTo(pos.maxScrollExtent, duration: const Duration(seconds: 5), curve: Curves.linear);
    await Future<void>.delayed(const Duration(milliseconds: 500));
    final secs = sw.elapsedMilliseconds / 1000;
    List<int> pct(List<int> v) {
      v.sort();
      return [v[v.length ~/ 2], v[(v.length * 0.95).floor()], v[(v.length * 0.99).floor()], v.last];
    }

    final build = pct([for (final t in timings) t.buildDuration.inMicroseconds]);
    final raster = pct([for (final t in timings) t.rasterDuration.inMicroseconds]);
    final total = pct([for (final t in timings) t.totalSpan.inMicroseconds]);
    // frame-to-frame interval (raster finish to raster finish, wall clock), the same quantity as the Slint notifier series
    final starts = [for (final t in timings) t.timestampInMicroseconds(ui.FramePhase.rasterFinish)];
    final gaps = [for (var i = 1; i < starts.length; i++) starts[i] - starts[i - 1]];
    final gp = pct(gaps);
    stdout.writeln('BENCH interval_us p50/p95/p99/max=${gp.join('/')}');
    final over = timings.where((t) => t.totalSpan.inMicroseconds > 16667).length;
    stdout.writeln(
      'BENCH scroll frames=${timings.length} fps=${(timings.length / secs).toStringAsFixed(1)} '
      'build_us p50/p95/p99/max=${build.join('/')} raster_us p50/p95/p99/max=${raster.join('/')} total_us p50/p95/p99/max=${total.join('/')} over16.7ms=$over rss_mb=${ProcessInfo.currentRss ~/ (1 << 20)}',
    );
    exit(0);
  });
}

/// Captures the real window's layer tree (release engine, Impeller) to a PNG: BENCH=shot-live|shot-vault|shot-quests.
final shotKey = GlobalKey();

void runShot(String out) {
  Future<void>.delayed(const Duration(seconds: 3), () async {
    final b = shotKey.currentContext!.findRenderObject() as RenderRepaintBoundary;
    final img = await b.toImage(pixelRatio: double.parse(Platform.environment['SHOT_RATIO'] ?? '1'));
    final bytes = await img.toByteData(format: ui.ImageByteFormat.png);
    File(out).writeAsBytesSync(bytes!.buffer.asUint8List());
    stdout.writeln('SHOT $out ${img.width}x${img.height} dpr=${ui.PlatformDispatcher.instance.views.first.devicePixelRatio}');
    exit(0);
  });
}


/// BENCH=interact: hover over the tooltip cell of the Vault, shot with the tooltip, then shot after every window
/// resize (D2_RESIZE=1 makes the native window resize itself, see MainFlutterWindow.swift). Shots go to SHOT_DIR.
void runInteract(int tooltipIndex) {
  final dir = Platform.environment['SHOT_DIR'] ?? '.';
  final view = ui.PlatformDispatcher.instance.views.first;
  Future<void> shot(String name) async {
    final b = shotKey.currentContext!.findRenderObject() as RenderRepaintBoundary;
    final img = await b.toImage(pixelRatio: 1);
    final bytes = await img.toByteData(format: ui.ImageByteFormat.png);
    File('$dir/$name.png').writeAsBytesSync(bytes!.buffer.asUint8List());
    stdout.writeln('SHOT $dir/$name.png ${img.width}x${img.height} dpr=${view.devicePixelRatio} physical=${view.physicalSize.width.round()}x${view.physicalSize.height.round()}');
  }

  Future<void>.delayed(const Duration(seconds: 2), () async {
    // centre of the same cell the golden test hovers (ValueKey 'cell-<tooltipIndex>')
    Offset? pos;
    void walk(Element e) {
      if (pos == null && e.widget.key == ValueKey('cell-$tooltipIndex')) {
        final b = e.renderObject as RenderBox;
        pos = b.localToGlobal(b.size.center(Offset.zero));
        return;
      }
      e.visitChildren(walk);
    }

    WidgetsBinding.instance.rootElement!.visitChildren(walk);
    final at = pos!;
    final sw = Stopwatch()..start();
    GestureBinding.instance.handlePointerEvent(PointerAddedEvent(position: at, kind: PointerDeviceKind.mouse));
    GestureBinding.instance.handlePointerEvent(PointerHoverEvent(position: at, kind: PointerDeviceKind.mouse));
    await Future<void>.delayed(const Duration(milliseconds: 400));
    stdout.writeln('HOVER at $at shot after ${sw.elapsedMilliseconds} ms');
    await shot('hover-vault');
    GestureBinding.instance.handlePointerEvent(PointerRemovedEvent(position: at, kind: PointerDeviceKind.mouse));
  });
  Timer? deb;
  final obs = _Metrics(() {
    deb?.cancel();
    final w = (view.physicalSize.width / view.devicePixelRatio).round(), h = (view.physicalSize.height / view.devicePixelRatio).round();
    stdout.writeln('METRICS logical=${w}x$h at ${DateTime.now().millisecondsSinceEpoch}');
    deb = Timer(const Duration(milliseconds: 500), () => shot('resize-${w}x$h'));
  });
  WidgetsBinding.instance.addObserver(obs);
}

class _Metrics with WidgetsBindingObserver {
  _Metrics(this.cb);
  final void Function() cb;
  @override
  void didChangeMetrics() => cb();
}
