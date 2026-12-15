// Goldens are kept per OS (goldens/<os>/): macos from the lab Mac, linux from the debian:13 CI image (card goldenslinux).
// A state with no file for the running OS fails. `flutter test --update-goldens` writes the files.
import 'package:flutter_test/flutter_test.dart';

Matcher osGolden(String path) => matchesGoldenFile(path);
