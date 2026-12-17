# Character screen boxes at 800x600 (2026-12-17)

> status: the A y column of this doc is wrong (A had been derived from the 800x600 capture minus a guessed picture y offset of 50). The authoritative values are the V constants in `ui/lib/panels/hero_section.dart` (measured directly in the served 320x432 panel-char picture, +-1 px, by the ui lane, commit d1226a79d on agent/uiarthero4, now on main); see "Correction (2026-12-17)" below.

Card: TASK-74701 (charboxes). Consumer: uiarthero3 (lane-ui). Numbers only: no image, crop or Blizzard asset is in the repo. Measured offline, with no game start, from the existing capture `panel_c.png` (Paladin level 1, left set, 800x600) with `town.png` as the panel-free reference, both in `~/.cache/d2lab/2026-12-16/panelcapture/` (method and capture notes: `docs/probes/panelcapture-2026-12-16.md`). Tags: V measured from the image with the stated accuracy, U unverified or an estimate.

## Method (V)
- PIL and numpy on `panel_c.png`. Box frames are the bright border lines (grey level 70 or more, runs of 22 px or more horizontally, 12 px or more vertically); each box was read from its top, bottom, left and right border lines. Accuracy about +-1 px for rectangle edges that have a visible border line on both sides, +-2 px where one edge had to be inferred (noted as +-1/2 below only where it matters). The capture has rain noise, which is why the frame edges of the earlier doc are +-2.
- Text bounding boxes: pixels of grey level 100 or more inside each box, inset by the border. Text height is the pixel rows of the glyphs (digits, capitals), not a font metric; +-1.
- The 2x2 composition of the picture is confirmed in code (V, read): `internal/art/panel.go` places invchar frames 0, 1, 2, 3 at (0,0), (256,0), (0,256), (256,256) of a 320x432 canvas, so frame 0 is top-left.

## Coordinate systems
- Screen / frame B: B is measured from the screen origin, which is the top-left of the half-screen frame (the frame is at x 0; its top edge was read as y 2 to 538 with +-2 noise, so B has its y 0 at the screen top: U within 2 px; subtract 2 from y if the UI takes the frame top as y 2).
- Picture A: relative to the top-left of the 320x432 panel-char picture as served.
- Offset of the picture inside the frame: (80, 50), so A = B - (80, 50). The x part is V +-2: the stone slab's left edge is at x 78 to 80 and the frame's right edge at x about 399 to 400, 400 - 320 = 80. The y part is U: the slab bottom edge is at y 479 to 482 and 482 - 432 = 50; the top ornament band hides the picture top, so the top could not be read directly. The 400x537 frame is wider and taller than the picture (ornate side and top and bottom borders outside the 320x432 picture); the boxes below all lie inside x 89 to 391 and y 68 to 473.

## Findings
- All boxes are drawn: a bright 1 to 3 px bevelled border around a black fill. Inner text area = outer rectangle inset by 2 px left, right and top and 3 px bottom (V +-1); the tables give both.
- Label cell and value cell of one stat are two adjacent cells of one drawn box (a bright divider line between them); both are listed.
- The classic screen has NO gold box, NO stash box and NO gold button (V: none drawn). The only extra control is the round stat-point button at x 207 to 242, y 437 to 473 (B), not needed.
- Experience and Next Level are boxes with two text lines: a label line and a value line below it (V).
- Resist boxes have a narrower label cell and their left edge is at x 253, not 240 (V).
- Level 1 Paladin shows two Attack Damage rows and two Attack Rating rows; this is the same box layout the game uses for the class (which row is which, U). Life and Stamina and Mana have two value cells (current, max) (V).
- Text colour or font names are not read; text sizes below are glyph pixel rows only.

## Rectangles (x, y, w, h in pixels, 800x600 design; accuracy +-1 unless stated; box rectangles V, offset-derived A columns carry the U y offset)

