// The bundled face and the base text style. IBM Plex Sans (SIL OFL 1.1, assets/fonts, ui/DEPENDENCIES.md) is bundled so the
// window looks the same on every host and its weights are not synthesised. Its digits are already one width (V: hmtx of
// the Regular file, 600 units for 0 to 9); tabularFigures keeps numbers steady if a fallback face ever draws them.
import 'dart:ui' show FontFeature;

import 'package:flutter/painting.dart';

import 'tokens.dart';

const fontFamily = 'IBMPlexSans';
const tabularFigures = [FontFeature.tabularFigures()];

/// The body style of a panel card and of the whole app (WidgetsApp.textStyle).
TextStyle bodyStyle(Tokens t) => TextStyle(
  fontFamily: fontFamily,
  fontFeatures: tabularFigures,
  color: t.color('text'),
  fontSize: t.type('body'),
  decoration: TextDecoration.none,
);
