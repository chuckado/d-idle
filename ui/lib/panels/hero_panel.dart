// Live hero status panel: class badge, name and class, life/mana/xp bars, activity, glance sentence, needs.
// Pure function of the model; no animation, so an idle window costs no frames.
import 'package:flutter/widgets.dart';

import '../art/art_cache.dart' show ArtCache, ArtImage;
import '../data/models.dart';
import '../layout/window_class.dart';
import '../state/live_model.dart';
import '../theme/tokens.dart';
import '../theme/typography.dart';
import 'merc_bar.dart';

class HeroPanel extends StatelessWidget {
  const HeroPanel({super.key, required this.model, this.merc, this.art});
  final LiveModel model;

  /// Game art from the bot (panel-char frame, class art); null or a miss draws the placeholders. The shell wiring is the
  /// shell card's (app.dart is a hot file).
  final ArtCache? art;

  /// The mercenary line with the Claim and Revive buttons; null leaves it out.
  final MercModel? merc;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: model,
      builder: (c, _) => LayoutBuilder(
        builder: (c, box) {
          // Fills the space given, capped by the window class, centered; an unbounded parent gets 460.
          final avail = box.maxWidth.isFinite ? box.maxWidth : 460.0;
          final cap =
              contentCap(WindowClassScope.of(c), ContentKind.cards) ??
              double.infinity;
          final width = avail < cap ? avail : cap;
          return Padding(
            padding: EdgeInsets.symmetric(horizontal: (avail - width) / 2),
            child: _body(c, width),
          );
        },
      ),
    );
  }

  Widget _body(BuildContext c, double width) {
    final t = TokenScope.of(c);
    final h = model.hero;
    final g = model.glance;
    final panel = BoxDecoration(
      color: t.color('panel'),
      borderRadius: BorderRadius.circular(t.radius('lg')),
      border: Border.all(color: t.color('line')),
    );
    final style = bodyStyle(t);
    return DefaultTextStyle(
      style: style,
      child: Container(
        width: width,
        decoration: panel,
        child: Stack(
          children: [
            // The character-panel picture is the backdrop: anchored at the top, kept in its 320x432 ratio, never stretched.
            if (h != null && art != null)
              Positioned.fill(
                child: Align(
                  alignment: Alignment.topCenter,
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(
                      maxWidth: heroFrameW,
                      maxHeight: heroFrameH,
                    ),
                    child: AspectRatio(
                      aspectRatio: heroFrameW / heroFrameH,
                      child: Opacity(
                        opacity: 0.55, // U: keeps the text readable over the real picture
                        child: ArtImage(
                          key: const ValueKey('hero-frame'),
                          cache: art,
                          artKey: 'panel-char',
                          fallback: const SizedBox.shrink(),
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            Padding(
              padding: EdgeInsets.all(t.space('x4')),
              child: h == null ? _status(t) : _hero(t, h, g),
            ),
          ],
        ),
      ),
    );
  }

  Widget _status(Tokens t) => Text(switch (model.link) {
    LinkState.connecting => 'Connecting to the bot...',
    LinkState.offline => 'Bot not reachable: ${model.error}',
    LinkState.contractMismatch => 'Update needed: ${model.error}',
    LinkState.ok => 'Waiting for the hero...',
  }, style: TextStyle(color: t.color('textDim'), fontSize: t.type('body')));

  Widget _hero(Tokens t, HeroStatus h, Glance? g) {
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            _Portrait(
              letter: h.cls.isEmpty ? '?' : h.cls[0],
              t: t,
              art: art,
              code: heroClassCode(h.cls),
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
                  Text('Level ${h.level} ${h.cls}  -  ${h.area}', style: dim),
                ],
              ),
            ),
            if (model.link != LinkState.ok)
              Text(
                model.link.name,
                style: TextStyle(
                  color: t.color('warn'),
                  fontSize: t.type('small'),
                ),
              ),
          ],
        ),
        SizedBox(height: t.space('x4')),
        _Bar(
          label: 'Life',
          text: '${h.life}/${h.maxLife}',
          frac: h.lifeFrac,
          fill: t.color('life'),
          back: t.color('lifeDeep'),
          t: t,
        ),
        SizedBox(height: t.space('x2')),
        _Bar(
          label: 'Mana',
          text: '${h.mana}/${h.maxMana}',
          frac: h.manaFrac,
          fill: t.color('mana'),
          back: t.color('manaDeep'),
          t: t,
        ),
        SizedBox(height: t.space('x2')),
        _Bar(
          label: 'XP',
          text: '${(h.xpFrac * 100).round()}%',
          frac: h.xpFrac,
          fill: t.color('xp'),
          back: t.color('inset'),
          t: t,
        ),
        SizedBox(height: t.space('x4')),
        Text(
          h.activity,
          style: TextStyle(color: t.color('text'), fontSize: t.type('body')),
        ),
        // The reason sentence is the whyline's job; the word alone is the verdict.
        if (g != null && g.word.isNotEmpty) Text(g.word, style: dim),
        SizedBox(height: t.space('x2')),
        Text(
          'Gold ${h.goldKnown ? h.gold : '?'}   Stash ${h.stashKnown ? h.stashGold : '?'}${h.hasGoal ? '   Kills ${h.kills}' : ''}   Deaths ${model.uptime?.deaths ?? 0}',
          style: dim,
        ),
        if (g != null && g.needs.isNotEmpty) ...[
          SizedBox(height: t.space('x3')),
          for (final n in g.needs)
            Padding(
              padding: EdgeInsets.only(top: t.space('x1')),
              child: Text(
                '${n.sev == 'danger' ? '!' : '-'} ${n.text}',
                style: TextStyle(
                  color: t.color(n.sev == 'danger' ? 'bad' : 'warn'),
                  fontSize: t.type('small'),
                ),
              ),
            ),
        ],
        if (merc != null) MercBar(model: merc!),
      ],
    );
  }
}

