// Licences: the bundled font's OFL text is registered with Flutter's LicenseRegistry (the OFL needs the text to travel with
// every copy), and a small view lists every registered licence. The app has no Material, so showLicensePage is not used.
import 'package:flutter/foundation.dart'
    show LicenseEntryWithLineBreaks, LicenseRegistry;
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import '../theme/tokens.dart';
import 'section_bits.dart';

const plexLicenseAsset = 'assets/fonts/OFL-IBMPlexSans.txt';
const plexPackage = 'IBM Plex Sans';

var _registered = false;

/// Adds the Plex OFL text under the package name 'IBM Plex Sans'. Safe to call twice. Pub package licences are collected
/// by Flutter itself (the NOTICES asset), so only the font needs this.
void registerAppLicenses({AssetBundle? bundle}) {
  if (_registered) return;
  _registered = true;
  LicenseRegistry.addLicense(() async* {
    final text = await (bundle ?? rootBundle).loadString(plexLicenseAsset);
    yield LicenseEntryWithLineBreaks(const [plexPackage], text);
  });
}

/// Every registered licence as (package, paragraph text), grouped by package name and sorted.
Future<Map<String, List<String>>> collectLicenses() async {
  final m = <String, List<String>>{};
  await for (final e in LicenseRegistry.licenses) {
    final text = e.paragraphs.map((p) => p.text).join('\n');
    for (final p in e.packages) {
      (m[p] ??= []).add(text);
    }
  }
  return Map.fromEntries(
    m.entries.toList()..sort((a, b) => a.key.compareTo(b.key)),
  );
}

void openLicenses(BuildContext context) {
  Navigator.of(context).push<void>(
    PageRouteBuilder<void>(
      opaque: true,
      pageBuilder: (c, _, _) =>
          LicensesPage(onClose: () => Navigator.of(c).pop()),
    ),
  );
}

class LicensesPage extends StatefulWidget {
  const LicensesPage({super.key, required this.onClose, this.source});
  final VoidCallback onClose;

  /// Tests inject a small set; the app reads the registry.
  final Future<Map<String, List<String>>> Function()? source;
  @override
  State<LicensesPage> createState() => _LicensesPageState();
}

class _LicensesPageState extends State<LicensesPage> {
  late final Future<Map<String, List<String>>> _f =
      (widget.source ?? collectLicenses)();

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final body = TextStyle(color: t.color('text'), fontSize: t.type('small'));
    final head = TextStyle(color: t.color('text'), fontSize: t.type('body'));
    return ColoredBox(
      color: t.color('bg'),
      child: SafeArea(
        child: Padding(
          padding: EdgeInsets.all(t.space('x3')),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Semantics(
                      header: true,
                      child: Text('Licences', style: head),
                    ),
                  ),
                  PanelButton(
                    'Close',
                    widget.onClose,
                    key: const ValueKey('licenses-close'),
                  ),
                ],
              ),
              SizedBox(height: t.space('x2')),
              Expanded(
                child: FutureBuilder<Map<String, List<String>>>(
                  future: _f,
                  builder: (c, s) {
                    final m = s.data;
                    if (m == null) {
                      return Text(
                        s.hasError
                            ? 'Could not read the licences.'
                            : 'Loading...',
                        style: body,
                      );
                    }
                    final rows = <(String, bool)>[
                      for (final e in m.entries) ...[
                        (e.key, true),
                        for (final l in e.value) (l, false),
                      ],
                    ];
                    return ListView.builder(
                      key: const ValueKey('licenses-list'),
                      itemCount: rows.length,
                      itemBuilder: (c, i) => Padding(
                        padding: EdgeInsets.only(
                          top: rows[i].$2 ? t.space('x3') : t.space('x1'),
                        ),
                        child: Text(
                          rows[i].$1,
                          style: rows[i].$2 ? head : body,
                        ),
                      ),
                    );
                  },
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