| Box | B outer | B inner text area | A outer | A inner text area | Alignment | Text height px |
|---|---|---|---|---|---|---|
| Panel title / name box (hero name) | 89, 68, 175, 19 | 91, 70, 171, 14 | 9, 18, 175, 19 | 11, 20, 171, 14 | centre, text centre x 166 (10 px left of box centre, U why) | 10 (caps) |
| Class-name box (Paladin) | 271, 68, 121, 19 | 273, 70, 117, 14 | 191, 18, 121, 19 | 193, 20, 117, 14 | centre (+-1) | 10 (caps) |
| Level box: 'Level' label line 1, value line 2 | 89, 89, 47, 37 | 91, 91, 43, 32 | 9, 39, 47, 37 | 11, 41, 43, 32 | centre (+-1), two lines: label then value | label 7, value 8 |
| Experience box: label line 1, value line 2 | 143, 89, 121, 37 | 145, 91, 117, 32 | 63, 39, 121, 37 | 65, 41, 117, 32 | centre (+-1), two lines | label 8, value 9 |
| Next Level box: label line 1, value line 2 | 271, 89, 121, 37 | 273, 91, 117, 32 | 191, 39, 121, 37 | 193, 41, 117, 32 | centre (+-1), two lines | label 7, value 9 |
| Strength label cell | 89, 139, 67, 20 | 91, 141, 63, 15 | 9, 89, 67, 20 | 11, 91, 63, 15 | centre (+-1) | label 9 (7 caps + descender) |
| Strength value cell | 155, 139, 42, 20 | 157, 141, 38, 15 | 75, 89, 42, 20 | 77, 91, 38, 15 | centre (+-2) | digits 10 |
| Dexterity label cell | 89, 200, 67, 20 | 91, 202, 63, 15 | 9, 150, 67, 20 | 11, 152, 63, 15 | centre | label 9 |
| Dexterity value cell | 155, 200, 42, 20 | 157, 202, 38, 15 | 75, 150, 42, 20 | 77, 152, 38, 15 | centre (+-2) | digits 10 |
| Vitality label cell | 89, 285, 67, 19 | 91, 287, 63, 14 | 9, 235, 67, 19 | 11, 237, 63, 14 | centre | label 8 |
| Vitality value cell | 155, 285, 42, 19 | 157, 287, 38, 14 | 75, 235, 42, 19 | 77, 237, 38, 14 | centre (+-2) | digits 9 |
| Energy label cell | 89, 344, 67, 21 | 91, 346, 63, 16 | 9, 294, 67, 21 | 11, 296, 63, 16 | centre | label 8 |
| Energy value cell | 155, 344, 42, 21 | 157, 346, 38, 16 | 75, 294, 42, 21 | 77, 296, 38, 16 | centre (+-2) | digits 10 |
| Damage 1 label cell (two lines, 8 px line pitch) | 240, 139, 100, 21 | 242, 141, 96, 16 | 160, 89, 100, 21 | 162, 91, 96, 16 | centre (+-3) | 7 per line |
| Damage 1 value cell | 339, 139, 53, 21 | 341, 141, 49, 16 | 259, 89, 53, 21 | 261, 91, 49, 16 | centre | digits 10 |
| Damage 2 label cell | 240, 161, 100, 22 | 242, 163, 96, 17 | 160, 111, 100, 22 | 162, 113, 96, 17 | centre (+-3) | 7 per line |
| Damage 2 value cell | 339, 161, 53, 22 | 341, 163, 49, 17 | 259, 111, 53, 22 | 261, 113, 49, 17 | centre | digits 10 |
| Attack Rating 1 label cell | 240, 200, 111, 20 | 242, 202, 107, 15 | 160, 150, 111, 20 | 162, 152, 107, 15 | centre | 7 per line, two lines |
| Attack Rating 1 value cell | 350, 200, 42, 20 | 352, 202, 38, 15 | 270, 150, 42, 20 | 272, 152, 38, 15 | centre (+-2) | digits 10 |
| Attack Rating 2 label cell | 240, 223, 111, 21 | 242, 225, 107, 16 | 160, 173, 111, 21 | 162, 175, 107, 16 | centre | 7 per line, two lines |
| Attack Rating 2 value cell | 350, 223, 42, 21 | 352, 225, 38, 16 | 270, 173, 42, 21 | 272, 175, 38, 16 | centre (+-2) | digits 10 |
| Defense label cell | 240, 247, 111, 20 | 242, 249, 107, 15 | 160, 197, 111, 20 | 162, 199, 107, 15 | centre (+-7, text centre 302 vs cell 295) | caps 7 |
| Defense value cell | 350, 247, 42, 20 | 352, 249, 38, 15 | 270, 197, 42, 20 | 272, 199, 38, 15 | centre (+-2) | digits 9 |
| Stamina label cell | 240, 284, 71, 20 | 242, 286, 67, 15 | 160, 234, 71, 20 | 162, 236, 67, 15 | centre (+-6) | caps 6 |
| Stamina value cell 1 (current) | 310, 284, 40, 20 | 312, 286, 36, 15 | 230, 234, 40, 20 | 232, 236, 36, 15 | centre (+-2) | digits 9 |
| Stamina value cell 2 (max) | 349, 284, 43, 20 | 351, 286, 39, 15 | 269, 234, 43, 20 | 271, 236, 39, 15 | centre (+-2) | digits 9 |
| Life label cell | 240, 307, 71, 21 | 242, 309, 67, 16 | 160, 257, 71, 21 | 162, 259, 67, 16 | centre (+-7) | caps 9 (incl. descender) |
| Life value cell 1 (current) | 310, 307, 40, 21 | 312, 309, 36, 16 | 230, 257, 40, 21 | 232, 259, 36, 16 | centre | digits 10 |
| Life value cell 2 (max) | 349, 307, 43, 21 | 351, 309, 39, 16 | 269, 257, 43, 21 | 271, 259, 39, 16 | centre | digits 10 |
| Mana label cell | 240, 344, 71, 21 | 242, 346, 67, 16 | 160, 294, 71, 21 | 162, 296, 67, 16 | centre (+-6) | caps 6 |
| Mana value cell 1 (current) | 310, 344, 40, 21 | 312, 346, 36, 16 | 230, 294, 40, 21 | 232, 296, 36, 16 | centre | digits 10 |
| Mana value cell 2 (max) | 349, 344, 43, 21 | 351, 346, 39, 16 | 269, 294, 43, 21 | 271, 296, 39, 16 | centre | digits 10 |
| Fire resist label cell (one line) | 253, 383, 98, 20 | 255, 385, 94, 15 | 173, 333, 98, 20 | 175, 335, 94, 15 | centre (+-8) | caps 7 |
| Fire resist value cell | 350, 383, 42, 20 | 352, 385, 38, 15 | 270, 333, 42, 20 | 272, 335, 38, 15 | centre (+-2) | digits 10 |
| Cold resist label cell (two lines) | 253, 406, 98, 21 | 255, 408, 94, 16 | 173, 356, 98, 21 | 175, 358, 94, 16 | centre (+-8) | 7 per line |
| Cold resist value cell | 350, 406, 42, 21 | 352, 408, 38, 16 | 270, 356, 42, 21 | 272, 358, 38, 16 | centre | digits 10 |
| Lightning resist label cell (two lines) | 253, 429, 98, 21 | 255, 431, 94, 16 | 173, 379, 98, 21 | 175, 381, 94, 16 | centre (+-8) | 7 per line |
| Lightning resist value cell | 350, 429, 42, 21 | 352, 431, 38, 16 | 270, 379, 42, 21 | 272, 381, 38, 16 | centre | digits 10 |
| Poison resist label cell (two lines) | 253, 452, 98, 22 | 255, 454, 94, 17 | 173, 402, 98, 22 | 175, 404, 94, 17 | centre (+-8) | 7 per line |
| Poison resist value cell | 350, 452, 42, 22 | 352, 454, 38, 17 | 270, 402, 42, 22 | 272, 404, 38, 17 | centre | digits 10 |