/// Size of the character-panel picture (V: dimensions measured on the worker host).
const heroFrameW = 320.0, heroFrameH = 432.0;

/// Art code of a class name (the same codes as the skill- keys), or '' for an unknown or empty class: no silent fallback
/// to the Sorceress, the caller draws the placeholder.
String heroClassCode(String cls) => switch (cls.trim().toLowerCase()) {
  'amazon' => 'ama',
  'sorceress' => 'sor',
  'necromancer' => 'nec',
  'paladin' => 'pal',
  'barbarian' => 'bar',
  'assassin' => 'ass',
  'druid' => 'dru',
  _ => '',
};

/// Header class picture: the class art (class-<code>, up to 118x198 px, fitted without stretching) when the bot has it,
/// else the drawn badge, the class initial on a gold-ringed disc.
class _Portrait extends StatelessWidget {
  const _Portrait({
    required this.letter,
    required this.t,
    required this.art,
    required this.code,
  });
  final String letter, code;
  final Tokens t;
  final ArtCache? art;
  @override
  Widget build(BuildContext context) {
    final badge = Container(
      width: 56,
      height: 56,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        color: t.color('inset'),
        border: Border.all(color: t.color('gold'), width: 2),
      ),
      child: Text(
        letter,
        style: TextStyle(color: t.color('gold'), fontSize: t.type('display')),
      ),
    );
    if (art == null || code.isEmpty) return badge;
    return SizedBox(
      key: const ValueKey('hero-class-art'),
      width: 64,
      height: 108,
      child: ArtImage(
        cache: art,
        artKey: 'class-$code',
        fallback: Align(alignment: Alignment.topCenter, child: badge),
      ),
    );
  }
}

class _Bar extends StatelessWidget {
  const _Bar({
    required this.label,
    required this.text,
    required this.frac,
    required this.fill,
    required this.back,
    required this.t,
  });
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
            height: 14,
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
