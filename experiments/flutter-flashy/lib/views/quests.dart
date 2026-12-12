// QUEST BOARD: quests with state chips and step progress; the selected quest's detail with Start.
import 'package:material_ui/material_ui.dart';

import '../data/fixture.dart';
import '../theme/tokens.dart';
import '../widgets/common.dart';
import '../widgets/icons.dart';
import 'live.dart' show StepTrack;

class QuestView extends StatefulWidget {
  const QuestView({super.key, required this.fx});
  final Fixture fx;

  @override
  State<QuestView> createState() => _QuestViewState();
}

class _QuestViewState extends State<QuestView> {
  late int _sel = widget.fx.quests.indexWhere(
    (q) => q.state == QuestState.ready,
  );

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final qs = widget.fx.quests;
    final done = qs.where((q) => q.state == QuestState.done).length;
    return Padding(
      padding: const EdgeInsets.all(Space.x6),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.end,
            children: [
              Semantics(
                header: true,
                child: Text(
                  'Quest board',
                  style: Txt.title.copyWith(color: t.text, fontSize: 26),
                ),
              ),
              const SizedBox(width: Space.x4),
              Padding(
                padding: const EdgeInsets.only(bottom: 3),
                child: Text(
                  'Act I · Normal',
                  style: Txt.body.copyWith(color: t.textDim),
                ),
              ),
              const Spacer(),
              for (final s in QuestState.values) ...[
                _Count(state: s, n: qs.where((q) => q.state == s).length),
                const SizedBox(width: Space.x4),
              ],
              Text(
                '$done of ${qs.length} done',
                style: Txt.numS.copyWith(color: t.textMute),
              ),
            ],
          ),
          const SizedBox(height: Space.x5),
          Expanded(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(
                  flex: 7,
                  child: ListView.separated(
                    padding: const EdgeInsets.only(
                      right: Space.x2,
                      bottom: Space.x2,
                    ),
                    itemCount: qs.length,
                    separatorBuilder: (_, _) =>
                        const SizedBox(height: Space.x3),
                    itemBuilder: (context, i) => _QuestRow(
                      quest: qs[i],
                      selected: i == _sel,
                      onTap: () => setState(() => _sel = i),
                    ),
                  ),
                ),
                const SizedBox(width: Space.x4),
                Expanded(flex: 5, child: _Detail(quest: qs[_sel])),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _Count extends StatelessWidget {
  const _Count({required this.state, required this.n});
  final QuestState state;
  final int n;
  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final c = _stateColor(t, state);
    return Row(
      children: [
        Container(
          width: 8,
          height: 8,
          decoration: BoxDecoration(shape: BoxShape.circle, color: c),
        ),
        const SizedBox(width: 6),
        Text('$n ${state.name}', style: Txt.numS.copyWith(color: t.textDim)),
      ],
    );
  }
}

Color _stateColor(DTokens t, QuestState s) => switch (s) {
  QuestState.ready => t.goldBright,
  QuestState.running => t.info,
  QuestState.held => t.warn,
  QuestState.done => t.good,
};

class _QuestRow extends StatefulWidget {
  const _QuestRow({
    required this.quest,
    required this.selected,
    required this.onTap,
  });
  final Quest quest;
  final bool selected;
  final VoidCallback onTap;

