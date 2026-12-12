// Four-ideas spike shell. Env (all optional): D2_API, START=inventory|map|map-large|feed|idle|idle-expanded, FEED_FPS, STATS=1 (frame lines every 5 s),
// AUTO=1 (scripted map camera), SHOT_OUT + SHOT_AFTER (own screenshot), EXIT_AFTER, IDLE_MOVE=x,y.
import 'dart:async';
import 'dart:io';
import 'dart:ui';

import 'package:flutter/widgets.dart';

import 'api.dart';
import 'bench.dart';
import 'feed.dart';
import 'idle.dart';
import 'inventory.dart';
import 'minimap.dart';
import 'theme.dart';
import 'win.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  FlutterError.onError = (d) => stdout.writeln('ERR ${d.exceptionAsString()}\n${d.stack.toString().split('\n').take(6).join('\n')}');
  PlatformDispatcher.instance.onError = (e, st) {
    stdout.writeln('ERR $e\n${st.toString().split('\n').take(6).join('\n')}');
    return true;
  };
  runApp(const App());
}

final env = Platform.environment;

class App extends StatefulWidget {
  const App({super.key});
  @override
  State<App> createState() => _AppState();
}

class _AppState extends State<App> {
  final api = Api(apiBase);
  final stats = FrameStats();
  late String tab;
  bool idle = false, expanded = false;
  MjpegFeed? mainFeed;
  late final int fps = int.tryParse(env['FEED_FPS'] ?? '') ?? 30;

  @override
  void initState() {
    super.initState();
    final s = env['START'] ?? 'inventory';
    tab = s.startsWith('idle') ? (env['IDLE_FROM'] ?? 'inventory') : s.split('-').first;
    if (env['STATS'] == '1') {
      stats.start();
      final sw = Stopwatch()..start();
      Timer.periodic(const Duration(seconds: 5), (_) {
        stdout.writeln(stats.take('$tab${idle ? "-idle" : ""}${expanded ? "-exp" : ""}', sw.elapsedMilliseconds / 1000));
        sw.reset();
      });
    }
    if (s.startsWith('idle')) {
      WidgetsBinding.instance.addPostFrameCallback((_) => _setIdle(true, s == 'idle-expanded'));
    }
    final after = double.tryParse(env['SHOT_AFTER'] ?? '');
    if (env['SHOT_OUT'] != null && after != null) {
      Timer(Duration(milliseconds: (after * 1000).round()), () async {
        await shot(env['SHOT_OUT']!);
        stdout.writeln('STATE ${await Win.state()}');
      });
    }
    final ex = double.tryParse(env['EXIT_AFTER'] ?? '');
    if (ex != null) Timer(Duration(milliseconds: (ex * 1000).round()), () => exit(0));
    final mv = env['IDLE_MOVE'];
    if (mv != null) {
      final p = mv.split(',').map(double.parse).toList();
      Timer(const Duration(seconds: 4), () async => stdout.writeln('MOVED ${await Win.moveTo(p[0], p[1])}'));
    }
    final dk = env['IDLE_DOCK'];
    if (dk != null) Timer(const Duration(seconds: 5), () async => stdout.writeln('DOCKED ${await Win.dock(dk)}'));
    _feedFor();
  }

  void _feedFor() {
    if (tab == 'feed' && !idle) {
      mainFeed ??= MjpegFeed(apiBase, fps: fps)..start();
    } else {
      mainFeed?.stop();
      mainFeed = null;
    }
  }

  Future<void> _setIdle(bool on, bool exp) async {
    expanded = exp;
    idle = on;
    final r = await Win.idle(on, expanded: exp);
    stdout.writeln('IDLE ${on ? "on" : "off"} $r');
    setState(_feedFor);
  }

  @override
  Widget build(BuildContext context) {
    final body = idle
        ? IdleView(
            api: api,
            fps: fps,
            expanded: expanded,
            onExpanded: (e) async {
              setState(() => expanded = e);
              stdout.writeln('EXPAND $e ${await Win.expand(e)}');
            },
            onExit: () => _setIdle(false, false),
          )
        : Column(children: [
            Container(
              height: 44,
              color: panel,
              padding: const EdgeInsets.symmetric(horizontal: 16),
              child: Row(children: [
                Text('d.idle', style: ts(16, color: accent, w: FontWeight.w700)),
                const SizedBox(width: 24),
                for (final (id, label) in [('inventory', 'Inventory'), ('map', 'Map'), ('feed', 'Feed')]) ...[
                  GestureDetector(
                    onTap: () => setState(() {
                      tab = id;
                      _feedFor();
                    }),
                    child: Container(
                      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
                      child: Text(label, style: ts(14, color: tab == id ? text : text2, w: tab == id ? FontWeight.w700 : null)),
                    ),
                  ),
                ],
                const Spacer(),
                GestureDetector(
                  onTap: () => _setIdle(true, false),
                  child: Container(padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6), decoration: BoxDecoration(border: Border.all(color: accent), borderRadius: BorderRadius.circular(4)), child: Text('Idle mode', style: ts(13, color: accent))),
                ),
              ]),
            ),
            Expanded(
              child: switch (tab) {
                'inventory' => Inventory(api: api, noArt: env['NO_ART'] == '1'),
                'map' => MiniMap(api: api, large: env['START'] == 'map-large' || env['LARGE'] == '1', auto: env['AUTO'] == '1'),
                _ => mainFeed == null ? const SizedBox() : Padding(padding: const EdgeInsets.all(16), child: FeedView(feed: mainFeed!)),
              },
            ),
          ]);
    return Directionality(
      textDirection: TextDirection.ltr,
      child: RepaintBoundary(
        key: shotKey,
        child: Container(color: idle ? const Color(0x00000000) : bg, child: body),
      ),
    );
  }
}
