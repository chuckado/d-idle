// LIVE: hero card, quest strip, orders, activity log.
import 'package:material_ui/material_ui.dart';

import '../data/fixture.dart';
import '../theme/tokens.dart';
import '../widgets/common.dart';
import '../widgets/icons.dart';

class LiveView extends StatelessWidget {
  const LiveView({super.key, required this.fx});
  final Fixture fx;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.all(Space.x6),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            flex: 7,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _HeroCard(hero: fx.hero),
                const SizedBox(height: Space.x3),
                _QuestStrip(fx: fx),
                const SizedBox(height: Space.x3),
                Expanded(child: _Orders(fx: fx)),
              ],
            ),
          ),
          const SizedBox(width: Space.x4),
          Expanded(
            flex: 4,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                _NowCard(quest: fx.quests.firstWhere((q) => q.state == QuestState.running), hero: fx.hero),
                const SizedBox(height: Space.x4),
                Expanded(child: _ActivityLog(lines: fx.log)),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _HeroCard extends StatelessWidget {
  const _HeroCard({required this.hero});
  final HeroStatus hero;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final toNext = hero.xpNext - hero.xp;
    return Panel(
      padding: const EdgeInsets.all(Space.x5),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              _Medallion(size: 76),
              const SizedBox(width: Space.x5),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Semantics(
                      header: true,
                      child: Text(hero.name, style: Txt.hero.copyWith(color: t.text)),
                    ),
                    const SizedBox(height: Space.x1),
                    Text.rich(
                      TextSpan(
                        children: [
                          TextSpan(
                            text: hero.cls,
                            style: Txt.bodyL.copyWith(color: t.textDim),
                          ),
                          TextSpan(
                            text: '  ·  ',
                            style: Txt.bodyL.copyWith(color: t.textMute),
                          ),
                          TextSpan(
                            text: 'Character level ',
                            style: Txt.bodyL.copyWith(color: t.textDim),
                          ),
                          TextSpan(
                            text: '${hero.clvl}',
                            style: Txt.num.copyWith(color: t.goldBright, fontSize: 15),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
              _Badge(label: hero.state.toUpperCase(), color: t.info),
            ],
          ),
          const SizedBox(height: Space.x4),
          Row(
            children: [
              Expanded(
                child: _Vital(glyph: Glyph.heart, label: 'Life', v: hero.life, max: hero.maxLife, from: t.lifeDeep, to: t.life),
              ),
              const SizedBox(width: Space.x6),
              Expanded(
                child: _Vital(glyph: Glyph.drop, label: 'Mana', v: hero.mana, max: hero.maxMana, from: t.manaDeep, to: t.mana),
              ),
            ],
          ),
          const SizedBox(height: Space.x4),
          Row(
            children: [
              Text('EXPERIENCE', style: Txt.label.copyWith(color: t.textMute)),
              const Spacer(),
              Text('${(hero.xpFrac * 100).round()}% to clvl ${hero.clvl + 1}', style: Txt.numS.copyWith(color: t.goldBright)),
              Text('  ·  ${thousands(toNext)} xp to go', style: Txt.numS.copyWith(color: t.textDim)),
            ],
          ),
          const SizedBox(height: Space.x2),
          Meter(frac: hero.xpFrac, from: const Color(0xFF7A5A1E), to: t.goldBright, height: 6, label: 'Experience to next level'),
          const SizedBox(height: Space.x4),
          Row(
            children: [
              Expanded(
                child: Stat(glyph: Glyph.pin, value: hero.area, caption: 'Area'),
              ),
              const SizedBox(width: Space.x3),
              Expanded(
                child: Stat(glyph: Glyph.skull, value: thousands(hero.kills), caption: 'Kills', tint: t.bad),
              ),
              const SizedBox(width: Space.x3),
              Expanded(
                child: Stat(glyph: Glyph.coin, value: thousands(hero.gold), caption: 'Gold'),
              ),
              const SizedBox(width: Space.x3),
              Expanded(
                child: Stat(glyph: Glyph.check, value: '${hero.deaths}', caption: 'Deaths', tint: t.good),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _Vital extends StatelessWidget {
  const _Vital({required this.glyph, required this.label, required this.v, required this.max, required this.from, required this.to});
  final Glyph glyph;
  final String label;
  final int v, max;
  final Color from, to;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            GlyphIcon(glyph, size: 14, color: to, fill: true),
            const SizedBox(width: Space.x2),
            Text(label.toUpperCase(), style: Txt.label.copyWith(color: t.textMute)),
            const Spacer(),
            Text('$v', style: Txt.num.copyWith(color: t.text)),
            Text(' / $max', style: Txt.num.copyWith(color: t.textMute)),
          ],
        ),
        const SizedBox(height: Space.x2),
        Meter(frac: v / max, from: from, to: to, height: 12, label: label),
      ],
    );
  }
}

/// The class medallion: a gilded ring with the class glyph; vector only.
class _Medallion extends StatelessWidget {
  const _Medallion({required this.size});
  final double size;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Container(
      width: size,
      height: size,
      padding: const EdgeInsets.all(3),
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        gradient: SweepGradient(colors: [t.gold, const Color(0xFF6B5220), t.goldBright, const Color(0xFF6B5220), t.gold]),
        boxShadow: [BoxShadow(color: t.gold.withValues(alpha: 0.25), blurRadius: 18)],
      ),
      child: Container(
        decoration: const BoxDecoration(
          shape: BoxShape.circle,
          gradient: RadialGradient(colors: [Color(0xFF3A1E14), Color(0xFF120D0A)]),
        ),
        alignment: Alignment.center,
        child: GlyphIcon(Glyph.flame, size: size * 0.46, color: const Color(0xFFF08A4B), fill: true, semanticLabel: 'Sorceress'),
      ),
    );
  }
}

class _Badge extends StatelessWidget {
  const _Badge({required this.label, required this.color});
  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) => Container(
    padding: const EdgeInsets.symmetric(horizontal: Space.x3, vertical: 6),
    decoration: BoxDecoration(
      color: color.withValues(alpha: 0.1),
      borderRadius: BorderRadius.circular(Radii.pill),
      border: Border.all(color: color.withValues(alpha: 0.45)),
    ),
    child: Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          width: 7,
          height: 7,
          decoration: BoxDecoration(shape: BoxShape.circle, color: color),
        ),
        const SizedBox(width: Space.x2),
        Text(label, style: Txt.label.copyWith(color: color)),
      ],
    ),
  );
}

