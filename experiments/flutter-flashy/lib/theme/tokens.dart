// Design tokens for the d.idle native client: colour, type, space, radius, elevation.
// One ThemeExtension so every widget reads Theme.of(context).extension<DTokens>().

import 'package:material_ui/material_ui.dart';

/// Spacing scale (4 px base). Use these, never literals, in layouts.
abstract final class Space {
  static const double x1 = 4,
      x2 = 8,
      x3 = 12,
      x4 = 16,
      x5 = 20,
      x6 = 24,
      x8 = 32,
      x10 = 40;
}

abstract final class Radii {
  static const double sm = 4, md = 8, lg = 12, pill = 999;
}

/// Item rarity, in the order the game sorts it.
enum Rarity { low, normal, superior, magic, rare, set, unique, crafted }

Rarity rarityOf(String q) => switch (q) {
  'low' => Rarity.low,
  'superior' => Rarity.superior,
  'magic' => Rarity.magic,
  'rare' => Rarity.rare,
  'set' => Rarity.set,
  'unique' => Rarity.unique,
  'crafted' => Rarity.crafted,
  _ => Rarity.normal,
};

@immutable
class DTokens extends ThemeExtension<DTokens> {
  const DTokens({
    required this.bg,
    required this.bgRaised,
    required this.panelTop,
    required this.panelBottom,
    required this.inset,
    required this.line,
    required this.lineStrong,
    required this.text,
    required this.textDim,
    required this.textMute,
    required this.gold,
    required this.goldBright,
    required this.onGold,
    required this.life,
    required this.lifeDeep,
    required this.mana,
    required this.manaDeep,
    required this.good,
    required this.warn,
    required this.bad,
    required this.info,
    required this.focus,
  });

  final Color bg, bgRaised, panelTop, panelBottom, inset, line, lineStrong;
  final Color text, textDim, textMute;
  final Color gold, goldBright, onGold;
  final Color life, lifeDeep, mana, manaDeep;
  final Color good, warn, bad, info, focus;

  static const ember = DTokens(
    bg: Color(0xFF0B0908),
    bgRaised: Color(0xFF12100D),
    panelTop: Color(0xFF1C1814),
    panelBottom: Color(0xFF15120F),
    inset: Color(0xFF0E0C0A),
    line: Color(0xFF2C2620),
    lineStrong: Color(0xFF453B30),
    text: Color(0xFFEDE4D3),
    textDim: Color(0xFFBDAE98),
    textMute: Color(0xFF9C8B76),
    gold: Color(0xFFC9A24F),
    goldBright: Color(0xFFE9CB7A),
    onGold: Color(0xFF1B1305),
    life: Color(0xFFD9463A),
    lifeDeep: Color(0xFF7A1A14),
    mana: Color(0xFF4D86E8),
    manaDeep: Color(0xFF1C3A7A),
    good: Color(0xFF7DCB86),
    warn: Color(0xFFE6AE4A),
    bad: Color(0xFFEE7A6A),
    info: Color(0xFF8FB0E8),
    focus: Color(0xFFF2D58C),
  );

  /// Rarity colours: the game's hues, lifted where needed for AA contrast on the dark tiles.
  Color rarity(Rarity r) => switch (r) {
    Rarity.low => const Color(0xFF9D978D),
    Rarity.normal => const Color(0xFFE4DED3),
    Rarity.superior => const Color(0xFFE4DED3),
    Rarity.magic => const Color(0xFF8495FF),
    Rarity.rare => const Color(0xFFF1DE6E),
    Rarity.set => const Color(0xFF55D46E),
    Rarity.unique => const Color(0xFFCDAE70),
    Rarity.crafted => const Color(0xFFF2A23A),
  };

  LinearGradient get panelGradient => LinearGradient(
    begin: Alignment.topCenter,
    end: Alignment.bottomCenter,
    colors: [panelTop, panelBottom],
  );

  List<BoxShadow> get panelShadow => const [
    BoxShadow(color: Color(0x8C000000), blurRadius: 18, offset: Offset(0, 8)),
    BoxShadow(color: Color(0x40000000), blurRadius: 2, offset: Offset(0, 1)),
  ];

  @override
  DTokens copyWith() => this;

  @override
  DTokens lerp(DTokens? other, double t) => this;
}

/// Type ramp. Cinzel (display) for titles, Inter (text) for everything else, tabular figures for numbers.
abstract final class Txt {
  static const displayFamily = 'Cinzel';
  static const bodyFamily = 'Inter';
  static const _tnum = [FontFeature.tabularFigures()];

  static TextStyle _t(
    String f,
    double size,
    double w,
    double height, {
    double ls = 0,
    bool tnum = false,
  }) => TextStyle(
    fontFamily: f,
    fontSize: size,
    fontWeight: FontWeight.values[((w / 100).round() - 1).clamp(0, 8)],
    fontVariations: [FontVariation.weight(w)],
    height: height,
    letterSpacing: ls,
    fontFeatures: tnum ? _tnum : null,
  );

  static final hero = _t(displayFamily, 30, 700, 1.1, ls: 0.6);
  static final title = _t(displayFamily, 22, 700, 1.15, ls: 0.4);
  static final panelTitle = _t(displayFamily, 13, 700, 1.2, ls: 1.6);
  static final itemName = _t(displayFamily, 15, 700, 1.25, ls: 0.3);
  static final bodyL = _t(bodyFamily, 15, 500, 1.4);
  static final body = _t(bodyFamily, 14, 400, 1.45);
  static final bodyStrong = _t(bodyFamily, 14, 600, 1.45);
  static final small = _t(bodyFamily, 12.5, 450, 1.4);
  static final label = _t(bodyFamily, 11, 650, 1.2, ls: 0.9);
  static final button = _t(bodyFamily, 14, 600, 1.0, ls: 0.2);
  static final num = _t(bodyFamily, 14, 600, 1.2, tnum: true);
  static final numL = _t(bodyFamily, 22, 650, 1.1, tnum: true, ls: -0.2);
  static final numS = _t(bodyFamily, 12.5, 500, 1.2, tnum: true);
  static final tiny = _t(bodyFamily, 10.5, 500, 1.25);
}

ThemeData buildTheme() {
  const t = DTokens.ember;
  return ThemeData(
    brightness: Brightness.dark,
    fontFamily: Txt.bodyFamily,
    scaffoldBackgroundColor: t.bg,
    colorScheme: const ColorScheme.dark(
      surface: Color(0xFF15120F),
      primary: Color(0xFFC9A24F),
      onPrimary: Color(0xFF1B1305),
      secondary: Color(0xFF8FB0E8),
      error: Color(0xFFEE7A6A),
    ),
    scrollbarTheme: ScrollbarThemeData(
      thumbColor: WidgetStateProperty.resolveWith(
        (s) => s.contains(WidgetState.hovered)
            ? t.goldBright.withValues(alpha: 0.6)
            : t.lineStrong,
      ),
      thickness: const WidgetStatePropertyAll(6),
      radius: const Radius.circular(3),
      thumbVisibility: const WidgetStatePropertyAll(true),
    ),
    extensions: const [t],
  );
}

extension TokensX on BuildContext {
  DTokens get tk => Theme.of(this).extension<DTokens>()!;
}

extension WeightX on TextStyle {
  /// Sets the weight on both the static and the variable-font axis (Inter and Cinzel ship as variable fonts).
  TextStyle wt(double w) => copyWith(
    fontWeight: FontWeight.values[((w / 100).round() - 1).clamp(0, 8)],
    fontVariations: [FontVariation.weight(w)],
  );
}
