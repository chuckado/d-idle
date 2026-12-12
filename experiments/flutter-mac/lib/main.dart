// d.idle native client, bake-off slice: Live, Vault and Quests drawn from fixture JSON.
import 'dart:io' show Platform, stdout;

import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import 'bench.dart';
import 'data/api.dart';
import 'data/fixture.dart';
import 'theme/tokens.dart';
import 'views/live.dart';
import 'views/quests.dart';
import 'views/vault.dart';
import 'widgets/icons.dart';

enum AppPage { live, vault, quests }

final _bench = Platform.environment['BENCH'] ?? const String.fromEnvironment('BENCH');

Future<void> main() async {
  final sinceMain = Stopwatch()..start();
  WidgetsFlutterBinding.ensureInitialized();
  var fx = Fixture.parse(await rootBundle.loadString('assets/data/fixture.json'));
  // The hero and the vault come from the bot's real local API; D2_OFFLINE=1 keeps the bake-off fixture (a test aid).
  Api? api;
  if (Platform.environment['D2_OFFLINE'] != '1') {
    api = Api(Platform.environment['D2_API'] ?? apiBase);
    try {
      fx = await api.load(fx);
    } catch (e) {
      stdout.writeln('API unavailable ($e): showing the bake-off fixture');
      api = null;
    }
  }
  if (_bench.startsWith('shot-')) {
    final page = AppPage.values.byName(_bench.substring(5));
    runApp(
      RepaintBoundary(
        key: shotKey,
        child: DidleApp(fixture: fx, page: page, api: api),
      ),
    );
    runShot(Platform.environment['SHOT_OUT'] ?? 'shot.png');
    return;
  }
  if (_bench == 'interact') {
    // Real window, real release engine: Vault page, synthetic hover (tooltip), then every metrics change (native window resize) is shot.
    runApp(RepaintBoundary(key: shotKey, child: DidleApp(fixture: fx, page: AppPage.vault, api: api)));
    runInteract(fx.tooltipIndex);
    return;
  }
  runApp(DidleApp(fixture: fx, page: _bench == 'vault' ? AppPage.vault : AppPage.live, api: api));
  if (_bench.isNotEmpty) runBench(sinceMain);
}

class DidleApp extends StatelessWidget {
  const DidleApp({super.key, required this.fixture, this.page = AppPage.live, this.vaultFirstRow = 0, this.api});
  final Fixture fixture;
  final Api? api;
  final AppPage page;
  final int vaultFirstRow;

  @override
  Widget build(BuildContext context) => MaterialApp(
    title: 'd.idle',
    debugShowCheckedModeBanner: false,
    theme: buildTheme(),
    home: Shell(fixture: fixture, initial: page, vaultFirstRow: vaultFirstRow, api: api),
  );
}

class Shell extends StatefulWidget {
  const Shell({super.key, required this.fixture, required this.initial, this.vaultFirstRow = 0, this.api});
  final Fixture fixture;
  final Api? api;
  final AppPage initial;
  final int vaultFirstRow;

  @override
  State<Shell> createState() => _ShellState();
}

class _ShellState extends State<Shell> {
  late AppPage _page = widget.initial;
  late Fixture _fx = widget.fixture;

