// Hero section (read-only): the fighting Loadout and the Codex of firsts. Data: GET /api/loadout and GET /api/codex.
// No buttons: editing the loadout stays on the bot's own page. Game art (frame, class) only through the ArtCache, drawn placeholders otherwise; no emoji.
import 'package:flutter/widgets.dart';

import '../art/art_cache.dart' show ArtCache, ArtImage;
import '../state/live_model.dart';
import '../state/panel_models.dart';
import '../theme/tokens.dart';
import 'hero_panel.dart' show heroClassCode, heroFrameW, heroFrameH;
import 'section_bits.dart';
import 'whyline.dart' show Disclosure;

/// Whether the identity card draws the panel-char frame behind its lines. Off: at opacity 0.55 it sat under the stat text and
/// made it unreadable in the real-art look of card uiarthero2 (lab Mac). The class-<code> art stays. uiarthero3 lays the
/// stats on the frame's boxes and reuses this path; the Hero widgets take it as `frameBackdrop` so tests can turn it on.
const heroFrameBackdrop = false;

class HeroSection extends StatelessWidget {
  const HeroSection({
    super.key,
    required this.loadout,
    required this.codex,
    this.live,
    this.top,
    this.art,
    this.frameBackdrop = heroFrameBackdrop,
  });
  final LoadoutModel loadout;

  /// Game art from the bot (panel-char frame, class art) for the sheet; null or a miss draws the placeholders.
  final ArtCache? art;

  /// Draw the panel-char backdrop in the sheet (default [heroFrameBackdrop]).
  final bool frameBackdrop;

  /// A bar above the sheet (the mercenary line). It lives inside the scroll view, so nothing is an Expanded sibling of it.
  final Widget? top;
  final CodexModel codex;

  /// The Live model's hero reply (/api/hero) for the sheet card; null leaves the card out.
  final LiveModel? live;

  /// From this width the sheet sits beside the loadout and codex (one scroll view either way).
  static const _twoColumnsFrom = 900.0;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (c, box) {
      final wide = box.maxWidth >= _twoColumnsFrom;
      final sheet = <Widget>[
        ?top,
        if (live != null)
          ListenableBuilder(
            listenable: live!,
            builder: (c, _) {
              final h = live!.hero;
              return h == null || !h.known
                  ? const SizedBox.shrink()
                  : HeroSheet(
                      raw: h.raw,
                      art: art,
                      frameBackdrop: frameBackdrop,
                    );
            },
          ),
      ];
      final plan = <Widget>[
        const Heading('Loadout'),
        ModelBody<LoadoutView>(
          model: loadout,
          what: 'Loadout',
          builder: (v) => _Loadout(v: v),
        ),
        const Heading('Codex'),
        ModelBody<CodexView>(
          model: codex,
          what: 'Codex',
          builder: (v) => _Codex(v: v),
        ),
      ];
      if (!wide) {
        return SectionPage(title: 'Hero', children: [...sheet, ...plan]);
      }
      return SectionPage(
        title: 'Hero',
        maxWidth: 1240,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: sheet,
                ),
              ),
              SizedBox(width: TokenScope.of(c).space('x6')),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: plan,
                ),
              ),
            ],
          ),
        ],
      );
    },
  );
}

class _Loadout extends StatelessWidget {
  const _Loadout({required this.v});
  final LoadoutView v;

  /// Lines the page shows elsewhere (the mercenary bar, the gear) or that repeat the refusal above.
  static bool _skip(String s) =>
      s.startsWith('Mercenary:') || s.startsWith('Gear:');

  @override
  Widget build(BuildContext context) {
    // One refusal or ceiling line, never both; the bot words them alike.
    final note = v.problem.isNotEmpty ? v.problem : v.ceiling;
    final sum = [
      for (final s in v.summary)
        if (!_skip(s) && s != note) s,
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        if (note.isNotEmpty) Line(note, dim: true, small: true),
        CardBox(
          label: 'How the hero fights',
          children: [
            if (sum.isEmpty) const Line('No fighting summary yet.', dim: true),
            for (final s in sum.take(2)) Line(s),
            if (sum.length > 2)
              Disclosure(
                label: 'More (${sum.length - 2})',
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    for (final s in sum.skip(2))
                      Line(s, dim: true, small: true),
                  ],
                ),
              ),
          ],
        ),
        if (v.slots.isNotEmpty)
          CardBox(
            label: 'Skill order',
            children: [
              for (var i = 0; i < v.slots.length; i++)
                Line(
                  '${i + 1}. ${v.slots[i].skill}'
                  '${v.slots[i].label.isEmpty ? '' : ' (${v.slots[i].label})'}'
                  '${v.slots[i].state == 'usable' ? '' : ', not learned yet'}',
                  dim: v.slots[i].state != 'usable',
                ),
            ],
          ),
      ],
    );
  }
}

