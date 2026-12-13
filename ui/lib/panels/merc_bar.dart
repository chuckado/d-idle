// The mercenary line of the hero panel: GET /api/merc (watch.merc/1: state alive|dead|none, price, gold, need, the bot's own
// button, the open request) and the player's orders POST /api/merc/revive, /cancel and /claim (V internal/watch/mercapi.go).
// The bot decides when a button is on; this shows its label and reason and never invents an order. Revive spends gold, so it
// asks once more; Claim (the free Rogue) and Cancel do not. Every line after a press is the bot's own words.
import 'dart:async';

import 'package:flutter/widgets.dart';

import '../data/errors.dart';
import '../live/action_api.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';

class MercView {
  MercView(Map<String, dynamic> j)
    : state = j['state'] as String? ?? 'none',
      price = (j['price'] as num?)?.toInt() ?? 0,
      gold = (j['gold'] as num?)?.toInt() ?? 0,
      need = (j['need'] as num?)?.toInt() ?? 0,
      action = ((j['button'] as Map?)?['action']) as String? ?? 'none',
      label = ((j['button'] as Map?)?['label']) as String? ?? '',
      enabled = ((j['button'] as Map?)?['enabled']) as bool? ?? false,
      reason = ((j['button'] as Map?)?['reason']) as String? ?? '',
      request = ((j['request'] as Map?)?['state']) as String? ?? '',
      requestWhy = ((j['request'] as Map?)?['reason']) as String? ?? '';
  final String state, action, label, reason, request, requestWhy;
  final int price, gold, need;
  final bool enabled;
}

class MercModel extends ChangeNotifier {
  MercModel(this.read, this.actions, {this.poll = const Duration(seconds: 10)});
  final Future<Map<String, dynamic>> Function() read;
  final ActionApi actions;
  final Duration poll;

  MercView? view;

  /// False once the bot said it has no mercenary desk (503 or 404): the bar draws nothing.
  bool available = true;
  bool busy = false;
  String note = '';
  Timer? _timer;
  bool _disposed = false;

  void run() {
    load();
    if (poll > Duration.zero) _timer = Timer.periodic(poll, (_) => load());
  }

  Future<void> load() async {
    try {
      view = MercView(await read());
      available = true;
    } on ApiError catch (e) {
      if (e.kind == ApiErrorKind.notFound || e.status == 503) {
        available = false;
      }
    } catch (_) {}
    if (!_disposed) notifyListeners();
  }

  /// [verb] is revive, cancel or claim. Never throws; [note] gets the bot's words.
  Future<void> order(String verb) async {
    if (busy) return;
    if (!actions.hasToken) {
      note = 'Mercenary: the access token is missing';
      notifyListeners();
      return;
    }
    busy = true;
    notifyListeners();
    try {
      final r = await actions.send('/api/merc/$verb', const {});
      note = r.status == 404
          ? 'Mercenary: this bot cannot do that'
          : r.line('Mercenary $verb');
    } catch (_) {
      note = 'Mercenary $verb: the bot did not answer';
    }
    busy = false;
    await load();
  }

  @override
  void dispose() {
    _disposed = true;
    _timer?.cancel();
    super.dispose();
  }
}

class MercBar extends StatefulWidget {
  const MercBar({super.key, required this.model});
  final MercModel model;
  @override
  State<MercBar> createState() => _MercBarState();
}

class _MercBarState extends State<MercBar> {
  bool _armed = false;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: widget.model,
    builder: (c, _) {
      final m = widget.model;
      final v = m.view;
      if (!m.available || v == null) return const SizedBox.shrink();
      final t = TokenScope.of(c);
      final dim = TextStyle(
        color: t.color('textDim'),
        fontSize: t.type('small'),
      );
      final line = switch (v.state) {
        'dead' =>
          'Mercenary: dead. Revive costs ${v.price} gold (you have ${v.gold}).',
        'alive' => 'Mercenary: alive.',
        _ => 'No mercenary hired yet.',
      };
      final canRevive = v.action == 'request' && v.enabled && !m.busy;
      final canCancel = v.action == 'cancel' && v.enabled && !m.busy;
      return Padding(
        padding: EdgeInsets.only(top: t.space('x3')),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(line, key: const ValueKey('merc-line'), style: dim),
            if (v.request.isNotEmpty)
              Text(
                'Order: ${v.request}${v.requestWhy.isEmpty ? '' : ' (${v.requestWhy})'}',
                style: dim,
              ),
            SizedBox(height: t.space('x1')),
            Wrap(
              spacing: t.space('x2'),
              runSpacing: t.space('x1'),
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                if (v.state == 'none')
                  PanelButton(
                    'Claim mercenary',
                    m.busy ? null : () => m.order('claim'),
                    key: const ValueKey('merc-claim'),
                    semanticLabel: 'Claim the free mercenary',
                  ),
                if (v.action == 'request' && !_armed)
                  PanelButton(
                    v.label.isEmpty ? 'Revive mercenary' : v.label,
                    canRevive ? () => setState(() => _armed = true) : null,
                    key: const ValueKey('merc-revive'),
                    semanticLabel: 'Revive the mercenary',
                  ),
                if (v.action == 'request' && _armed) ...[
                  PanelButton(
                    'Confirm revive for ${v.price} gold',
                    m.busy
                        ? null
                        : () {
                            setState(() => _armed = false);
                            m.order('revive');
                          },
                    key: const ValueKey('merc-revive-confirm'),
                    danger: true,
                  ),
                  PanelButton(
                    'Cancel',
                    () => setState(() => _armed = false),
                    key: const ValueKey('merc-revive-back'),
                  ),
                ],
                if (v.action == 'cancel')
                  PanelButton(
                    v.label.isEmpty ? 'Cancel revive' : v.label,
                    canCancel ? () => m.order('cancel') : null,
                    key: const ValueKey('merc-cancel'),
                  ),
              ],
            ),
            if (v.action != 'none' && !v.enabled && v.reason.isNotEmpty)
              Text(v.reason, key: const ValueKey('merc-why'), style: dim),
            if (m.note.isNotEmpty)
              Semantics(
                liveRegion: true,
                child: Text(
                  m.note,
                  key: const ValueKey('merc-note'),
                  style: dim,
                ),
              ),
          ],
        ),
      );
    },
  );
}