  @override
  void initState() {
    super.initState();
    final api = widget.api;
    if (api == null) return;
    var busy = false;
    api.watch(() async {
      if (busy) return;
      busy = true;
      try {
        final next = await api.load(_fx);
        if (mounted) setState(() => _fx = next);
      } catch (_) {}
      busy = false;
    });
  }

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final fx = _fx;
    return Scaffold(
      body: DecoratedBox(
        // a low, warm vignette behind everything: the only "atmosphere" the design allows itself
        decoration: BoxDecoration(
          gradient: RadialGradient(center: const Alignment(-0.6, -1.1), radius: 1.5, colors: [const Color(0xFF231A12), t.bg]),
        ),
        child: Column(
          children: [
            _TopBar(hero: fx.hero, page: _page, onPage: (p) => setState(() => _page = p)),
            Expanded(
              child: AnimatedSwitcher(
                duration: const Duration(milliseconds: 180),
                child: KeyedSubtree(
                  key: ValueKey(_page),
                  child: switch (_page) {
                    AppPage.live => LiveView(fx: fx),
                    AppPage.vault => VaultView(fx: fx, firstRow: widget.vaultFirstRow),
                    AppPage.quests => QuestView(fx: fx),
                  },
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _TopBar extends StatelessWidget {
  const _TopBar({required this.hero, required this.page, required this.onPage});
  final HeroStatus hero;
  final AppPage page;
  final ValueChanged<AppPage> onPage;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Container(
      height: 60,
      padding: const EdgeInsets.symmetric(horizontal: Space.x6),
      decoration: BoxDecoration(
        gradient: LinearGradient(begin: Alignment.topCenter, end: Alignment.bottomCenter, colors: [const Color(0xFF16120E), t.bgRaised]),
        border: Border(bottom: BorderSide(color: t.line)),
        boxShadow: const [BoxShadow(color: Color(0x66000000), blurRadius: 12, offset: Offset(0, 4))],
      ),
      child: Row(
        children: [
          const _Sigil(),
          const SizedBox(width: Space.x3),
          Text('d.idle', style: Txt.title.copyWith(color: t.goldBright, fontSize: 21)),
          const SizedBox(width: Space.x10),
          for (final p in AppPage.values) _NavTab(label: _label(p), selected: p == page, onTap: () => onPage(p)),
          const Spacer(),
          Semantics(
            label: 'Hero ${hero.name}, ${hero.cls}, level ${hero.clvl}, ${hero.state}',
            excludeSemantics: true,
            child: Row(
              children: [
                Container(
                  width: 8,
                  height: 8,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: t.good,
                    boxShadow: [BoxShadow(color: t.good.withValues(alpha: 0.6), blurRadius: 8)],
                  ),
                ),
                const SizedBox(width: Space.x2),
                Text(hero.state, style: Txt.bodyStrong.copyWith(color: t.text)),
                const SizedBox(width: Space.x4),
                Container(width: 1, height: 22, color: t.line),
                const SizedBox(width: Space.x4),
                Text(hero.name, style: Txt.bodyStrong.copyWith(color: t.text)),
                const SizedBox(width: Space.x2),
                Text('${hero.cls} · clvl ${hero.clvl}', style: Txt.body.copyWith(color: t.textDim)),
              ],
            ),
          ),
        ],
      ),
    );
  }

  static String _label(AppPage p) => switch (p) {
    AppPage.live => 'Live',
    AppPage.vault => 'Vault',
    AppPage.quests => 'Quests',
  };
}

class _NavTab extends StatefulWidget {
  const _NavTab({required this.label, required this.selected, required this.onTap});
  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  State<_NavTab> createState() => _NavTabState();
}

class _NavTabState extends State<_NavTab> {
  bool _hover = false;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final c = widget.selected ? t.goldBright : (_hover ? t.text : t.textDim);
    return Semantics(
      selected: widget.selected,
      button: true,
      label: widget.label,
      excludeSemantics: true,
      child: MouseRegion(
        cursor: SystemMouseCursors.click,
        onEnter: (_) => setState(() => _hover = true),
        onExit: (_) => setState(() => _hover = false),
        child: GestureDetector(
          onTap: widget.onTap,
          child: Container(
            height: 60,
            padding: const EdgeInsets.symmetric(horizontal: Space.x4),
            alignment: Alignment.center,
            decoration: BoxDecoration(
              border: Border(bottom: BorderSide(color: widget.selected ? t.gold : const Color(0x00000000), width: 2)),
              gradient: widget.selected
                  ? LinearGradient(
                      begin: Alignment.bottomCenter,
                      end: Alignment.topCenter,
                      colors: [t.gold.withValues(alpha: 0.14), t.gold.withValues(alpha: 0)],
                    )
                  : null,
            ),
            child: Text(widget.label, style: Txt.bodyL.wt(widget.selected ? 650 : 500).copyWith(color: c)),
          ),
        ),
      ),
    );
  }
}

/// The brand mark: a gold lozenge with an inner flame, drawn as vector.
class _Sigil extends StatelessWidget {
  const _Sigil();
  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Transform.rotate(
      angle: 0.785398,
      child: Container(
        width: 22,
        height: 22,
        decoration: BoxDecoration(
          border: Border.all(color: t.gold, width: 1.5),
          borderRadius: BorderRadius.circular(3),
          boxShadow: [BoxShadow(color: t.gold.withValues(alpha: 0.35), blurRadius: 10)],
        ),
        alignment: Alignment.center,
        child: Transform.rotate(angle: -0.785398, child: GlyphIcon(Glyph.flame, size: 13, color: t.goldBright, fill: true)),
      ),
    );
  }
}