  @override
  State<_QuestRow> createState() => _QuestRowState();
}

class _QuestRowState extends State<_QuestRow> {
  bool _hover = false;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final q = widget.quest;
    final c = _stateColor(t, q.state);
    final dim = q.state == QuestState.held;
    final doneSteps = q.state == QuestState.done ? q.steps.length : q.at;
    return Semantics(
      button: true,
      selected: widget.selected,
      label: '${q.title}, ${q.state.name}, ${q.note}',
      child: MouseRegion(
        cursor: SystemMouseCursors.click,
        onEnter: (_) => setState(() => _hover = true),
        onExit: (_) => setState(() => _hover = false),
        child: GestureDetector(
          onTap: widget.onTap,
          child: AnimatedContainer(
            duration: const Duration(milliseconds: 140),
            padding: const EdgeInsets.fromLTRB(
              Space.x4,
              Space.x4,
              Space.x5,
              Space.x4,
            ),
            decoration: BoxDecoration(
              gradient: LinearGradient(
                colors: widget.selected
                    ? [
                        Color.alphaBlend(
                          t.gold.withValues(alpha: 0.12),
                          t.panelTop,
                        ),
                        t.panelBottom,
                      ]
                    : [
                        _hover ? const Color(0xFF201B16) : t.panelTop,
                        t.panelBottom,
                      ],
              ),
              borderRadius: BorderRadius.circular(Radii.lg),
              border: Border.all(
                color: widget.selected ? t.gold.withValues(alpha: 0.6) : t.line,
              ),
              boxShadow: t.panelShadow,
            ),
            child: Row(
              children: [
                _ActSeal(act: q.act, color: c, dim: dim),
                const SizedBox(width: Space.x4),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Flexible(
                            child: Text(
                              q.title,
                              style: Txt.itemName.copyWith(
                                color: dim ? t.textDim : t.text,
                                fontSize: 16,
                              ),
                              overflow: TextOverflow.ellipsis,
                            ),
                          ),
                          const SizedBox(width: Space.x3),
                          StateChip(q.state),
                        ],
                      ),
                      const SizedBox(height: Space.x1),
                      Text(q.note, style: Txt.small.copyWith(color: t.textDim)),
                      const SizedBox(height: Space.x3),
                      Row(
                        children: [
                          Expanded(
                            child: StepTrack(
                              total: q.steps.length,
                              done: doneSteps,
                              running: q.state == QuestState.running,
                            ),
                          ),
                          const SizedBox(width: Space.x3),
                          Text(
                            '$doneSteps / ${q.steps.length}',
                            style: Txt.numS.copyWith(color: t.textMute),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
                const SizedBox(width: Space.x5),
                SizedBox(
                  width: 96,
                  child: Align(
                    alignment: Alignment.centerRight,
                    child: switch (q.state) {
                      QuestState.ready => DButton(
                        'Start',
                        icon: Glyph.play,
                        kind: ButtonKind.primary,
                        dense: true,
                        onPressed: () {},
                      ),
                      QuestState.running => DButton(
                        'Pause',
                        icon: Glyph.pause,
                        dense: true,
                        onPressed: () {},
                      ),
                      QuestState.held => GlyphIcon(
                        Glyph.lock,
                        size: 18,
                        color: t.textMute,
                        semanticLabel: 'Held',
                      ),
                      QuestState.done => GlyphIcon(
                        Glyph.check,
                        size: 20,
                        color: t.good,
                        semanticLabel: 'Done',
                      ),
                    },
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

/// A small wax-seal style act marker: a ring tinted by quest state with the act numeral.
class _ActSeal extends StatelessWidget {
  const _ActSeal({required this.act, required this.color, required this.dim});
  final int act;
  final Color color;
  final bool dim;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    return Container(
      width: 44,
      height: 44,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        shape: BoxShape.circle,
        gradient: RadialGradient(
          colors: [
            color.withValues(alpha: dim ? 0.08 : 0.2),
            color.withValues(alpha: 0.02),
          ],
        ),
        border: Border.all(
          color: color.withValues(alpha: dim ? 0.35 : 0.7),
          width: 1.5,
        ),
      ),
      child: Text(
        const ['I', 'II', 'III', 'IV', 'V'][act - 1],
        style: Txt.title.copyWith(fontSize: 16, color: dim ? t.textDim : color),
      ),
    );
  }
}

class _Detail extends StatelessWidget {
  const _Detail({required this.quest});
  final Quest quest;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final q = quest;
    final doneSteps = q.state == QuestState.done ? q.steps.length : q.at;
    return Panel(
      padding: const EdgeInsets.all(Space.x6),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Row(
            children: [
              Text('ACT I QUEST', style: Txt.label.copyWith(color: t.textMute)),
              const Spacer(),
              StateChip(q.state),
            ],
          ),
          const SizedBox(height: Space.x2),
          Semantics(
            header: true,
            child: Text(
              q.title,
              style: Txt.title.copyWith(color: t.text, fontSize: 24),
            ),
          ),
          const SizedBox(height: Space.x1),
          Text(
            'Given by ${q.giver} · about 8 to 15 min · routine risk',
            style: Txt.body.copyWith(color: t.textDim),
          ),
          const SizedBox(height: Space.x5),
          Text('STEPS', style: Txt.label.copyWith(color: t.textMute)),
          const SizedBox(height: Space.x3),
          for (final (i, s) in q.steps.indexed)
            _StepLine(
              n: i + 1,
              text: s,
              done: i < doneSteps,
              current: i == doneSteps && q.state != QuestState.held,
              last: i == q.steps.length - 1,
            ),
          const SizedBox(height: Space.x5),
          Container(
            padding: const EdgeInsets.all(Space.x3),
            decoration: BoxDecoration(
              color: t.inset.withValues(alpha: 0.7),
              borderRadius: BorderRadius.circular(Radii.md),
              border: Border.all(color: t.line),
            ),
            child: Row(
              children: [
                GlyphIcon(Glyph.info, size: 15, color: t.info),
                const SizedBox(width: Space.x3),
                Expanded(
                  child: Text(
                    'Safe for a clvl 4 Sorceress. The hero walks to the Den, clears it and reports to Akara by itself.',
                    style: Txt.small.copyWith(color: t.textDim),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: Space.x5),
          if (q.state == QuestState.ready)
            DButton(
              'Start Den of Evil',
              icon: Glyph.play,
              kind: ButtonKind.primary,
              expand: true,
              autofocus: true,
              onPressed: () {},
            ),
          const SizedBox(height: Space.x2),
          Row(
            children: [
              Expanded(
                child: DButton(
                  'Start by itself: off',
                  kind: ButtonKind.secondary,
                  expand: true,
                  onPressed: () {},
                ),
              ),
              const SizedBox(width: Space.x2),
              DButton(
                'Hold',
                icon: Glyph.hourglass,
                kind: ButtonKind.ghost,
                onPressed: () {},
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _StepLine extends StatelessWidget {
  const _StepLine({
    required this.n,
    required this.text,
    required this.done,
    required this.current,
    required this.last,
  });
  final int n;
  final String text;
  final bool done, current, last;

  @override
  Widget build(BuildContext context) {
    final t = context.tk;
    final c = done ? t.gold : (current ? t.goldBright : t.lineStrong);
    return Semantics(
      label:
          'Step $n: $text, ${done ? 'done' : (current ? 'next' : 'not started')}',
      excludeSemantics: true,
      child: IntrinsicHeight(
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SizedBox(
              width: 24,
              child: Column(
                children: [
                  Container(
                    width: 24,
                    height: 24,
                    alignment: Alignment.center,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color: done
                          ? t.gold
                          : (current
                                ? t.gold.withValues(alpha: 0.15)
                                : const Color(0xFF1E1A15)),
                      border: Border.all(color: c, width: 1.5),
                    ),
                    child: done
                        ? GlyphIcon(Glyph.check, size: 13, color: t.onGold)
                        : Text(
                            '$n',
                            style: Txt.numS
                                .wt(650)
                                .copyWith(
                                  fontSize: 12,
                                  color: current ? t.goldBright : t.textDim,
                                ),
                          ),
                  ),
                  if (!last)
                    Expanded(
                      child: Container(
                        width: 1.5,
                        color: done ? t.gold.withValues(alpha: 0.6) : t.line,
                      ),
                    ),
                ],
              ),
            ),
            const SizedBox(width: Space.x3),
            Expanded(
              child: Padding(
                padding: EdgeInsets.only(top: 3, bottom: last ? 0 : Space.x4),
                child: Text(
                  text,
                  style: (current ? Txt.bodyStrong : Txt.body).copyWith(
                    color: current || done ? t.text : t.textDim,
                  ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
