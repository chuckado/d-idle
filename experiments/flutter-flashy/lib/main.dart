// d.idle native client, bake-off slice: Live, Vault and Quests drawn from fixture JSON.
import 'dart:io' show Platform, stdout;

import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import 'bench.dart';
import 'effects/budget.dart';
import 'effects/particles.dart';
import 'data/api.dart';
import 'data/fixture.dart';
import 'theme/tokens.dart';
import 'views/live.dart';
import 'views/quests.dart';
import 'views/vault.dart';
import 'widgets/hero_header.dart';
import 'widgets/icons.dart';

enum AppPage { live, vault, quests }

final _bench =
    Platform.environment['BENCH'] ?? const String.fromEnvironment('BENCH');

Future<void> main() async {
  final sinceMain = Stopwatch()..start();
  WidgetsFlutterBinding.ensureInitialized();
  var fx = Fixture.parse(
    await rootBundle.loadString('assets/data/fixture.json'),
  );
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
    runApp(
      RepaintBoundary(
        key: shotKey,
        child: DidleApp(fixture: fx, page: AppPage.vault, api: api),
      ),
    );
    runInteract(fx.tooltipIndex);
    return;
  }
  if (_bench == 'flashy-frames') {
    // frames of the real window for the contact sheet and the GIFs (the app's own screenshot facility)
    runApp(
      RepaintBoundary(
        key: shotKey,
        child: DidleApp(fixture: fx, page: AppPage.live, api: api),
      ),
    );
    runFrames(fx.tooltipIndex).catchError(
      (Object e, StackTrace st) => stdout.writeln('FRAMES error $e\n$st'),
    );
    return;
  }
  runApp(
    DidleApp(
      fixture: fx,
      page: _bench == 'vault' ? AppPage.vault : AppPage.live,
      api: api,
    ),
  );
  if (_bench == 'flashy') {
    runFlashy(fx.tooltipIndex).catchError(
      (Object e, StackTrace st) => stdout.writeln('FLASHY error $e\n$st'),
    );
    return;
  }
  if (_bench == 'flashy-hold') {
    runFlashyHold(fx.tooltipIndex).catchError(
      (Object e, StackTrace st) => stdout.writeln('HOLD error $e\n$st'),
    );
    return;
  }
  if (_bench.isNotEmpty) runBench(sinceMain);
}

class DidleApp extends StatefulWidget {
  const DidleApp({
    super.key,
    required this.fixture,
    this.page = AppPage.live,
    this.vaultFirstRow = 0,
    this.api,
    this.budget,
  });
  final Fixture fixture;
  final Api? api;
  final AppPage page;
  final int vaultFirstRow;
  final EffectsBudget? budget;

  @override
  State<DidleApp> createState() => _DidleAppState();
}

class _DidleAppState extends State<DidleApp> {
  late final EffectsBudget _budget =
      widget.budget ??
      EffectsBudget(reduced: Platform.environment['FLASHY_REDUCED'] == '1');

  @override
  void initState() {
    super.initState();
    HardwareKeyboard.instance.addHandler(_key);
  }

  bool _key(KeyEvent _) {
    _budget.poke();
    return false;
  }

  @override
  void dispose() {
    HardwareKeyboard.instance.removeHandler(_key);
    if (widget.budget == null) _budget.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => BudgetScope(
    budget: _budget,
    // any pointer activity counts as "the user is here" for the idle rule
    child: Listener(
      behavior: HitTestBehavior.translucent,
      onPointerHover: (_) => _budget.poke(),
      onPointerMove: (_) => _budget.poke(),
      onPointerDown: (_) => _budget.poke(),
      onPointerSignal: (_) => _budget.poke(),
      child: MaterialApp(
        title: 'd.idle',
        debugShowCheckedModeBanner: false,
        theme: buildTheme(),
        home: Shell(
          key: shellKey,
          fixture: widget.fixture,
          initial: widget.page,
          vaultFirstRow: widget.vaultFirstRow,
          api: widget.api,
        ),
      ),
    ),
  );
}

final shellKey = GlobalKey<ShellState>();

class Shell extends StatefulWidget {
  const Shell({
    super.key,
    required this.fixture,
    required this.initial,
    this.vaultFirstRow = 0,
    this.api,
  });
  final Fixture fixture;
  final Api? api;
  final AppPage initial;
  final int vaultFirstRow;

