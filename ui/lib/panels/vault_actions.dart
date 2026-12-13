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

enum _Armed { none, sell, identify }

class VaultActionBar extends StatefulWidget {
  const VaultActionBar({
    super.key,
    required this.api,
    required this.item,
    this.onChanged,
  });
  final ActionApi api;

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

  Future<void> _equip(VaultItem it) => _run(() async {
    final r = await widget.api.send('/api/vault/equip', {
      'ids': [it.id],
      'slot': 'auto',
    });
    if (!mounted) return;
    setState(() => _words = vaultWords('Equip', r));
    if (r.ok) widget.onChanged?.call();
  }, 'Equip');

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
    final armed = _armed != _Armed.none && it != null;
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
                PanelButton(
                  'Equip',
                  can ? () => _equip(it) : null,
                  key: const ValueKey('vault-equip'),
                  semanticLabel: 'Equip the selected vault item',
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
                  _armed == _Armed.sell
                      ? _ask
                      : 'Identify ${it.name} with stash gold? The bot says the price.',
                  key: const ValueKey('vault-ask'),
                  style: TextStyle(
                    color: t.color('warn'),
                    fontSize: t.type('small'),
                  ),
                ),
                PanelButton(
                  _armed == _Armed.sell ? 'Confirm sell' : 'Confirm identify',
                  _busy
                      ? null
                      : () => _armed == _Armed.sell ? _sell(it) : _identify(it),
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
                Text('Pick an item with the arrow keys.', style: dim),
            ],
          ),
          if (_words.isNotEmpty)
            Semantics(
              liveRegion: true,
              child: Padding(
                padding: EdgeInsets.only(top: t.space('x1')),
                child: Text(
                  _words,
                  key: const ValueKey('vault-words'),
                  style: dim,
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
