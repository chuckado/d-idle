// Tripwire: WCAG 2.x contrast of the token pairs the UI audit lists (docs/research/ui-principles-audit-2026-12-13.md, section 2.5).
// Text tokens need 4.5:1 on every surface; the meter fills need 3:1 against their track and against the surfaces.
// `line` (1.4:1) is decorative and exempt; `focus` is the only edge of a focusable thing and is checked as UI.
import 'dart:io';
import 'dart:math' as math;

import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/painting.dart';
import 'package:flutter_test/flutter_test.dart';

double _lin(double c) =>
    c <= 0.04045 ? c / 12.92 : math.pow((c + 0.055) / 1.055, 2.4).toDouble();

double _lum(Color c) =>
    0.2126 * _lin(c.r) + 0.7152 * _lin(c.g) + 0.0722 * _lin(c.b);

double ratio(Color a, Color b) {
  final x = _lum(a), y = _lum(b);
  return (math.max(x, y) + 0.05) / (math.min(x, y) + 0.05);
}

void main() {
  final t = Tokens.parse(File('assets/tokens.json').readAsStringSync());
  const surfaces = ['bg', 'panel', 'inset', 'cell'];

  test('text tokens reach 4.5:1 on every surface', () {
    for (final tok in const [
      'text',
      'textDim',
      'textMute',
      'gold',
      'good',
      'warn',
      'bad',
      'rarityMagic',
      'rarityRare',
      'raritySet',
      'rarityUnique',
      'rarityCrafted',
    ]) {
      for (final s in surfaces) {
        final r = ratio(t.color(tok), t.color(s));
        expect(r, greaterThanOrEqualTo(4.5), reason: '$tok on $s is $r');
      }
    }
  });

  test(
    'UI components reach 3:1: meter fill vs track and vs surfaces, focus ring',
    () {
      for (final p in const [
        ['life', 'lifeDeep'],
        ['mana', 'manaDeep'],
        ['xp', 'inset'],
      ]) {
        final r = ratio(t.color(p[0]), t.color(p[1]));
        expect(
          r,
          greaterThanOrEqualTo(3.0),
          reason: '${p[0]} on ${p[1]} is $r',
        );
      }
      for (final tok in const ['life', 'mana', 'focus']) {
        for (final s in surfaces) {
          final r = ratio(t.color(tok), t.color(s));
          expect(r, greaterThanOrEqualTo(3.0), reason: '$tok on $s is $r');
        }
      }
    },
  );
}
