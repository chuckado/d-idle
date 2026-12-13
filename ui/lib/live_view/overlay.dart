// What the game picture shows over itself (hero, area, activity), handed down by LivePanel through an inherited
// widget so VideoPanel needs no new constructor argument from the app wiring. Absent scope: no overlay.
import 'package:flutter/widgets.dart';

import '../data/models.dart';

class LiveOverlayInfo {
  const LiveOverlayInfo({
    required this.name,
    required this.line,
    required this.activity,
    required this.lifeFrac,
    required this.manaFrac,
  });
  factory LiveOverlayInfo.fromHero(HeroStatus h) => LiveOverlayInfo(
    name: h.name,
    line: 'Level ${h.level} ${h.cls}${h.area.isEmpty ? '' : '  -  ${h.area}'}',
    activity: h.activity,
    lifeFrac: h.lifeFrac,
    manaFrac: h.manaFrac,
  );
  final String name, line, activity;
  final double lifeFrac, manaFrac;
}

class LiveOverlayScope extends InheritedWidget {
  const LiveOverlayScope({super.key, required this.info, required super.child});
  final LiveOverlayInfo? info;

  static LiveOverlayInfo? of(BuildContext c) =>
      c.dependOnInheritedWidgetOfExactType<LiveOverlayScope>()?.info;

  @override
  bool updateShouldNotify(LiveOverlayScope old) =>
      old.info?.name != info?.name ||
      old.info?.line != info?.line ||
      old.info?.activity != info?.activity ||
      old.info?.lifeFrac != info?.lifeFrac ||
      old.info?.manaFrac != info?.manaFrac;
}
