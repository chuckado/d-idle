// Debug-only entrypoint for agent-driven UI runs (Marionette, docs/research/marionette-trial-2026-12-13.md).
// Run: flutter run -d macos --debug -t lib/main_marionette.dart. The shipped app starts at lib/main.dart, which never
// imports this file or marionette_flutter, so the release bundle does not contain the package.
// ignore_for_file: depend_on_referenced_packages
import 'package:flutter/foundation.dart';
import 'package:marionette_flutter/marionette_flutter.dart';

import 'main.dart' as app;

Future<void> main(List<String> args) async {
  // main() calls WidgetsFlutterBinding.ensureInitialized(), which returns the binding created here.
  if (kDebugMode) MarionetteBinding.ensureInitialized();
  await app.main(args);
}
