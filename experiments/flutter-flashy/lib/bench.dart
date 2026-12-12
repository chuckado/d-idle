// Release-mode measurement: first-frame time and vault scroll frame timings, printed to stdout, then exit.
// Built only when --dart-define=BENCH=vault is passed.
import 'dart:async';
import 'dart:io';

import 'dart:ui' as ui;

import 'package:flutter/gestures.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';

import 'effects/budget.dart';
import 'main.dart';

void runBench(Stopwatch sinceMain) {
  final timings = <FrameTiming>[];
  var first = true;
  SchedulerBinding.instance.addPostFrameCallback((_) {
    if (first) {
      first = false;
      stdout.writeln(
        'BENCH first_frame_ms=${sinceMain.elapsedMilliseconds} epoch_ms=${DateTime.now().millisecondsSinceEpoch}',
      );
    }
  });
  if (Platform.environment['BENCH_IDLE'] == '1')
    return; // steady-state runs: stay up, measured from outside
  Future<void>.delayed(const Duration(seconds: 2), () async {
    ScrollableState? grid;
    void walk(Element e) {
      if (e is StatefulElement && e.state is ScrollableState)
        grid ??= e.state as ScrollableState;
      e.visitChildren(walk);
    }

    WidgetsBinding.instance.rootElement!.visitChildren(walk);
    final pos = grid!.position;
    SchedulerBinding.instance.addTimingsCallback(timings.addAll);
    final sw = Stopwatch()..start();
    // scripted scroll: 5 s linear down the 2000-cell grid (about 2.3 viewport heights per second)
    await pos.animateTo(
      pos.maxScrollExtent,
      duration: const Duration(seconds: 5),
      curve: Curves.linear,
    );
    await Future<void>.delayed(const Duration(milliseconds: 500));
    final secs = sw.elapsedMilliseconds / 1000;
    List<int> pct(List<int> v) {
      v.sort();
      return [
        v[v.length ~/ 2],
        v[(v.length * 0.95).floor()],
        v[(v.length * 0.99).floor()],
        v.last,
      ];
    }

    final build = pct([
      for (final t in timings) t.buildDuration.inMicroseconds,
    ]);
    final raster = pct([
      for (final t in timings) t.rasterDuration.inMicroseconds,
    ]);
    final total = pct([for (final t in timings) t.totalSpan.inMicroseconds]);
    // frame-to-frame interval (raster finish to raster finish, wall clock), the same quantity as the Slint notifier series
    final starts = [
      for (final t in timings)
        t.timestampInMicroseconds(ui.FramePhase.rasterFinish),
    ];
    final gaps = [
      for (var i = 1; i < starts.length; i++) starts[i] - starts[i - 1],
    ];
    final gp = pct(gaps);
    stdout.writeln('BENCH interval_us p50/p95/p99/max=${gp.join('/')}');
    final over = timings
        .where((t) => t.totalSpan.inMicroseconds > 16667)
        .length;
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
    final b =
        shotKey.currentContext!.findRenderObject() as RenderRepaintBoundary;
    final img = await b.toImage(
      pixelRatio: double.parse(Platform.environment['SHOT_RATIO'] ?? '1'),
    );
    final bytes = await img.toByteData(format: ui.ImageByteFormat.png);
    File(out).writeAsBytesSync(bytes!.buffer.asUint8List());
    stdout.writeln(
      'SHOT $out ${img.width}x${img.height} dpr=${ui.PlatformDispatcher.instance.views.first.devicePixelRatio}',
    );
    exit(0);
  });
}

