// Goldens are kept per OS (goldens/<os>/). Only goldens/macos is committed (card uitest23): on an OS with no file for a
// state there is nothing to compare against, so the comparison is skipped instead of failing. `flutter test
// --update-goldens` still writes the files, and GOLDEN_STRICT=1 makes a missing file fail as before.
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

Matcher osGolden(String path) {
  final strict = Platform.environment['GOLDEN_STRICT'] == '1';
  if (!autoUpdateGoldenFiles && !strict && !File('test/$path').existsSync()) {
    return anything;
  }
  return matchesGoldenFile(path);
}
