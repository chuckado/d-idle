// Vault cell scale and centered grid (card uiresp4): the tab-grid cell follows the pane up to 64 px in 4 px steps, the grid is
// centered, and the list grid reflows (no overflow) when the pane is narrower than one cell.
import 'dart:io';

import 'package:didle_ui/effects/glow.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

Widget _app(VaultModel m, EffectsBudget b, Size s) => TokenScope(
  tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
  child: BudgetScope(
    budget: b,
    child: Directionality(
      textDirection: TextDirection.ltr,
      child: MediaQuery(
        data: MediaQueryData(size: s),
        child: Align(
          alignment: Alignment.topLeft,
          child: SizedBox(
            width: s.width,
            height: s.height,
            child: VaultPanel(model: m, frozenGlow: 0.3),
          ),
        ),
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
    await t.pumpWidget(_app(m, b, s));
    await t.pump();
  }

  VaultModel tabModel() => VaultModel(null)
    ..seed(
      [
        for (final j in fixture('vault_tabs')['items'] as List)
          VaultItem(j as Map<String, dynamic>),
      ],
      tabs: [
        for (final j in (fixture('vault_tabs')['tabs'] as Map)['tabs'] as List)
          VaultTab(j as Map<String, dynamic>),
      ],
      tab: 'main',
    );

  // Main tab is 10 columns by 8 rows. Height is generous so the width binds.
  for (final (w, expectCell) in [
    (700.0, 68.0),
    (900.0, 88.0),
    (1300.0, 128.0),
    (1800.0, 180.0),
  ]) {
    testWidgets('tab grid at $w px: cell <= 64, stepped, centered', (t) async {
      await open(t, Size(w, 1400), tabModel());
      final g = find.byKey(const ValueKey('vault-tab-grid'));
      final size = t.getSize(g);
      final cs = size.width / 10;
      expect(cs, lessThanOrEqualTo(64.0), reason: 'would be $expectCell');
      expect(cs % 4, 0.0, reason: 'zoom step is 4 px');
      expect(cs, greaterThanOrEqualTo(24.0));
      final left = t.getTopLeft(g).dx;
      expect(left, closeTo(w - (left + size.width), 0.01), reason: 'centered');
    });
  }

  testWidgets('tab grid below the cap still fits the width', (t) async {
    await open(t, const Size(400, 1400), tabModel());
    final g = find.byKey(const ValueKey('vault-tab-grid'));
    expect(t.getSize(g).width, lessThanOrEqualTo(400));
    expect((t.getSize(g).width / 10) % 4, 0.0);
    expect(t.getSize(g).width / 10, greaterThan(24.0));
  });

  testWidgets('list grid is centered and holds at its minimum extent', (
    t,
  ) async {
    final its = [
      for (final j in fixture('vault_grid')['items'] as List)
        VaultItem(j as Map<String, dynamic>),
    ];
    await open(t, const Size(1000, 600), VaultModel(null)..seed(its));
    final g = find.byType(GridView);
    final left = t.getTopLeft(g).dx;
    expect(left, closeTo(1000 - (left + t.getSize(g).width), 0.01));
    for (final w in [360.0, 240.0, 160.0]) {
      await open(t, Size(w, 600), VaultModel(null)..seed(its));
      expect(t.takeException(), isNull, reason: 'no overflow at $w px');
      expect(t.getSize(find.byType(GridView)).width, lessThanOrEqualTo(w));
    }
  });
}
