# Flutter four-ideas spike: inventory art grid, heatmap minimap, game feed, idle corner window (2026-12-10)

> status: spike result (card ideas4, TASK-56000). The owner chose Flutter for the app window ([flutter-decision-pack](flutter-decision-pack-2026-12-10.md)) but worries it boxes in the design ideas. This builds four of them in one throwaway Flutter app on the lab Mac mini, measures them against the pack's gates (250 MB RSS, 1.5 % idle CPU, effects budget) and says where Flutter fought back. Docs and experiments only; nothing here is a contract. Base: the flashy spike's Mac project (doc flutter-flashy-slice-2026-12-10.md, branch `agent/flashy`, not yet on main).

Tags: V = measured or seen in this run (how is said), S = from a source I read, U = not verified.

## Verdicts

| Idea | Verdict | Real-build effort | Where Flutter's model fought |
|---|---|---|---|
| 1. Inventory grid with game art, tooltips, rarity glow | works | 4 days | tooltip placement is hand-made (no anchored popover without Material); an always-on glow needs hand-made frame pacing |
| 2. Minimap, heatmap, layers, pan and zoom, 60 fps | works | 6 days | a painted map has no hit testing and no accessibility tree: every hover target needs a hand-made spatial index |
| 3. Live game feed embedded | works with caveats | 2.5 days | no widget for MJPEG (100 lines of parser); JPEG decode costs 33 % of a core at 30 fps and 800x600; ask the engine for a `w=` size parameter |
| 4. Idle mode: frameless, always on top, corner docked, all Spaces | works with caveats (macOS only) | 5 days (macOS 3, then 1 to 2 per other OS, Wayland may be blocked) | window chrome is outside Flutter: 140 lines of Swift per OS; drag and Spaces behaviour not exercised |

Lock-in verdict: no idea was blocked and the widget and layout model never prevented a layout (grid = `Stack` + `Positioned`, strip = `Row`, map and feed = `CustomPaint`). The friction sits at four edges: OS window behaviour (native code per OS), frame pacing (a running `Ticker` renders at every vsync), pixels you paint yourself (no picking, no semantics), and media the browser gave for free (`<img>` of an MJPEG stream). Those are costs, not walls, except Wayland-style window placement (U). Details in "Friction" below.

## Pictures

