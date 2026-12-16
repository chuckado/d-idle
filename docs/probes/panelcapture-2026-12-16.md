# Panel capture: classic 1.14d client at 800x600 (2026-12-16)

Card: TASK-74679 (panelcapture). Consumer: uiresp6 (TASK-74667, game-like panel zoom). Numbers only: no capture and no Blizzard asset is in the repo. Raw images stay outside it in `~/.cache/d2lab/2026-12-16/panelcapture/` (town, panel_c, panel_i, panel_q, panel_t, after, _probe), per the result directory convention in `docs/process/lab-lane.md`.

Measured by a Sonnet d2-live worker on a hidden instance; this doc was transcribed from its report and not re-measured (tag V = measured live, U = unverified).

## Method (V)
- Classic Diablo II LoD 1.14d client, 800x600, hidden instance i5 (private Xvfb display), muted.
- Window note: the Xvfb screen is 800x600 but the Wine window was 800x587 at (3,22), so first shots were 797x578 with the HUD bottom clipped. `xdotool windowmove 0 0` then `xdotool windowsize 800 600` on the instance's display gave a full 800x600 capture with the whole HUD. A fresh game start needs this again.
- Keys c, i, t, q were sent as raw d2input lines over TCP (`key press X`, port 47017, same protocol as `input.NewClient`).
- Edges read with PIL/numpy on the PNGs: each panel shot is diffed against the panel-free town shot (`town.png`); an edge is the column or row where more than 50 percent of the pixels differ. Rain noise gives about +-2 px.
- Character: no "Multi" existed; "Panely" (Paladin, level 1, fresh) was created through the OOG tooling ("create Panely paladin", "start Panely"). Zero memory writes, no cheats. Left alive in the Rogue Encampment with no panel open; instance i5 stopped with `tools/game.sh stop i5`.

## Results (all V unless marked)
| Item | Width x height | x offset / position | Notes |
|---|---|---|---|
| Character panel (c, left set) | about 400 x about 537 | x 0 (cols 1 to 399) | y 2 to 538; ends where the HUD starts |
| Quest log (q, left set) | same frame as Character | x 0 | same frame as c |
| Inventory (i, right set) | about 400 x about 537 | x about 400 (first diff column 401, frame left edge about 402) | y 2 to 538 |
| Skill tree (t, right set) | cols 404 to 799 (about 396 wide) x about 537 | x about 400 | y 2 to 538 |
| Inventory grid | 10 x 4 cells, 290 x 112 | x 417 to 707, y 309 to 421 | pitch 29 px in x (grid lines at 419, 446 ... 708), 28 px in y (rows at 337, 365); a 29 px square cell is U |
| Belt row | 4 slots | x 421, 452, 483, 514, 545 | pitch 31 px; HUD top border at y 541 |
| Merc panel | not captured, U | n/a | a fresh Paladin has no mercenary |

Left set (c, q) sits at x offset 0; right set (i, t) at x offset about 400.

## Differences from earlier text-read facts
- The guide said inventory grid y 315 to 428; measured 309 to 421.
- The guide said a 432 px panel height; measured frames are about 537 tall. 432 was probably the inventory background picture, not the frame.
- Trust the measured numbers above.

## Not done
- Merc panel: needs a character with a hired mercenary (U).
- Belt row height and the per-panel sub-areas (stat buttons, skill slots) were not measured.
