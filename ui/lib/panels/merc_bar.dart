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
      name = j['name'] as String? ?? '',
      level = (j['level'] as num?)?.toInt() ?? 0,
      life = (j['life'] as num?)?.toInt() ?? 0,
      lifeMax = (j['life_max'] as num?)?.toInt() ?? 0,
      lifePct = (j['lifePct'] as num?)?.toInt().clamp(0, 100),
      kind = j['kind'] as String? ?? '',
      request = ((j['request'] as Map?)?['state']) as String? ?? '',
      requestWhy = ((j['request'] as Map?)?['reason']) as String? ?? '';
  final String state, action, label, reason, request, requestWhy, name, kind;
  final int price, gold, need, level, life, lifeMax;

  /// Life 0-100 from the wire's lifePct; null when not read (0 is a dead merc).
  final int? lifePct;
  final bool enabled;
}

extension MercLine on MercView {
  /// The game's merc terms: name, level, life; a dead one carries a marker. Fields the wire lacks are left out (V internal/watch/mercapi.go:
  /// name, level, lifePct and kind are optional; life/life_max is the older spelling).
  String get line {
    if (state == 'none') return 'No mercenary';
    final p = <String>[
      name.isNotEmpty ? name : (kind.isNotEmpty ? kind : 'Mercenary'),
      if (level > 0) 'Lv $level',
      if (lifePct != null)
        'Life $lifePct%'
      else if (lifeMax > 0)
        'Life $life/$lifeMax',
      if (state == 'dead') '[dead]',
    ];
    return p.join('  ');
  }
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

  /// False when the note is a refusal or an error: it then sits behind the Why control.
  bool noteOk = true;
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
      noteOk = false;
      notifyListeners();
      return;
    }
    busy = true;
    notifyListeners();
    try {
      final r = await actions.send('/api/merc/$verb', const {});
      noteOk = r.status < 300;
      note = r.status == 404
          ? 'Mercenary: this bot cannot do that'
          : r.line('Mercenary $verb');
    } catch (_) {
      noteOk = false;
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

/// The cost sits on the button: the bot's own label plus the price (the gold comes from the same reply).
String _withCost(MercView v) {
  final l = v.label.isEmpty ? 'Revive mercenary' : v.label;
  return v.price > 0 ? '$l, ${v.price} gold' : l;
}

class _MercBarState extends State<MercBar> {
  bool _armed = false, _why = false;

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
      final okNote = m.note.isNotEmpty && m.noteOk;
      // The bot's refusal words, verbatim, behind the Why control.
      final why = !m.noteOk && m.note.isNotEmpty
          ? m.note
          : (v.action != 'none' && !v.enabled ? v.reason : '');
      final canRevive = v.action == 'request' && v.enabled && !m.busy;
      final canCancel = v.action == 'cancel' && v.enabled && !m.busy;
      return Padding(
        padding: EdgeInsets.only(top: t.space('x3')),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(v.line, key: const ValueKey('merc-line'), style: dim),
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
                    _withCost(v),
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
            if (why.isNotEmpty) ...[
              PanelButton(
                _why ? 'Hide' : 'Why',
                () => setState(() => _why = !_why),
                key: const ValueKey('merc-why-toggle'),
                semanticLabel: 'Why the mercenary order is not possible',
              ),
              if (_why)
                Semantics(
                  liveRegion: true,
                  child: Text(why, key: const ValueKey('merc-why'), style: dim),
                ),
            ],
            if (okNote)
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
