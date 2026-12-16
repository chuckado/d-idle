import 'dart:io';

import 'package:flutter/widgets.dart';

import 'art/art_cache.dart';
import 'data/client.dart';
import 'data/connection.dart';
import 'data/session.dart';
import 'data/token.dart';
import 'effects/budget.dart';
import 'live/live_api.dart';
import 'live/live_view_model.dart';
import 'panels/alerts.dart';
import 'panels/builds.dart';
import 'panels/characters.dart';
import 'panels/hero_section.dart';
import 'panels/orders.dart';
import 'panels/journal.dart';
import 'panels/licenses.dart';
import 'panels/live.dart';
import 'panels/merc_bar.dart';
import 'panels/settings.dart';
import 'panels/section_bits.dart' show PanelButton;
import 'panels/away.dart';
import 'panels/progress_panel.dart';
import 'panels/unlocks.dart';
import 'panels/whyline.dart';
import 'panels/quests.dart';
import 'panels/shell.dart';
import 'panels/vault.dart';
import 'panels/h264_panel.dart';
import 'state/alerts_model.dart';
import 'state/journal_model.dart';
import 'state/live_model.dart';
import 'state/pause_model.dart';
import 'state/panel_models.dart';
import 'state/away_model.dart';
import 'state/progress_model.dart';
import 'state/scoped_loader.dart';
import 'state/unlocks_model.dart';
import 'state/why_model.dart';
import 'state/video_model.dart';
import 'state/video_source.dart';
import 'layout/responsive_scope.dart';
import 'theme/density.dart';
import 'theme/tokens.dart';
import 'theme/typography.dart';

/// Everything the window shares: one client, one [Session] (contract check plus the one SSE stream) and the models of the
/// sections. The Vault model is built when its section is first opened.
class Services {
  Services({
    required this.api,
    required this.session,
    required this.live,
    required this.liveVm,
    this.pause,
    this.makeVideo,
    this.h264Backend,
    this.makeH264,
    this.makeVault,
    this.makeQuests,
    this.makeAlerts,
    this.makeJournal,
    this.makeLoadout,
    this.makeCodex,
    this.makeCharacters,
    this.makeCommands,

    this.makeProgress,
    this.makeMerc,
    this.makeWhy,
    this.makeAway,
    this.makeUnlocks,
  });

  /// [h264Backend] is the H.264 player of this build (main.dart passes media_kit's); null keeps the Live video on MJPEG.
  factory Services.fromEnv(
    ClientEnv env, {
    String questsReferer = '',
    H264Backend Function()? h264Backend,
  }) {
    final api = ApiClient(
      env.addr,
      tokenSource: env.token,
      addrSource: env.addrSource,
      verifyBase: env.verifyBase,
    );
    final session = Session(api);
    final live = LiveModel(api, session: session);
    final liveApi = HttpLiveApi(api, questsReferer: questsReferer);
    return Services(
      api: api,
      session: session,
      live: live,
      liveVm: LiveViewModel(live, liveApi),
      pause: PauseModel(() => api.getJson('/api/pause'), liveApi),
      makeVideo: () => HttpFrameSource(api),
      h264Backend: h264Backend,
      makeH264: h264Backend == null ? null : () => ApiH264Setup(api),
      makeVault: () => VaultModel(api, session: session, actions: liveApi),
      makeQuests: () => QuestsModel(api, session: session, actions: liveApi),
      makeAlerts: () => AlertsModel(api, session: session),
      makeJournal: () => JournalModel(api, session: session),
      makeLoadout: () => loadoutModel(api, session),
      makeCodex: () => codexModel(api, session),
      makeCharacters: () => charactersModel(api, session),
      makeCommands: () => commandsModel(api, session),

      makeProgress: () => ProgressModel(api, session: session),
      makeMerc: () => MercModel(() => api.getJson('/api/merc'), liveApi),
      makeWhy: () => whyModel(api, session),
      makeAway: () => awayModel(api, session),
      makeUnlocks: () => unlocksModel(api, session),
    );
  }

  final ApiClient api;
  final Session session;
  final LiveModel live;
  final LiveViewModel liveVm;

