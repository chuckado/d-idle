// Orders section: the bot's own command list, what is blocked and what it does when the list is empty, plus the player's
// verbs when the model carries a desk: place an order (rest, fight here, farm an area), pay an above-range charter after
// an explicit yes, cancel a row after a confirm. Data: GET /api/commands; writes: POST /api/orders and each row's own
// cancel route (V internal/watch/http_answer.go, commands.go). Every outcome is the server's own words.
import 'package:flutter/widgets.dart';

import '../state/panel_models.dart';
import '../layout/window_class.dart';
import '../theme/tokens.dart';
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

class OrdersPanel extends StatefulWidget {
  const OrdersPanel({super.key, required this.model, this.desk});
  final CommandsModel model;

  /// Overrides the desk the model carries (tests); null and no desk on the model means read-only.
  final OrdersDesk? desk;

  @override
  State<OrdersPanel> createState() => _OrdersPanelState();
}

class _OrdersPanelState extends State<OrdersPanel> {
  /// Ended orders the player hid. Local to this window: the bot has no route to delete a finished row.
  final _dismissed = <String>{};

  OrdersDesk? get _desk {
    final m = widget.model;
    return widget.desk ?? (m is CommandsReadModel ? m.desk : null);
  }

  @override
  void initState() {
    super.initState();
    _desk?.loadOptions();
  }

  @override
  Widget build(BuildContext context) {
    final desk = _desk;
    return _Capped(
      child: (w) => SectionPage(
        maxWidth: w,
        title: 'Orders',
        children: [
          ModelBody<CommandsView>(
            model: widget.model,
            what: 'Orders',
            builder: (v) => Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (v.paused)
                  const Note('Paused. The bot is not working through orders.'),
                if (v.safety.isNotEmpty) Note(v.safety),
                if (v.rows.every((r) => _dismissed.contains(r.id)))
                  const Note('No orders. The bot follows its own plan.')
                else
                  for (final r in v.rows)
                    if (!_dismissed.contains(r.id))
                      _Row(
                        key: ValueKey('order-${r.id}'),
                        r: r,
                        desk: desk,
                        onDismiss: r.state == 'failed' || r.state == 'cancelled'
                            ? () => setState(() => _dismissed.add(r.id))
                            : null,
                      ),
                for (final b in v.blocked) Note(b),
                if (v.plan.isNotEmpty) Note('Then: ${v.plan}'),
              ],
            ),
          ),
          if (desk != null) _NewOrder(desk: desk),
        ],
      ),
    );
  }
}

class _Row extends StatefulWidget {
  const _Row({super.key, required this.r, required this.desk, this.onDismiss});
  final CommandRow r;
  final OrdersDesk? desk;

  /// Set for an ended order (failed or cancelled): hides the row in this window.
  final VoidCallback? onDismiss;
  @override
  State<_Row> createState() => _RowState();
}

class _RowState extends State<_Row> {
  bool _asking = false;

  @override
  Widget build(BuildContext context) {
    final r = widget.r;
    final desk = widget.desk;
    final meta = [
      stateWord(r.state),
      if (r.phase.isNotEmpty) r.phase,
      if (r.progressLabel.isNotEmpty) r.progressLabel,
      if (r.eta != null) 'about ${(r.eta! / 60).ceil()} min',
    ].where((x) => x.isNotEmpty).join(', ');
    final t = TokenScope.of(context);
    final canCancel = desk != null && r.cancelPath.isNotEmpty;
    return CardBox(
      label: '${r.text}: $meta',
      children: [
        Line(r.text),
        Line(meta, dim: true, small: true),
        if (r.why.isNotEmpty) Line(r.why, dim: true, small: true),
        if (canCancel)
          ListenableBuilder(
            listenable: desk,
            builder: (c, _) => Padding(
              padding: EdgeInsets.only(top: t.space('x2')),
              child: _asking
                  ? Wrap(
                      spacing: t.space('x2'),
                      runSpacing: t.space('x2'),
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        const Line('Cancel this order?', small: true),
                        PanelButton(
                          'Yes, cancel',
                          desk.busy
                              ? null
                              : () {
                                  setState(() => _asking = false);
                                  desk.cancel(r);
                                },
                          danger: true,
                          semanticLabel: 'Yes, cancel the order ${r.text}',
                        ),
                        PanelButton(
                          'Keep it',
                          () => setState(() => _asking = false),
                        ),
                      ],
                    )
                  : PanelButton(
                      'Cancel',
                      desk.busy ? null : () => setState(() => _asking = true),
                      danger: true,
                      semanticLabel: 'Cancel the order ${r.text}',
                    ),
            ),
          ),
        if (widget.onDismiss != null)
          Padding(
            padding: EdgeInsets.only(top: t.space('x2')),
            child: PanelButton(
              'Dismiss',
              widget.onDismiss,
              semanticLabel: 'Dismiss the ended order ${r.text}',
            ),
          ),
      ],
    );
  }
}

