// The Live view: hero header (class, level, life/mana/xp bars), activity line, quest strip, Needs-you row, recent feed.
// States: loading, empty, error, disconnected (data kept, banner over it). No animation: an idle window costs no frames,
// so the effects budget is not touched.
import 'package:flutter/widgets.dart';

import '../data/connection.dart';
import '../data/errors.dart';
import '../data/models.dart';
import '../effects/glow.dart';
import '../live/live_view_model.dart';
import '../live_view/overlay.dart';
import '../layout/window_class.dart';
import '../theme/tokens.dart';
import '../theme/typography.dart';
import 'section_bits.dart';
import '../state/health_model.dart';
import '../state/pause_model.dart';
import 'health_strip.dart';
import 'whyline.dart' show worstOf;
import 'quest_strip.dart';

String agoWord(double s) => s < 5
    ? 'now'
    : s < 90
    ? '${s.round()}s'
    : s < 5400
    ? '${(s / 60).round()}m'
    : '${(s / 3600).round()}h';

class LivePanel extends StatelessWidget {
  const LivePanel({
    super.key,
    required this.vm,
    this.video,
    this.progress,
    this.pause,
    this.whyline,
    this.away,
    this.unlocks,
  });
  final LiveViewModel vm;

  /// The Pause/Resume control; null leaves it out (tests, a bot without the route).
  final PauseModel? pause;

  /// The game video (VideoPanel); null leaves it out (tests, a bot without video wiring).
  final Widget? video;

  /// The progress sparkline and hero stats (ProgressPanel); null leaves them out.
  final Widget? progress;

  /// The status line under the video (WhyPanel); gets the count waiting for the player and the worst health light.
  final Widget Function(int needs, Light worst)? whyline;

  /// The welcome-back digest (AwayPanel) and the automation card (UnlocksPanel); null leaves them out.
  final Widget? away, unlocks;

  @override
  Widget build(BuildContext context) =>
      ListenableBuilder(listenable: vm, builder: (c, _) => _body(c));

  Widget _body(BuildContext c) {
    final t = TokenScope.of(c);
    return LayoutBuilder(
      builder: (c, box) {
        // Wide windows put the picture and the feed beside the hero column; narrow ones stack everything in one
        // column that shrinks to the window. Unbounded parents (a bare test host) get a 520 px card.
        final avail = box.maxWidth.isFinite ? box.maxWidth : 520.0;
        final wide = avail >= wideFrom;
        // The cap comes from the window class (uiresp3); the shell already caps its content, so this only matters
        // outside the shell. Centered, never wider than the space given.
        final cap =
            contentCap(WindowClassScope.of(c), ContentKind.cards) ??
            double.infinity;
        final width = avail < cap ? avail : cap;
        // Padding (not Align) so the card keeps the height the parent gave it.
        return Padding(
          padding: EdgeInsets.symmetric(horizontal: (avail - width) / 2),
          child: _card(c, t, width, wide),
        );
      },
    );
  }

  /// Width from which the two-column layout is used.
  static const wideFrom = 860.0;

  Widget _card(BuildContext c, Tokens t, double width, bool wide) {
    return DefaultTextStyle(
      style: bodyStyle(t),
      child: Container(
        width: width,
        padding: EdgeInsets.all(t.space('x4')),
        decoration: BoxDecoration(
          color: t.color('panel'),
          borderRadius: BorderRadius.circular(t.radius('lg')),
          border: Border.all(color: t.color('line')),
        ),
        child: switch (vm.status) {
          LiveStatus.loading => _note(t, 'Connecting to the bot...'),
          LiveStatus.empty => _note(t, 'No hero is running yet.'),
          LiveStatus.error => _note(t, 'Update needed: ${vm.base.error}'),
          LiveStatus.disconnected when vm.base.hero == null => _note(
            t,
            _offlineLine(),
          ),
          _ => LiveOverlayScope(
            info: LiveOverlayInfo.fromHero(vm.base.hero!),
            child: _data(t, vm.base.hero!, wide),
          ),
        },
      ),
    );
  }

  String _offlineLine() => offlineLine(
    vm.base.session?.errorKind,
    vm.base.api.base,
    vm.base.api.hasToken,
  );

  /// The same words as the banner above (adviceFor): a wrong token must not read as "not reachable".
  static String offlineLine(ApiErrorKind? kind, String addr, bool tokenSet) {
    if (kind != ApiErrorKind.unauthorized) {
      return 'Bot not reachable. Retrying...';
    }
    final adv = adviceFor(kind, addr: addr, tokenSet: tokenSet);
    return '${adv.title}. ${adv.steps.first}';
  }

