// Hero section (read-only): the fighting Loadout and the Codex of firsts. Data: GET /api/loadout and GET /api/codex.
// No buttons: editing the loadout stays on the bot's own page. No art, no emoji.
import 'package:flutter/widgets.dart';

import '../state/panel_models.dart';
import 'section_bits.dart';

class HeroSection extends StatelessWidget {
  const HeroSection({super.key, required this.loadout, required this.codex});
  final LoadoutModel loadout;
  final CodexModel codex;

  @override
  Widget build(BuildContext context) => SectionPage(
    title: 'Hero',
    children: [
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
    ],
  );
}

class _Loadout extends StatelessWidget {
  const _Loadout({required this.v});
  final LoadoutView v;
  @override
  Widget build(BuildContext context) {
    final gear = [v.weapon, v.armor, v.tier].where((x) => x.isNotEmpty);
    return Column(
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
            if (v.survival.isNotEmpty) Line(v.survival, dim: true, small: true),
          ],
        ),
        if (v.slots.isNotEmpty)
          CardBox(
            label: 'Skill order',
            children: [
              for (var i = 0; i < v.slots.length; i++)
                Line(
                  '${i + 1}. ${v.slots[i].label.isEmpty ? v.slots[i].skill : v.slots[i].label}'
                  '${v.slots[i].when.isEmpty ? '' : '  (${v.slots[i].when})'}',
                ),
            ],
          ),
        if (gear.isNotEmpty || v.merc.isNotEmpty)
          CardBox(
            label: 'Gear and mercenary',
            children: [
              if (gear.isNotEmpty) Line(gear.join(', ')),
              if (v.merc.isNotEmpty) Line(v.merc, dim: true),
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
