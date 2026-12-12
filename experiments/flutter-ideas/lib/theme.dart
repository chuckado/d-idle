import 'package:flutter/widgets.dart';

const bg = Color(0xFF14110E);
const panel = Color(0xFF1E1A15);
const line = Color(0xFF3A3128);
const text = Color(0xFFE8E0D0);
const text2 = Color(0xFFA89D8A);
const accent = Color(0xFFC7A44A);
const good = Color(0xFF6FBF73);
const bad = Color(0xFFEC7D6C);
const info = Color(0xFF7AB0E8);

/// Rarity colours (the web UI's quality tokens).
Color rarityColor(String q) => switch (q) {
  'magic' => const Color(0xFF6F8FFF),
  'rare' => const Color(0xFFFFE066),
  'set' => const Color(0xFF4DD16A),
  'unique' => const Color(0xFFC7A44A),
  'crafted' => const Color(0xFFFF9A3C),
  _ => const Color(0xFFB8B0A0),
};

/// Glow strength per rarity (data, like the flashy slice).
double glowStrength(String q) => switch (q) {
  'magic' => 0.5,
  'rare' => 0.75,
  'set' => 0.85,
  'unique' => 1.0,
  'crafted' => 0.8,
  _ => 0.0,
};

const font = 'Helvetica Neue';
TextStyle ts(double size, {Color color = text, FontWeight? w}) =>
    TextStyle(fontFamily: font, fontSize: size, color: color, fontWeight: w, decoration: TextDecoration.none, height: 1.25);