class _Codex extends StatelessWidget {
  const _Codex({required this.v});
  final CodexView v;
  @override
  Widget build(BuildContext context) {
    final tips = [
      for (final e in v.recent)
        if (e.tip.isNotEmpty) e,
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Line('${v.filled} of ${v.total} Act 1 entries'),
        if (v.recent.isEmpty)
          const Line('Nothing met yet.', dim: true, small: true)
        else
          CardBox(
            label: 'Codex entries',
            children: [
              // The decision word is the bot's; "(default)" says nothing the word does not.
              for (final e in v.recent)
                Line(
                  e.label.isEmpty
                      ? e.title
                      : '${e.title}: ${e.label}${e.source == 'default' || e.source.isEmpty ? '' : ' (${e.source})'}',
                ),
              if (tips.isNotEmpty)
                Disclosure(
                  label: 'Tips (${tips.length})',
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      for (final e in tips)
                        Line('${e.title}: ${e.tip}', dim: true, small: true),
                    ],
                  ),
                ),
            ],
          ),
      ],
    );
  }
}

String _pct(Object? v) =>
    v is num ? '${v.toStringAsFixed(v == v.roundToDouble() ? 0 : 1)}%' : '';

/// The hero's sheet from the /api/hero reply (V: internal/watch/hero.go Hero). Null stays "not read yet" or is left out;
/// a real 0 is shown as 0.
class HeroSheet extends StatelessWidget {
  const HeroSheet({
    super.key,
    required this.raw,
    this.art,
    this.frameBackdrop = heroFrameBackdrop,
  });
  final Map<String, dynamic> raw;

  /// Frame (panel-char, backdrop of the identity card) and class art (class-<code>); null leaves the card as it was.
  final ArtCache? art;

  /// Draw the panel-char backdrop behind the lines (default [heroFrameBackdrop]).
  final bool frameBackdrop;

  Map<String, dynamic>? _m(Object? v) =>
      v is Map ? v.cast<String, dynamic>() : null;
  String _s(Object? v) => v is String ? v : '';

