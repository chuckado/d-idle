import 'dart:io';

import 'package:didle_ui/state/video_model.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('every video error kind maps to plain words', () {
    for (final e in [
      const HttpException('video: SocketException'),
      const HttpException('video: HTTP 401'),
      const HttpException('video: HTTP 500'),
      const HttpException('video: bad part'),
      StateError('x'),
    ]) {
      final w = videoErrorWords(e);
      expect(w, isNot(contains('Exception')));
      expect(w, isNot(contains('HTTP')));
      expect(w, isNot(contains('StateError')));
    }
    expect(
      videoErrorWords(const HttpException('video: HTTP 403')),
      contains('token'),
    );
    expect(
      videoErrorWords(const HttpException('video: SocketException')),
      contains('not reachable'),
    );
  });
}
