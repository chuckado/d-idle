// Earned automation, visible: every automation with its state in words (On, Off, or Locked with the condition and
// "have of need" progress as text and a bar), plus the next ladder unlock teaser. A locked row never hides; progress is
// words first, the bar is only a second cue. Data: UnlocksView (state/unlocks_model.dart).
import 'package:flutter/widgets.dart';

import '../state/scoped_loader.dart';
import '../state/unlocks_model.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';

class UnlocksPanel extends StatelessWidget {
  const UnlocksPanel({super.key, required this.model});
  final ScopedLoader<UnlocksView> model;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: model,
    builder: (c, _) {
      final v = model.value;
      if (v == null || v.isEmpty) return const SizedBox.shrink();
      final t = TokenScope.of(c);
      return CardBox(
        label: 'Automation',
        children: [
          const Heading('Automation'),
          for (final r in v.rows) _row(t, r),
          if (v.next != null)
            Line(
              'Next unlock: ${v.next!.title}${v.next!.teaser.isEmpty ? '' : '. ${v.next!.teaser}'}${v.next!.price > 0 ? ' (costs ${v.next!.price})' : ''}',
              dim: true,
              small: true,
            ),
        ],
      );
    },
  );

  Widget _row(Tokens t, AutoRow r) {
    final state = !r.unlocked
        ? 'Locked'
        : r.active
        ? 'On'
        : 'Off';
    final cond = r.unlocked
        ? r.text
        : '${r.unlockText.isEmpty ? r.text : r.unlockText} (${r.have} of ${r.need})';
    return Semantics(
      container: true,
      label: '${r.title}: $state. $cond',
      child: ExcludeSemantics(
        child: Padding(
          padding: EdgeInsets.only(bottom: t.space('x2')),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                '${r.title}: $state',
                style: TextStyle(
                  color: t.color(r.unlocked ? 'text' : 'textDim'),
                  fontSize: t.type('body'),
                ),
              ),
              Text(
                cond,
                style: TextStyle(
                  color: t.color('textDim'),
                  fontSize: t.type('small'),
                ),
              ),
              if (!r.unlocked && r.need > 0)
                Container(
                  key: ValueKey('unlock-bar-${r.id}'),
                  height: 4,
                  margin: EdgeInsets.only(top: t.space('x1')),
                  alignment: Alignment.centerLeft,
                  color: t.color('inset'),
                  child: FractionallySizedBox(
                    widthFactor: r.frac,
                    child: Container(color: t.color('xp')),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
