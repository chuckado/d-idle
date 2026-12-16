// d.idle native window: the shell (Live, Vault, Quests, Settings) over one shared client and one SSE connection.
// Env: DIDLE_UI_ADDR (base URL, default the watch port), DIDLE_UI_TOKEN (access token, never argv; D2_API and D2_TOKEN
// still work with a deprecation note), SHOT_OUT (write one PNG of the window once the Live view has data, then exit: the
// in-app screenshot harness), DIDLE_INITIAL_SECTION (open this section first: live, vault, quests, alerts, journal, settings;
// also --dart-define; unknown gives live and a stderr line), D2_VIEW=vault and D2_BENCH=vault (measurement windows of the Vault grid alone).
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter/scheduler.dart';
import 'package:flutter/widgets.dart';

import 'app.dart';
import 'data/client.dart';
import 'data/connection.dart';
import 'data/token.dart';
import 'live/live_main.dart' show shootLive;
import 'panels/licenses.dart' show registerAppLicenses;
import 'panels/shell.dart' show parseInitialSection;
import 'panels/vault.dart';
import 'shot.dart';
import 'state/media_kit_backend.dart';
import 'state/video_source.dart' show H264Backend;
import 'theme/tokens.dart';

Future<void> main(List<String> args) async {
  final about = AboutInfo.load();
  if (args.contains('--version')) {
    stdout.writeln(about.line);
    exit(0);
  }
  WidgetsFlutterBinding.ensureInitialized();
  registerAppLicenses();
  final env = Platform.environment;
  final tokens = Tokens.parse(
    await rootBundle.loadString('assets/tokens.json'),
  );
  final cenv = ClientEnv.withLegacy(env, note: (m) => stderr.writeln(m));
  stderr.writeln(
    '${about.line}: watch API ${cenv.addr}, token ${cenv.token().isEmpty ? "not set" : "set"}',
  );
  final out = env['SHOT_OUT'];
  if (env['D2_BENCH'] == 'vault') {
    runVaultBench(tokens);
    return;
  }
  if (env['D2_VIEW'] == 'vault') {
    final vm = VaultModel(
      ApiClient(
        cenv.addr,
        tokenSource: cenv.token,
        addrSource: cenv.addrSource,
        verifyBase: cenv.verifyBase,
      ),
      initialCursor: int.tryParse(env['D2_HOVER'] ?? ''),
    );
    runApp(
      RepaintBoundary(
        key: shotKey,
        child: VaultApp(tokens: tokens, model: vm),
      ),
    );
    if (out != null && out.isNotEmpty) shootVaultWhenReady(vm, out);
    vm.run();
    return;
  }
  // H.264 video: if the player library cannot be set up, the Live video stays on MJPEG (no backend = no negotiation).
  H264Backend Function()? h264;
  try {
    initVideoPlayer();
    h264 = MediaKitBackend.new;
  } catch (e) {
    stderr.writeln(
      'video: H.264 player unavailable (${e.runtimeType}); using MJPEG',
    );
  }
  final sv = Services.fromEnv(
    cenv,
    questsReferer: env['D2_QUESTS_REF'] ?? '',
    h264Backend: h264,
  )..aboutLine = AboutInfo.load().line;
  runApp(
    RepaintBoundary(
      key: shotKey,
      child: DidleApp(
        tokens: tokens,
        services: sv,
        initialSection: parseInitialSection(
          env['DIDLE_INITIAL_SECTION'] ??
              const String.fromEnvironment('DIDLE_INITIAL_SECTION'),
          log: (m) => stderr.writeln(m),
        ),
      ),
    ),
  );
  // SHOT_FORCE_MS: shoot after that many ms whatever the data (the connection-failed banners have no hero to wait for)
  final force = int.tryParse(env['SHOT_FORCE_MS'] ?? '');
  if (out != null && out.isNotEmpty && force != null) {
    Future<void>.delayed(Duration(milliseconds: force), () async {
      await shoot(out, settle: false);
      exit(0);
    });
  } else if (out != null && out.isNotEmpty) {
    shootLive(sv.liveVm, out);
  }
  sv.start();
}

/// Vault shot: waits for the items, then for the tooltip of the cursor cell (400 ms delay plus the item fetch), shoots, quits.
void shootVaultWhenReady(VaultModel m, String path) {
  void check() async {
    if (m.state != VaultState.ok && m.state != VaultState.empty) return;
    m.removeListener(check);
    await Future<void>.delayed(
      Duration(milliseconds: m.initialCursor == null ? 800 : 1500),
    );
    await WidgetsBinding.instance.endOfFrame;
    await shoot(path);
    exit(0);
  }

  m.addListener(check);
}

/// Scroll bench (card fwvault): 2000 synthetic cells, the grid scrolled top to bottom and back for 8 s, build plus raster of
/// every frame measured with FrameTiming. Prints one BENCH line and quits. Never talks to the API.
void runVaultBench(Tokens tokens) {
  const q = ['normal', 'magic', 'rare', 'set', 'unique', 'low', 'superior'];
  final m = VaultModel(null)
    ..seed([
      for (var i = 0; i < 2000; i++)
        VaultItem({
          'id': 'b$i',
          'name': 'Item $i',
          'quality': q[i % q.length],
          'ilvl': i % 80,
        }),
    ]);
  final sc = ScrollController();
  final times = <double>[];
  SchedulerBinding.instance.addTimingsCallback((ts) {
    for (final t in ts) {
      times.add(t.totalSpan.inMicroseconds / 1000);
    }
  });
  runApp(VaultApp(tokens: tokens, model: m, scroll: sc));
  Future<void>(() async {
    await Future<void>.delayed(const Duration(seconds: 2));
    times.clear();
    final sw = Stopwatch()..start();
    while (sw.elapsedMilliseconds < 8000) {
      final p = sc.position;
      final phase = (sw.elapsedMilliseconds % 4000) / 4000;
      final f = phase < 0.5 ? phase * 2 : 2 - phase * 2;
      sc.jumpTo(f * p.maxScrollExtent);
      await WidgetsBinding.instance.endOfFrame;
    }
    final v = [...times]..sort();
    double pct(double p) => v[((v.length - 1) * p).round()];
    final over = v.where((x) => x > 16.7).length;
    stdout.writeln(
      'BENCH vault cells=2000 frames=${v.length} p50=${pct(0.5).toStringAsFixed(1)}ms '
      'p95=${pct(0.95).toStringAsFixed(1)}ms p99=${pct(0.99).toStringAsFixed(1)}ms max=${v.last.toStringAsFixed(1)}ms over16.7=$over',
    );
    exit(0);
  });
}