/// BENCH=interact: hover over the tooltip cell of the Vault, shot with the tooltip, then shot after every window
/// resize (D2_RESIZE=1 makes the native window resize itself, see MainFlutterWindow.swift). Shots go to SHOT_DIR.
void runInteract(int tooltipIndex) {
  final dir = Platform.environment['SHOT_DIR'] ?? '.';
  final view = ui.PlatformDispatcher.instance.views.first;
  Future<void> shot(String name) async {
    final b =
        shotKey.currentContext!.findRenderObject() as RenderRepaintBoundary;
    final img = await b.toImage(pixelRatio: 1);
    final bytes = await img.toByteData(format: ui.ImageByteFormat.png);
    File('$dir/$name.png').writeAsBytesSync(bytes!.buffer.asUint8List());
    stdout.writeln(
      'SHOT $dir/$name.png ${img.width}x${img.height} dpr=${view.devicePixelRatio} physical=${view.physicalSize.width.round()}x${view.physicalSize.height.round()}',
    );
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
    GestureBinding.instance.handlePointerEvent(
      PointerAddedEvent(position: at, kind: PointerDeviceKind.mouse),
    );
    GestureBinding.instance.handlePointerEvent(
      PointerHoverEvent(position: at, kind: PointerDeviceKind.mouse),
    );
    await Future<void>.delayed(const Duration(milliseconds: 400));
    stdout.writeln('HOVER at $at shot after ${sw.elapsedMilliseconds} ms');
    await shot('hover-vault');
    GestureBinding.instance.handlePointerEvent(
      PointerRemovedEvent(position: at, kind: PointerDeviceKind.mouse),
    );
  });
  Timer? deb;
  final obs = _Metrics(() {
    deb?.cancel();
    final w = (view.physicalSize.width / view.devicePixelRatio).round(),
        h = (view.physicalSize.height / view.devicePixelRatio).round();
    stdout.writeln(
      'METRICS logical=${w}x$h at ${DateTime.now().millisecondsSinceEpoch}',
    );
    deb = Timer(
      const Duration(milliseconds: 500),
      () => shot('resize-${w}x$h'),
    );
  });
  WidgetsBinding.instance.addObserver(obs);
}

class _Metrics with WidgetsBindingObserver {
  _Metrics(this.cb);
  final void Function() cb;
  @override
  void didChangeMetrics() => cb();
}

// ---- BENCH=flashy: scripted phases on the real window, frame timings per phase (card flashy) ----
// BENCH=flashy-hold: hover the glow tooltip and keep the app "in use" (a synthetic poke every 2 s); CYCLE=1 also switches pages every 6 s
// and plays a level-up every 15 s. Prints "FRAMES n in 5 s, budget=<why>" every 5 s; measured from outside with ps/top.

Offset? _cellCentre(int index) {
  Offset? pos;
  void walk(Element e) {
    if (pos == null && e.widget.key == ValueKey('cell-$index')) {
      final b = e.renderObject as RenderBox;
      pos = b.localToGlobal(b.size.center(Offset.zero));
      return;
    }
    e.visitChildren(walk);
  }

  WidgetsBinding.instance.rootElement!.visitChildren(walk);
  return pos;
}

void _hover(Offset at) {
  GestureBinding.instance.handlePointerEvent(
    PointerAddedEvent(position: at, kind: PointerDeviceKind.mouse),
  );
  GestureBinding.instance.handlePointerEvent(
    PointerHoverEvent(position: at, kind: PointerDeviceKind.mouse),
  );
}

String _pct(List<int> v) {
  if (v.isEmpty) return 'n/a';
  v = [...v]..sort();
  return '${v[v.length ~/ 2]}/${v[(v.length * 0.95).floor()]}/${v[(v.length * 0.99).floor()]}/${v.last}';
}

BuildContext get _ctx => shellKey.currentContext!;

