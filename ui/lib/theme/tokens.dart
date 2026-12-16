// Design tokens loaded from assets/tokens.json at start (data, not Dart constants).
import 'dart:convert';

import 'package:flutter/widgets.dart';

class Tokens {
  Tokens(Map<String, dynamic> j)
    : _color = {
        for (final e in (j['color'] as Map).entries)
          e.key as String: _parse(e.value as String),
      },
      _num = {
        for (final g in const ['space', 'radius', 'type', 'motionMs', 'size'])
          for (final e in (j[g] as Map).entries)
            '$g.${e.key}': (e.value as num).toDouble(),
      },
      _compact = {
        for (final e in ((j['spaceCompact'] ?? j['space']) as Map).entries)
          'space.${e.key}': (e.value as num).toDouble(),
      };

  factory Tokens.parse(String s) =>
      Tokens(jsonDecode(s) as Map<String, dynamic>);

  final Map<String, Color> _color;
  final Map<String, double> _num;
  final Map<String, double> _compact;

  /// The same tokens with the tighter space set (`spaceCompact`; uiresp7). Cached so TokenScope sees a stable object.
  late final Tokens compact = Tokens._withSpace(this);

  Tokens._withSpace(Tokens o)
    : _color = o._color,
      _num = {...o._num, ...o._compact},
      _compact = o._compact;

  static Color _parse(String hex) {
    final h = hex.substring(1);
    final v = int.parse(h.length == 6 ? 'FF$h' : h, radix: 16);
    return Color(v);
  }

  /// Throws a [StateError] naming the token when it is missing: no silent defaults.
  Color color(String name) =>
      _color[name] ?? (throw StateError('unknown colour token "$name"'));
  double space(String name) =>
      _num['space.$name'] ?? (throw StateError('unknown space token "$name"'));
  double radius(String name) =>
      _num['radius.$name'] ??
      (throw StateError('unknown radius token "$name"'));
  double type(String name) =>
      _num['type.$name'] ?? (throw StateError('unknown type token "$name"'));

  /// Fixed sizes in logical pixels (the vault grid's cell range).
  double size(String name) =>
      _num['size.$name'] ?? (throw StateError('unknown size token "$name"'));
  Duration motion(String name) => Duration(
    milliseconds:
        (_num['motionMs.$name'] ??
                (throw StateError('unknown motion token "$name"')))
            .round(),
  );
}

class TokenScope extends InheritedWidget {
  const TokenScope({super.key, required this.tokens, required super.child});
  final Tokens tokens;
  static Tokens of(BuildContext c) =>
      c.dependOnInheritedWidgetOfExactType<TokenScope>()!.tokens;
  @override
  bool updateShouldNotify(TokenScope old) => tokens != old.tokens;
}
