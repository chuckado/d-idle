// Vault detail pane: a click selects an item and shows its tooltip card beside (wide) or over (narrow) the grid; a second
// click, Esc or the X closes it; the selection follows the item id through a data refresh. Read-only: no verb in the pane.
import 'dart:io';

import 'package:didle_ui/effects/glow.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

List<VaultItem> _items() => [
  for (final j in fixture('vault_grid')['items'] as List)
    VaultItem(j as Map<String, dynamic>),
];

Widget _app(VaultModel m, EffectsBudget b) => TokenScope(
  tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
  child: BudgetScope(
    budget: b,
    child: Directionality(
      textDirection: TextDirection.ltr,
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: VaultPanel(model: m, frozenGlow: 0.3),
      ),
    ),
  ),
);

void main() {
  Future<void> open(WidgetTester t, Size s, VaultModel m) async {
    t.view.physicalSize = s;
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final b = EffectsBudget();
    addTearDown(b.dispose);
    await t.pumpWidget(_app(m, b));
  }

  // The first cell of the list grid (60 px cells).
  Future<void> clickFirst(WidgetTester t) async {
    await t.tapAt(t.getTopLeft(find.byType(GridView)) + const Offset(30, 30));
    await t.pump();
  }

  final pane = find.byKey(const ValueKey('vault-detail'));

  for (final (label, size) in [
    ('wide', const Size(1000, 600)),
    ('narrow', const Size(420, 700)),
  ]) {
    testWidgets('$label: click shows the pane, click again closes', (t) async {
      final its = _items();
      final m = VaultModel(null)..seed(its);
      await open(t, size, m);
      expect(pane, findsNothing);
      await clickFirst(t);
      expect(pane, findsOneWidget);
      expect(
        find.descendant(of: pane, matching: find.text(its.first.name)),
        findsOneWidget,
      );
      expect(
        find.descendant(of: pane, matching: find.byType(GestureDetector)),
        findsOneWidget,
        reason: 'only the close button: no verbs',
      );
      await clickFirst(t);
      expect(pane, findsNothing);
    });
  }

  testWidgets('Esc and the X close the pane', (t) async {
    final m = VaultModel(null)..seed(_items());
    await open(t, const Size(1000, 600), m);
    await clickFirst(t);
    expect(pane, findsOneWidget);
    await t.sendKeyEvent(LogicalKeyboardKey.escape);
    await t.pump();
    expect(pane, findsNothing);
    await clickFirst(t);
    await t.tap(find.byKey(const ValueKey('vault-detail-close')));
    await t.pump();
    expect(pane, findsNothing);
  });

  testWidgets('selection survives a refresh while the item exists', (t) async {
    final its = _items();
    final m = VaultModel(null)..seed(its);
    await open(t, const Size(1000, 600), m);
    await clickFirst(t);
    final name = its.first.name;
    // The same items, one new item in front: the index moves, the selection stays on the id.
    final extra = VaultItem({'id': 'new1', 'name': 'Newcomer'});
    m.seed([extra, ...its]);
    await t.pump();
    expect(
      find.descendant(of: pane, matching: find.text(name)),
      findsOneWidget,
    );
    // The item goes away: the pane closes.
    m.seed([extra, ...its.skip(1)]);
    await t.pump();
    expect(pane, findsNothing);
  });
}
