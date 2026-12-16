// Discrete zoom for game-like panels (card uiresp6; docs/research/ui-responsive-layout-2026-12-16.md sections 8, 11).
// A game-like panel has a fixed design size (like the classic panels), so it scales in steps instead of stretching.
// Capture facts: docs/probes/panelcapture-2026-12-16.md (pending; the images are not in the repo).
// These V numbers supersede the earlier text-read figures (432 px tall panel, inventory grid y range) of section 13.
import 'dart:math' as math;

import 'package:flutter/widgets.dart';

/// V (classic Diablo II 1.14d, 800x600, hidden instance, +-2 px; pixel diff of each panel shot against a panel-free shot).
const int gameDesignWidth = 800, gameDesignHeight = 600;

/// V (same method): a half-screen panel set is about 400 wide and 537 tall (y 2..538; the HUD begins near y 541).
/// Left set (Character, Quest log) at x 0..399; right set (Inventory) frame left about 402; Skill tree x 404..799.
const double halfPanelWidth = 400, halfPanelHeight = 537;

/// V (same method): inventory grid 10 x 4 cells, 290 x 112 px (x 417..707, y 309..421); pitch 29 px in x, 28 px in y.
const int inventoryCols = 10, inventoryRows = 4;
const double inventoryGridWidth = 290, inventoryGridHeight = 112;
const double inventoryCellPitchX = 29, inventoryCellPitchY = 28;

/// V (same method): belt slot pitch 31 px (slots at x 421, 452, 483, 514, 545).
const double beltSlotPitch = 31;

// U: a 29 px SQUARE cell (the measured pitch is 29 x 28), the merc panel size (never encode one), and the steps below.

/// U (opinion): the zoom steps, ascending, first is 1. Never below 1x: a panel that does not fit at 1x stays at 1x.
const List<double> defaultZoomSteps = [1, 1.25, 1.5, 2, 2.5, 3];

/// The largest step in [steps] (ascending, steps.first >= 1 is not required but the result is never below 1) whose
/// scaled [design] size fits [free]. Pure; monotone in width and height. Below 1x it returns 1 (the widget then scales
/// down to fit so nothing clips; a caller that wants scrolling instead can read [fitsAtOne]).
double zoomStepFor(
  Size design,
  Size free, {
  List<double> steps = defaultZoomSteps,
}) {
  if (design.width <= 0 || design.height <= 0) {
    throw ArgumentError.value(design, 'design', 'must be positive');
  }
  if (!free.width.isFinite || !free.height.isFinite) return 1;
  final fit = math.min(free.width / design.width, free.height / design.height);
  var best = 1.0;
  for (final s in steps) {
    if (s > best && s <= fit) best = s;
  }
  return best;
}

/// True when [design] fits [free] at 1x.
bool fitsAtOne(Size design, Size free) =>
    free.width >= design.width && free.height >= design.height;

/// Lays [child], built for [design] logical px, out at the zoom step the free area allows, centered. No animation.
class PanelZoom extends StatelessWidget {
  const PanelZoom({
    super.key,
    required this.design,
    required this.child,
    this.steps = defaultZoomSteps,
  });
  final Size design;
  final List<double> steps;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (c, box) {
        final free = Size(
          box.maxWidth.isFinite ? box.maxWidth : design.width,
          box.maxHeight.isFinite ? box.maxHeight : design.height,
        );
        final z = zoomStepFor(design, free, steps: steps);
        // FittedBox scales the design-size child up by z; the outer scaleDown only acts when 1x does not fit.
        return Center(
          child: FittedBox(
            fit: BoxFit.scaleDown,
            child: SizedBox(
              width: design.width * z,
              height: design.height * z,
              child: FittedBox(
                fit: BoxFit.fill,
                child: SizedBox.fromSize(size: design, child: child),
              ),
            ),
          ),
        );
      },
    );
  }
}
