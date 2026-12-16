// Welcome back: one to three headline sentences (deaths first and never hidden, then what waits for you, then the server's
// summary) and a collapsible timeline of the trips. No loading bar: until the reply arrives the card says so in words.
// Data: AwayView (state/away_model.dart, GET /api/return). Contract 1.6 deathRecords give a post-mortem per death: one
// 'what happened' line, the last fight, and the last decisions behind one collapsible second level; older servers fall back
// to the cause strings. Unknown fields are left out, never shown as null.
import 'package:flutter/widgets.dart';

import '../state/away_model.dart';
import '../state/scoped_loader.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';
import 'whyline.dart' show Disclosure;

class AwayPanel extends StatelessWidget {
  const AwayPanel({super.key, required this.model});
  final ScopedLoader<AwayView> model;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: model,
    builder: (c, _) {
      final v = model.value;
      if (v == null) {
        return model.error.isEmpty
            ? const SizedBox.shrink()
            : const Line(
                'Since you left: unavailable.',
                dim: true,
                small: true,
              );
      }
      if (v.isEmpty) return const SizedBox.shrink();
      final t = TokenScope.of(c);
      final heads = v.headlines;
      return CardBox(
        label: 'Since you left. ${heads.join(' ')}',
        children: [
          const Heading('Since you left'),
          // One headline (deaths come first); the others sit behind the expand control.
          if (heads.isNotEmpty) Line(heads.first),
          if (v.records.isNotEmpty)
            for (final r in v.records) _PostMortem(r)
          else if (v.deathNotes.isNotEmpty)
            Line(v.deathNotes.first, dim: true, small: true),
          if (v.trips.isNotEmpty || v.gaps.isNotEmpty || heads.length > 1)
            Disclosure(
              label: v.trips.isEmpty
                  ? 'More'
                  : 'Timeline (${v.trips.length} trips)',
              child: Padding(
                padding: EdgeInsets.only(left: t.space('x3')),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    for (final h in heads.skip(1))
                      Line(h, dim: true, small: true),
                    for (final tr in v.trips) Line(_trip(tr), small: true),
                    for (final d in v.deathNotes.skip(1))
                      Line(d, dim: true, small: true),
                    for (final g in v.gaps)
                      Line('Not recorded: $g', dim: true, small: true),
                  ],
                ),
              ),
            ),
        ],
      );
    },
  );

  static String _trip(AwayTrip t) {
    final where = t.zones.isEmpty ? 'Trip' : t.zones.join(', ');
    final parts = [
      '${t.kills} kills',
      if (t.drops.isNotEmpty) '${t.drops.length} drops',
      if (t.deaths.isNotEmpty) 'died: ${t.deaths.join('; ')}',
    ];
    return '$where: ${parts.join(', ')}';
  }
}

/// One death: a plain sentence, the known last-fight facts, and the last decisions in a collapsible second level.
class _PostMortem extends StatelessWidget {
  const _PostMortem(this.r);
  final DeathRecord r;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final when = r.wall == null
        ? ''
        : ' (${_clock(DateTime.fromMillisecondsSinceEpoch(r.wall! * 1000))})';
    final fight = r.lastFight;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Line('${r.summary}$when', small: true),
        if (fight.isNotEmpty) Line('$fight.', dim: true, small: true),
        if (r.decisions.isNotEmpty)
          Disclosure(
            label: 'What the bot decided before (${r.lastDecisions.length})',
            child: Padding(
              padding: EdgeInsets.only(left: t.space('x3')),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  for (final d in r.lastDecisions)
                    Line(d, dim: true, small: true),
                ],
              ),
            ),
          ),
      ],
    );
  }

  static String _clock(DateTime d) =>
      '${d.hour.toString().padLeft(2, '0')}:${d.minute.toString().padLeft(2, '0')}';
}
