// Window size classes for the shell (card uiresp2; docs/research/ui-responsive-layout-2026-12-16.md sections 7, 8).
// The class numbers and caps live here as named constants because ui/lib/theme/tokens.json does not exist (tokens are
// assets/tokens.json, outside the card's owns). All numbers are the research note's recommendation (opinion, tried against screenshots later).
import 'package:flutter/widgets.dart';

enum WindowClass {
  compact,
  medium,
  expanded,
  large;

  /// Width at which each class starts (window width, not content width).
  static const mediumFrom = 760.0, expandedFrom = 1120.0, largeFrom = 1600.0;

  static WindowClass of(double width) {
    if (width >= largeFrom) return large;
    if (width >= expandedFrom) return expanded;
    if (width >= mediumFrom) return medium;
    return compact;
  }

  /// Content margin in logical px (section 7 table).
  double get margin => switch (this) {
    compact => 12,
    medium => 16,
    expanded || large => 24,
  };
}

/// What a section shows, which sets its width cap (section 8.2 and 8.3).
enum ContentKind { cards, list, form }

ContentKind contentKindOf(String sectionId) => switch (sectionId) {
  'journal' || 'alerts' || 'orders' || 'quests' => ContentKind.list,
  'settings' => ContentKind.form,
  _ => ContentKind.cards,
};

/// Max content width, or null for no cap (compact: full width).
double? contentCap(WindowClass c, ContentKind k) => switch ((c, k)) {
  (WindowClass.compact, _) => null,
  (WindowClass.medium, ContentKind.form) => 640,
  (WindowClass.medium, _) => 760,
  (WindowClass.expanded, ContentKind.cards) => 1180,
  (WindowClass.expanded, ContentKind.list) => 920,
  (WindowClass.expanded, ContentKind.form) => 720,
  (WindowClass.large, ContentKind.cards) => 1440,
  (WindowClass.large, ContentKind.list) => 1100,
  (WindowClass.large, ContentKind.form) => 720,
};

/// The window class, computed once in the shell and handed down.
class WindowClassScope extends InheritedWidget {
  const WindowClassScope({
    super.key,
    required this.value,
    required super.child,
  });
  final WindowClass value;

  static WindowClass of(BuildContext context) {
    final s = context.dependOnInheritedWidgetOfExactType<WindowClassScope>();
    return s?.value ?? WindowClass.of(MediaQuery.sizeOf(context).width);
  }

  @override
  bool updateShouldNotify(WindowClassScope old) => value != old.value;
}
