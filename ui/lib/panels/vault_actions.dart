// The Vault item verbs: Sell (quote first, then a confirm), Equip and Identify with stash gold (confirm). They act on the
// item under the grid cursor and post through the answer-listener seam ([ActionApi]); the token only ever goes into the
// request header there. Every line shown is the bot's own words (V internal/watch/vaultapi.go, ADR 0029). The player
// decides: nothing here runs on its own, and a verb that spends gold or removes a record asks once more.
import 'package:flutter/widgets.dart';

import '../live/action_api.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';
import 'vault.dart';

/// The bot's words for a vault reply: the sale or gold order line, else the first failure, else the common line.
String vaultWords(String label, ActionReply r) {
  final b = r.body;
  final sale = b['sale'];
  if (sale is Map && '${sale['line'] ?? ''}'.isNotEmpty) {
    return '$label: ${sale['line']}';
  }
  final order = b['order'];
  if (order is Map && '${order['line'] ?? ''}'.isNotEmpty) {
    return '$label: ${order['line']}';
  }
  final failed = b['failed'];
  if (failed is List && failed.isNotEmpty && failed.first is Map) {
    final e = '${(failed.first as Map)['error'] ?? ''}';
    if (e.isNotEmpty) return '$label: $e';
  }
  final worn = b['equipped'];
  if (r.ok && worn is List && worn.isNotEmpty && worn.first is Map) {
    final m = worn.first as Map;
    final off = (m['removed'] as List?)?.length ?? 0;
    return '$label: worn in ${m['slot']}'
        '${off > 0 ? ', $off piece${off == 1 ? '' : 's'} back in the vault' : ''}';
  }
  return r.line(label);
}

/// The pieces the player marked for "Wear set" (id to name); lives with the panel so it survives the cursor moving.
class WearSet extends ChangeNotifier {
  final Map<String, String> items = {};
  bool has(String id) => items.containsKey(id);
  void toggle(VaultItem it) {
    if (items.remove(it.id) == null) items[it.id] = it.name;
    notifyListeners();
  }

  void clear() {
    items.clear();
    notifyListeners();
  }
}

/// Words for a Wear set reply: what was worn and, per refused piece, the bot's own reason.
String wearWords(ActionReply r) {
  final b = r.body;
  final done = (b['done'] as List?)?.length ?? 0;
  final failed = [
    for (final f in (b['failed'] as List?) ?? const [])
      if (f is Map) '${f['error'] ?? f['code'] ?? ''}',
  ].where((e) => e.isNotEmpty).toList();
  if (done == 0 && failed.isEmpty) return r.line('Wear set');
  return 'Wear set: $done piece${done == 1 ? '' : 's'} ordered'
      '${failed.isEmpty ? '' : '. Left in the vault: ${failed.join('; ')}'}';
}

enum _Armed { none, sell, identify, discard, wearSet }

class VaultActionBar extends StatefulWidget {
  const VaultActionBar({
    super.key,
    required this.api,
    required this.item,
    this.onChanged,
    this.wear,
  });
  final ActionApi api;

  /// The marked Wear set; null leaves the set verbs out.
  final WearSet? wear;

  /// The item under the cursor; null disables the verbs.
  final VaultItem? item;

  /// Called after a verb the bot accepted (the panel re-reads the vault).
  final VoidCallback? onChanged;

  @override
  State<VaultActionBar> createState() => _VaultActionBarState();
}

class _VaultActionBarState extends State<VaultActionBar> {
  _Armed _armed = _Armed.none;
  bool _busy = false;
  bool _needAck = false;
  String _words = '';
  String _ask = '';
  static int _seq = 0;

