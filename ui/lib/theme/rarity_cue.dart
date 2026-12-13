// Rarity is never colour alone: each coloured rarity also has a name and a one-letter mark (M, R, S, U, C) and a border
// weight. Colours stay in tokens.json and the glow in effects/glow.dart. U: sources disagree whether D2's magic colour is
// blue or violet; check in game before changing `rarityMagic` (not changed here).
import '../effects/glow.dart';

/// Display name of a rarity that has a cue; null for normal, low and superior (plain text).
String? rarityName(Rarity r) => switch (r) {
  Rarity.magic => 'Magic',
  Rarity.rare => 'Rare',
  Rarity.set => 'Set',
  Rarity.unique => 'Unique',
  Rarity.crafted => 'Crafted',
  _ => null,
};

/// One-letter corner mark of a cell; null when the rarity has no cue.
String? rarityMark(Rarity r) => rarityName(r)?.substring(0, 1);

/// Border width of a vault cell: heavier for the rarer kinds, so the edge differs in shape as well as colour.
double rarityEdge(Rarity r) => switch (r) {
  Rarity.magic => 1,
  Rarity.rare => 1.5,
  Rarity.set || Rarity.crafted => 2,
  Rarity.unique => 2.5,
  _ => 1,
};
