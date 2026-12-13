// Hero section (read-only): the fighting Loadout and the Codex of firsts. Data: GET /api/loadout and GET /api/codex.
// No buttons: editing the loadout stays on the bot's own page. No art, no emoji.
import 'package:flutter/widgets.dart';

import '../state/live_model.dart';
import '../state/panel_models.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';

class HeroSection extends StatelessWidget {
  const HeroSection({
    super.key,
    required this.loadout,
    required this.codex,
    this.live,
    this.top,
  });
  final LoadoutModel loadout;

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
                  : HeroSheet(raw: h.raw);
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
  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      if (v.ceiling.isNotEmpty) Note(v.ceiling),
      if (v.problem.isNotEmpty) Note(v.problem),
      CardBox(
        label: 'How the hero fights',
        children: [
          if (v.summary.isEmpty)
            const Line('No fighting summary yet.', dim: true),
          for (final s in v.summary) Line(s),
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

class _Codex extends StatelessWidget {
  const _Codex({required this.v});
  final CodexView v;
  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      Line('${v.filled} of ${v.total} Act 1 entries'),
      if (v.recent.isEmpty)
        const Note('Nothing met yet. The bot fills the Codex as it plays.')
      else
        for (final e in v.recent)
          CardBox(
            label: 'Codex entry ${e.title}',
            children: [
              Line(e.title),
              if (e.label.isNotEmpty)
                Line('${e.label} (${e.source})', dim: true, small: true),
              if (e.tip.isNotEmpty) Line(e.tip, dim: true, small: true),
            ],
          ),
    ],
  );
}

String _pct(Object? v) =>
    v is num ? '${v.toStringAsFixed(v == v.roundToDouble() ? 0 : 1)}%' : '';

/// The hero's sheet from the /api/hero reply (V: internal/watch/hero.go Hero). Null stays "not read yet" or is left out;
/// a real 0 is shown as 0.
class HeroSheet extends StatelessWidget {
  const HeroSheet({super.key, required this.raw});
  final Map<String, dynamic> raw;

  Map<String, dynamic>? _m(Object? v) =>
      v is Map ? v.cast<String, dynamic>() : null;
  String _s(Object? v) => v is String ? v : '';

  @override
  Widget build(BuildContext context) {
    final stats = _m(raw['stats']);
    final attrs = _m(stats?['attrs']);
    final res = _m(stats?['resists']);
    final dmg = _m(stats?['damage']);
    final rd = _m(stats?['readiness']);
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
        if (raw['level'] is num) 'level ${n(raw['level'])}',
        if (_s(raw['difficulty']).isNotEmpty) _s(raw['difficulty']),
      ].join(', '),
    ].where((x) => x.isNotEmpty).toList();
    final xp = [
      if (raw['xpPct'] is num) '${_pct(raw['xpPct'])} to the next level',
      raw['xpPerHour'] is num
          ? '${(raw['xpPerHour'] as num).round()} experience per hour'
          : 'experience rate building up',
    ].join(', ');
    final left = goal?['leftMin'];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        CardBox(
          label: 'Hero ${who.join(', ')}',
          children: [
            if (who.isNotEmpty) Line(who.join('  -  ')),
            if (_s(raw['area']).isNotEmpty) Line(_s(raw['area']), dim: true),
            Line(xp, dim: true, small: true),
            Line(
              raw['gold'] is num
                  ? 'Gold ${n(raw['gold'])}'
                        '${raw['stashGold'] is num ? ', stash ${n(raw['stashGold'])}' : ''}'
                  : 'Gold not read yet',
              dim: true,
              small: true,
            ),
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
            if (_s(why?['now']).isNotEmpty) Line(_s(why!['now']), dim: true),
            if (_s(why?['change']).isNotEmpty)
              Line(_s(why!['change']), dim: true, small: true),
            if (_s(why?['next']).isNotEmpty)
              Line(_s(why!['next']), dim: true, small: true),
            if (goal != null)
              Line(
                'Order: ${_s(goal['text'])}'
                '${goal['pct'] is num ? ', ${_pct(goal['pct'])} of the time gone' : ''}'
                '${left is num ? ', $left min left' : ''}'
                ', ${n(goal['kills'])} kills',
                small: true,
              ),
            if (queue.isNotEmpty)
              Line('Next orders: ${queue.join(', ')}', dim: true, small: true),
            if (ex != null)
              Line(
                'Explored ${n(ex['visited'])} of ${n(ex['total'])} '
                '(${n(ex['pct'])}%, moves on at ${n(ex['threshold'])}%)',
                dim: true,
                small: true,
              ),
          ],
        ),
        CardBox(
          label: 'Defences and attributes',
          children: [
            if (stats == null)
              const Line('Not read from the game yet.', dim: true)
            else ...[
              if (attrs != null)
                Line(
                  'Str ${n(attrs['str'])}   Dex ${n(attrs['dex'])}   '
                  'Vit ${n(attrs['vit'])}   Energy ${n(attrs['energy'])}',
                ),
              if (res != null)
                Line(
                  'Resist fire ${n(res['fire'])}  cold ${n(res['cold'])}  '
                  'lightning ${n(res['light'])}  poison ${n(res['poison'])}',
                ),
              if (stats['defense'] is num || dmg != null)
                Line(
                  [
                    if (stats['defense'] is num)
                      'Defense ${n(stats['defense'])}',
                    if (dmg != null) 'Damage ${n(dmg['min'])}-${n(dmg['max'])}',
                  ].join('   '),
                  dim: true,
                  small: true,
                ),
              if (rd != null)
                Line(
                  'Readiness ${_s(rd['light'])}'
                  '${_s(rd['area']).isEmpty ? '' : ' in ${_s(rd['area'])}'}'
                  '${_s(rd['reason']).isEmpty ? '' : ': ${_s(rd['reason'])}'}',
                  dim: true,
                  small: true,
                ),
            ],
          ],
        ),
        if (plan != null)
          CardBox(
            label: 'Build ${_s(plan['name'])}',
            children: [
              Line(_s(plan['name'])),
              if (_s(plan['style']).isNotEmpty)
                Line(_s(plan['style']), dim: true, small: true),
              for (final y
                  in (_m(plan['facts'])?['youWillSee'] as List?) ?? const [])
                if (y is Map && y['text'] is String)
                  Line(
                    'Level ${n(y['clvl'])}: ${y['text']}',
                    dim: true,
                    small: true,
                  ),
            ],
          ),
      ],
    );
  }
}
