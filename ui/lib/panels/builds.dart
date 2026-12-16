// Builds section (card uibuilds): the plan the hero follows, the skills it spends points on (the plan's skill order with
// points so far of the total, the way the game's skill list reads), the plans of the hero's class and a Change button.
// Data and verbs: BuildsDesk (panel_models.dart). The bot's refusals are shown as it worded them. No game art.
import 'package:flutter/widgets.dart';

import '../data/client.dart';
import '../layout/window_class.dart';
import '../state/panel_models.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';

class BuildsPanel extends StatefulWidget {
  const BuildsPanel({super.key, this.client, this.desk});

  /// The real client; the panel then makes its own desk. Tests pass [desk] instead; neither means nothing to show.
  final ApiClient? client;
  final BuildsDesk? desk;

  @override
  State<BuildsPanel> createState() => _BuildsPanelState();
}

class _BuildsPanelState extends State<BuildsPanel> {
  BuildsDesk? _desk;
  bool _own = false;

  @override
  void initState() {
    super.initState();
    _desk = widget.desk;
    final c = widget.client;
    if (_desk == null && c != null) {
      _desk = buildsDesk(c);
      _own = true;
    }
    _desk?.load();
  }

  @override
  void dispose() {
    if (_own) _desk?.dispose();
    super.dispose();
  }

  /// Centred and capped by the window class like Live and Hero (card uirespbuilds). SectionPage's own 760 px limit made
  /// the column a left-aligned strip in wide windows; the shell already caps its content, so this only matters outside
  /// the shell. A bare host with unbounded width keeps the old 760 px column.
  Widget _framed(Widget Function(double maxWidth) page) => LayoutBuilder(
    builder: (c, box) {
      if (!box.maxWidth.isFinite) return page(760);
      final cap =
          contentCap(WindowClassScope.of(c), ContentKind.cards) ??
          double.infinity;
      final width = box.maxWidth < cap ? box.maxWidth : cap;
      return Padding(
        padding: EdgeInsets.symmetric(horizontal: (box.maxWidth - width) / 2),
        child: SizedBox(width: width, child: page(width)),
      );
    },
  );

  @override
  Widget build(BuildContext context) {
    final desk = _desk;
    if (desk == null) {
      return _framed(
        (w) => SectionPage(
          title: 'Builds',
          maxWidth: w,
          children: const [Note('Builds unavailable')],
        ),
      );
    }
    return ListenableBuilder(
      listenable: desk,
      builder: (c, _) {
        final v = desk.view;
        return _framed(
          (w) => SectionPage(
            title: 'Builds',
            maxWidth: w,
            children: [
              if (v == null)
                Note(desk.failed ? 'Builds unavailable' : 'Loading builds...')
              else ...[
                _Current(v: v),
                _HeroSkills(desk: desk),
                if (v.skills.isNotEmpty || v.unspentSkill > 0) _Skills(v: v),
                const Heading('Plans'),
                if (v.locked && !v.isDefault && v.sw != null && v.sw!.legal)
                  Note(v.sw!.sentence)
                else if (v.locked &&
                    !v.isDefault &&
                    v.sw != null &&
                    v.sw!.why.isNotEmpty)
                  Note(v.sw!.why),
                if (v.plans.isEmpty && v.community.isEmpty)
                  const Note('No plans for this class.')
                else ...[
                  for (final p in v.plans)
                    _PlanCard(key: ValueKey('plan-${p.id}'), p: p, desk: desk),
                  if (v.community.isNotEmpty) ...[
                    const Heading('Community orders'),
                    for (final p in v.community)
                      _PlanCard(
                        key: ValueKey('plan-${p.id}'),
                        p: p,
                        desk: desk,
                      ),
                  ],
                ],
              ],
              if (desk.note.isNotEmpty)
                Semantics(liveRegion: true, child: Note(desk.note)),
            ],
          ),
        );
      },
    );
  }
}

class _Current extends StatelessWidget {
  const _Current({required this.v});
  final BuildsView v;
  @override
  Widget build(BuildContext context) {
    final who = [
      if (v.level > 0) 'Level ${v.level}',
      if (v.cls.isNotEmpty) v.cls,
    ].join(' ');
    return CardBox(
      label: 'Current plan ${v.plan.isEmpty ? 'none' : v.plan}',
      children: [
        Line(v.plan.isEmpty ? 'No plan chosen' : v.plan),
        if (who.isNotEmpty) Line(who, dim: true, small: true),
        if (v.status.isNotEmpty) Line(v.status, dim: true, small: true),
        if (v.meter.isNotEmpty) Line(v.meter, dim: true, small: true),
        if (v.next.isNotEmpty) Line(v.next, dim: true, small: true),
        if (v.isDefault) const Line('Default plan', dim: true, small: true),
      ],
    );
  }
}

/// The hero's own skills (GET /api/skills), laid out as the game's skill screen: three trees, skill and points.
class _HeroSkills extends StatefulWidget {
  const _HeroSkills({required this.desk});
  final BuildsDesk desk;
  @override
  State<_HeroSkills> createState() => _HeroSkillsState();
}

