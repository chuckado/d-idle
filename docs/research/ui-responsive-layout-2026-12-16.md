# Responsive layout for the d.idle window: research and recommendation (card uiresp)

> status: research note, 2026-12-16. Consumer: the implementation cards in section 11 (first: uiresp2). Docs only; no code was changed.
> Author line for tags: V = page fetched this run (URL given), S = search snippet or secondary retelling, U = from memory or inference, not checked.
> Target: the Flutter desktop app (`ui/`), classic D2 1.14d as the game it mirrors. D2R-only facts are marked "D2R".

## 0. Bottom line (read this if nothing else)

- The complaint (stretch, dead space) has a concrete cause in our code (section 2): content is top-left aligned in the pane, widths are fixed or clamped without centering, there is no minimum window size, and nothing reads a size class.
- Every mature source agrees on the same small set of moves: decide on the WINDOW (not the device) width, use 3 to 5 size classes, collapse the multi-pane layout to fewer panes as the window narrows, cap prose and card width on wide windows, let grids reflow by minimum item size, and keep video at its aspect ratio (V: Android, Windows, Flutter docs).
- Game-like panels (hero, inventory, stash, belt, merc, quest log) are fixed-size artefacts in the game itself. The game never stretches them: it keeps them at native size and either pads around them or caps the aspect (section 6). So for those panels "cap and anchor" beats "reflow", and we scale them only as a whole (integer-ish zoom), never per-element.
- Proposed classes: Compact under 760, Medium 760 to 1119, Expanded 1120 to 1599, Large 1600 and up (section 8). Proven means "the sources do this"; the exact numbers are opinion and need a screenshot pass.

## 1. Sources (named, tagged by how read)

| # | Source | Tag | Used for |
|---|---|---|---|
| 1 | Android, "Use window size classes" https://developer.android.com/develop/ui/compose/layouts/adaptive/use-window-size-classes | V | class table, dynamic class, width matters more than height |
| 2 | Android, "Support different display sizes" https://developer.android.com/develop/ui/compose/layouts/adaptive/support-different-screen-sizes | V | window not device, app-level vs component-level, hoist data |
| 3 | Android, "Canonical layouts" https://developer.android.com/develop/ui/compose/layouts/adaptive/canonical-layouts | V | list-detail collapse, supporting pane 70/30, adaptive grid min size |
| 4 | Flutter, "General approach to adaptive apps" https://docs.flutter.dev/ui/adaptive-responsive/general | V | LayoutBuilder vs MediaQuery, 600 example, measure then branch |
| 5 | Flutter, "Large screens" https://docs.flutter.dev/ui/adaptive-responsive/large-screens | V | max-width ConstrainedBox, GridView maxCrossAxisExtent, no portrait lock |
| 6 | Flutter, "Understanding constraints" https://docs.flutter.dev/ui/layout/constraints | V | constraints down, sizes up; Align gives loose constraints (our dead-space cause) |
| 7 | Flutter API, BoxFit https://api.flutter.dev/flutter/painting/BoxFit.html | V | contain / cover / fill / scaleDown |
| 8 | Flutter API, MediaQuery.textScalerOf https://api.flutter.dev/flutter/widgets/MediaQuery/textScalerOf.html | V | text scaler exists; no layout guidance on that page |
| 9 | Microsoft, "Screen sizes and breakpoints" https://learn.microsoft.com/en-us/windows/apps/design/layout/screen-sizes-and-breakpoints-for-responsive-design | V | 640 / 1008 breakpoints, effective pixels, multiples of 4 |
| 10 | Microsoft, NavigationView https://learn.microsoft.com/en-us/windows/apps/design/controls/navigationview | V | sidebar Auto: expanded 1008+, compact 641 to 1007, minimal 640-; content margin 12 vs 24 |
| 11 | MDN, Container queries https://developer.mozilla.org/en-US/docs/Web/CSS/CSS_containment/Container_queries | V | container vs viewport, `cqi` units |
| 12 | Unity uGUI, Canvas Scaler docs.unity3d.com, ugui manual, page script-CanvasScaler | V | constant pixel vs scale-with-screen (reference resolution, match width/height, expand, shrink) |
| 13 | Unreal UMG, Safe Zones https://dev.epicgames.com/documentation/unreal-engine/umg-safe-zones-in-unreal-engine | V | safe zone widget scales children into the visible area |
| 14 | VS Code, user interface https://code.visualstudio.com/docs/getstarted/userinterface | V | resizable sidebars and panel, centered layout for one editor on a big monitor, zen mode, layout restored |
| 15 | Blizzard forum, D2R HUD at high resolution https://eu.forums.blizzard.com/en/d2r/t/hudinterface-ingame-in-high-resolution-screens/190 | V (player reports) | D2R HUD floats mid-screen on 5K in fullscreen |
| 16 | Blizzard forum, Diablo IV UI sliders for ultrawide https://us.forums.blizzard.com/en/d4/t/can-we-get-ui-sliders-for-uw-players/208622 | V (one player post) | D4 HUD spreads to the screen edges at 3440x1440, player asks for a 16:9 HUD area |
| 17 | PC Gamer, "D2R ditched ultrawide because it breaks the game" https://www.pcgamer.com/diablo-2-resurrected-ditched-ultrawide-support-because-it-breaks-the-game | S (subtitle only; body truncated) | aggro outside the 16:9 area, so ultrawide capped |
| 18 | Web search digests (NME, TechRadar, Prima, GameSpot via search; pages 403 or truncated) | S | D2R cap 21:9 to about 19:9 with a side vignette |
| 19 | Widescreen Gaming Forum, Diablo II https://img.wsgf.org/dr/diablo-ii (403, seen as a search snippet) | S | D2 side panels keep original size and take half the screen on a tiled background |
| 20 | D2DX README (GitHub raw) https://github.com/bolrog/d2dx | V | high-quality scaling to modern screens incl. widescreen; no AA on UI surfaces; custom in-game resolution via SlashGaming free-res |
| 21 | Search results, PoE forums (UI scale affects only the main HUD, panels stay small) | S | PoE |
| 22 | Search digest of game-dev blogs (16:9 safe zone inside a wider canvas; edge HUD anchors to it) | S, low authority | ultrawide HUD pattern |
| 23 | Apple HIG: Layout, Windows, Sidebars (readable content width, safe area, min window size, collapsible sidebar) | U (pages are JS shells; the fetch returned no body) | macOS behaviour, from memory |
| 24 | Material 3 window size classes and canonical layouts (m3.material.io) | U for the page (404/JS); the same table is V in #1 | |
| 25 | Steam client, Discord, Slack, Diablo IV, Path of Exile layout behaviour | U (from memory of using them) | examples in section 5, each marked U |
| 26 | Game UI Database (gameuidatabase.com) | not read (HTTP 403) | gap, see section 12 |