Future<void> runFlashyHold(int tooltipIndex) async {
  var frames = 0;
  SchedulerBinding.instance.addTimingsCallback((t) => frames += t.length);
  await Future<void>.delayed(
    const Duration(seconds: 2),
  ); // the first frame builds the shell
  shellKey.currentState!.goto(AppPage.vault);
  await Future<void>.delayed(const Duration(seconds: 1));
  final at = _cellCentre(tooltipIndex)!;
  _hover(at);
  final budget = BudgetScope.read(_ctx);
  stdout.writeln(
    'HOLD started os_reduce_motion=${budget.osReduced} reduced=${budget.reduced}',
  );
  final cycle = Platform.environment['CYCLE'] == '1';
  var n = 0;
  Timer.periodic(const Duration(seconds: 2), (_) {
    n++;
    if (Platform.environment['NOPOKE'] != '1')
      _hover(at + Offset(n.isEven ? 1 : 0, 0));
  });
  if (cycle) {
    var i = 0;
    Timer.periodic(const Duration(seconds: 6), (_) {
      i++;
      final p = [
        AppPage.live,
        AppPage.vault,
        AppPage.quests,
        AppPage.vault,
      ][i % 4];
      shellKey.currentState!.goto(p);
      if (p == AppPage.vault)
        Future<void>.delayed(
          const Duration(milliseconds: 600),
          () => _hover(_cellCentre(tooltipIndex)!),
        );
    });
    Timer.periodic(
      const Duration(seconds: 15),
      (_) => shellKey.currentState!.levelUp(),
    );
  }
  Timer.periodic(const Duration(seconds: 5), (_) {
    stdout.writeln(
      'FRAMES $frames in 5 s, budget=${budget.why} rss_mb=${ProcessInfo.currentRss ~/ (1 << 20)}',
    );
    frames = 0;
  });
}

Future<void> runFlashy(int tooltipIndex) async {
  final timings = <FrameTiming>[];
  SchedulerBinding.instance.addTimingsCallback(timings.addAll);
  await Future<void>.delayed(
    const Duration(seconds: 2),
  ); // the first frame builds the shell
  final budget = BudgetScope.read(_ctx);
  final shell = shellKey.currentState!;
  Offset at0() => _cellCentre(tooltipIndex)!;

  Future<void> phase(
    String name,
    Duration d,
    Future<void> Function() during,
  ) async {
    await Future<void>.delayed(const Duration(milliseconds: 400));
    timings.clear();
    final sw = Stopwatch()..start();
    await during();
    final left = d - sw.elapsed;
    if (left > Duration.zero) await Future<void>.delayed(left);
    await Future<void>.delayed(
      const Duration(milliseconds: 300),
    ); // the engine batches timings
    final secs = d.inMilliseconds / 1000;
    final total = [for (final t in timings) t.totalSpan.inMicroseconds];
    final build = [for (final t in timings) t.buildDuration.inMicroseconds];
    final raster = [for (final t in timings) t.rasterDuration.inMicroseconds];
    final over = total.where((x) => x > 16667).length;
    stdout.writeln(
      'FLASHY $name frames=${timings.length} fps=${(timings.length / secs).toStringAsFixed(1)} '
      'total_us p50/p95/p99/max=${_pct(total)} build_us=${_pct(build)} raster_us=${_pct(raster)} over16.7ms=$over budget=${budget.why} rss_mb=${ProcessInfo.currentRss ~/ (1 << 20)}',
    );
  }

  Future<void> keepAlive(Duration total, void Function(int) tick) async {
    final steps = total.inMilliseconds ~/ 100;
    for (var i = 0; i < steps; i++) {
      tick(i);
      await Future<void>.delayed(const Duration(milliseconds: 100));
    }
  }

  await Future<void>.delayed(const Duration(seconds: 2));
  shell.goto(AppPage.vault);
  await Future<void>.delayed(const Duration(seconds: 1));
  stdout.writeln(
    'FLASHY start os_reduce_motion=${budget.osReduced} reduced=${budget.reduced}',
  );
  _hover(at0());
  await phase('glow-tooltip', const Duration(seconds: 5), () async {
    await keepAlive(
      const Duration(seconds: 5),
      (i) =>
          i % 10 == 0 ? _hover(at0() + Offset(i % 20 == 0 ? 1 : 0, 0)) : null,
    );
  });
  await phase('glow+transitions', const Duration(seconds: 5), () async {
    // the hovered tooltip stays up while the pages slide: Vault -> Live -> Vault -> Quests -> Vault
    for (final p in [
      AppPage.live,
      AppPage.vault,
      AppPage.quests,
      AppPage.vault,
    ]) {
      shell.goto(p);
      await Future<void>.delayed(const Duration(milliseconds: 1100));
      if (p == AppPage.vault) _hover(at0());
    }
  });
  await phase('transitions-only', const Duration(seconds: 5), () async {
    shell.goto(AppPage.live);
    await Future<void>.delayed(const Duration(milliseconds: 400));
    for (final p in [
      AppPage.quests,
      AppPage.live,
      AppPage.quests,
      AppPage.live,
      AppPage.quests,
      AppPage.live,
    ]) {
      shell.goto(p);
      await Future<void>.delayed(const Duration(milliseconds: 750));
    }
  });
  await phase('levelup-burst', const Duration(milliseconds: 3000), () async {
    unawaited(shell.levelUp());
  });
  // idle: back on the Vault with the tooltip up, no input for 6 s, then count what the next 5 s cost
  shell.goto(AppPage.vault);
  await Future<void>.delayed(const Duration(milliseconds: 800));
  _hover(at0());
  await Future<void>.delayed(const Duration(milliseconds: 6500));
  stdout.writeln('FLASHY idle reached: budget=${budget.why}');
  await phase('idle-static-5s', const Duration(seconds: 5), () async {});
  _hover(at0());
  budget.manualReduced = true;
  await phase('reduced-effects-hover-5s', const Duration(seconds: 5), () async {
    await keepAlive(
      const Duration(seconds: 5),
      (i) =>
          i % 10 == 0 ? _hover(at0() + Offset(i % 20 == 0 ? 1 : 0, 0)) : null,
    );
  });
  stdout.writeln('FLASHY done rss_mb=${ProcessInfo.currentRss ~/ (1 << 20)}');
  exit(0);
}

