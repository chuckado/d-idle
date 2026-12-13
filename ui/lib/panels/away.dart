// Welcome back: one to three headline sentences (deaths first and never hidden, then what waits for you, then the server's
// summary) and a collapsible timeline of the trips. No loading bar: until the reply arrives the card says so in words.
// Data: AwayView (state/away_model.dart, GET /api/return). U: the reply carries a cause per death but no post-mortem record.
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
          for (final h in heads) Line(h),
          if (v.deathNotes.isNotEmpty)
            Line(v.deathNotes.first, dim: true, small: true),
          if (v.trips.isNotEmpty || v.gaps.isNotEmpty)
            Disclosure(
              label: 'Timeline (${v.trips.length} trips)',
              child: Padding(
                padding: EdgeInsets.only(left: t.space('x3')),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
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