  /// Game art from the bot, shared by the sections that draw it (Hero); one cache for the window.
  late ArtCache art = ArtCache(HttpArtSource(api));

  /// The About row text; main passes `AboutInfo.load().line`, tests keep the default.
  String aboutLine = 'd.idle window (development build)';

  /// The Pause/Resume model of the Live header; null leaves the control out.
  final PauseModel? pause;

  /// The game video source; null leaves the Video panel out of the Live view.
  final FrameSource Function()? makeVideo;

  /// The H.264 player and where its stream is; both null = MJPEG only (state/video_source.dart).
  final H264Backend Function()? h264Backend;
  final H264Setup Function()? makeH264;
  final VaultModel Function()? makeVault;
  final QuestsModel Function()? makeQuests;
  final AlertsModel Function()? makeAlerts;
  final JournalModel Function()? makeJournal;
  final LoadoutModel Function()? makeLoadout;
  final CodexModel Function()? makeCodex;
  final CharactersModel Function()? makeCharacters;
  final CommandsModel Function()? makeCommands;

  /// The progress model of the Live view; null leaves the sparkline and hero stats out.
  final ProgressModel Function()? makeProgress;

  /// The mercenary model of the Hero section; null leaves the Claim and Revive line out.
  final MercModel Function()? makeMerc;

  /// Status line, welcome-back digest and automation card of the Live view; null leaves each out.
  final ScopedLoader<WhyView> Function()? makeWhy;
  final ScopedLoader<AwayView> Function()? makeAway;
  final ScopedLoader<UnlocksView> Function()? makeUnlocks;
  ScopedLoader<WhyView>? _why;
  ScopedLoader<AwayView>? _away;
  ScopedLoader<UnlocksView>? _unlocks;
  MercModel? _merc;
  ProgressModel? _progress;
  VaultModel? _vault;
  QuestsModel? _quests;
  AlertsModel? _alerts;
  JournalModel? _journal;
  LoadoutModel? _loadout;
  CodexModel? _codex;
  CharactersModel? _characters;
  CommandsModel? _commands;

  /// The Vault model, started on first use.
  VaultModel get vault {
    final m = _vault;
    if (m != null) return m;
    final v = (makeVault ?? () => VaultModel(api, session: session))();
    _vault = v;
    v.run();
    return v;
  }

  /// The Quests model, started on first use.
  QuestsModel get quests {
    final m = _quests;
    if (m != null) return m;
    final q = (makeQuests ?? () => QuestsModel(api, session: session))();
    _quests = q;
    q.run();
    return q;
  }

  /// The Alerts model, started on first use.
  AlertsModel get alerts {
    final m = _alerts;
    if (m != null) return m;
    final a = (makeAlerts ?? () => AlertsModel(api, session: session))();
    _alerts = a;
    a.run();
    return a;
  }

  /// The Journal model, started on first use.
  JournalModel get journal {
    final m = _journal;
    if (m != null) return m;
    final j = (makeJournal ?? () => JournalModel(api, session: session))();
    _journal = j;
    j.run();
    return j;
  }

  /// The Loadout model, started on first use.
  LoadoutModel get loadout =>
      _loadout ??= (makeLoadout ?? () => loadoutModel(api, session))()..run();

  /// The Codex model, started on first use.
  CodexModel get codex =>
      _codex ??= (makeCodex ?? () => codexModel(api, session))()..run();

  /// The Characters model, started on first use.
  CharactersModel get characters =>
      _characters ??= (makeCharacters ?? () => charactersModel(api, session))()
        ..run();

  /// The Orders (commands) model, started on first use.
  CommandsModel get commands =>
      _commands ??= (makeCommands ?? () => commandsModel(api, session))()
        ..run();

  /// The Progress model, started on first use; null when the app was built without one.
  ProgressModel? get progress {
    final mk = makeProgress;
    if (mk == null) return null;
    final m = _progress;
    if (m != null) return m;
    final p = mk();
    _progress = p;
    p.run();
    return p;
  }

  /// The Mercenary model, started on first use; null when the app was built without one.
  MercModel? get merc {
    final mk = makeMerc;
    if (mk == null) return null;
    return _merc ??= mk()..run();
  }

