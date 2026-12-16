// Spacing density (card uiresp7; docs/research/ui-responsive-layout-2026-12-16.md sections 3.5, 8.2, 9).
// Auto follows the window class (compact and medium: tight, expanded and large: comfortable; opinion, the research
// table); the user can pin either one in Settings. The choice is local to this machine (a small file), never sent to the bot.
import 'dart:io';

import 'package:flutter/widgets.dart';

import '../layout/window_class.dart';

enum DensityChoice {
  auto('Automatic'),
  comfortable('Comfortable'),
  compact('Compact');

  const DensityChoice(this.label);
  final String label;
}

/// True when the tight spacing set applies at [cls] under [choice].
bool useCompactSpace(DensityChoice choice, WindowClass cls) => switch (choice) {
  DensityChoice.compact => true,
  DensityChoice.comfortable => false,
  DensityChoice.auto => cls == WindowClass.compact || cls == WindowClass.medium,
};

const envPrefsFile = 'DIDLE_UI_PREFS_FILE';

/// `ui-prefs` beside the token file, else in the d.idle data dir under HOME; null when neither is known.
String? prefsFilePath(Map<String, String> env) {
  final f = env[envPrefsFile] ?? '';
  if (f.isNotEmpty) return f;
  final tf = env['DIDLE_UI_TOKEN_FILE'] ?? '';
  if (tf.isNotEmpty) {
    final i = tf.lastIndexOf('/');
    return i < 0 ? 'ui-prefs' : '${tf.substring(0, i)}/ui-prefs';
  }
  final h = env['HOME'] ?? '';
  return h.isEmpty ? null : '$h/Library/Application Support/d.idle/ui-prefs';
}

/// The user's density choice. Persists to [path] (one word); a missing or unreadable file means auto, a failed write is
/// ignored (the choice then lasts for this run).
class DensityPref extends ChangeNotifier {
  DensityPref({this.path}) {
    final p = path;
    if (p == null) return;
    try {
      final w = File(p).readAsStringSync().trim();
      _choice = DensityChoice.values.firstWhere(
        (c) => c.name == w,
        orElse: () => DensityChoice.auto,
      );
    } on FileSystemException {
      // no file yet
    }
  }
  final String? path;
  DensityChoice _choice = DensityChoice.auto;
  DensityChoice get choice => _choice;

  set choice(DensityChoice c) {
    if (c == _choice) return;
    _choice = c;
    final p = path;
    if (p != null) {
      try {
        File(p).writeAsStringSync(c.name);
      } on FileSystemException {
        // keep the choice for this run
      }
    }
    notifyListeners();
  }
}

/// Hands the [DensityPref] to Settings. Absent (probe, tests) means Settings shows no density row.
class DensityPrefScope extends InheritedNotifier<DensityPref> {
  const DensityPrefScope({
    super.key,
    required DensityPref pref,
    required super.child,
  }) : super(notifier: pref);

  static DensityPref? maybeOf(BuildContext c) =>
      c.dependOnInheritedWidgetOfExactType<DensityPrefScope>()?.notifier;
}
