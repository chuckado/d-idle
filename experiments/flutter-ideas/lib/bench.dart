// Measurement helpers: frame timings (build + raster per frame, like the flashy spike) and the app's own screenshot (RepaintBoundary).
import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/rendering.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';

final shotKey = GlobalKey();

class FrameStats {
  final List<double> _ms = [];
  void start() {
    SchedulerBinding.instance.addTimingsCallback((ts) {
      for (final t in ts) {
        _ms.add(t.totalSpan.inMicroseconds / 1000);
      }
    });
  }

  /// One line per call: frames since the last call, p50/p95/p99/max of build+raster and how many frames took over 16.7 ms.
  String take(String label, double seconds) {
    final v = [..._ms]..sort();
    _ms.clear();
    if (v.isEmpty) return 'FRAMES $label n=0 over16=0';
    double p(double q) => v[((v.length - 1) * q).round()];
    final over = v.where((x) => x > 16.7).length;
    return 'FRAMES $label n=${v.length} fps=${(v.length / seconds).toStringAsFixed(1)} p50=${p(.5).toStringAsFixed(1)} p95=${p(.95).toStringAsFixed(1)} p99=${p(.99).toStringAsFixed(1)} max=${v.last.toStringAsFixed(1)} over16=$over';
  }
}

Future<void> shot(String path) async {
  final b = shotKey.currentContext!.findRenderObject() as RenderRepaintBoundary;
  final img = await b.toImage(pixelRatio: 1);
  final d = await img.toByteData(format: ui.ImageByteFormat.png);
  File(path).writeAsBytesSync(d!.buffer.asUint8List());
  stdout.writeln('SHOT $path ${img.width}x${img.height}');
}
