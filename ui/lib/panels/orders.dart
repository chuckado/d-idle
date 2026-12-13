// Orders section (read-only): the bot's own command list, what is blocked and what it does when the list is empty.
// Data: GET /api/commands (rows, blocked, plan, safety, paused). No cancel or verb buttons here.
import 'package:flutter/widgets.dart';

import '../state/panel_models.dart';
import 'section_bits.dart';

String stateWord(String s) => switch (s) {
  'queued' => 'Queued',
  'waiting' => 'Waiting',
  'active' => 'Active',
  'done' => 'Done',
  'failed' => 'Failed',
  'cancelled' => 'Cancelled',
  '' => '',
  _ => s[0].toUpperCase() + s.substring(1),
};

class OrdersPanel extends StatelessWidget {
  const OrdersPanel({super.key, required this.model});
  final CommandsModel model;

  @override
  Widget build(BuildContext context) => SectionPage(
    title: 'Orders',
    children: [
      ModelBody<CommandsView>(
        model: model,
        what: 'Orders',
        builder: (v) => Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (v.paused)
              const Note('Paused. The bot is not working through orders.'),
            if (v.safety.isNotEmpty) Note(v.safety),
            if (v.rows.isEmpty)
              const Note('No orders. The bot follows its own plan.')
            else
              for (final r in v.rows) _Row(r: r),
            for (final b in v.blocked) Note(b),
            if (v.plan.isNotEmpty) Note('Then: ${v.plan}'),
          ],
        ),
      ),
    ],
  );
}

class _Row extends StatelessWidget {
  const _Row({required this.r});
  final CommandRow r;
  @override
  Widget build(BuildContext context) {
    final meta = [
      stateWord(r.state),
      if (r.phase.isNotEmpty) r.phase,
      if (r.progressLabel.isNotEmpty) r.progressLabel,
      if (r.eta != null) 'about ${(r.eta! / 60).ceil()} min',
    ].where((x) => x.isNotEmpty).join(', ');
    return CardBox(
      label: '${r.text}: $meta',
      children: [
        Line(r.text),
        Line(meta, dim: true, small: true),
        if (r.why.isNotEmpty) Line(r.why, dim: true, small: true),
      ],
    );
  }
}