class _HeroSkillsState extends State<_HeroSkills> {
  int _tab = 0;

  @override
  Widget build(BuildContext context) {
    final sk = widget.desk.skills;
    final head = sk != null && sk.unspent > 0
        ? 'Skills, ${sk.unspent} points left'
        : 'Skills';
    if (sk == null || sk.empty) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Heading(head),
          Note(sk == null ? 'Skills unavailable' : 'No skills yet'),
        ],
      );
    }
    final trees = sk.trees.where((t) => t.nodes.isNotEmpty).toList();
    return LayoutBuilder(
      builder: (c, box) {
        final wide = box.maxWidth >= 720;
        final t = TokenScope.of(c);
        final tab = _tab < trees.length ? _tab : 0;
        Widget tree(int i) => _TreeBox(i: i, tree: trees[i]);
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Heading(head),
            if (wide)
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  for (var i = 0; i < trees.length; i++) ...[
                    if (i > 0) SizedBox(width: t.space('x2')),
                    Expanded(child: tree(i)),
                  ],
                ],
              )
            else ...[
              Wrap(
                spacing: t.space('x2'),
                runSpacing: t.space('x2'),
                children: [
                  for (var i = 0; i < trees.length; i++)
                    PanelButton(
                      trees[i].title(i),
                      i == tab ? null : () => setState(() => _tab = i),
                      semanticLabel: trees[i].title(i),
                    ),
                ],
              ),
              SizedBox(height: t.space('x2')),
              tree(tab),
            ],
          ],
        );
      },
    );
  }
}

class _TreeBox extends StatelessWidget {
  const _TreeBox({required this.i, required this.tree});
  final int i;
  final SkillTree tree;
  @override
  Widget build(BuildContext context) {
    return CardBox(
      label: '${tree.title(i)}, ${tree.spent} points',
      children: [
        Line('${tree.title(i)}  ${tree.spent}', dim: true, small: true),
        for (final n in tree.nodes)
          Row(
            key: ValueKey('skill-${n.name}'),
            children: [
              Expanded(child: Line(n.name, dim: n.level == 0)),
              Line(
                n.bonus > 0 ? '${n.base}+${n.bonus}' : '${n.base}',
                dim: n.level == 0,
              ),
            ],
          ),
      ],
    );
  }
}

class _Skills extends StatelessWidget {
  const _Skills({required this.v});
  final BuildsView v;
  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const Heading('Plan:'),
        CardBox(
          label: 'Skills of the plan',
          children: [
            if (v.unspentSkill > 0)
              Line('${v.unspentSkill} skill points to spend', small: true),
            if (v.skills.isNotEmpty)
              StatGrid([
                for (final s in v.skills) (s.name, '${s.done} of ${s.total}'),
              ]),
          ],
        ),
      ],
    );
  }
}

class _PlanCard extends StatefulWidget {
  const _PlanCard({super.key, required this.p, required this.desk});
  final BuildPlan p;
  final BuildsDesk desk;
  @override
  State<_PlanCard> createState() => _PlanCardState();
}

class _PlanCardState extends State<_PlanCard> {
  bool _asking = false;

  @override
  Widget build(BuildContext context) {
    final p = widget.p;
    final desk = widget.desk;
    final t = TokenScope.of(context);
    final current = desk.isCurrent(p);
    final sw = desk.view?.sw;
    final respec =
        desk.view != null && desk.view!.locked && !desk.view!.isDefault;
    final line = p.sentence.isNotEmpty ? p.sentence : p.identity;
    return CardBox(
      label: '${p.name}${current ? ', current plan' : ''}',
      children: [
        Line(current ? '${p.name}  (current)' : p.name),
        if (line.isNotEmpty) Line(line, dim: true, small: true),
        if (!current)
          Padding(
            padding: EdgeInsets.only(top: t.space('x2')),
            child: Wrap(
              spacing: t.space('x2'),
              runSpacing: t.space('x2'),
              crossAxisAlignment: WrapCrossAlignment.center,
              children: _asking
                  ? [
                      Line(
                        respec && sw != null && sw.sentence.isNotEmpty
                            ? 'Change to ${p.name}? ${sw.sentence}'
                            : 'Change to ${p.name}?',
                        small: true,
                      ),
                      PanelButton(
                        'Yes',
                        desk.busy
                            ? null
                            : () {
                                setState(() => _asking = false);
                                desk.change(p);
                              },
                        semanticLabel: 'Yes, change to ${p.name}',
                      ),
                      PanelButton(
                        'No',
                        () => setState(() => _asking = false),
                        semanticLabel: 'Keep the current plan',
                      ),
                    ]
                  : [
                      PanelButton(
                        'Change',
                        desk.busy ? null : () => setState(() => _asking = true),
                        semanticLabel: 'Change to ${p.name}',
                      ),
                    ],
            ),
          ),
      ],
    );
  }
}
