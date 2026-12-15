// The tooltip glow must hug the card at any content width and rarity (it once took the tooltip's full 270 px slot).
import 'dart:io';

import 'package:didle_ui/effects/glow.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  for (final r in [Rarity.magic, Rarity.rare, Rarity.set, Rarity.unique]) {
    for (final (name, title) in [
      ('short', 'Ring'),
      ('long', 'Wirt\'s Leg of the Bear and a very long name'),
    ]) {
      testWidgets('glow equals card: ${r.name} $name', (t) async {
        final tip = VaultTip(r, title, const [], const []);
        await t.pumpWidget(
          TokenScope(
            tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
            child: Directionality(
              textDirection: TextDirection.ltr,
              child: Stack(
                children: [
                  Positioned(
                    left: 20,
                    top: 20,
                    width: 270,
                    child: VaultTipCard(tip: tip, frozen: 0.3),
                  ),
                ],
              ),
            ),
          ),
        );
        final glow = t.getSize(find.byKey(const ValueKey('tip-glow')));
        final card = t.getSize(find.byKey(const ValueKey('tip-card')));
        expect(glow, card);
        if (name == 'short') expect(card.width, lessThan(270));
      });
    }
  }
}