  Widget _note(Tokens t, String msg) => Semantics(
    liveRegion: true,
    label: msg,
    child: ExcludeSemantics(
      child: Text(
        msg,
        style: TextStyle(color: t.color('textDim'), fontSize: t.type('body')),
      ),
    ),
  );

  Widget _data(Tokens t, HeroStatus h, bool wide) {
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    final gap = SizedBox(height: t.space('x3'));
    final head = <Widget>[
      if (vm.stale) ...[
        Semantics(
          liveRegion: true,
          label: 'Disconnected. Showing the last data.',
          child: ExcludeSemantics(
            child: Text(
              'Disconnected: showing the last data, reconnecting...',
              style: TextStyle(
                color: t.color('warn'),
                fontSize: t.type('small'),
              ),
            ),
          ),
        ),
        gap,
      ],
      _header(t, h, dim),
      if (pause != null) _PauseBar(model: pause!),
      gap,
      Text(
        h.activity,
        style: TextStyle(color: t.color('text'), fontSize: t.type('body')),
      ),
    ];
    final health = HealthModel.from(vm.base.glance?.raw, h.raw);
    final worst = worstOf(health.lights.map((l) => l.light));
    final why = whyline?.call(vm.needs.length, worst);
    final stats = <Widget>[
      if (away != null) ...[away!, gap],
      HealthStrip(health: health),
      gap,
      if (progress != null) ...[progress!, gap],
      QuestStrip(board: vm.board, error: vm.boardError),
      if (vm.needs.isNotEmpty) ...[gap, _needs(t)],
      if (vm.actionMsg.isNotEmpty) ...[
        SizedBox(height: t.space('x1')),
        Text(vm.actionMsg, style: dim),
      ],
    ];
    if (wide) {
      return Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            flex: 3,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (video != null) ...[video!, gap],
                if (why != null) ...[why, gap],
                if (unlocks != null) ...[unlocks!, gap],
                _feed(t, dim),
              ],
            ),
          ),
          SizedBox(width: t.space('x4')),
          Expanded(
            flex: 2,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [...head, gap, ...stats],
            ),
          ),
        ],
      );
    }
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        ...head,
        // narrow: the video is tall, so the status line and the automation summary sit above it to stay above the fold
        if (why != null) ...[gap, why],
        if (unlocks != null) ...[gap, unlocks!],
        if (video != null) ...[gap, video!],
        gap,
        ...stats,
        gap,
        _feed(t, dim),
      ],
    );
  }

  Widget _header(Tokens t, HeroStatus h, TextStyle dim) {
    return Semantics(
      container: true,
      label:
          'Hero ${h.name}, level ${h.level} ${h.cls}. Life ${h.life} of ${h.maxLife}. Mana ${h.mana} of ${h.maxMana}. Experience ${(h.xpFrac * 100).round()} percent.',
      child: ExcludeSemantics(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Container(
                  width: 44,
                  height: 44,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: t.color('inset'),
                    border: Border.all(color: t.color('gold'), width: 2),
                  ),
                  child: Text(
                    h.cls.isEmpty ? '?' : h.cls[0],
                    style: TextStyle(
                      color: t.color('gold'),
                      fontSize: t.type('title'),
                    ),
                  ),
                ),
                SizedBox(width: t.space('x3')),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        h.name,
                        style: TextStyle(
                          color: t.color('gold'),
                          fontSize: t.type('title'),
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      Text(
                        'Level ${h.level} ${h.cls}  -  ${h.area}',
                        style: dim,
                      ),
                    ],
                  ),
                ),
              ],
            ),
            SizedBox(height: t.space('x3')),
            _Meter(
              'Life',
              '${h.life}/${h.maxLife}',
              h.lifeFrac,
              t.color('life'),
              t.color('lifeDeep'),
              t,
            ),
            SizedBox(height: t.space('x1')),
            _Meter(
              'Mana',
              '${h.mana}/${h.maxMana}',
              h.manaFrac,
              t.color('mana'),
              t.color('manaDeep'),
              t,
            ),
            SizedBox(height: t.space('x1')),
            _Meter(
              'XP',
              '${(h.xpFrac * 100).round()}%',
              h.xpFrac,
              t.color('xp'),
              t.color('inset'),
              t,
            ),
          ],
        ),
      ),
    );
  }

  Widget _needs(Tokens t) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      for (final n in vm.needs)
        Padding(
          padding: EdgeInsets.only(bottom: t.space('x2')),
          child: Row(
            children: [
              Expanded(
                child: Text(
                  '${n.sev == 'danger' ? '!' : '-'} ${n.text}',
                  style: TextStyle(
                    color: t.color(n.sev == 'danger' ? 'bad' : 'warn'),
                    fontSize: t.type('small'),
                  ),
                ),
              ),
              for (final a in n.actions)
                Padding(
                  padding: EdgeInsets.only(left: t.space('x2')),
                  child: _Button(
                    a.label,
                    t,
                    vm.posting ? null : () => vm.press(a),
                  ),
                ),
            ],
          ),
        ),
    ],
  );

  Widget _feed(Tokens t, TextStyle dim) {
    final rows = vm.feed;
    if (rows.isEmpty) {
      final msg = vm.feedError.isNotEmpty
          ? 'Feed unavailable'
          : (vm.feedNote.isEmpty ? 'Nothing yet.' : vm.feedNote);
      return Text(msg, style: dim);
    }
    return Semantics(
      container: true,
      label: 'Recent events, newest first',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (final r in rows.take(8))
            Padding(
              padding: EdgeInsets.only(bottom: t.space('x1')),
              child: Row(
                children: [
                  SizedBox(width: 40, child: Text(agoWord(r.ago), style: dim)),
                  Expanded(
                    child: Text(
                      r.text,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        color: r.quality.isEmpty
                            ? t.color('text')
                            : rarityColor(t, rarityOf(r.quality)),
                        fontSize: t.type('small'),
                      ),
                    ),
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

class _Meter extends StatelessWidget {
  const _Meter(this.label, this.text, this.frac, this.fill, this.back, this.t);
  final String label, text;
  final double frac;
  final Color fill, back;
  final Tokens t;
  @override
  Widget build(BuildContext context) {
    final small = TextStyle(
      color: t.color('textDim'),
      fontSize: t.type('small'),
    );
    return Row(
      children: [
        SizedBox(width: 44, child: Text(label, style: small)),
        Expanded(
          child: Container(
            height: 12,
            decoration: BoxDecoration(
              color: back,
              borderRadius: BorderRadius.circular(t.radius('sm')),
            ),
            alignment: Alignment.centerLeft,
            child: FractionallySizedBox(
              widthFactor: frac,
              child: Container(
                decoration: BoxDecoration(
                  color: fill,
                  borderRadius: BorderRadius.circular(t.radius('sm')),
                ),
              ),
            ),
          ),
        ),
        SizedBox(
          width: 72,
          child: Text(text, textAlign: TextAlign.right, style: small),
        ),
      ],
    );
  }
}

class _Button extends StatelessWidget {
  const _Button(this.label, this.t, this.onTap);
  final String label;
  final Tokens t;
  final VoidCallback? onTap;
  @override
  Widget build(BuildContext context) => PanelButton(label, onTap);
}

/// Pause/Resume plus the bot's word on the state. Draws nothing when the bot has no pause route.
class _PauseBar extends StatelessWidget {
  const _PauseBar({required this.model});
  final PauseModel model;
  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: model,
    builder: (c, _) {
      final v = model.view;
      if (!model.available || v == null) return const SizedBox.shrink();
      final t = TokenScope.of(c);
      final off = v.paused || v.goingHome;
      final word = v.paused
          ? (v.frozen ? 'Paused: the game is frozen' : 'Paused')
          : v.goingHome
          ? 'Going home, then pausing'
          : '';
      final line = model.note.isNotEmpty
          ? model.note
          : (v.error.isNotEmpty && !off ? v.error : word);
      return Padding(
        padding: EdgeInsets.only(top: t.space('x2')),
        child: Row(
          children: [
            _Button(
              model.busy ? 'Working...' : (off ? 'Resume' : 'Pause'),
              t,
              model.busy ? null : model.toggle,
            ),
            if (line.isNotEmpty)
              Expanded(
                child: Padding(
                  padding: EdgeInsets.only(left: t.space('x2')),
                  child: Semantics(
                    liveRegion: true,
                    child: Text(
                      line,
                      style: TextStyle(
                        color: t.color(off ? 'warn' : 'textDim'),
                        fontSize: t.type('small'),
                      ),
                    ),
                  ),
                ),
              ),
          ],
        ),
      );
    },
  );
}