Fetch gaps are honest gaps: Apple, Fextralife-style game wikis and Game UI Database could not be read, so Apple and the Diablo IV and PoE behaviour below is memory and snippets, not proof.

## 2. Baseline: what the app does today (all V, read from the tree at this commit)

| Piece | What the code does | Effect on resize and fullscreen |
|---|---|---|
| `panels/shell.dart` | `LayoutBuilder`; sidebar collapses to a 56 px rail under `collapseBelow` = 1100, else 200 px; Ctrl/Cmd+B overrides. Content: `Align(topLeft)` in `Padding(x6)` | Everything is pinned to the top-left; a 2560 px window leaves a wide dead band on the right and below. The only breakpoint is the rail. |
| `panels/live.dart` | `LayoutBuilder`: `wide` when avail >= 860 (`wideFrom`), card width `avail.clamp(0, 1180)` when wide, `clamp(0, 760)` when narrow | Capped at 1180 but left aligned, so a cap becomes dead space instead of a centered column. Two layouts only (one or two columns). |
| `panels/hero_panel.dart` | `Container(width: 460)` | Fixed width, never grows, never shrinks: clips under 460 + padding, floats in a wide window. |
| `panels/video_panel.dart` | `AspectRatio(policy.aspect)` in the card; picture `BoxFit.contain` (Fit) or `cover` (Fill); decode width chosen from the shown width times DPR; Fullscreen route button hidden when there is no Navigator (app.dart builds Shell above the navigator) | Video is right (contain, DPR aware) but it is bound to the 1180 card, so a fullscreen window never gets a bigger picture. The Fullscreen button is hidden today. |
| `panels/vault.dart` | list path: `_cell = 60`, columns = floor((w + gap) / (cell + gap)); tab grid path: square cell = width/cols, clamped to tokens `vaultCellMin`/`vaultCellMax` (24 to 48 per docs/ui-vault.md); detail pane beside the grid at width >= 720, over the grid otherwise | Good reflow logic already, but cell max 48 means a 6 x 8 stash tab on a 4K window is a small island; the list path is a different cell size from the grid path. |
| `app.dart` | `_scrolls()` wraps natural-height sections in a scroll view with `minHeight` | Small heights scroll; there is no `minimumSize` for the window and no text-scale handling anywhere in `ui/lib` (grep found neither). |
| docs/ui-design-system.md section 4.2 (web) | breakpoints 640 / 1024 / 1440 / 1920 (phone, tablet, laptop, wide, kiosk), 12 columns, `cqi` units inside panels, density knob `comfortable|compact` | The Flutter app follows none of this; the web rule "panels size from the container, never from the viewport" is the right model. |
| docs/ui-test-howto.md section 6 | known gap: hero panel scrolling at 800 px height untested | confirms small-window handling is unproven. |