  ScopedLoader<WhyView>? get why => _why ??= makeWhy?.call()?..run();
  ScopedLoader<AwayView>? get away => _away ??= makeAway?.call()?..run();
  ScopedLoader<UnlocksView>? get unlocks =>
      _unlocks ??= makeUnlocks?.call()?..run();

  /// Starts the connection. Safe to call once.
  void start() {
    session.run();
    live.run();
    pause?.run();
  }

  bool _disposed = false;

  /// Idempotent: the app tears the services down on detach and on dispose, a test may do it too.
  void dispose() {
    if (_disposed) return;
    _disposed = true;
    _vault?.dispose();
    _quests?.dispose();
    _alerts?.dispose();
    _journal?.dispose();
    pause?.dispose();
    _loadout?.dispose();
    _codex?.dispose();
    _characters?.dispose();
    _commands?.dispose();
    _progress?.dispose();
    _merc?.dispose();
    _why?.dispose();
    _away?.dispose();
    _unlocks?.dispose();
    liveVm.dispose();
    live.dispose();
    session.dispose();
  }
}

/// Dark-first: the token palette is dark; a light theme is a second tokens file, not code.
class DidleApp extends StatefulWidget {
  const DidleApp({
    super.key,
    required this.tokens,
    required this.services,
    this.budget,
    this.collapsed,
    this.ownsServices = true,
    this.initialSection = 'live',
  });
  final Tokens tokens;
  final Services services;

  /// Tests inject a budget with a fake clock; null builds one from the environment knobs.
  final EffectsBudget? budget;
  final bool? collapsed;

  /// Section id opened first (see parseInitialSection); an unknown id falls back in the shell lookup, not here.
  final String initialSection;

  /// True when this app tears the services down on close (main builds them for it); a caller that shares or keeps
  /// services passes false and disposes them itself.
  final bool ownsServices;

  @override
  State<DidleApp> createState() => _DidleAppState();
}

class _DidleAppState extends State<DidleApp> with WidgetsBindingObserver {
  // The user's spacing choice (card uiresp7); the file path comes from prefsFilePath(Platform.environment).
  late final DensityPref _density = DensityPref(
    path: prefsFilePath(Platform.environment),
  );

  late final EffectsBudget _budget =
      widget.budget ??
      EffectsBudget(policy: EffectsPolicy.fromEnv(Platform.environment));

  // Built once: a Shell rebuild (section change, sidebar toggle, resize) hands the Live card the same widgets, so the
  // video, its frame source and the progress chart are not rebuilt or reopened with it.
  late final Widget? _video = widget.services.makeVideo == null
      ? null
      : AutoVideoPanel(
          mjpeg: widget.services.makeVideo!(),
          h264: widget.services.makeH264?.call(),
          makeBackend: widget.services.h264Backend,
        );
  late final Widget? _progress = widget.services.progress == null
      ? null
      : ProgressPanel(
          model: widget.services.progress!,
          live: widget.services.live,
        );

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState s) {
    if (s == AppLifecycleState.detached && widget.ownsServices) {
      widget.services.dispose();
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    if (widget.ownsServices) widget.services.dispose();
    if (widget.budget == null) _budget.dispose();
    _density.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = widget.tokens;
    final sv = widget.services;
    return TokenScope(
      tokens: t,
      child: WidgetsApp(
        color: t.color('bg'),
        textStyle: bodyStyle(t),
        title: 'd.idle',
        debugShowCheckedModeBanner: false,
        pageRouteBuilder: <T>(settings, builder) => PageRouteBuilder<T>(
          settings: settings,
          pageBuilder: (c, _, _) => builder(c),
        ),
        // The Shell is the home route so a Navigator sits above it (the video Fullscreen route needs one); the effects
        // scope wraps the Navigator so pushed routes see it too.
        builder: (c, child) =>
            EffectsScope(budget: _budget, child: child ?? const SizedBox()),
        home: Builder(
          builder: (c) => ResponsiveScope(
            pref: _density,
            child: Shell(
              initial: widget.initialSection,
              forceCollapsed: widget.collapsed,
              banner: LinkBanner(session: sv.session),
              content: (c, section) => switch (section) {
                'live' => _scrolls(
                  LivePanel(
                    vm: sv.liveVm,
                    pause: sv.pause,
                    video: _video,
                    progress: _progress,
                    whyline: sv.why == null
                        ? null
                        : (n, w) =>
                              WhyPanel(model: sv.why!, needs: n, worst: w),
                    away: sv.away == null ? null : AwayPanel(model: sv.away!),
                    unlocks: sv.unlocks == null
                        ? null
                        : UnlocksPanel(model: sv.unlocks!),
                  ),
                ),
                'vault' => SizedBox.expand(child: VaultPanel(model: sv.vault)),
                'settings' => Column(
                  children: [
                    Expanded(
                      child: SettingsPanel(client: sv.api, session: sv.session),
                    ),
                    AboutLine(sv.aboutLine),
                  ],
                ),
                'quests' => QuestsPanel(model: sv.quests),
                'alerts' => AlertsPanel(model: sv.alerts),
                'journal' => JournalPanel(model: sv.journal),
                'hero' => _heroSection(sv),
                'builds' => _scrolls(BuildsPanel(client: sv.api)),
                'characters' => _scrolls(CharactersPanel(model: sv.characters)),
                'orders' => _scrolls(OrdersPanel(model: sv.commands)),
                _ => SectionStub(
                  title: sections.firstWhere((s) => s.id == section).label,
                ),
              },
            ),
          ),
        ),
      ),
    );
  }
}