void unawaited(Future<void> f) {}

/// BENCH=flashy-frames: PNG frames of the real window into SHOT_DIR: glow-NN (rare tooltip, one pulse), slide-NN (Vault to Live),
/// slide2-NN (Live to Quests), level-NN (burst). Capture is back to back, so the spacing is the capture time, written to frames.txt.
Future<void> runFrames(int tooltipIndex) async {
  final dir = Platform.environment['SHOT_DIR'] ?? '.';
  final log = StringBuffer();
  Future<void> shot(String name) async {
    final b =
        shotKey.currentContext!.findRenderObject() as RenderRepaintBoundary;
    final img = await b.toImage(pixelRatio: 1);
    final bytes = await img.toByteData(format: ui.ImageByteFormat.png);
    File('$dir/$name.png').writeAsBytesSync(bytes!.buffer.asUint8List());
    log.writeln('$name ${DateTime.now().millisecondsSinceEpoch}');
  }

  await Future<void>.delayed(const Duration(seconds: 2));
  final shell = shellKey.currentState!;
  shell.goto(AppPage.vault);
  await Future<void>.delayed(const Duration(seconds: 1));
  final at = _cellCentre(tooltipIndex)!;
  _hover(at);
  await Future<void>.delayed(const Duration(milliseconds: 500));
  for (var i = 0; i < 20; i++) {
    await shot('glow-${i.toString().padLeft(2, '0')}');
    await Future<void>.delayed(const Duration(milliseconds: 190));
    if (i % 5 == 4) _hover(at + Offset(i % 10 == 4 ? 1 : 0, 0));
  }
  _hover(at);
  shell.goto(AppPage.live);
  for (var i = 0; i < 14; i++) {
    await shot('slide-${i.toString().padLeft(2, '0')}');
  }
  await Future<void>.delayed(const Duration(milliseconds: 600));
  shell.goto(AppPage.quests);
  for (var i = 0; i < 14; i++) {
    await shot('slide2-${i.toString().padLeft(2, '0')}');
  }
  await Future<void>.delayed(const Duration(milliseconds: 600));
  shell.goto(AppPage.live);
  await Future<void>.delayed(const Duration(milliseconds: 800));
  unawaited(shell.levelUp());
  for (var i = 0; i < 30; i++) {
    await shot('level-${i.toString().padLeft(2, '0')}');
    await Future<void>.delayed(const Duration(milliseconds: 40));
  }
  File('$dir/frames.txt').writeAsStringSync(log.toString());
  stdout.writeln('FRAMES-DONE');
  exit(0);
}
