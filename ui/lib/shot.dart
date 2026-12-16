// In-app screenshot: the window's own render tree to a PNG (no screen capture, so nothing else on the desktop is read).
import 'dart:io';
import 'dart:ui' as ui;

import 'package:flutter/rendering.dart';
import 'package:flutter/widgets.dart';

import 'state/live_model.dart';

final shotKey = GlobalKey();

/// SHOT_DELAY_MS as a non-negative duration; unset or unparsable is zero.
Duration shotDelay(Map<String, String> env) {
  final ms = int.tryParse(env['SHOT_DELAY_MS'] ?? '') ?? 0;
  return Duration(milliseconds: ms < 0 ? 0 : ms);
}

/// True for the placeholder a section shows while its first load runs ("Loading builds...", "Loading the vault...").
bool isLoadingText(String s) => s.startsWith('Loading');

/// How long [shoot] waits for the section's "Loading ..." placeholders to go before it shoots anyway.
const shotLoadTimeout = Duration(seconds: 15);

bool _anyLoading(BuildContext root) {
  var found = false;
  void visit(Element e) {
    if (found) return;
    final w = e.widget;
    if (w is Text && isLoadingText(w.data ?? w.textSpan?.toPlainText() ?? '')) {
      found = true;
      return;
    }
    e.visitChildren(visit);
  }

  (root as Element).visitChildren(visit);
  return found;
}

/// Waits SHOT_DELAY_MS, then until no "Loading ..." text is on screen (bounded by [shotLoadTimeout]; on a timeout it prints
/// that and shoots anyway). Without it a section that loads from initState (Builds: four sequential GETs) is shot half empty.
Future<void> settleForShot({
  Map<String, String>? env,
  Duration timeout = shotLoadTimeout,
  bool Function(BuildContext)? loading,
  bool frames = true,
}) async {
  final d = shotDelay(env ?? Platform.environment);
  if (d > Duration.zero) await Future<void>.delayed(d);
  final isLoading = loading ?? _anyLoading;
  const step = Duration(milliseconds: 100);
  var left = timeout.inMilliseconds ~/ step.inMilliseconds;
  // Three clean polls in a row: the first frames of a freshly opened section can lack the placeholder.
  var clean = 0;
  while (shotKey.currentContext != null && clean < 3) {
    clean = isLoading(shotKey.currentContext!) ? 0 : clean + 1;
    if (clean >= 3) break;
    if (left-- <= 0) {
      stdout.writeln(
        'SHOT timed out waiting for "Loading..." to go; shooting anyway',
      );
      break;
    }
    await Future<void>.delayed(step);
  }
  if (!frames) return;
  await WidgetsBinding.instance.endOfFrame;
  await WidgetsBinding.instance.endOfFrame;
}

/// [settle] false shoots at once (SHOT_FORCE_MS: the banners of a failed connection).
Future<void> shoot(String path, {bool settle = true}) async {
  // The macOS window is created tiny and resized by the runner shortly after start: wait for a real size.
  for (var i = 0; i < 100; i++) {
    final s = (shotKey.currentContext?.findRenderObject() as RenderBox?)?.size;
    if (s != null && s.width >= 400 && s.height >= 300) break;
    await Future<void>.delayed(const Duration(milliseconds: 100));
  }
  if (settle) await settleForShot();
  final b = shotKey.currentContext!.findRenderObject() as RenderRepaintBoundary;
  final img = await b.toImage(
    pixelRatio: ui.PlatformDispatcher.instance.views.first.devicePixelRatio,
  );
  final data = await img.toByteData(format: ui.ImageByteFormat.png);
  await File(path).writeAsBytes(data!.buffer.asUint8List());
  stdout.writeln('SHOT $path ${img.width}x${img.height}');
}

/// Waits for the first hero, lets two frames paint, shoots and quits.
void shootWhenReady(LiveModel m, String path) {
  void check() async {
    if (m.hero == null) return;
    m.removeListener(check);
    await WidgetsBinding.instance.endOfFrame;
    await WidgetsBinding.instance.endOfFrame;
    await shoot(path); // honours SHOT_DELAY_MS and the Loading wait
    exit(0);
  }

  m.addListener(check);
}
