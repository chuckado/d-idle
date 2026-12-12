import 'dart:io';

import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/painting.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  final t = Tokens.parse(File('assets/tokens.json').readAsStringSync());
  test('tokens load from the data file', () {
    expect(t.color('gold'), const Color(0xFFC9A24B));
    expect(t.space('x4'), 16);
    expect(t.motion('base'), const Duration(milliseconds: 220));
  });
  test('an unknown token is an error, not a default', () {
    expect(() => t.color('nope'), throwsStateError);
  });
}
