// Accessibility basics (card uia11y): every action button is a PanelButton (named, focusable, Enter and Space), the Tab
// order follows the screen order, a disabled button is skipped, the sidebar reads as nine named buttons with one selected.
import 'dart:io';

import 'package:didle_ui/panels/section_bits.dart';
import 'package:didle_ui/panels/shell.dart';
import 'package:didle_ui/theme/tokens.dart';

import 'dart:ui' show Tristate;

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'shell_test.dart' show pumpShell;

Future<void> pumpApp(WidgetTester tester, Widget w) async {
  tester.view.physicalSize = const Size(900, 600);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: WidgetsApp(
        color: const Color(0xff000000),
        builder: (c, _) =>
            Directionality(textDirection: TextDirection.ltr, child: w),
      ),
    ),
  );
}

void main() {
  testWidgets('Tab walks the buttons in screen order, Enter and Space press', (
    tester,
  ) async {
    final log = <String>[];
    final h = tester.ensureSemantics();
    await pumpApp(
      tester,
      FocusScope(
        autofocus: true,
        child: Column(
          children: [
            PanelButton('Start', () => log.add('start')),
            PanelButton('Skip', null),
            PanelButton('Stop', () => log.add('stop'), danger: true),
          ],
        ),
      ),
    );
    await tester.sendKeyEvent(LogicalKeyboardKey.tab);
    await tester.sendKeyEvent(LogicalKeyboardKey.enter);
    await tester.sendKeyEvent(
      LogicalKeyboardKey.tab,
    ); // Skip is disabled: lands on Stop
    await tester.sendKeyEvent(LogicalKeyboardKey.space);
    expect(log, ['start', 'stop']);
    final s = tester.getSemantics(find.text('Start'));
    expect(s.label, 'Start');
    expect(s.flagsCollection.isButton, true);
    expect(s.flagsCollection.isEnabled != Tristate.none, true);
    expect(
      tester.getSemantics(find.text('Skip')).flagsCollection.isEnabled,
      Tristate.isFalse,
    );
    h.dispose();
  });

  testWidgets('a long screen-reader label replaces the short word', (
    tester,
  ) async {
    final h = tester.ensureSemantics();
    await pumpApp(
      tester,
      PanelButton('Retry', () {}, semanticLabel: 'Retry the game video'),
    );
    expect(
      tester.getSemantics(find.text('Retry')).label,
      'Retry the game video',
    );
    h.dispose();
  });

  testWidgets('the sidebar is nine named buttons, one selected', (
    tester,
  ) async {
    final h = tester.ensureSemantics();
    await pumpShell(tester, const Size(1280, 800));
    for (final s in sections) {
      final n = tester.getSemantics(find.text(s.label));
      expect(n.label, s.label, reason: s.id);
      expect(n.flagsCollection.isButton, true, reason: s.id);
      expect(
        n.flagsCollection.isSelected == Tristate.isTrue,
        s.id == 'live',
        reason: s.id,
      );
    }
    h.dispose();
  });

  test('no panel draws its own tap target: PanelButton is the only one', () {
    for (final f in Directory('lib/panels').listSync().whereType<File>()) {
      if (f.path.endsWith('shell.dart') ||
          f.path.endsWith('section_bits.dart')) {
        continue;
      }
      expect(
        f.readAsStringSync().contains('GestureDetector('),
        false,
        reason: '${f.path} has a tap target the keyboard cannot reach',
      );
    }
  });
}