  /// The identity card body. With art: the class picture beside the lines and the panel-char picture behind them, kept in
  /// its 320x432 ratio, anchored top-centre, never stretched. Without art the lines alone, as before.
  Widget _framed(BuildContext context, List<Widget> lines) {
    final a = art;
    final body = Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: lines,
    );
    if (a == null) return body;
    final t = TokenScope.of(context);
    final code = heroClassCode(_s(raw['class']));
    final letter = _s(raw['class']).isEmpty ? '?' : _s(raw['class'])[0];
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
    return Stack(
      children: [
        if (frameBackdrop)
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
                      cache: a,
                      artKey: 'panel-char',
                      fallback: const SizedBox.shrink(),
                    ),
                  ),
                ),
              ),
            ),
          ),
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (code.isEmpty)
              badge
            else
              SizedBox(
                key: const ValueKey('hero-class-art'),
                width: 64,
                height: 108,
                child: ArtImage(
                  cache: a,
                  artKey: 'class-$code',
                  fallback: Align(alignment: Alignment.topCenter, child: badge),
                ),
              ),
            SizedBox(width: t.space('x3')),
            Expanded(child: body),
          ],
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final stats = _m(raw['stats']);
    final attrs = _m(stats?['attrs']);
    final res = _m(stats?['resists']);
    final dmg = _m(stats?['damage']);
    final why = _m(raw['why']);
    final goal = _m(raw['goal']);
    final ex = _m(raw['explored']);
    final plan = _m(raw['plan']);
    final queue = [for (final q in (raw['queue'] as List?) ?? const []) '$q'];
    String n(Object? v) => v is num ? '${v.toInt()}' : '-';
    final who = [
      _s(raw['name']),
      [
        if (_s(raw['class']).isNotEmpty) _s(raw['class']),
        if (raw['level'] is num) 'Level ${n(raw['level'])}',
        if (_s(raw['difficulty']).isNotEmpty) _s(raw['difficulty']),
      ].join('   '),
    ].where((x) => x.isNotEmpty).toList();
    final left = goal?['leftMin'];
    final rate = raw['xpPerHour'];
    // The game's character screen order: Experience, Next Level, the four attributes, Defense, Damage, Life, Mana, the
    // resistances, then Gold. A value the bot has not read is left out; a real 0 is shown.
    String? v(Object? x) => x is num ? '${x.toInt()}' : null;
    final cells = <(String, String)>[
      for (final c in <(String, String?)>[
        ('Experience', v(raw['xp'])),
        ('Next Level', v(raw['xpNext'])),
        ('Strength', v(attrs?['str'])),
        ('Dexterity', v(attrs?['dex'])),
        ('Vitality', v(attrs?['vit'])),
        ('Energy', v(attrs?['energy'])),
        ('Defense', v(stats?['defense'])),
        (
          'Damage',
          dmg?['min'] is num && dmg?['max'] is num
              ? '${n(dmg!['min'])}-${n(dmg['max'])}'
              : null,
        ),
        (
          'Life',
          raw['life'] is num ? '${n(raw['life'])}/${n(raw['maxLife'])}' : null,
        ),
        (
          'Mana',
          raw['mana'] is num ? '${n(raw['mana'])}/${n(raw['maxMana'])}' : null,
        ),
        ('Fire', v(res?['fire'])),
        ('Cold', v(res?['cold'])),
        ('Lightning', v(res?['light'])),
        ('Poison', v(res?['poison'])),
        ('Gold', v(raw['gold'])),
        ('Stash', v(raw['stashGold'])),
      ])
        if (c.$2 != null) (c.$1, c.$2!),
    ];
    final whyLines = [
      for (final k in const ['now', 'change', 'next'])
        if (_s(why?[k]).isNotEmpty) _s(why![k]),
    ];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        CardBox(
          label: 'Hero ${who.join(', ')}',
          children: [
            _framed(context, [
              for (final w in who) Line(w),
              if (_s(raw['area']).isNotEmpty) Line(_s(raw['area']), dim: true),
              if (cells.isNotEmpty) StatGrid(cells),
              if (rate is num)
                Line('${rate.round()} xp/h', dim: true, small: true),
            ]),
          ],
        ),
        CardBox(
          label: 'What the hero is doing',
          children: [
            Line(
              _s(raw['stateLabel']).isNotEmpty
                  ? _s(raw['stateLabel'])
                  : _s(raw['activity']),
            ),
            if (goal != null)
              Line(
                'Order: ${_s(goal['text'])} (${[if (goal['pct'] is num) _pct(goal['pct']), if (left is num) '$left min left', '${n(goal['kills'])} kills'].join(', ')})',
                small: true,
              ),
            if (queue.isNotEmpty)
              Line('Next: ${queue.join(', ')}', dim: true, small: true),
            if (ex != null)
              Line(
                'Explored ${n(ex['visited'])} of ${n(ex['total'])} (${n(ex['pct'])}%)',
                dim: true,
                small: true,
              ),
            if (whyLines.isNotEmpty)
              Disclosure(
                label: 'Why',
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    for (final w in whyLines) Line(w, dim: true, small: true),
                  ],
                ),
              ),
          ],
        ),
        if (plan != null)
          CardBox(
            label: 'Build ${_s(plan['name'])}',
            children: [
              Line(_s(plan['name'])),
              if (_s(plan['style']).isNotEmpty ||
                  ((_m(plan['facts'])?['youWillSee'] as List?) ?? const [])
                      .isNotEmpty)
                Disclosure(
                  label: 'About this build',
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      if (_s(plan['style']).isNotEmpty)
                        Line(_s(plan['style']), dim: true, small: true),
                      for (final y
                          in (_m(plan['facts'])?['youWillSee'] as List?) ??
                              const [])
                        if (y is Map && y['text'] is String)
                          Line(
                            'Level ${n(y['clvl'])}: ${y['text']}',
                            dim: true,
                            small: true,
                          ),
                    ],
                  ),
                ),
            ],
          ),
      ],
    );
  }
}
