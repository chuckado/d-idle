import 'package:didle_ui/layout/window_class.dart';
import 'package:didle_ui/panels/shell.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'shell_test.dart' show pumpShell;

double _cap(WidgetTester t) =>
    t.getSize(find.byKey(const ValueKey('content-cap'))).width;

void main() {
  test('class thresholds', () {
    expect(WindowClass.of(759), WindowClass.compact);
    expect(WindowClass.of(760), WindowClass.medium);
    expect(WindowClass.of(1119), WindowClass.medium);
    expect(WindowClass.of(1120), WindowClass.expanded);
    expect(WindowClass.of(1599), WindowClass.expanded);
    expect(WindowClass.of(1600), WindowClass.large);
  });

  testWidgets('700: compact, no inline sidebar, menu opens an overlay', (
    tester,
  ) async {
    await pumpShell(tester, const Size(700, 600));
    expect(find.byKey(const ValueKey('menu-button')), findsOneWidget);
    expect(find.text('Orders'), findsNothing);
    expect(_cap(tester), 700);
    await tester.tap(find.byKey(const ValueKey('menu-button')));
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.text('Orders'), findsOneWidget);
    await tester.tap(find.text('Orders'));
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byKey(const ValueKey('menu-scrim')), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('900: medium, rail, capped at 760 and centered', (tester) async {
    await pumpShell(tester, const Size(900, 700));
    expect(find.byKey(const ValueKey('menu-button')), findsNothing);
    expect(find.text('Orders'), findsNothing);
    expect(_cap(tester), 760);
    final r = tester.getRect(find.byKey(const ValueKey('content-cap')));
    expect(r.center.dx, closeTo((sidebarRail + 1 + 900) / 2, 1));
  });

  testWidgets('1300: expanded, full sidebar, capped at 1180', (tester) async {
    await pumpShell(tester, const Size(1300, 800));
    expect(find.text('Orders'), findsOneWidget);
    expect(_cap(tester), 1300 - sidebarWide - 1); // area under the 1180 cap
  });

  testWidgets('1800: large, full sidebar, capped at 1440 and centered', (
    tester,
  ) async {
    await pumpShell(tester, const Size(1800, 900));
    expect(find.text('Orders'), findsOneWidget);
    expect(_cap(tester), 1440);
    final r = tester.getRect(find.byKey(const ValueKey('content-cap')));
    expect(r.center.dx, closeTo((sidebarWide + 1 + 1800) / 2, 1));
  });
}