/// Rest in town, fight where the hero stands, or farm one area, for a time or until cancelled. The area list is the
/// server's (GET /api/orders areas), so a choice the bot would refuse is not offered.
class _NewOrder extends StatefulWidget {
  const _NewOrder({required this.desk});
  final OrdersDesk desk;
  @override
  State<_NewOrder> createState() => _NewOrderState();
}

class _NewOrderState extends State<_NewOrder> {
  String _area = '';
  int _minutes = 30;

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final d = widget.desk;
    return ListenableBuilder(
      listenable: d,
      builder: (c, _) {
        final o = d.options;
        final max = o?.maxMinutes ?? 240;
        final off = d.busy || d.pendingBody != null;
        final gap = t.space('x2');
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Heading('Give an order'),
            Wrap(
              spacing: gap,
              runSpacing: gap,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                PanelButton(
                  'Rest in town',
                  off ? null : () => d.place(kind: 'home'),
                ),
                PanelButton(
                  'Fight here for $_minutes min',
                  off ? null : () => d.place(kind: 'fight', minutes: _minutes),
                  semanticLabel: 'Fight here for $_minutes minutes',
                ),
                PanelButton(
                  'Shorter',
                  _minutes > 10 ? () => setState(() => _minutes -= 10) : null,
                  semanticLabel: 'Ten minutes shorter',
                ),
                PanelButton(
                  'Longer',
                  _minutes + 10 <= max
                      ? () => setState(() => _minutes += 10)
                      : null,
                  semanticLabel: 'Ten minutes longer',
                ),
              ],
            ),
            if (o != null && o.areas.isNotEmpty) ...[
              const Heading('Farm an area'),
              Wrap(
                spacing: gap,
                runSpacing: gap,
                children: [
                  for (final a in o.areas)
                    PanelButton(
                      a == _area ? '$a (chosen)' : a,
                      () => setState(() => _area = a),
                      semanticLabel: a == _area ? '$a, chosen' : 'Choose $a',
                    ),
                ],
              ),
              Padding(
                padding: EdgeInsets.only(top: gap),
                child: PanelButton(
                  _area.isEmpty
                      ? 'Farm (choose an area first)'
                      : 'Farm $_area for $_minutes min',
                  off || _area.isEmpty
                      ? null
                      : () =>
                            d.place(kind: 'go', area: _area, minutes: _minutes),
                ),
              ),
            ],
            if (d.pendingBody != null) ...[
              Note(d.charterText),
              Padding(
                padding: EdgeInsets.only(top: gap),
                child: Wrap(
                  spacing: gap,
                  children: [
                    PanelButton(
                      d.charterPrice > 0
                          ? 'Pay ${d.charterPrice} gold and go'
                          : 'Pay and go',
                      d.busy ? null : d.payCharter,
                      danger: true,
                    ),
                    PanelButton('Not now', d.declineCharter),
                  ],
                ),
              ),
            ],
            if (d.note.isNotEmpty)
              Semantics(liveRegion: true, child: Note(d.note)),
          ],
        );
      },
    );
  }
}

/// Centred and capped by the window class (card uirespsections), like builds.dart. A bare host with unbounded width
/// keeps the old 760 px column.
class _Capped extends StatelessWidget {
  const _Capped({required this.child});
  final Widget Function(double maxWidth) child;
  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (c, box) {
      if (!box.maxWidth.isFinite) return child(760);
      final cap =
          contentCap(WindowClassScope.of(c), ContentKind.list) ??
          double.infinity;
      final width = box.maxWidth < cap ? box.maxWidth : cap;
      return Align(
        alignment: Alignment.topCenter,
        child: SizedBox(width: width, child: child(width)),
      );
    },
  );
}