## Not measured, U
- Fonts and colours (glyph shapes are the game's; no font file here).
- Stat-point button and its hover state; the right side set (inventory) not read here.
- Picture y offset inside the frame: U (see above). A capture with the panel of another class or higher level would not change the box rectangles (U).

## Correction (2026-12-17)

Source: ui lane probe (numbers only, read from the served 320x432 panel-char picture, +-1 px), constants in `ui/lib/panels/hero_section.dart` at d1226a79d. Tag V. The measured A y is higher (smaller y) than the doc's.

| Row | Doc A y | Measured A y | Delta |
|---|---|---|---|
| Name / class | 18 | 8 | 10 |
| Level / Experience / Next Level | 39 | 30 | 9 |
| Strength | 89 | 82 | 7 |
| Damage rows | 89, 111 | 81, 105 | 8 and 6 |
| Dexterity | 150 | 144 | 6 |
| Attack Rating rows | 150, 173 | 143, 167 | 7 and 6 |
| Defense | 197 | 191 | 6 |
| Vitality | 235 | 230 | 5 |
| Stamina | 234 | 229 | 5 |
| Life | 257 | 253 | 4 |
| Energy / Mana | 294 | 291 | 3 |
| Resists | 333, 356, 379, 402 | 330, 354, 378, 402 | 3, 2, 1, 0 |

Widths, heights and x match the doc and are unchanged (V).

The "picture y offset 50" was a guess, and B minus 50 does not hold uniformly: the error shrinks downward (10 at the top, 0 at the last resist row). The B column may therefore carry a scale or offset error (U). A corrected B column needs a new capture and is a later card.
