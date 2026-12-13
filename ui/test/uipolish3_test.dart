// NoArt cells keep whole words, never a mid-word break.
import 'dart:io';

import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  testWidgets('NoArt shrinks the font so a word stays whole in a 1x1 cell', (
    tester,
  ) async {
    final t = Tokens.parse(File('assets/tokens.json').readAsStringSync());
    await tester.pumpWidget(
      Directionality(
        textDirection: TextDirection.ltr,
        child: TokenScope(
          tokens: t,
          child: Center(
            child: SizedBox(
              width: 24,
              height: 24,
              child: const NoArt(
                name: 'Fortified Amulet',
                glyph: 'F',
                color: Color(0xFFFFFFFF),
              ),
            ),
          ),
        ),
      ),
    );
    // 'Fortified' is wider than the 24 px cell at the base size, so the font shrinks to fit it whole.
    final text = tester.widget<Text>(find.text('Fortified Amulet'));
    expect(text.style!.fontSize!, lessThan(t.type('small')));
  });
}