/// Sections that lay out at their natural height scroll when a small window cannot show them whole.
Widget _scrolls(Widget child) => LayoutBuilder(
  builder: (c, box) => SingleChildScrollView(
    child: ConstrainedBox(
      constraints: BoxConstraints(
        minHeight: box.maxHeight.isFinite ? box.maxHeight : 0,
      ),
      child: child,
    ),
  ),
);

/// The Hero section: the loadout and codex, with the mercenary Claim and Revive line above them when the bot has one.
Widget _heroSection(Services sv) {
  final merc = sv.merc;
  return HeroSection(
    loadout: sv.loadout,
    codex: sv.codex,
    live: sv.live,
    art: sv.art,
    top: merc == null ? null : MercBar(model: merc),
  );
}

/// One dim line under Settings: version and commit of this build (the About row).
class AboutLine extends StatelessWidget {
  const AboutLine(this.text, {super.key});
  final String text;
  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    return Padding(
      padding: EdgeInsets.all(t.space('x2')),
      child: Row(
        children: [
          Expanded(
            child: Text(
              text,
              key: const ValueKey('about-line'),
              style: TextStyle(
                color: t.color('textDim'),
                fontSize: t.type('small'),
              ),
            ),
          ),
          PanelButton(
            'Licences',
            () => openLicenses(context),
            key: const ValueKey('about-licences'),
          ),
        ],
      ),
    );
  }
}

/// The link state over every section: nothing while connected, a line while the bot is unreachable or the app is too old.
class LinkBanner extends StatelessWidget {
  const LinkBanner({super.key, required this.session});
  final Session session;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: session,
    builder: (c, _) {
      if (session.link != LinkState.offline &&
          session.link != LinkState.contractMismatch) {
        return const SizedBox.shrink();
      }
      final adv = adviceFor(
        session.errorKind,
        addr: session.api.base,
        tokenSet: session.api.hasToken,
      );
      final msg = [adv.title, ...adv.steps].join(' ');
      final t = TokenScope.of(c);
      return Semantics(
        liveRegion: true,
        label: msg,
        child: Container(
          key: const ValueKey('link-banner'),
          padding: EdgeInsets.symmetric(
            horizontal: t.space('x4'),
            vertical: t.space('x2'),
          ),
          color: t.color('panel'),
          child: Row(
            children: [
              Expanded(
                child: ExcludeSemantics(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        adv.title,
                        style: TextStyle(
                          color: t.color('warn'),
                          fontSize: t.type('body'),
                        ),
                      ),
                      for (final step in adv.steps)
                        Text(
                          step,
                          style: TextStyle(
                            color: t.color('textDim'),
                            fontSize: t.type('small'),
                          ),
                        ),
                    ],
                  ),
                ),
              ),
              if (session.link == LinkState.offline)
                PanelButton('Retry', session.retryNow),
            ],
          ),
        ),
      );
    },
  );
}