  Future<void> _run(Future<void> Function() f, String label) async {
    setState(() => _busy = true);
    try {
      await f();
    } catch (e) {
      if (mounted) setState(() => _words = '$label: the bot did not answer');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _quote(VaultItem it) => _run(() async {
    final r = await widget.api.send('/api/vault/sellquote', {
      'ids': [it.id],
    });
    if (!mounted) return;
    final b = r.body;
    final why = '${b['why'] ?? ''}';
    final count = (b['count'] as num?)?.toInt() ?? 0;
    if (!r.ok || why.isNotEmpty || count == 0) {
      final reasons = b['reasons'];
      final rs = reasons is List && reasons.isNotEmpty && reasons.first is Map
          ? '${(reasons.first as Map)['why'] ?? ''}'
          : '';
      final why2 = why.isNotEmpty ? why : rs;
      setState(
        () => _words = why2.isNotEmpty
            ? 'Sell: $why2'
            : (r.ok ? 'Sell: nothing to sell' : r.line('Sell')),
      );
      return;
    }
    setState(() {
      _armed = _Armed.sell;
      _needAck = b['needConfirm'] as bool? ?? false;
      _ask =
          'Sell ${widget.item?.name ?? 'this item'} for ${b['total']} gold? Stash after: ${b['stashAfter']}.';
      _words = '';
    });
  }, 'Sell');

  Future<void> _sell(VaultItem it) => _run(() async {
    final r = await widget.api.send('/api/vault/sell', {
      'ids': [it.id],
      'confirm': true,
      'ack': _needAck,
      'orderId': 'ui-${DateTime.now().millisecondsSinceEpoch}-${_seq++}',
    });
    if (!mounted) return;
    setState(() {
      _armed = _Armed.none;
      _words = vaultWords('Sell', r);
    });
    if (r.ok) widget.onChanged?.call();
  }, 'Sell');

  Future<void> _equip(VaultItem it, {String slot = 'auto'}) => _run(() async {
    final r = await widget.api.send('/api/vault/equip', {
      'ids': [it.id],
      'slot': slot,
    });
    if (!mounted) return;
    setState(() => _words = vaultWords('Equip', r));
    if (r.ok) widget.onChanged?.call();
  }, 'Equip');

  Future<void> _wearSet() => _run(() async {
    final ids = widget.wear!.items.keys.toList();
    final r = await widget.api.send('/api/vault/equip', {'ids': ids});
    if (!mounted) return;
    setState(() {
      _armed = _Armed.none;
      _words = wearWords(r);
    });
    if (r.ok) {
      widget.wear!.clear();
      widget.onChanged?.call();
    }
  }, 'Wear set');

  Future<void> _pin(VaultItem it) => _run(() async {
    final label = it.pin ? 'Unpin' : 'Pin';
    final r = await widget.api.send(
      it.pin ? '/api/vault/unpin' : '/api/vault/pin',
      {
        'ids': [it.id],
      },
    );
    if (!mounted) return;
    setState(() => _words = vaultWords(label, r));
    if (r.ok) widget.onChanged?.call();
  }, it.pin ? 'Unpin' : 'Pin');

  Future<void> _discard(VaultItem it) => _run(() async {
    final r = await widget.api.send('/api/vault/discard', {
      'ids': [it.id],
      'confirm': true,
    });
    if (!mounted) return;
    setState(() {
      _armed = _Armed.none;
      _words = vaultWords('Discard', r);
    });
    if (r.ok) {
      widget.wear?.items.remove(it.id);
      widget.onChanged?.call();
    }
  }, 'Discard');

  Future<void> _identify(VaultItem it) => _run(() async {
    final r = await widget.api.send('/api/vault/revealgold', {
      'ids': [it.id],
      'confirm': true,
    });
    if (!mounted) return;
    setState(() {
      _armed = _Armed.none;
      _words = vaultWords('Identify', r);
    });
    if (r.ok) widget.onChanged?.call();
  }, 'Identify');

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final it = widget.item;
    final can = it != null && !_busy && widget.api.hasToken;
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    final armed =
        _armed != _Armed.none && (it != null || _armed == _Armed.wearSet);
    return Padding(
      padding: EdgeInsets.only(top: t.space('x2')),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: t.space('x2'),
            runSpacing: t.space('x1'),
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (!armed) ...[
                PanelButton(
                  'Sell',
                  can ? () => _quote(it) : null,
                  key: const ValueKey('vault-sell'),
                  semanticLabel: 'Sell the selected vault item',
                ),
                if (it?.isRing ?? false) ...[
                  PanelButton(
                    'Equip left',
                    can ? () => _equip(it, slot: 'left') : null,
                    key: const ValueKey('vault-equip-left'),
                    semanticLabel: 'Equip the selected ring on the left hand',
                  ),
                  PanelButton(
                    'Equip right',
                    can ? () => _equip(it, slot: 'right') : null,
                    key: const ValueKey('vault-equip-right'),
                    semanticLabel: 'Equip the selected ring on the right hand',
                  ),
                ] else
                  PanelButton(
                    'Equip',
                    can ? () => _equip(it) : null,
                    key: const ValueKey('vault-equip'),
                    semanticLabel: 'Equip the selected vault item',
                  ),
                if (widget.wear != null) ...[
                  PanelButton(
                    it != null && widget.wear!.has(it.id)
                        ? 'Remove from set'
                        : 'Add to set',
                    it == null ? null : () => widget.wear!.toggle(it),
                    key: const ValueKey('vault-set-toggle'),
                    semanticLabel:
                        'Add or remove the selected item in the set to wear',
                  ),
                  PanelButton(
                    'Wear set (${widget.wear!.items.length})',
                    widget.api.hasToken &&
                            !_busy &&
                            widget.wear!.items.length > 1
                        ? () => setState(() {
                            _armed = _Armed.wearSet;
                            _words = '';
                          })
                        : null,
                    key: const ValueKey('vault-wear-set'),
                    semanticLabel: 'Wear all the items in the set',
                  ),
                ],
                PanelButton(
                  it?.pin ?? false ? 'Unpin' : 'Pin',
                  can ? () => _pin(it) : null,
                  key: const ValueKey('vault-pin'),
                  semanticLabel: 'Pin or unpin the selected vault item',
                ),
                PanelButton(
                  'Discard',
                  can
                      ? () => setState(() {
                          _armed = _Armed.discard;
                          _words = '';
                        })
                      : null,
                  key: const ValueKey('vault-discard'),
                  semanticLabel: 'Discard the selected vault item',
                ),
                PanelButton(
                  'Identify (gold)',
                  can && !it.identified ? () => _armIdentify(it) : null,
                  key: const ValueKey('vault-identify'),
                  semanticLabel:
                      'Identify the selected vault item with stash gold',
                ),
              ] else ...[
                Text(
                  switch (_armed) {
                    _Armed.sell => _ask,
                    _Armed.discard =>
                      'Discard ${it?.name} from the vault? The bot archives the record first, but the item is gone from your list.',
                    _Armed.wearSet =>
                      'Wear ${widget.wear!.items.length} pieces (${widget.wear!.items.values.join(', ')})? The bot swaps them in and says what went back to the vault.',
                    _ =>
                      'Identify ${it?.name} with stash gold? The bot says the price.',
                  },
                  key: const ValueKey('vault-ask'),
                  style: TextStyle(
                    color: t.color('warn'),
                    fontSize: t.type('small'),
                  ),
                ),
                PanelButton(
                  switch (_armed) {
                    _Armed.sell => 'Confirm sell',
                    _Armed.discard => 'Confirm discard',
                    _Armed.wearSet => 'Confirm wear set',
                    _ => 'Confirm identify',
                  },
                  _busy
                      ? null
                      : switch (_armed) {
                          _Armed.sell => () => _sell(it!),
                          _Armed.discard => () => _discard(it!),
                          _Armed.wearSet => _wearSet,
                          _ => () => _identify(it!),
                        },
                  key: const ValueKey('vault-confirm'),
                  danger: true,
                ),
                PanelButton(
                  'Cancel',
                  _busy ? null : () => setState(() => _armed = _Armed.none),
                  key: const ValueKey('vault-cancel'),
                ),
              ],
              if (!widget.api.hasToken)
                Text('No access token: the verbs are off.', style: dim)
              else if (it == null)
                Text(
                  'Click an item, or pick one with the arrow keys.',
                  style: dim,
                ),
            ],
          ),
          // One line is always reserved, so a result or an error does not push the grid down.
          SizedBox(
            height: t.type('small') * 1.5 + t.space('x1'),
            child: _words.isEmpty
                ? null
                : Semantics(
                    liveRegion: true,
                    child: Padding(
                      padding: EdgeInsets.only(top: t.space('x1')),
                      child: Text(
                        _words,
                        key: const ValueKey('vault-words'),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: dim,
                      ),
                    ),
                  ),
          ),
        ],
      ),
    );
  }

  void _armIdentify(VaultItem it) => setState(() {
    _armed = _Armed.identify;
    _words = '';
  });
}