class _QuestStrip extends StatelessWidget {
  const _QuestStrip({required this.fx});
  final Fixture fx;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final ready = fx.quests.firstWhere((q) => q.state == QuestState.ready);
    return Panel(
      title: 'Quests',
      trailing: Text('Act I · Normal', style: Txt.small.copyWith(color: t.textMute)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Container(
            padding: const EdgeInsets.symmetric(horizontal: Space.x4, vertical: Space.x3),
            decoration: BoxDecoration(
              color: t.info.withValues(alpha: 0.06),
              borderRadius: BorderRadius.circular(Radii.md),
              border: Border.all(color: t.info.withValues(alpha: 0.22)),
            ),
            child: Row(
              children: [
                GlyphIcon(Glyph.info, size: 16, color: t.info, semanticLabel: 'Info'),
                const SizedBox(width: Space.x3),
                Expanded(
                  child: Text(fx.info, style: Txt.body.copyWith(color: t.textDim)),
                ),
              ],
            ),
          ),
          const SizedBox(height: Space.x3),
          Container(
            padding: const EdgeInsets.fromLTRB(Space.x4, Space.x3, Space.x3, Space.x3),
            decoration: BoxDecoration(
              gradient: LinearGradient(colors: [t.gold.withValues(alpha: 0.13), t.gold.withValues(alpha: 0.03)]),
              borderRadius: BorderRadius.circular(Radii.md),
              border: Border.all(color: t.gold.withValues(alpha: 0.4)),
            ),
            child: Row(
              children: [
                GlyphIcon(Glyph.star, size: 18, color: t.goldBright, fill: true),
                const SizedBox(width: Space.x3),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(fx.readyText, style: Txt.bodyStrong.copyWith(color: t.text, fontSize: 15)),
                      Text('${ready.giver} · about 8 to 15 min · ${ready.steps.length} steps', style: Txt.small.copyWith(color: t.textDim)),
                    ],
                  ),
                ),
                DButton('Start', icon: Glyph.play, kind: ButtonKind.primary, onPressed: () {}),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _Orders extends StatelessWidget {
  const _Orders({required this.fx});
  final Fixture fx;

  static const _icons = [Glyph.compass, Glyph.town, Glyph.pause, Glyph.more];

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Panel(
      title: 'Orders',
      trailing: Text('${fx.queue.length} queued', style: Txt.small.copyWith(color: t.textMute)),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              for (var i = 0; i < fx.verbs.length; i++) ...[
                if (i > 0) const SizedBox(width: Space.x2),
                DButton(
                  fx.verbs[i],
                  icon: _icons[i],
                  kind: i == fx.verbs.length - 1 ? ButtonKind.ghost : ButtonKind.secondary,
                  onPressed: () {},
                ),
              ],
            ],
          ),
          const SizedBox(height: Space.x2),
          for (var i = 0; i < fx.queue.length; i++)
            Padding(
              padding: const EdgeInsets.only(top: Space.x2),
              child: Row(
                children: [
                  Container(
                    width: 22,
                    height: 22,
                    alignment: Alignment.center,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color: t.inset,
                      border: Border.all(color: t.lineStrong),
                    ),
                    child: Text('${i + 1}', style: Txt.numS.copyWith(color: t.textDim, fontSize: 11)),
                  ),
                  const SizedBox(width: Space.x3),
                  Text(fx.queue[i], style: Txt.body.copyWith(color: i == 0 ? t.text : t.textDim)),
                  const SizedBox(width: Space.x2),
                  if (i == 0) Text('next', style: Txt.small.copyWith(color: t.textMute)),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

class _NowCard extends StatelessWidget {
  const _NowCard({required this.quest, required this.hero});
  final Quest quest;
  final HeroStatus hero;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Panel(
      title: 'Now',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(quest.title, style: Txt.itemName.copyWith(color: t.text, fontSize: 17)),
          const SizedBox(height: Space.x1),
          Text('Step ${quest.at + 1} of ${quest.steps.length}: ${quest.steps[quest.at]}', style: Txt.body.copyWith(color: t.textDim)),
          const SizedBox(height: Space.x3),
          StepTrack(total: quest.steps.length, done: quest.at, running: true),
          const SizedBox(height: Space.x3),
          Row(
            children: [
              GlyphIcon(Glyph.pin, size: 14, color: t.textMute),
              const SizedBox(width: Space.x2),
              Text(hero.area, style: Txt.small.copyWith(color: t.textDim)),
              const Spacer(),
              Text('started 6 min ago', style: Txt.small.copyWith(color: t.textMute)),
            ],
          ),
        ],
      ),
    );
  }
}

/// Segmented step progress: done segments gold, the current one pulsing-blue (static in a still), the rest inset.
class StepTrack extends StatelessWidget {
  const StepTrack({super.key, required this.total, required this.done, this.running = false});
  final int total, done;
  final bool running;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Semantics(
      label: 'Step progress',
      value: '$done of $total steps done',
      excludeSemantics: true,
      child: Row(
        children: [
          for (var i = 0; i < total; i++) ...[
            if (i > 0) const SizedBox(width: 4),
            Expanded(
              child: Container(
                height: 6,
                decoration: BoxDecoration(
                  borderRadius: BorderRadius.circular(3),
                  color: i < done ? t.gold : (i == done && running ? t.info : t.inset),
                  border: i < done || (i == done && running) ? null : Border.all(color: t.line),
                  boxShadow: i == done && running ? [BoxShadow(color: t.info.withValues(alpha: 0.5), blurRadius: 8)] : null,
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _ActivityLog extends StatelessWidget {
  const _ActivityLog({required this.lines});
  final List<LogLine> lines;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    (Glyph, Color) look(String k) => switch (k) {
      'kill' => (Glyph.skull, t.bad),
      'loot' => (Glyph.sparkle, t.rarity(Rarity.rare)),
      'quest' => (Glyph.scroll, t.goldBright),
      'town' => (Glyph.town, t.info),
      'warn' => (Glyph.heart, t.warn),
      _ => (Glyph.check, t.good),
    };
    return Panel(
      title: 'Activity',
      trailing: Text('last 6', style: Txt.small.copyWith(color: t.textMute)),
      child: Column(
        children: [
          for (var i = 0; i < lines.length; i++)
            Container(
              padding: const EdgeInsets.symmetric(vertical: Space.x3),
              decoration: BoxDecoration(
                border: i == 0 ? null : Border(top: BorderSide(color: t.line.withValues(alpha: 0.7))),
              ),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Builder(
                    builder: (context) {
                      final (g, c) = look(lines[i].kind);
                      return Container(
                        width: 26,
                        height: 26,
                        alignment: Alignment.center,
                        decoration: BoxDecoration(shape: BoxShape.circle, color: c.withValues(alpha: 0.1)),
                        child: GlyphIcon(g, size: 14, color: c, fill: true),
                      );
                    },
                  ),
                  const SizedBox(width: Space.x3),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(lines[i].text, style: Txt.body.copyWith(color: i == 0 ? t.text : t.textDim, height: 1.35)),
                        const SizedBox(height: 2),
                        Text(lines[i].time, style: Txt.numS.copyWith(color: t.textMute, fontSize: 11.5)),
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
}

