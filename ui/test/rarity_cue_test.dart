// Rarity is not colour alone: a vault cell of a coloured rarity carries a letter mark and a heavier edge, and the tooltip
// names the rarity as text.
import 'dart:io';

import 'package:didle_ui/effects/glow.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/theme/rarity_cue.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

const _qualities = ['normal', 'magic', 'rare', 'set', 'unique', 'crafted'];

List<VaultItem> _items() {
  final base =
      (fixture('vault_grid')['items'] as List).first as Map<String, dynamic>;
  return [
    for (var i = 0; i < _qualities.length; i++)
      VaultItem({...base, 'id': 'q$i', 'quality': _qualities[i]}),
  ];
}

Widget _app(VaultModel m, EffectsBudget b) => TokenScope(
  tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
  child: BudgetScope(
    budget: b,
    child: Directionality(
      textDirection: TextDirection.ltr,
      child: ColoredBox(
        color: const Color(0xFF0B0908),
        child: VaultPanel(model: m, frozenGlow: 0.3),
      ),
    ),
  ),
);

void main() {
  test('names, marks and edges are distinct per coloured rarity', () {
    const coloured = [
      Rarity.magic,
      Rarity.rare,
      Rarity.set,
      Rarity.unique,
      Rarity.crafted,
    ];
    expect({for (final r in coloured) rarityName(r)}.length, 5);
    expect({for (final r in coloured) rarityMark(r)}.length, 5);
    expect(rarityName(Rarity.normal), isNull);
    expect(rarityMark(Rarity.low), isNull);
    expect(rarityEdge(Rarity.unique), greaterThan(rarityEdge(Rarity.rare)));
    expect(rarityEdge(Rarity.rare), greaterThan(rarityEdge(Rarity.normal)));
  });

  testWidgets('cells carry a mark for every coloured rarity, none for normal', (
    t,
  ) async {
    t.view.physicalSize = const Size(560, 520);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final b = EffectsBudget();
    addTearDown(b.dispose);
    final m = VaultModel(null)..seed(_items(), total: 6);
    await t.pumpWidget(_app(m, b));
    expect(find.byKey(const ValueKey('rarity-mark-0')), findsNothing);
    for (var i = 1; i < _qualities.length; i++) {
      expect(find.byKey(ValueKey('rarity-mark-$i')), findsOneWidget);
    }
    expect(
      (t.widget(find.byKey(const ValueKey('rarity-mark-2'))) as Text).data,
      'R',
    );
  });

  testWidgets('the tooltip names the rarity as text', (t) async {
    t.view.physicalSize = const Size(560, 520);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final b = EffectsBudget();
    addTearDown(b.dispose);
    final m = VaultModel(null)..seed(_items(), total: 6);
    await t.pumpWidget(_app(m, b));
    for (var i = 0; i < 3; i++) {
      await t.sendKeyEvent(
        LogicalKeyboardKey.arrowRight,
      ); // cursor on the rare cell
    }
    await t.pump(const Duration(milliseconds: 450));
    await t.pump();
    // Two copies since card vaultdetail: the detail pane (at once) and the tooltip (after 400 ms).
    expect(find.byKey(const ValueKey('rarity-name')), findsNWidgets(2));
    expect(find.text('Rare'), findsNWidgets(2));
  });
}
