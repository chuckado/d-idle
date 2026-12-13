// Hero section (read-only): the fighting Loadout and the Codex of firsts. Data: GET /api/loadout and GET /api/codex.
// No buttons: editing the loadout stays on the bot's own page. No art, no emoji.
import 'package:flutter/widgets.dart';

import '../state/hero_plan.dart';
import '../state/live_model.dart';
import '../state/panel_models.dart';
import 'section_bits.dart';

class HeroSection extends StatelessWidget {
  const HeroSection({
    super.key,
    required this.loadout,
    required this.codex,
    this.live,
  });
  final LoadoutModel loadout;

  /// The Live model whose `/api/hero` reply feeds the status and plan cards; null leaves them out.
  final LiveModel? live;
  final CodexModel codex;

  @override
  Widget build(BuildContext context) => SectionPage(
    title: 'Hero',
    children: [
      if (live != null)
        ListenableBuilder(
          listenable: live!,
          builder: (c, _) {
            final h = live!.hero;
            return h == null || !h.known
                ? const SizedBox.shrink()
                : _Status(v: HeroPlanView(h.raw));
          },
        ),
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

class _Status extends StatelessWidget {
  const _Status({required this.v});
  final HeroPlanView v;
  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      const Heading('Right now'),
      CardBox(
        label: 'Hero status',
        children: [
          if (v.state.isNotEmpty) Line(v.state),
          if (v.difficulty.isNotEmpty)
            Line('Difficulty: ${v.difficulty}', dim: true, small: true),
          if (v.explored.isNotEmpty) Line(v.explored, dim: true, small: true),
          if (v.ether.isNotEmpty) Line(v.ether, dim: true, small: true),
          if (v.queue.isNotEmpty)
            Line('Up next: ${v.queue.join(', ')}', dim: true, small: true),
        ],
      ),
      if (v.hasWhy)
        CardBox(
          label: 'Why the hero does this',
          children: [
            if (v.now.isNotEmpty) Line(v.now),
            if (v.change.isNotEmpty) Line(v.change, dim: true, small: true),
            if (v.next.isNotEmpty) Line(v.next, dim: true, small: true),
          ],
        ),
      if (v.hasPlan) ...[
        const Heading('Build plan'),
        CardBox(
          label: 'Build plan ${v.planName}',
          children: [
            Line(v.planName),
            if (v.style.isNotEmpty) Line(v.style, dim: true, small: true),
            for (final m in v.milestones)
              Line(m.text, dim: true, small: true),
          ],
        ),
      ],
    ],
  );
}