In-app screenshots (`RepaintBoundary.toImage` of the app's own render; nothing of the Mac desktop was captured). **Art:** the committed pictures use the fixture server's placeholder squares, not game art. The real game icons were read at runtime from the owner's own install on the worker host and shown only in a scratch screenshot that is not in the repo (see "Art source"): in it 11 of 12 items showed their real icon (staff, ring, sword, scrolls, tome, plate, spear, the Horadric Cube) and the fixture's "tar" fell back to its code text because the game has no such item (V, I looked at it).

| File | What |
|---|---|
| `data/ui-flutter-ideas/inventory-placeholder-tooltip.png` | Backpack 10x4 and stash 6x8, rare ring tooltip with a pulsing glow (placeholder art) |
| `data/ui-flutter-ideas/inventory-placeholder-unique-tooltip.png` | Same, unique tooltip |
| `data/ui-flutter-ideas/map-fixture-area.png` | The fixture's 48x32 area with a synthetic heat layer, coverage, trail, events, units |
| `data/ui-flutter-ideas/map-large-fit.png` | Generated 320x240-cell cave fitted to the window, every layer on |
| `data/ui-flutter-ideas/map-large-zoom.png` | Same, zoomed 5x on the hero: heat under coverage under the activity-coloured trail, kill and loot markers |
| `data/ui-flutter-ideas/feed-embedded.png` | The feed tab at 30 fps with its own counters (30 parts/s, 30 decoded/s, 2.7 MB/s) |
| `data/ui-flutter-ideas/idle-expanded.png`, `idle-collapsed.png` | The idle window, 440x356 and 440x56, as drawn by the app |

## What was built and how it is wired (V: all four run in the real window on the lab M4 mini)

`experiments/flutter-ideas/` (Flutter 3.50.3 SDK only, no pub package; about 1500 lines of Dart plus 140 of Swift and a 100-line Dart proxy; release app 18.7 MB). It reads the bot's loopback API as the web UI does; against the fixture server `tools/uishots serve` behind `tools/proxy.dart`, which adds what the fixture lacks in the real wire formats (SSE `/api/events`, MJPEG `/stream?fps=N`, art route).

1. **Inventory** (`lib/inventory.dart`): `GET /api/inventory` (backpack and stash, items with `x,y,w,h,code,quality,props`), icons from the bot's own art route `GET /watch/art/item-<art>.png` with `Image.network` (S: `internal/watch/artapi.go`, key grammar in `internal/art/store.go`; the web UI does exactly this in `internal/watch/web/inventory.js`). The item's `art` field names the icon (`artKey`); the fixture omits it, so the app asks a scratch helper that maps code to invfile through the game tables (the real bot sets `art`; the helper is a test shim, not an engine ask). Glow: blur layers per rarity (data table `glowStrength`), one shared clock. Native art is 28 px per cell; cells are drawn at 44 px with `FilterQuality.medium`.
2. **Minimap** (`lib/minimap.dart`): parses `/api/senses` (S: `internal/watch/senses.go`; map RLE, exits, waypoints, hero, units, trail, events, coverage, objective) and the heat block (`HeatBlock`, cells `[x,y,kills,dwell,damage]`, at most 3000 cells; U for a real bot, the fixture has no heat so a synthetic block in that shape is used). The ground is one 1-px-per-cell image drawn with one call; heat and coverage are recorded once into `ui.Picture`s and replayed; trail, events, units, waypoints, exits, shrines, objective and hero are drawn live. Pan by drag, zoom by wheel or pinch about the cursor, six layer toggles, heat mode cycles kills, time, damage (the web UI's three). The large area is generated in the same shapes at the caps the real data has: 900 trail points, 3000 heat cells, 60 units, 60 events.
3. **Feed** (`lib/feed.dart`): `GET /stream?fps=N` is a `multipart/x-mixed-replace` MJPEG stream (S: `internal/watch/video.go`, `?fps` 1 to 30). Flutter has no widget for it: `dart:io` `HttpClient`, a small part splitter (Content-Length framed, one growing buffer), the engine decodes each JPEG (`ImageDescriptor`, optionally at a target width), the newest frame wins (a frame that arrives while one decodes is dropped), `CustomPaint` draws it letterboxed. No engine change is needed.
4. **Idle mode** (`lib/idle.dart`, `macos/Runner/MainFlutterWindow.swift`, 16 lines of Dart in `lib/win.dart`): a method channel turns the one window into a frameless (`.borderless`), `.floating` window with `collectionBehavior` canJoinAllSpaces + stationary + fullScreenAuxiliary, docked to the bottom right (or left) of the screen's visible area, 440 px wide: a data strip (hero, level, area, XP/h, deaths, potions, gold, needs-you count from `/api/hero` and `/api/glance`, refreshed on the SSE `change`) and, expanded, the feed above it; expanding grows upward from the docked edge. Collapsed, no feed connection exists.

## Measurements (V; lab M4 mini, release build, Impeller Metal, display 100 Hz; `tools/measure.sh`: 23 s warm-up then 30 s sampled, `ps` for RSS and cputime)

The Mac is shared: other agents' game jobs kept its load average at 3 to 5 during every run, so CPU figures have a few points of noise and WindowServer (the compositor; `top` 5 s sample, blank = below the top 15 = about 0) is the least stable column. Frame lines are build plus raster per frame from the app's own `FrameTiming` callback.

| Scenario | RSS MB (gate 250) | CPU, % of one core | WindowServer % | Frames (p50 / p95 / over 16.7 ms) |
|---|---|---|---|---|
| Inventory, first build: a plain `Ticker` for the glow, nobody touching it | 133 | 28.0 | 43.6 | 101 fps, 1.7 / 2.1 ms / 0 |
| Inventory, same, rare tooltip hovered | 134 | 29.2 | 43.2 | 101 fps, 1.8 / 2.4 ms / 0 |
| Inventory with the pacer, no input for 5 s (glow asleep) | 134 | 0.03 | 0 | 0 frames |
| Inventory with the pacer, pointer active (glow 30 fps timer, 6 glowing cells and a tooltip) | 133 | 12.7 | 13.4 | 31 fps, 2.4 / 2.8 ms / 0 |
| Map, fixture area, asleep (10 s after the last input) | 132 | 0.00 | 0 | 0 frames |
| Map, fixture area, 15 fps idle motion | 133 | 6.3 | 6.4 | 16 fps, 2.4 / 3.0 ms / 0 |
| Map, large area fitted (everything in view), 15 fps idle motion | 128 | 16.5 | 11.1 | 16 fps, 9.1 / 9.9 ms / 0 |
| Map, large area, scripted pan and zoom, every layer, vsync | 126 | 38.3 | 45.2 | 101 fps, 2.7 to 3.5 / 4.0 to 4.8 ms, max 5.9, over 16.7 ms: 0 |
| Feed tab, 30 fps, 800x600 JPEG, 2.7 MB/s, full-size decode | 125 to 138 | 35.7 to 35.8 | 23.6 | 32 fps, 1.4 / 1.8 ms / 0 |
| Feed tab, 30 fps, frames parsed and copied but not decoded | 115 | 2.5 | 0 | (nothing drawn) |
| Feed tab, 10 fps | 116 | 13.9 | 8.8 | 12 fps, 1.6 / 2.0 ms / 0 |
| Idle window collapsed (strip only, SSE every 2 s, no feed) | 131 | 0.03 | 0 | 0 frames |
| Idle window expanded, feed 30 fps, decoded at full size | 129 | 40.0 (38.4 in an earlier run) | 36.6 | 30 fps |
| Idle window expanded, feed 30 fps, decoded at 440 px wide | 126 | 30.0 | 35.9 | 30 fps |
| Idle window expanded, feed 10 fps | 117 to 122 | 13.1 to 13.2 | 7.6 to 7.8 | 10 fps |
| Idle window expanded, feed 5 fps | 117 | 6.4 | 3.8 | 5 fps |

Reading it:
- **Memory is a non-issue.** 115 to 138 MB in every scenario, against the 250 MB gate, with a 56 px strip or a 20 MB bundle. The 8 h growth is unmeasured (U).
- **At rest the gates hold.** Collapsed idle window, asleep map, asleep inventory: 0.00 to 0.03 % against the 1.5 % gate, and no frames at all (V). Pausing is what makes this true; see the Ticker finding below.
- **Map drawing holds 60 fps but is not cheap.** With 3000 heat cells, 900 trail segments and 60 units on a 77 k-cell area the scripted pan and zoom (camera mostly zoomed in) never exceeded 6 ms (p99 about 5) and ran at the display's 100 fps; the worst case is the fitted view with everything on screen, 9 to 10 ms per frame (p50 to p95), still inside 16.7 ms but with less room. The CPU at vsync (38 %) is the price of re-drawing the trail and units every frame; at 15 fps for ambient pulses it is 6 % (fixture) to 16 % (large). A real build would cache the trail in a picture and cull by view.
- **The feed is the one expensive thing: JPEG decode, not Flutter.** Parsing and copying 2.7 MB/s costs 2.5 %; the engine's decode and upload cost about 33 points at 30 fps and 800x600. Decoding at the display width saves about a quarter (40 to 30 %); the rest scales with fps (30 fps 36 to 40 %, 10 fps 13 %, 5 fps 6 %). An idle-mode feed at 5 to 10 fps is affordable; at 30 fps it breaks the "idle is cheap" idea on this machine.
- **The pointer-active glow is over the pack's "3 % with the glow on one rare cell" gate** (12.7 % for six cells and a tooltip at 30 fps), as the flashy spike also found. It sleeps after 5 s without input, so at rest it is 0.03 %.

## Friction (the lock-in question, case by case)

1. **A `Ticker` is a vsync loop and a frame is never free.** An always-running glow ticker held the app at 101 fps and 28 % of a core although only 30 fps of changes existed, because every ticker callback schedules a frame and the engine composites it even when no pixel changed (V, the first inventory row). The fix is architectural: `lib/pacer.dart` (82 lines) runs a vsync ticker only for 1.5 s after a drag or zoom, a plain `Timer` at a low rate otherwise, and nothing when the app is not in front or after N seconds without input; it took the inventory from 28 % to 0.03 %. Every animated widget in the real app must go through such a pacer; a design with an ambient animation that never sleeps costs 5 to 30 % of a core (S flashy: 19 % for a 30 fps glow). A browser did this per element for free. This is the main reason "flashy" and "idle-cheap" need a rule, not a missing feature.
2. **Pixels you paint have no picking and no semantics.** The minimap draws 4000 marks with one `CustomPainter`; hovering a kill marker for a tooltip, selecting a unit or giving a screen reader the legend needs a hand-made spatial index and `Semantics` nodes. The web UI's canvas has the same gap, so this is parity, but the grid (real widgets) is accessible by default and the map is not. Not built here (U); I count it in the 6 days.
3. **No native view for MJPEG.** `Image.network` cannot read `multipart/x-mixed-replace` (a browser `<img>` can). 100 lines of Dart, and a decode cost the browser hides in its own thread: here it showed up as 33 % of a core. The engine can make this cheaper with one parameter: a `?w=` (scaled JPEG) on `/stream` next to `?fps=`, which would cut bytes and decode in proportion; palfeed (`/stream.pfeed`, lossless) needs a binary decoder written in Dart and was not tried (U).
4. **A native crash from a Dart API misuse.** Disposing the `ImageDescriptor` before its async decode finished segfaulted the release app inside the engine (`SkData::size()` on null, V from the crash report): no Dart exception to catch. Fixed by disposing after `getNextFrame`. A reminder that engine-level APIs in Flutter fail like C++, and that release builds print Dart errors nowhere unless `FlutterError.onError` is wired to stdout (the first map paint threw silently and I lost 20 minutes to a blank screen; main.dart now logs).
5. **Window chrome is not in Flutter at all.** Everything in idea 4 that is not drawing is Swift: styleMask, level, collectionBehavior, docking maths, persisted position, `canBecomeKey` for a borderless window (without it the window cannot take input), a `performDrag` hook for a dragless window. The Dart side is 16 lines. For Windows and Linux the same mode is separate native code (U): the `window_manager` package covers frameless, always-on-top, drag and position on all three desktop OSes (S: its README, not tried here, and a new pub dependency under the pack's allow-list rule); "visible on every virtual desktop" is a macOS flag, a COM call on Windows and not available to a normal Wayland client (U). Also a second simultaneous window (main plus corner) is not a thing in this embedder; I morphed the one window instead and it works because the state lives in Dart (U for the multi-window API of 3.50).
6. **Layout surprises, none blocking.** At the first frame the window content is 0x0 and grows 0.3 s later (the window is resized after launch), so a fit-to-window computed in the first `LayoutBuilder` gave scale 0 and a blank map until it was recomputed on size change (V). Positioned tooltips are computed by hand (no screen-edge flip; a real build uses `OverlayPortal` and a follower). A `Wrap` inside a `Column` is centred by default. These are Flutter's ordinary rough edges; the widget tree expressed every layout asked for.
7. **Fonts and text.** Not used (system font only); the web UI's typographic details (tabular numerals, the Cinzel title) cost nothing extra in the flashy spike (S) but were not rebuilt here.

## What the engine must add (nothing blocks; each is a wish)

- Nothing for the inventory, the map or the feed to work today (V against the fixture; S against the real routes).
- `/api/glance` or `/api/hero` carry no death count and no potion count, only `health.supplies.word` ("stocked"); the idle strip shows `deaths n/a` (U where a real number would come from; `events` of kind `death` on `/api/senses` exist per area, not as a total).
- XP/h is `null` in `/api/hero` of the fixture and a number in `/api/glance` `progress.xpPerHour`; the strip reads the latter.
- `?w=` on `/stream` (above), and the access token: the spike sends none (U how the real `/stream` is authorised for a native client; the pack plans a bearer token from the environment).
- The `art` field is set by the real bot on items (S: `inventory.js` reads `it.art`); this spike's `/ideas/invfile` shim is not an ask.

## Art source and what is not in the repo

Done: the app asks the bot's art route. For this spike the route was served by a scratch Go program (not committed, deleted from the worktree before the commit) that opens `internal/art` on the owner's own game install on the worker host and mounts the repo's `watch.ArtAPI`; the decoded PNGs were cached in a scratch directory on the worker host outside the repo, reached from the Mac app through an ssh loopback tunnel, and torn down at the end. A native client gets art the same way the web UI does: HTTP from the bot, decoded at runtime from the user's install; there is no art in the web assets (S: `grep` of `internal/watch/web` shows only `/watch/art/<key>.png` URLs). No Blizzard art is committed or shipped: the pictures above show placeholder squares from the fixture server; the real-art screenshot stayed in scratch.

## Not done, not verified

- Dragging the idle window (`performDrag` from a Dart pan) and snapping to a corner on release: no synthetic mouse is available without accessibility permission on the shared Mac (U). Position persistence was tested by moving the window programmatically (`setFrameOrigin` posts the same move notification a drag does) and relaunching: it came back at the saved place; switching the dock corner re-anchors (V, `IDLE_MOVE`, `IDLE_DOCK`).
- "Joins all Spaces": the flag is set and read back (`collectionBehavior` 273, `onActiveSpace` true, V), but I did not switch Spaces on the shared console (U for the visible behaviour).
- Retina (2x doubles decode and raster cost), Windows, Linux, VoiceOver, an 8 h run, a real bot's `/api/senses` heat block: U.
- Pixel perfection of the inventory against the web page: not compared.

## Reproduce

```
# Mac (lab mini through the lab ssh alias; SDK, build and fixture live under ~/maclab/flutterspike on the Mac)
experiments/flutter-ideas/tools/mac.sh sync && tools/mac.sh frames DIR_OF_JPEGS && tools/mac.sh build
# on the Mac: uishots serve -addr 127.0.0.1:18961 ; dart run tools/proxy.dart 18962   (env UP, FRAMES, ART_UP)
tools/run.sh NAME SECS START=inventory|map|map-large|feed|idle|idle-expanded [HOVER=rin] [SHOT_OUT=PATH SHOT_AFTER=5] [ZOOM_HERO=5] [AUTO=1]
tools/measure.sh none inv inv-active map map-active map-large-active map-large-auto feed30 feed30-nodecode feed10 idle-col idle-exp30 idle-exp10 idle-exp5
```
The feed frames are 90 synthetic 800x600 JPEGs (95 KB each, a lit floor with moving discs); any dozen JPEGs do. Left on the Mac: `~/maclab/flutterspike/ideas` (build and `run/` output; `rm -rf` when finished); my fixture server, proxies and tunnel were stopped by pid.
