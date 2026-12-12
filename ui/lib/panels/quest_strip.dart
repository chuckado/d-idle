// The quest strip of the Live view: the running chunk with its step progress, else the first offer, else why there is none.
// A pure function of the board; no animation.
import 'package:flutter/widgets.dart';

import '../live/live_api.dart';
import '../theme/tokens.dart';

String humanStep(String s) => s.replaceAll('_', ' ');

String stateWord(String s) => switch (s) {
  'in_progress' => 'Running',
  'blocked' => 'Blocked',
  'awaiting_handin' => 'Hand-in',
  '' => '',
  _ => s.replaceAll('_', ' '),
};

class QuestStrip extends StatelessWidget {
  const QuestStrip({super.key, required this.board, this.error = ''});
  final QuestBoard? board;
  final String error;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    final b = board;
    final lines = <Widget>[];
    var label = 'Quest: none';
    if (b == null) {
      final msg = error.isEmpty ? 'Loading quests...' : 'Quests unavailable';
      lines.add(Text(msg, style: dim));
      label = msg;
    } else if (!b.enabled) {
      final msg = b.reason.isEmpty ? 'The quest board is off.' : b.reason;
      lines.add(Text(msg, style: dim));
      label = 'Quests: $msg';
    } else if (b.strip != null) {
      final s = b.strip!;
      final head = '${s.quest}: ${s.title}';
      final step = s.stepCount > 0
          ? 'Step ${s.stepNo} of ${s.stepCount}  -  ${humanStep(s.step)}'
          : humanStep(s.step);
      lines.addAll([
        Row(
          children: [
            Expanded(
              child: Text(
                head,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  color: t.color('text'),
                  fontSize: t.type('body'),
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
            Text(
              stateWord(s.state),
              style: TextStyle(
                color: t.color(s.state == 'blocked' ? 'bad' : 'good'),
                fontSize: t.type('small'),
              ),
            ),
          ],
        ),
        SizedBox(height: t.space('x2')),
        _Steps(b: b, s: s, t: t),
        SizedBox(height: t.space('x1')),
        Text(
          s.npc.isEmpty ? step : '$step  -  ${s.npc}',
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
          style: dim,
        ),
        if (s.queued.isNotEmpty) Text(s.queued, style: dim),
      ]);
      label = '$head, $step';
    } else if (b.offerTitle.isNotEmpty) {
      final msg = 'Next: ${b.offerTitle} (${b.offerWord})';
      lines.add(Text(msg, style: dim));
      label = msg;
    } else {
      final msg = b.meterLine.isEmpty ? 'No quest on offer.' : b.meterLine;
      lines.add(Text(msg, style: dim));
      label = msg;
    }
    return Semantics(
      container: true,
      label: 'Quest strip. $label',
      child: ExcludeSemantics(
        child: Container(
          width: double.infinity,
          padding: EdgeInsets.all(t.space('x3')),
          decoration: BoxDecoration(
            color: t.color('inset'),
            borderRadius: BorderRadius.circular(t.radius('md')),
            border: Border.all(color: t.color('line')),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: lines,
          ),
        ),
      ),
    );
  }
}

/// One segment per step: done filled, the current one gold, the rest empty. Falls back to stepNo/stepCount.
class _Steps extends StatelessWidget {
  const _Steps({required this.b, required this.s, required this.t});
  final QuestBoard b;
  final QuestRun s;
  final Tokens t;
  @override
  Widget build(BuildContext context) {
    final st = b.steps.isNotEmpty
        ? [for (final x in b.steps) x.state]
        : [
            for (var i = 1; i <= s.stepCount; i++)
              i < s.stepNo ? 'done' : (i == s.stepNo ? 'now' : 'todo'),
          ];
    if (st.isEmpty) return const SizedBox.shrink();
    return Row(
      children: [
        for (final x in st)
          Expanded(
            child: Container(
              height: 6,
              margin: EdgeInsets.only(right: t.space('x1')),
              decoration: BoxDecoration(
                color: switch (x) {
                  'done' => t.color('good'),
                  'now' => t.color('gold'),
                  _ => t.color('line'),
                },
                borderRadius: BorderRadius.circular(t.radius('sm')),
              ),
            ),
          ),
      ],
    );
  }
}
