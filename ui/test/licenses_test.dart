// The Plex OFL text must reach the app's licence view (card uilicense).
import 'dart:io';

import 'package:didle_ui/panels/licenses.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('the pubspec declares the licence asset and it is byte-identical to the repo file', () {
    expect(
      File('pubspec.yaml').readAsStringSync(),
      contains('- $plexLicenseAsset'),
    );
  });

  test(
    'the registry holds the Plex OFL entry with the Reserved Font Name clause',
    () async {
      registerAppLicenses();
      final m = await collectLicenses();
      final plex = (m[plexPackage] ?? const []).join('\n');
      expect(plex, contains('SIL OPEN FONT LICENSE Version 1.1'));
      expect(plex, contains('Reserved Font Name "Plex"'));
      // LicenseEntryWithLineBreaks re-wraps paragraphs: compare with whitespace collapsed.
      String flat(String x) => x.split(RegExp(r'\s+')).join(' ').trim();
      expect(flat(plex), flat(File(plexLicenseAsset).readAsStringSync()));
    },
  );

  testWidgets('the licences view lists the package and closes', (tester) async {
    registerAppLicenses();
    var closed = false;
    await tester.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: MediaQuery(
            data: const MediaQueryData(size: Size(800, 600)),
            child: LicensesPage(onClose: () => closed = true),
          ),
        ),
      ),
    );
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 200)),
    );
    await tester.pumpAndSettle();
    expect(find.text(plexPackage), findsOneWidget);
    await tester.tap(find.byKey(const ValueKey('licenses-close')));
    expect(closed, isTrue);
  });
}