  @override
  State<Shell> createState() => ShellState();
}

class ShellState extends State<Shell> with SingleTickerProviderStateMixin {
  late AppPage _page = widget.initial;
  AppPage _from = AppPage.live;
  late Fixture _fx = widget.fixture;
  // header carry: 1 on Live, 0 elsewhere
  late final _expand = AnimationController(
    vsync: this,
    duration: const Duration(milliseconds: 460),
    value: widget.initial == AppPage.live ? 1 : 0,
  );
  final burst = BurstController();
  // simulated hero state for the level-up and hit demos (the fixture API carries no such events)
  int _levels = 0;
  double? _xp, _lifeFrac;
  bool _snapXp = false;

  AppPage get page => _page;

  @override
  void initState() {
    super.initState();
    final api = widget.api;
    if (api == null) return;
    var busy = false;
    api.watch((ev) async {
      if (ev == 'level') {
        levelUp();
        return;
      }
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
  void didChangeDependencies() {
    super.didChangeDependencies();
    final os = MediaQuery.of(context).disableAnimations;
    final b = BudgetScope.read(context);
    WidgetsBinding.instance.addPostFrameCallback((_) => b.setOsReduced(os));
  }

  @override
  void dispose() {
    _expand.dispose();
    super.dispose();
  }

  void goto(AppPage p) {
    if (p == _page) return;
    final reduced = BudgetScope.read(context).reduced;
    setState(() {
      _from = _page;
      _page = p;
    });
    _expand.animateTo(
      p == AppPage.live ? 1 : 0,
      duration: reduced
          ? const Duration(milliseconds: 1)
          : const Duration(milliseconds: 460),
    );
  }

  /// Level-up: the XP bar runs to full, the burst plays on the portrait, the level ticks up, the bar restarts.
  Future<void> levelUp() async {
    final b = BudgetScope.read(context);
    b.poke();
    stdout.writeln('LEVELUP burst=${b.animating} why=${b.why}');
    setState(() => _xp = 1.0);
    await Future<void>.delayed(
      b.animating ? const Duration(milliseconds: 700) : Duration.zero,
    );
    if (!mounted) return;
    burst.play();
    setState(() {
      _levels++;
      _snapXp = true;
      _xp = 0.03;
      _lifeFrac = 1;
    });
    await Future<void>.delayed(const Duration(milliseconds: 50));
    if (mounted) setState(() => _snapXp = false);
  }

  void hit() {
    BudgetScope.read(context).poke();
    setState(
      () => _lifeFrac = ((_lifeFrac ?? _fx.hero.life / _fx.hero.maxLife) - 0.28)
          .clamp(0.08, 1.0),
    );
  }

  HeroView _view() {
    final h = _fx.hero;
    final lf = _lifeFrac ?? h.life / h.maxLife;
    return HeroView(
      name: h.name,
      cls: h.cls,
      clvl: h.clvl + _levels,
      state: h.state,
      life: (lf * h.maxLife).round(),
      maxLife: h.maxLife,
      mana: h.mana,
      maxMana: h.maxMana,
      xpFrac: _xp ?? h.xpFrac,
      xpToGo: h.xpNext - h.xp,
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final fx = _fx;
    final budget = BudgetScope.of(context);
    final fwd = _page.index >= _from.index;
    final dur = budget.reduced
        ? const Duration(milliseconds: 120)
        : const Duration(milliseconds: 340);
    return Scaffold(
      body: DecoratedBox(
        // a low, warm vignette behind everything: the only "atmosphere" the design allows itself
        decoration: BoxDecoration(
          gradient: RadialGradient(
            center: const Alignment(-0.6, -1.1),
            radius: 1.5,
            colors: [const Color(0xFF231A12), t.bg],
          ),
        ),
        child: Column(
          children: [
            _TopBar(
              hero: fx.hero,
              page: _page,
              onPage: goto,
              budget: budget,
              onLevel: levelUp,
              onHit: hit,
            ),
            HeroHeader(
              expand: _expand,
              hero: _view(),
              burst: burst,
              fill: _snapXp || !budget.animating
                  ? Duration.zero
                  : const Duration(milliseconds: 900),
            ),
            Expanded(
              child: ClipRect(
                child: AnimatedSwitcher(
                  duration: dur,
                  switchInCurve: Curves.easeOutCubic,
                  switchOutCurve: Curves.easeInCubic,
                  layoutBuilder: (cur, prev) =>
                      Stack(fit: StackFit.expand, children: [...prev, ?cur]),
                  transitionBuilder: (child, anim) {
                    // the incoming view slides in from the side it lies on, the outgoing one leaves the other way
                    final incoming = child.key == ValueKey(_page);
                    final sign = (incoming ? 1.0 : -1.0) * (fwd ? 1.0 : -1.0);
                    final dx = budget.reduced ? 0.0 : 0.07 * sign;
                    return FadeTransition(
                      opacity: anim,
                      child: SlideTransition(
                        position: Tween(
                          begin: Offset(dx, 0),
                          end: Offset.zero,
                        ).animate(anim),
                        child: child,
                      ),
                    );
                  },
                  child: KeyedSubtree(
                    key: ValueKey(_page),
                    child: switch (_page) {
                      AppPage.live => LiveView(fx: fx),
                      AppPage.vault => VaultView(
                        fx: fx,
                        firstRow: widget.vaultFirstRow,
                      ),
                      AppPage.quests => QuestView(fx: fx),
                    },
                  ),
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
  const _TopBar({
    required this.hero,
    required this.page,
    required this.onPage,
    required this.budget,
    required this.onLevel,
    required this.onHit,
  });
  final HeroStatus hero;
  final AppPage page;
  final ValueChanged<AppPage> onPage;
  final EffectsBudget budget;
  final VoidCallback onLevel, onHit;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Container(
      height: 60,
      padding: const EdgeInsets.symmetric(horizontal: Space.x6),
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: [const Color(0xFF16120E), t.bgRaised],
        ),
        border: Border(bottom: BorderSide(color: t.line)),
        boxShadow: const [
          BoxShadow(
            color: Color(0x66000000),
            blurRadius: 12,
            offset: Offset(0, 4),
          ),
        ],
      ),
      child: Row(
        children: [
          const _Sigil(),
          const SizedBox(width: Space.x3),
          Text(
            'd.idle',
            style: Txt.title.copyWith(color: t.goldBright, fontSize: 21),
          ),
          const SizedBox(width: Space.x10),
          for (final p in AppPage.values)
            _NavTab(
              label: _label(p),
              selected: p == page,
              onTap: () => onPage(p),
            ),
          const Spacer(),
          ListenableBuilder(
            listenable: budget,
            builder: (context, _) => Row(
              children: [
                Container(
                  width: 8,
                  height: 8,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: budget.animating ? t.good : t.textMute,
                  ),
                ),
                const SizedBox(width: Space.x2),
                Text(
                  'effects ${budget.why}',
                  style: Txt.small.copyWith(color: t.textDim),
                ),
                const SizedBox(width: Space.x4),
                _Chip(label: 'Level up', onTap: onLevel),
                const SizedBox(width: Space.x2),
                _Chip(label: 'Hit', onTap: onHit),
                const SizedBox(width: Space.x4),
                Semantics(
                  label: 'Reduced effects',
                  toggled: budget.manualReduced,
                  child: Row(
                    children: [
                      Text(
                        'Reduced effects',
                        style: Txt.small.copyWith(color: t.textDim),
                      ),
                      const SizedBox(width: Space.x2),
                      Switch(
                        value: budget.manualReduced,
                        onChanged: (v) => budget.manualReduced = v,
                      ),
                    ],
                  ),
                ),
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
  const _NavTab({
    required this.label,
    required this.selected,
    required this.onTap,
  });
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
              border: Border(
                bottom: BorderSide(
                  color: widget.selected ? t.gold : const Color(0x00000000),
                  width: 2,
                ),
              ),
              gradient: widget.selected
                  ? LinearGradient(
                      begin: Alignment.bottomCenter,
                      end: Alignment.topCenter,
                      colors: [
                        t.gold.withValues(alpha: 0.14),
                        t.gold.withValues(alpha: 0),
                      ],
                    )
                  : null,
            ),
            child: Text(
              widget.label,
              style: Txt.bodyL
                  .wt(widget.selected ? 650 : 500)
                  .copyWith(color: c),
            ),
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
          boxShadow: [
            BoxShadow(color: t.gold.withValues(alpha: 0.35), blurRadius: 10),
          ],
        ),
        alignment: Alignment.center,
        child: Transform.rotate(
          angle: -0.785398,
          child: GlyphIcon(
            Glyph.flame,
            size: 13,
            color: t.goldBright,
            fill: true,
          ),
        ),
      ),
    );
  }
}

class _Chip extends StatelessWidget {
  const _Chip({required this.label, required this.onTap});
  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Semantics(
      button: true,
      label: label,
      excludeSemantics: true,
      child: MouseRegion(
        cursor: SystemMouseCursors.click,
        child: GestureDetector(
          onTap: onTap,
          child: Container(
            padding: const EdgeInsets.symmetric(
              horizontal: Space.x3,
              vertical: 6,
            ),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(Radii.pill),
              border: Border.all(color: t.lineStrong),
            ),
            child: Text(label, style: Txt.small.copyWith(color: t.goldBright)),
          ),
        ),
      ),
    );
  }
}
