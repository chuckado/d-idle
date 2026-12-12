// The hero status header. It lives in the shell, so the portrait is one widget that is carried between the large Live
// state and the compact state of Vault and Quests (a hero-style shared element, driven by [expand] 0..1), and the XP, life
// and mana bars fill smoothly. A level-up plays a particle burst over the portrait.
import 'package:material_ui/material_ui.dart';

import '../effects/particles.dart';
import '../theme/tokens.dart';
import '../widgets/common.dart';
import '../widgets/icons.dart';

class HeroView {
  const HeroView({
    required this.name,
    required this.cls,
    required this.clvl,
    required this.state,
    required this.life,
    required this.maxLife,
    required this.mana,
    required this.maxMana,
    required this.xpFrac,
    required this.xpToGo,
  });
  final String name, cls, state;
  final int clvl, life, maxLife, mana, maxMana, xpToGo;
  final double xpFrac;
}

const compactHeight = 72.0;
const expandedHeight = 196.0;

class HeroHeader extends StatelessWidget {
  const HeroHeader({
    super.key,
    required this.expand,
    required this.hero,
    required this.burst,
    required this.fill,
  });
  final Animation<double> expand;
  final HeroView hero;
  final BurstController burst;

  /// How long a bar takes to move to a new value (zero when effects are reduced).
  final Duration fill;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return AnimatedBuilder(
      animation: expand,
      builder: (context, _) {
        final e = Curves.easeInOutCubic.transform(expand.value);
        double l(double a, double b) => a + (b - a) * e;
        final h = l(compactHeight, expandedHeight);
        return Container(
          height: h,
          decoration: BoxDecoration(
            gradient: LinearGradient(
              begin: Alignment.topCenter,
              end: Alignment.bottomCenter,
              colors: [const Color(0xFF17130F), t.bg],
            ),
            border: Border(bottom: BorderSide(color: t.line)),
          ),
          child: LayoutBuilder(
            builder: (context, c) {
              final w = c.maxWidth;
              final s = l(42, 88); // portrait size
              final pad = 24.0;
              final textX = pad + s + l(14, 20);
              // bars: compact = three short columns on the right, expanded = life|mana row and a full-width XP row
              const cw = 150.0, gap = 20.0;
              Rect bar(int i) {
                final compact = Rect.fromLTWH(
                  w - pad - (3 - i) * cw - (2 - i) * gap,
                  24,
                  cw,
                  8,
                );
                final half = (w - 2 * pad - 24) / 2;
                final big = switch (i) {
                  0 => Rect.fromLTWH(pad, 124, half, 12),
                  1 => Rect.fromLTWH(pad + half + 24, 124, half, 12),
                  _ => Rect.fromLTWH(pad, 168, w - 2 * pad, 8),
                };
                return Rect.lerp(compact, big, e)!;
              }

              Widget vital(
                int i,
                String label,
                String value,
                double frac,
                Color from,
                Color to,
                Glyph? g,
              ) {
                final r = bar(i);
                return Positioned(
                  left: r.left,
                  top: r.top - 17,
                  width: r.width,
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      SizedBox(
                        height: 14,
                        child: Row(
                          children: [
                            Text(
                              label,
                              style: Txt.label.copyWith(
                                color: t.textMute,
                                fontSize: l(10, 11),
                              ),
                            ),
                            const Spacer(),
                            Text(
                              value,
                              style: Txt.numS.copyWith(
                                color: t.text,
                                fontSize: l(11, 12.5),
                              ),
                            ),
                          ],
                        ),
                      ),
                      const SizedBox(height: 3),
                      TweenAnimationBuilder<double>(
                        tween: Tween(end: frac.clamp(0, 1)),
                        duration: fill,
                        curve: Curves.easeOutCubic,
                        builder: (context, f, _) => Meter(
                          frac: f,
                          from: from,
                          to: to,
                          height: r.height,
                          label: label,
                        ),
                      ),
                    ],
                  ),
                );
              }

              return Stack(
                clipBehavior: Clip.none,
                children: [
                  Positioned(
                    left: pad,
                    top: l(15, 22),
                    width: s,
                    height: s,
                    child: Stack(
                      clipBehavior: Clip.none,
                      alignment: Alignment.center,
                      children: [
                        Medallion(size: s),
                        Positioned(
                          left: -80,
                          top: -80,
                          right: -80,
                          bottom: -80,
                          child: ParticleBurst(
                            controller: burst,
                            color: t.goldBright,
                            radius: 130,
                          ),
                        ),
                      ],
                    ),
                  ),
                  Positioned(
                    left: textX,
                    top: l(12, 24),
                    child: Semantics(
                      header: true,
                      child: Text(
                        hero.name,
                        style: Txt.hero.copyWith(
                          color: t.text,
                          fontSize: l(18, 30),
                        ),
                      ),
                    ),
                  ),
                  Positioned(
                    left: textX,
                    top: l(38, 66),
                    child: Row(
                      children: [
                        Text(
                          '${hero.cls}  ·  clvl ',
                          style: Txt.bodyL.copyWith(
                            color: t.textDim,
                            fontSize: l(12.5, 15),
                          ),
                        ),
                        TweenAnimationBuilder<double>(
                          // the level number pops when it changes
                          key: ValueKey(hero.clvl),
                          tween: Tween(begin: 1.0, end: 0.0),
                          duration: fill == Duration.zero
                              ? Duration.zero
                              : const Duration(milliseconds: 700),
                          curve: Curves.easeOutBack,
                          builder: (context, k, _) => Transform.scale(
                            scale: 1 + 0.5 * (hero.clvl > 1 ? k : 0),
                            child: Text(
                              '${hero.clvl}',
                              style: Txt.num.copyWith(
                                color: t.goldBright,
                                fontSize: l(13, 16),
                              ),
                            ),
                          ),
                        ),
                        SizedBox(width: l(8, 14)),
                        Opacity(
                          opacity: e,
                          child: Text(
                            hero.state.toUpperCase(),
                            style: Txt.label.copyWith(color: t.info),
                          ),
                        ),
                      ],
                    ),
                  ),
                  vital(
                    0,
                    'LIFE',
                    '${hero.life} / ${hero.maxLife}',
                    hero.life / hero.maxLife,
                    t.lifeDeep,
                    t.life,
                    Glyph.heart,
                  ),
                  vital(
                    1,
                    'MANA',
                    '${hero.mana} / ${hero.maxMana}',
                    hero.mana / hero.maxMana,
                    t.manaDeep,
                    t.mana,
                    Glyph.drop,
                  ),
                  vital(
                    2,
                    'EXPERIENCE',
                    '${(hero.xpFrac * 100).round()}%',
                    hero.xpFrac,
                    const Color(0xFF7A5A1E),
                    t.goldBright,
                    null,
                  ),
                ],
              );
            },
          ),
        );
      },
    );
  }
}

/// The class medallion: a gilded ring with the class glyph; vector only.
class Medallion extends StatelessWidget {
  const Medallion({super.key, required this.size});
  final double size;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Container(
      width: size,
      height: size,
      padding: EdgeInsets.all(size > 60 ? 3 : 2),
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        gradient: SweepGradient(
          colors: [
            t.gold,
            const Color(0xFF6B5220),
            t.goldBright,
            const Color(0xFF6B5220),
            t.gold,
          ],
        ),
        boxShadow: [
          BoxShadow(color: t.gold.withValues(alpha: 0.25), blurRadius: 18),
        ],
      ),
      child: Container(
        decoration: const BoxDecoration(
          shape: BoxShape.circle,
          gradient: RadialGradient(
            colors: [Color(0xFF3A1E14), Color(0xFF120D0A)],
          ),
        ),
        alignment: Alignment.center,
        child: GlyphIcon(
          Glyph.flame,
          size: size * 0.46,
          color: const Color(0xFFF08A4B),
          fill: true,
          semanticLabel: 'Hero portrait',
        ),
      ),
    );
  }
}
