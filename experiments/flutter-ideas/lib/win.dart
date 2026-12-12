// The only native piece: window mode changes through a method channel to macos/Runner/MainFlutterWindow.swift (no pub.dev package).
import 'package:flutter/services.dart';

class Win {
  static const _ch = MethodChannel('d2/window');
  static const idleW = 440.0, stripH = 56.0, feedH = 300.0;

  /// Turns the window into the frameless always-on-top corner window ([expanded]: feed above the strip).
  static Future<Map?> idle(bool on, {bool expanded = false}) =>
      _ch.invokeMethod<Map>('idle', {'on': on, 'expanded': expanded, 'w': idleW, 'h0': stripH, 'h1': stripH + feedH});
  static Future<Map?> expand(bool expanded) => _ch.invokeMethod<Map>('expand', {'expanded': expanded});
  static Future<void> drag() => _ch.invokeMethod('drag');
  static Future<Map?> dock(String corner) => _ch.invokeMethod<Map>('dock', {'corner': corner});
  static Future<Map?> state() => _ch.invokeMethod<Map>('state');
  static Future<Map?> moveTo(double x, double y) => _ch.invokeMethod<Map>('moveTo', {'x': x, 'y': y});
}