Cause in one line: Flutter hands `Align` loose constraints (V #6), so a fixed or clamped child sits at the top-left; nothing centers, nothing caps per class, nothing scales.

## 3. Concepts, with what the sources prove

### 3.1 Window size classes and breakpoints

| Source | Classes (width) | Tag |
|---|---|---|
| Android / Material 3 (#1) | compact < 600, medium 600 to 839, expanded 840 to 1199, large 1200 to 1599, extra-large >= 1600 (large and XL added for desktop). Height: compact < 480, medium 480 to 899, expanded >= 900. | V |
| Windows (#9) | small <= 640, medium 641 to 1007, large >= 1008 (effective pixels) | V |
| Windows NavigationView (#10) | sidebar expanded >= 1008, icon rail 641 to 1007, menu button only <= 640; thresholds are properties you can change | V |
| Flutter (#4) | example: bottom nav under 600, rail at 600+; "choose by window width, not device type" | V |
| Our web UI | 640 / 1024 / 1440 / 1920 | V (repo) |

Proven points: classify the WINDOW, it changes while the app runs (#1: "the window size class can change throughout the lifetime of your app"); few classes beat many; width is the main axis, height matters for two-pane (#1 note); do the decision once at the top and pass the class down (#2). Opinion: the numbers for a desktop-only game companion; none of these sources targets a D2 window.

### 3.2 Container queries versus window queries

- V (#11, #2): media queries ask how wide the viewport is; container queries and `LayoutBuilder` ask how wide the space given to this component is. Android adds: layout decisions for the app belong to the window class; a reusable component uses the width it is given ("do not use the window metrics directly").
- Flutter mapping (V #4): `MediaQuery.sizeOf` = window; `LayoutBuilder` = container. Our web design already says the same (`cqi`, never `vw`). Rule for Flutter: ONE place (the shell) computes the window class; panels receive it, and inner components use `LayoutBuilder` for their own cards. Always pass the data for the wide variant even when hidden (V #2) so a resize does not lose state.

### 3.3 Reflow versus scale versus cap

| Strategy | What it means | Used by | Fits |
|---|---|---|---|
| Reflow | change structure: columns appear or fold, grid columns change, sidebar to rail | Android/Windows apps (#1, #3, #10), VS Code panels (#14), web design system | content: lists, cards, grids, text |
| Scale | the whole surface is drawn at a reference size and zoomed | Unity "Scale With Screen Size" with a reference resolution (#12), D2DX scales the 4:3 picture (#20), Windows effective pixels (#9) | art-bound surfaces: game-like panels, HUD, video |
| Cap | max width, centered; extra window is margin | Flutter large screens (#5), VS Code centered layout for one editor (#14), Apple readable width (U) | prose, forms, card columns |
| Pad / pillarbox | keep native size, fill around | D2 side panels on a tiled background (S #19), D2R vignette at 21:9 (S #18), Flutter letterbox warning (#5) | fixed-art panels, video |

Unity's modes (V #12): Constant Pixel Size, Scale With Screen Size (Expand never smaller than the reference, Shrink never larger, Match slider between width and height), Constant Physical Size. The lesson: when you scale, pick ONE factor for the whole surface and say what happens at aspect ratios you did not design for (expand or crop). Per-element scaling is how HUDs go inconsistent (S #22).

### 3.4 Max-width columns

- V (#5): "neither text nor boxes should take up the full screen width"; wrap in `ConstrainedBox(maxWidth)` and `Center`; values come from the Material breakpoints. V (#14): VS Code offers "Centered Layout" for a single editor on a large monitor. U: Apple's readable content guide does the same for text.
- Opinion for us: cap by content type, not one global number (table in section 8.3). A cap without centering (our Live today) is the worst of both.

### 3.5 Density modes

V (repo): web has one knob `data-density` (dense default, user decision 2026-11-09). V (#10): Windows suggests 12 px content margin in minimal mode, 24 px otherwise. V (#9): sizes in multiples of 4. Opinion: Flutter should do the same with one token set (`comfortable` and `compact` spacing) chosen by window class (Compact class implies compact density), with a user override in Settings like the web knob. Do not make density a second breakpoint system.

### 3.6 DPI and text scaling

- V (#9): design in effective pixels; the OS picks a scale factor per screen and viewing distance; Windows plateaus 100 to 400 percent; 4 px base unit keeps edges crisp. Flutter logical pixels play the same role (V #4 uses logical pixels).
- V (#7, repo): `RawImage` with `BoxFit` and DPR-aware decode width exists in video_panel. U: a Retina or 4K window should decode to `shown width x DPR`; already done.
- V (#8): `MediaQuery.textScalerOf` is the hook for the OS text scale. We read it nowhere (grep). Opinion: honour it for content text; for game-like panels with art-bound cells keep their size and instead let the whole panel's zoom follow it (section 9).
- S (#21): PoE's UI scale slider reportedly affects only the main HUD, not panels. Cautionary: a scale knob that moves some surfaces and not others reads as a bug. Our zoom must apply to a whole surface.

### 3.7 Ultrawide and fullscreen

- S (#17, #18): D2R limited ultrawide from 21:9 to about 19:9 with a side vignette because enemies outside the 16:9 area did not aggro but could be hit; so the cap is a gameplay fairness fix, not a UI choice. Not our problem: our video is a stream of the game window with a fixed aspect.
- V (#16): a Diablo IV player on 3440x1440 says the UI goes to the screen edges and wants the HUD held to a 16:9 area, citing other games that do it. S (#22): the common pattern is a centered 16:9 safe rectangle inside the canvas, edge elements anchored to the rectangle, centre elements to the canvas. V (#13): Unreal's Safe Zone widget scales its children into the visible area.
- Our case is simpler: an app, not a world view. In fullscreen on a 3440 or 5120 wide display the correct move is a capped, centered content area (opinion), with the sidebar anchored to the real left edge and the video allowed to use the free height.
- V (#5): do not lock orientation or size, because the window then floats in black. Same for us: set a minimum window size, never a maximum.

### 3.8 Multi-pane to single-pane, resizable panes

- V (#3): list-detail shows two panes at expanded width, one pane at medium and compact; narrowing keeps the DETAIL, widening restores the list with the item selected, widening from list-only shows a placeholder detail. Supporting pane: side by side at medium (50/50) and expanded (70/30), below or in a sheet at compact.
- V (#10): the sidebar goes full, icon rail, menu button. We have two of three (200 and 56); the third (hidden behind a button) is needed only under a narrow Compact.
- V (#14): VS Code lets the user drag sidebar, panel and editor-group splits and restores the layout on start. Opinion: user-resizable splitters are a later card; a fixed ratio with a cap is enough first.
- Our vault detail pane already does the supporting-pane move (beside at >= 720, over the grid otherwise).

### 3.9 Video aspect: letterbox versus fill

- V (#7): `contain` letterboxes, `cover` crops, `fill` stretches, `scaleDown` never enlarges. V (repo): the app already offers Fit (contain) and Fill (cover). Opinion: default Fit; never `fill`; allow the video to use free height before free width (it is bound by the card cap today); in the Large class put it in a supporting pane (about 70/30 with the feed, V #3 as the pattern).
- S (#18): D2R vignette = pillarbox with art instead of black. Opinion: use the panel colour `bg`, not pure black, for the bars.

### 3.10 Grid reflow for item grids

- V (#5, #3): `maxCrossAxisExtent` or `GridCells.Adaptive(minSize)`: "as many columns as fit"; do not hardcode a column count by device. Applies to LIST views (currency tabs, journal cards).
- Does NOT apply to the item grid itself: a D2 stash is 6 x 8 cells (V repo, design-system component 14) and inventory 10 x 4; the column count is the game's data, so the only free variable is the cell size. Our tab grid does this already (square cell = fit, clamp min..max). Fix: raise the max, add a scale step (section 8.4), keep the aspect square.

## 4. Real-world examples (what each does; tag per row)

| Product | Behaviour | Tag |
|---|---|---|
| Windows apps / WinUI | three classes, NavigationView Auto (expanded / rail / button), 12 vs 24 px margins | V (#9, #10) |
| Material 3 apps | list-detail collapse, supporting pane, adaptive feed grid | V (#3) |
| VS Code | everything is a user-resizable split; sidebar and panel toggle; centered layout; zen mode; layout restored | V (#14) |
| Slack | sidebar fixed width plus flexible message column; thread pane opens beside; collapses to channel list or messages under narrow widths | U |
| Discord | server rail (fixed) plus channel list (fixed) plus chat (flexible) plus member list that hides under about 1000 px; chat column is not capped | U |
| Steam client | library: sidebar plus grid of cards that reflows by minimum card width; "small mode" and a UI scale in settings; Big Picture scales the whole UI for TVs | U |
| macOS apps (HIG) | minimum window size, collapsible sidebar, readable content width, system full screen | U (#23) |
| Diablo IV | HUD spreads to the screen edges on ultrawide; players ask for a 16:9 HUD area; a UI scale option exists | V for the player request (#16), U for the rest |
| Path of Exile | UI scale slider reportedly scales the HUD only; ultrawide partial | S (#21) |
| Diablo II / II LoD | fixed panels, resolution picks the layout; see section 6 | S/U |
| Diablo II Resurrected | HUD pinned bottom; ultrawide capped at about 19:9; HUD floats on very high resolution in fullscreen reports | S (#15, #18) |

## 5. What the sources say NOT to do (apply to our code)

- Do not decide by device type or `isTablet` (V #1, #2). Do not cap or center with `Align(topLeft)` and a clamp (V #6, our bug).
- Do not hard-code column counts for list grids (V #5); do not scale individual widgets differently (S #21, #22).
- Do not set a maximum window size, and do set a minimum (V #5 letterbox warning; U Apple).
- Do not put the resize decision inside leaf widgets that read the window directly (V #2).

## 6. How the game UI itself handles resolution (owner principle: game-like panels default to the game's layout)

> Principle (owner, 2026-12-16): every surface with a Diablo II counterpart (hero/character screen, inventory and stash, skills, belt and potions, merc panel, quest log, waypoints, automap, life and mana orbs) defaults to the game's own layout, structure, labels, stat order and terminology; deviate only where our function needs it. Constraint: public repo, no Blizzard art, fonts or sprites; layout, colours and wording only, drawn by us.

Evidence is thin (the game wikis and Blizzard pages are blocked), so most of this is S or U. Verify live against screenshots before it becomes a spec.

| Fact | Tag |
|---|---|
| Classic D2 shipped at 640x480; LoD added 800x600 with a revised interface | S (gry-online and Steam discussion via search) |
| In the original layout the side panels (character, inventory, skill tree, quest log, etc.) are fixed-size, one at the left half and one at the right half of the screen; a panel keeps its native size and the rest of the half is a tiled background | S (WSGF snippet #19) |
| The bottom control panel (life orb left, mana orb right, skill buttons, belt, stamina and run) is anchored to the bottom edge, orbs at the outer left and right ends, belt and skills in the middle; it does not stretch | U (memory of play) |
| Free-resolution mods keep the 800x600 positions as the base and move/tile around them | S (#19 search digest of SlashGaming) |
| D2DX scales the game picture (and its UI, which is part of the picture) to fit the window; no filtering of UI surfaces | V (#20) |
| D2R: HUD anchored to the bottom, panels at fixed places; reports of the HUD floating mid-screen on 5K fullscreen; layout lives in a JSON that mods edit; 21:9 capped to about 19:9 with a vignette | V (#15 player reports), S (#18), S (Nexus Mods digest) |
| D2R shipped no HUD scale slider as far as search shows; D4 players ask for one | S (search), V (#16) |

What this means for our app (opinion, derived):

1. Treat each game-like panel as a FIXED-SIZE SURFACE with a design size, like the game does: the panel keeps its native proportions (inventory 10x4 cells plus the paper doll arrangement, stash 6x8, belt 4 columns), and only a whole-surface zoom changes its size. This is Unity's "scale with screen size" applied per panel (V #12), not per element.
2. Anchor like the game: orbs (life left, mana right) and belt to the bottom of the Live stage; skill row between them; character-type panels in a left half / right half arrangement when the window is Large enough to show two at once (this is also the supporting pane pattern, V #3); a single panel centered when only one fits.
3. Fill around the panel with a plain tiled or flat colour, drawn by us (pad, section 3.3), never stretch the panel.
4. Keep labels, stat order and terms from the game on these panels. Responsiveness never renames or reorders: under Compact the panel scrolls or zooms down; it does not drop to another structure. Deviations (a Claim button, advisor marks) sit in a footer or header band, not inside the doll or cell grid.
5. Our own surfaces with no game counterpart (journal, alerts, orders, settings, the Live status card) are normal responsive content: reflow and cap by class.

Open: are D2's real panel dimensions (the 320 x 432-style half-screen panels) worth copying as the design size? U; needs a measurement from the lab game, a card for the d2 SME, not for this lane.

## 7. Recommendation, part 1: size classes

Width of the content area (window minus the sidebar is NOT used; classify the window, as the sources do). Height class is a second flag, `shortHeight` under 640 (U threshold, opinion).

| Class | Window width | Sidebar | Content | Notes |
|---|---|---|---|---|
| Compact | < 760 | hidden behind a menu button, overlay on open (Windows "minimal", V #10) | one column, 12 px margins | the window minimum is 560 x 480 (opinion; below that scroll, never clip) |
| Medium | 760 to 1119 | icon rail 56 | one column or two-up cards, 16 px margins | Live: picture above feed |
| Expanded | 1120 to 1599 | full 200 | two columns (hero and picture) capped, 24 px margins | today's `collapseBelow` 1100 moves to 1120 only to align with the table; U whether to keep 1100 |
| Large | >= 1600 | full 200 | centered capped area; optional third column (supporting pane) | covers 1440p, 4K at 100 to 150 percent, ultrawide |

The numbers follow Android's 840/1200/1600 and Windows' 640/1008 loosely (V #1, #9) but are tuned to the app's needs (the 860 two-column `wideFrom` in live.dart and the 1100 rail); they are opinion until tried against screenshots at 800x600, 1280x720, 1920x1080, 2560x1440, 3440x1440, 3840x2160.

## 8. Recommendation, part 2: what reflows, scales, is capped

### 8.1 Rules

- One `WindowClass` computed in the shell (`MediaQuery.sizeOf` once) and given down through an inherited widget; leaf cards use `LayoutBuilder` for their own width (V #2, #4).
- Content area is centered: `Align(topCenter)` plus `ConstrainedBox(maxWidth)` per content type. No more `Align(topLeft)`.
- The sidebar is anchored to the real left edge and full height; the banner spans the content width.
- A minimum window size is set natively (Mac and Linux window code, outside `ui/lib`; see the card list), never a maximum.

### 8.2 Table

| Surface | Compact | Medium | Expanded | Large |
|---|---|---|---|---|
| Shell sidebar | overlay | rail | 200 | 200 |
| Live card (status, hero) | 1 col, full width up to 760 | 1 col up to 760, centered | 2 cols, up to 1180, centered | up to 1440, centered; picture may take a third column |
| Live video | full width, contain | full width up to 760 | beside the hero column | supporting pane about 70/30 vs feed; free height used first |
| Hero panel (game-like) | scroll, whole-panel zoom 0.85 | design size | design size | zoom 1.25 to 1.5 if height allows |
| Vault grid | cell min 24 (scroll) | cell 28 to 40 | cell 32 to 48 | cell up to 64 plus scale step; detail pane beside |
| Lists (journal, alerts, orders, quests) | full width | full width up to 760 | up to 920, centered | up to 1100 or two columns for journal plus feed |
| Settings, forms | full width | up to 640, centered | up to 720 | up to 720 |
| Density | compact | compact | comfortable | comfortable |

### 8.3 Max widths by content type (opinion; V only that the practice is recommended, #5)

Prose, forms and lists: 640 to 920. Card columns: 1180 to 1440. Game-like panels: design size times zoom, never wider. Video: height-first (see 8.5).

### 8.4 Game-like panels: zoom steps, not stretch

Zoom = a whole-panel `FittedBox`/`Transform` scale chosen from the free space and snapped to steps (0.75, 1.0, 1.25, 1.5; integer-like steps keep pixel edges crisp, V #9 multiples-of-4 reasoning). The step is chosen by min(width fit, height fit), capped at the largest step. Because the panel is a design-size surface, text inside scales with it and the OS text scale (#8) is applied to the panel zoom, not to cell text (opinion).

### 8.5 Live video

- Aspect from the stream policy; `contain` by default (V #7); the bars are the panel colour.
- Size rule: available = content area minus status and feed; take the largest rect of the stream aspect that fits, capped at the picture's native width times the zoom step (do not upscale past 2x; U threshold) so we do not enlarge a blurry stream.
- Fullscreen: the button is hidden today because Shell is above the Navigator. A window-level full screen (the OS button, V #5 on not trapping the window) should enlarge the same widget; the in-app Fullscreen route needs the Shell under the navigator (a hot-file change in `app.dart`).
- Decode width = shown width x DPR (already V repo); keep.

### 8.6 Vault grid

- Columns and rows come from the tab data (V repo, 10x4 pack, 6x8 stash); never reflow the count.
- Cell size = min(width / cols, height / rows), clamped to token `vaultCellMin..vaultCellMax`; raise the max from 48 (opinion: 64 at Large) and add the zoom step so a 4K window is not an island; the grid is centered in the pane with the same cell colour as the ground, not top-left.
- The list view (currency tabs, no-tabs fallback) uses `maxCrossAxisExtent` style reflow (V #5), not the fixed 60 px `_cell`; fold the two cell sizes into the token.
- Detail pane: beside when the pane is wide enough (today 720), as an overlay otherwise. Keep.

## 9. Density and text scale

- Density token set `comfortable|compact` (sp3 and sp2 pads), chosen by class, user override in Settings (mirrors the web knob, V repo).
- Read the OS text scaler (V #8) for content text; clamp to 1.0 to 1.5 so cards do not break; test at 1.5.
- Game-like panels ignore the text scaler and use the whole-panel zoom instead.

## 10. Proven versus opinion

| Claim | Status |
|---|---|
| Decide on the window, few classes, window class changes live | proven by sources (V #1, #2, #4, #9) |
| Capped, centered content columns on wide windows | recommended by V #5 and #14; numbers are opinion |
| Collapse multi-pane to single-pane, sidebar to rail to button | V #3, #10 |
| Video contain by default, never fill | V #7 plus repo; default is opinion |
| Game panels fixed size, padded, not stretched | S (D2 snippets), U for D2R; the design rule is the owner's principle |
| The exact class numbers, zoom steps, 2x video cap, min window 560x480 | opinion, to be tested |
| Apple, Discord, Slack, Steam, D4, PoE behaviours | U or S, listed for flavour not as proof |

## 11. Proposed card list (one UI worker at a time; hot files have one integrator)

Hot files (owner 2026-12-14): `ui/lib/app.dart`, `ui/lib/panels/vault.dart`, `ui/lib/panels/video_panel.dart`. Cards that touch one run alone and in this order; non-hot cards may overlap only if their `owns` are disjoint. Native window min size is outside `ui/lib` (macOS and Linux runner code); the card says which file after a read.

| Order | Card | Owns | Hot file | Depends on | Done when |
|---|---|---|---|---|---|
| 1 | uiresp2: window class, centering, caps (shell only) | `ui/lib/panels/shell.dart`, new `ui/lib/layout/window_class.dart`, `ui/lib/theme/tokens.json` (class numbers, caps) | no | this note | `WindowClass` provider; content `Align(topCenter)` + per-type cap; sidebar thresholds from the table; widget tests at 700/900/1300/1800 |
| 2 | uiresp3: Live reflow and caps | `ui/lib/panels/live.dart`, `ui/lib/panels/hero_panel.dart` (fixed 460 removed) | no | 1 | Live and Hero centered, capped by class; no clipping at the minimum width; screenshots at six sizes |
| 3 | uiresp4: Vault cell scale and centered grid | `ui/lib/panels/vault.dart`, tokens | YES | 1 | cell max 64, zoom step, grid centered, list view min-extent reflow |
| 4 | uiresp5: video sizing and window fullscreen | `ui/lib/panels/video_panel.dart`, `ui/lib/app.dart` (Shell under the Navigator) | YES (two) | 1, 2 | height-first sizing, 2x cap, Fullscreen button live; give app.dart and video_panel.dart to ONE worker, same card |
| 5 | uiresp6: game-like panel zoom (Hero loadout, belt, merc) | the game-like panel files named by their cards, new `ui/lib/layout/panel_zoom.dart` | maybe vault.dart (if so, after 3) | 1; d2 SME measurement of panel proportions | zoom steps; labels, order, terms unchanged; no Blizzard art |
| 6 | uiresp7: density and text scale | tokens, `ui/lib/theme/*`, Settings | no | 1 | density by class, user override, text scaler clamp, 1.5x test |
| 7 | uiresp8: native minimum window size | the macOS and Linux runner files (read first, `owns` after) | no | none (parallel to 1) | window cannot shrink below the minimum; no maximum |
| 8 | uiresp9: screenshot matrix | `ui/tools/` capture script, `docs/ui-test-howto.md` section 6 | no | 1 to 3 | six window sizes captured on the Mac mini, committed list; closes the "800 px height untested" gap |

Not proposed (freeze): third-party design packages, per-element scaling, user-drag splitters (later), kiosk mode, new panels, art.

## 12. Gaps and next reads

- Not read: Apple HIG (JS shell), Game UI Database (403), Fextralife, Fandom, WSGF page (403), PC Gamer and GameSpot article bodies, Blizzard's own D2R notes. To close: use the headless browser fetcher on the worker host for Apple and Game UI Database; ask the d2 SME (read-only) for the real D2 and D2R panel proportions at 800x600 and 1080p, and measure the lab game window.
- Whether the window class should use the window width or the content-area width after the sidebar (this note says window; a Windows source says "available to your app", V #9 tip).
- Whether D2's half-screen panel pair is the Large-class model for Hero plus Vault side by side (opinion, needs the owner).
- Live check: nothing here was run in the app or the game. No pictures were taken.

## 13. Addendum (card uirespread, 2026-12-16): the section 12 gaps, read with headless Playwright

Method: Playwright (python, headless chromium), `inner_text` of each page, read-only, one GET per URL, no login, no clicks beyond the page load, no private display or game involved. Page text was treated as data. No game art, screenshot or asset was saved or copied into the repo; only URLs and short paraphrases are cited. Tags: V = read from the fetched page this run; U = inference or not verified. Where a site returned 403 or a Cloudflare challenge it was not retried or worked around.

### 13.1 Source status

| Source | URL | Result |
|---|---|---|
| Apple HIG, Layout | https://developer.apple.com/design/human-interface-guidelines/layout | read (200) |
| Apple HIG, Windows | https://developer.apple.com/design/human-interface-guidelines/windows | read (200) |
| Game UI Database | https://www.gameuidatabase.com/ | blocked (403, challenge page) |
| Fextralife D2R wiki | https://diablo2.wiki.fextralife.com/Diablo+2+Wiki | home page read; Inventory, Inventory Screen and Stash pages returned 404 |
| Fandom (diablo, diablo-2, diablo-archive) | diablo.fandom.com, diablo-2.fandom.com | blocked (403) |
| WSGF | https://www.wsgf.org/dre/diablo-ii-resurrected | blocked (403, Cloudflare) |
| PC Gamer article | https://www.pcgamer.com/diablo-2-resurrected-ditched-ultrawide-support-because-it-breaks-the-game/ | read (200) |
| GameSpot article | https://www.gamespot.com/articles/diablo-2-resurrected-wont-support-ultrawide-monitors-because-it-breaks-the-game/1100-6491606/ | blocked (403, challenge page) |
| Blizzard news, D2R | https://news.blizzard.com/en-us/diablo2 | index read (200); the technical FAQ and system-requirements article URLs I guessed returned 404, so no D2R patch or UI note was read |
| Phrozen Keep, Inventory.txt guide | https://d2mods.info/forum/kb/viewarticle?a=230 | read (200) |
| Phrozen Keep threads | https://d2mods.info/forum/viewtopic.php?t=67689 , https://d2mods.info/forum/viewtopic.php?t=5442 , https://www.d2mods.info/forum/viewtopic.php?f=4&p=487605&t=63087 | read (200) |
| SlashGaming Free Resolution README | https://github.com/mir-diablo-ii-tools/SlashGaming-Diablo-II-Free-Resolution | read (200) |
| diablowiki.net, diabloii.net | various | blocked (403) |

### 13.2 What the newly read sources add

Apple HIG (V, both pages):
- Layout: decide by size class (compact or regular per axis), not by device or orientation; the system sets classes from the actual window or multitasking state, so resizable Mac and iPad windows change class live. This matches V #1, #2, #9.
- Layout: keep functionality the same as the class changes; only the amount shown changes (tab bar to sidebar, overflow menu to exposed actions). This backs section 6 rule 4 (never rename or reorder game-like panels as the window shrinks).
- Layout: layout guides apply standard margins and "restrict the width of text for optimal readability". This backs capping prose width (section 8).
- Layout: be prepared for text-size changes; adjacent views may need to stack and rows may need to grow. Backs section 9.
- Layout (visionOS paragraph): "prefer to keep content horizontally centered at very large sizes". Same direction as the centered, capped column recommended from V #5 and #14.
- Windows: set a minimum and maximum window size so elements do not overlap when small and layouts do not become unwieldy when large, but not as a way to prevent resizing. Backs the minimum window size (card uiresp8) and "no maximum" (the HIG allows a maximum; our "no maximum" stays opinion).
- Windows: the system remembers window size and placement. Relevant to restoring the window across launches (U for our runner; not checked).
- Nothing in the HIG pages gives numeric breakpoints for the Mac; the 760/1120/1600 numbers stay opinion.

PC Gamer (V, body read): Blizzard limited D2R to about 19:9 (the article's wording; 21:9 was only in the technical alpha) because wider views would change what is on screen versus 16:9 players; wider monitors get black bars at the sides. Source for the claim that D2R pads rather than stretches the play area, so the "pad around a capped aspect" model in section 6 is V for the playfield. It does not say what happens to the HUD or panels. The article body also did not give any UI-panel numbers.

Fextralife (V, home page only): no layout or resolution content on the page that loaded; the pages that would hold panel layouts were 404. Nothing usable.

Blizzard news index (V): lists seasons and events only; no UI or resolution note. Section 12's "Blizzard D2R notes" gap is NOT closed.

### 13.3 Real D2 panel proportions (AC 2)

What can be said from public pages:

- V (Phrozen Keep Inventory.txt guide): the game has two panel sets, one for 640x480 and one for 800x600, selected by resolution (rows named `Amazon` through `Assassin` for 640x480 and `Amazon2` through `Assassin2` for 800x600, plus `Bank Page2`, `Big Bank Page2`, `Transmogrify Box2`, `Hireling2`, `Monster2` and trade pages). Panels are authored at fixed pixel size per resolution; there is no scaling inside one resolution.
- V (same guide): the inventory grid cell defaults to 29 by 29 px, and the 800x600 example row for the player inventory gives the grid horizontally from x=419 to x=706 and vertically from y=315 to y=428 (screen pixels at 800x600; the row's column labels are shifted in the page text, so I read the numbers by position, which is U for the exact column mapping). The grid therefore starts right of the 400 px midline: V that the inventory sits in the RIGHT half of an 800x600 screen.
- V (Phrozen Keep thread t=67689, player reports): the inventory background picture cannot be made shorter than 432 px, one modder's 13x9 mod used a 378 px wide picture and went 58 px off screen at 640x480, and a 548 px tall picture overlaps the 800x600 border. So the standard panel height is 432 px (as reported by a modder, not from a spec) and 800x600 has a border frame that the 640x480 mode lacks.
- V (SlashGaming README): its free-resolution mod "automatically adjusts the positions of inventory and UI elements, using 800x600 as a base for positions". Confirms 800x600 is the design resolution of the panel layout, and that the community solution to larger windows is to move panels, not to stretch them.
- U (arithmetic from the above): a 320 px wide panel in the right half would span x=400 to x=720, which contains the grid right edge (706) with 14 px margin, so 320 x 432 is plausible for the inventory panel at 800x600, with the left panel set (character, stash, vendor) mirrored in the left half. The width 320 itself was NOT found on any page; treat 320 x 432 as unconfirmed. Exactly half of 800 by 432 of 600 is 50 percent by 72 percent of the screen (U).
- U: stash and cube sizes at 800x600 were not read as numbers; their rows exist in the guide, but the page text did not give the numbers for them.

Not measured, plainly:
- D2R panel proportions at 1080p: no page read gave them, and no measurement of the game window was made (owner rule for this run: no game, no lab host, no game archives). D2R panel size and its UI scaling at 1080p are U. The only V item for D2R is the Blizzard forum post already cited (V #15, player report: the HUD floats mid-screen on a very large display).
- The lab game window was not captured, so AC 2's second option (lab window via private display) was not used. A measurement card for the d2 SME or lab lane remains the way to close the 1080p and D2R half.
- No pixel was measured from any image; every number above is text read from a page.

### 13.4 Effect on earlier sections (opinion, for the owner)

- Section 10 row "Game panels fixed size, padded, not stretched": D2 classic part is now V (two fixed-size panel sets chosen by resolution, community mods move panels instead of scaling), D2R part is still U except the 19:9 playfield padding (V).
- Section 9 "Open" (is 320 x 432 worth copying as design size): still open. The evidence only supports 432 tall at 800x600 and "right half"; a worker should not hard-code 320 until it is measured.
- The section 11 card list is unchanged. No uiresp2..uiresp9 card was cut or proposed here; the owner decides after reading.
- Section 12 gaps: Apple HIG closed (V); PC Gamer closed (V); Game UI Database, Fandom, WSGF, GameSpot blocked, still open; Fextralife and Blizzard D2R notes read but empty for this question; panel proportions partly closed (D2 800x600 V, D2R and 1080p open).
