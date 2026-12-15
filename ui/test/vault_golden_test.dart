// Vault panel: one golden per state (loading, empty, error, grid, grid with the rare tooltip and glow at a frozen phase),
// plus keyboard and 400 ms tooltip behaviour. The test font is Ahem (blocks): goldens pin layout, colours and the glow,
// not glyph shapes; the real window shot shows the text. Regenerate: flutter test --update-goldens test/vault_golden_test.dart
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/effects/glow.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'golden_guard.dart';

Widget _app(VaultModel m, EffectsBudget b, {double? frozen}) => TokenScope(
  tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
  child: BudgetScope(
    budget: b,
    child: Directionality(
      textDirection: TextDirection.ltr,
      child: ColoredBox(
        color: const Color(0xFF0B0908),
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: VaultPanel(model: m, frozenGlow: frozen),
        ),
      ),
    ),
  ),
);

List<VaultItem> _items() => [
  for (final j in fixture('vault_grid')['items'] as List)
    VaultItem(j as Map<String, dynamic>),
];

void main() {
  EffectsBudget newBudget() {
    final b = EffectsBudget();
    addTearDown(b.dispose);
    return b;
  }

  Future<void> size(WidgetTester t) async {
    t.view.physicalSize = const Size(560, 520);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
  }

  Future<void> golden(WidgetTester t, String name) => expectLater(
    find.byType(VaultPanel),
    osGolden('goldens/${Platform.operatingSystem}/vault_$name.png'),
  );

  testWidgets('loading state', (t) async {
    await size(t);
    await t.pumpWidget(_app(VaultModel(null), newBudget()));
    expect(find.text('Loading the vault...'), findsOneWidget);
    await golden(t, 'loading');
  });

  testWidgets('empty state', (t) async {
    await size(t);
    final m = VaultModel(null)..seed(const []);
    await t.pumpWidget(_app(m, newBudget()));
    expect(find.text('The vault is empty.'), findsOneWidget);
    await golden(t, 'empty');
  });

  testWidgets('error state with retry', (t) async {
    await size(t);
    final m = VaultModel(null)..fail('connection refused');
    await t.pumpWidget(_app(m, newBudget()));
    expect(find.textContaining('connection refused'), findsOneWidget);
    expect(find.text('Retry'), findsOneWidget);
    await golden(t, 'error');
  });

  testWidgets('grid state', (t) async {
    await size(t);
    final m = VaultModel(null)..seed(_items(), total: 140);
    await t.pumpWidget(_app(m, newBudget(), frozen: 0.3));
    expect(find.text('140 items'), findsOneWidget);
    await golden(t, 'grid');
  });

  testWidgets('keyboard cursor, tooltip after 400 ms, glow, plain fallback', (
    t,
  ) async {
    await size(t);
    final its = _items();
    final rare = its.indexWhere((i) => i.quality == 'rare');
    final m = VaultModel(null)..seed(its, total: 140);
    await t.pumpWidget(_app(m, newBudget(), frozen: 0.3));
    await RarityGlow.load(); // the shader asset; null (plain rim) is also a legal outcome
    for (var i = 0; i <= rare; i++) {
      await t.sendKeyEvent(LogicalKeyboardKey.arrowRight);
    }
    await t.pump(const Duration(milliseconds: 300));
    // The detail pane (card vaultdetail) shows the card at once; the tooltip is the second copy after 400 ms.
    expect(
      find.textContaining('Item level'),
      findsOneWidget,
      reason: 'under 400 ms: the pane only',
    );
    await t.pump(const Duration(milliseconds: 150));
    await t.pump();
    expect(find.textContaining('Item level'), findsNWidgets(2));
    await golden(t, 'tooltip_rare');
    await t.sendKeyEvent(LogicalKeyboardKey.escape);
    await t.pump();
    expect(find.textContaining('Item level'), findsNothing);
  });

  test('tipView parses; a reply without it falls back to the row', () {
    final j = jsonDecode(
      File('test/fixtures/vault_item_tipview.json').readAsStringSync(),
    ) as Map<String, dynamic>;
    final tip = VaultTip.fromJson(j['tipView'] as Map<String, dynamic>);
    expect(tip.rarity, Rarity.unique);
    expect(tip.lines.first.k, 'type');
    final it = VaultItem(
      (fixture('vault_grid')['items'] as List).first as Map<String, dynamic>,
    );
    expect(VaultTip.fromItem(it).title, it.name);
  });

  testWidgets('the glow stops with the budget (no frames when idle)', (
    t,
  ) async {
    await size(t);
    final b = EffectsBudget(idleAfter: const Duration(seconds: 5));
    addTearDown(b.dispose);
    final m = VaultModel(null)..seed(_items());
    await t.pumpWidget(_app(m, b));
    await t.sendKeyEvent(
      LogicalKeyboardKey.arrowRight,
    ); // cursor on cell 0 (rare)
    await t.pump(const Duration(milliseconds: 100));
    expect(b.animating, isTrue);
    await t.pump(const Duration(seconds: 6));
    expect(b.animating, isFalse);
    expect(b.why, 'idle');
    expect(t.binding.hasScheduledFrame, isFalse);
  });
}
