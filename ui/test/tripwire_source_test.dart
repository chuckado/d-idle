// Tripwire: no looping tickers and no blur layers in ui/lib (calm by default; ui-principles audit 2026-12-13, P2).
// A hit fails unless the file is listed in test/tripwire_allow.txt (one lib-relative path per line, `#` comments).
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

void main() {
  test('no AnimationController().repeat( and no BackdropFilter( outside the allowlist', () {
    final allow = {
      for (final l in File('test/tripwire_allow.txt').readAsLinesSync())
        if (l.trim().isNotEmpty && !l.trim().startsWith('#')) l.trim(),
    };
    final loop = RegExp(
      r'AnimationController\s*\([^;]*?\)\s*\.\s*repeat\s*\(',
      dotAll: true,
    );
    final loopCascade = RegExp(r'\.\.\s*repeat\s*\(');
    final blur = RegExp(r'\bBackdropFilter\s*\(');
    final hits = <String>[];
    for (final f in Directory('lib').listSync(recursive: true)) {
      if (f is! File || !f.path.endsWith('.dart')) continue;
      final rel = f.path.substring('lib/'.length);
      if (allow.contains(rel)) continue;
      final src = f.readAsStringSync();
      if (loop.hasMatch(src) ||
          (src.contains('AnimationController') && loopCascade.hasMatch(src))) {
        hits.add('$rel: AnimationController repeat');
      }
      if (blur.hasMatch(src)) hits.add('$rel: BackdropFilter');
    }
    expect(
      hits,
      isEmpty,
      reason: 'add the file to test/tripwire_allow.txt only with a reason',
    );
  });
}
