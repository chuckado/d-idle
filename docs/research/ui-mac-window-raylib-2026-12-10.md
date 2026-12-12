# Raylib in a real Mac window: measured on the lab Mac (2026-12-10)

> status: one-day spike for the owner's side-by-side (card TASK-54703, branch agent/raylibmac). The owner has chosen Flutter ([flutter-decision-pack-2026-12-10.md](flutter-decision-pack-2026-12-10.md)); this measures Raylib with the same acceptance as [Slint](ui-mac-window-slint-2026-12-10.md) and [Flutter](ui-mac-window-flutter-2026-12-10.md) (re-run numbers: [ui-mac-window-rerun-2026-12-10.md](ui-mac-window-rerun-2026-12-10.md)). It does not block the Flutter work. Code: `experiments/raylib-mac/` (C, not in the Go module). Pictures and raw lines: `data/ui-mac-raylib/`. Tags: V = measured here with the command shown, U = not measured or inferred.

## What was built and run (V)

- **C raylib 5.5**, built from the release source tarball under `~/maclab/raylibspike` on the lab M4 mini (arm64, macOS 27.0.1, Apple clang 21): `make -C src PLATFORM=PLATFORM_DESKTOP`, a few seconds, no cmake, no Homebrew, nothing system-wide. The app is one file (`main.c`, 644 counted lines) plus one fragment shader, linked statically (`libraylib.a` 2.4 MB; GLFW is bundled in it) against system frameworks only (Cocoa, IOKit, OpenGL, CoreVideo). **Go bindings (raylib-go) were not used**: they need cgo and add a Go-to-C call per draw call; for this spike C was tested directly. Toolchain cost: Xcode command line tools only (already on the Mac); a Linux build needs X11 and GL dev headers (present).
- Same fixture and API path as the other two spikes: the real `internal/watch` handlers through `tools/uishots serve` (GETs only), `sse_front.py` for `GET /api/events`, hero from `/api/hero`, 140 vault items from `/api/vault` (two pages of 100) cycled to 2000 cells, a thread that follows the SSE `change` events, re-reads the hero and wakes the UI loop. Hand-rolled socket client and JSON scan (raylib has no networking and no JSON; the toolbox is libc). Window 1280x800, display 1920x1080 at backing scale 1.0, 100 Hz, console unlocked (V `IOConsoleLocked` false). Lab soaks were running on the Mac (load 1.5 to 3.4).
- Views: **Live** (hero, life/mana/xp bars, stat tiles, **quest strip**, orders from the API queue, Now and Activity panels), **Vault** (chips, buttons, virtualised grid of 2000 cells, wheel scroll, scrollbar thumb, hover tooltip after 400 ms with a pulsing halo in the rarity colour). **Not built:** the Quests board (the Flutter spike has it, 366 lines; the tab shows a placeholder), icons are plain geometric stand-ins (rings, diamonds, triangles) instead of the vector icon set, no resize handling, no click actions.
- Text: raylib's own font path, **Fira Sans Regular and SemiBold, Cinzel Bold** (the Slint spike's set; the fonts are fetched by `fonts.sh`, not committed). `LoadFontEx` rasterises with stb_truetype into an atlas per face and size (21 atlases at startup), bilinear sampling, no hinting, no subpixel positioning of glyph bitmaps beyond integer snapping. Raylib sizes a font by ascent plus descent, not by em, so all sizes are multiplied by 1.17 to match the other spikes.
- Panels, bars, tiles, buttons, cells and the tooltip are **one fragment shader** (`panel.fs`, 33 lines): rounded-box signed distance, vertical gradient, border ring, drop shadow, animated halo.

## Measured on the Mac (V unless marked)

| Item | Raylib | Slint (software / FemtoVG) | Flutter (Metal) | How |
|---|---|---|---|---|
| First paint, `main` to first present | **193 to 215 ms** (6 cold runs); 318 ms once from the `.app`; of it 125 to 146 ms is font atlas generation and shader load | 116 to 143 ms / 292 to 327 (window on screen) | 19 to 27 ms `main` to first frame, 193 to 234 ms exec to first frame | `measure_mac.sh paint`; app's own `FIRSTPAINT` line |
| Steady RSS, live view, 60 s, API + SSE | **99.5 to 100 MB flat** from the first second | 114 MB flat / 114.5 | 142 to 146 MB then 120 to 126 | `ps -o rss` from inside the app, `data/ui-mac-raylib/idle.txt` |
| RSS after the 5 s scroll | 100.1 to 100.5 MB | 120 / 136 to 146 | 145 to 151 | same |
| Idle CPU, event-waiting loop, SSE change every 2 s | **1.5 %** of one core (0.95 CPU-s over 62 s: one full redraw per SSE event, 34 frames) | 0.13 to 0.20 % / 0.14 % | 0.00 % offline, 1.0 % with the 2 s re-fetch | `getrusage` in the app |
| Idle CPU, plain raylib loop (continuous, vsync) | **32 % of one core**, 57 fps (9.6 CPU-s over 30 s), 100.2 MB | not applicable | not applicable | `--cont`; this is what a stock raylib main loop does |
| Paced scroll, first version (one draw call and uniform set per shape) | frame interval p50 **44.1 to 44.7 ms**, p95 49.5 to 49.7, 108 to 111 frames in 5 s, all over 16.7 ms; CPU in the frame about 44 ms | | | `scroll-first-version.txt` |
| Paced scroll, after batching the cell backgrounds (one draw call, border colour in the vertex tint) | interval **p50 13.2 ms, p95 14.3 to 14.5, max 15.4**, 376 to 377 frames in 5 s (75 fps; CPU-bound, the display is 100 Hz), **0 frames over 16.7 ms**, CPU per frame p50 12.7 ms | software: no interval hook; FemtoVG 9.9 / 13.4 | 10.0 / 13.2 | `measure_mac.sh scroll`, 3 runs, `scroll-batched.txt` |
| Bundle | `d.idle-ui.app` **1.96 MB on disk, 0.84 MB zipped**; binary 0.96 MB arm64; 8 files, **0 symlinks**; links only system frameworks (no embedded dylib) | 17.0 MB, 8.3 MB zipped | 20 MB, 8.6 MB tar.gz, 6 symlinks (the extractor refuses them) | `du -sk`, `ditto -c -k`, `find -type l` |
| Signing | `codesign --force --sign - --options runtime`, then `codesign --verify --deep --strict --verbose=2`: "valid on disk", "satisfies its Designated Requirement", `flags=0x10002(adhoc,runtime)`. Runs from `open -n -W` and by exec of the inner binary. Developer ID and notarization not tried (no identity, U) | same | ad hoc, no hardened runtime | `make_app.sh` |
| GL version on this Mac | **OpenGL 4.1 Metal - 91.7, vendor Apple, renderer Apple M4** (core profile; macOS translates GL to Metal) | Metal / OpenGL | Metal (Impeller) | `glGetString`, first lines of `data/ui-mac-raylib/scroll-batched.txt` |

Reading it: Raylib is the smallest (bundle 1.96 MB, RSS 100 MB) and starts in the same 200 ms class as Flutter. The stock main loop is expensive for an app that is idle for 8 hours (32 % of a core at 57 fps) and needs the event-waiting mode and a hand-written wake-up from the SSE thread (about 15 lines) to get to 1.5 %; Slint and Flutter are at 0.1 to 1 % without being asked.

### What the scroll numbers mean

The first version drew each cell with its own shader call (set about 14 uniforms, flush, draw) and measured about 0.3 ms per shape through Apple's OpenGL, 44 ms per frame for roughly 150 shapes. Only after moving the cell backgrounds into one batched call (a `tint` uniform that takes the border colour from the vertex colour, `cells_background` in `main.c`) did it reach 13 ms. The 20 remaining header shapes still cost about 6 to 7 ms of that. So the budget is met (0 frames over 16.7 ms, p95 14.4 ms) but only because the author knows to batch; there is no retained scene, layout cache or damage tracking, and every redraw re-issues every draw call (the idle redraw above costs about 27 ms of CPU for the Live view). A real UI would need a render-texture cache for static chrome or an instanced shape renderer. That is the effort, not the measurement.

## Pixel difference, Mac vs Linux (V)

Linux = the same C source on x86-64, Mesa llvmpipe (OpenGL 4.6 core software) under a private Xvfb through `tools/guirun.sh`; Mac = Apple GPU. Both captured with raylib's own `LoadImageFromScreen` + `ExportImage` from the real window's framebuffer (so no title bar, no compositor, no colour management; U whether the compositor changes pixels). Same fixture data, fixed halo phase (`--shot`), hover at (450,470). `experiments/slint-mac/pngdiff.py` and `experiments/raylib-mac/cropdiff.py`; `data/ui-mac-raylib/crops.txt`.

| View | size | pixels differing | by more than 2 levels | max delta |
|---|---|---|---|---|
| Live | 1280x800 | 7.41 % | 0.0001 % (1 px) | 3 |
| Vault + tooltip + halo | 1280x800 | 6.02 % | 0.0006 % (6 px) | 3 |
| Live, offscreen 2x (render texture, scale 2) | 2560x1600 | 6.87 % | 0.0000 % (1 px) | 3 |
| Vault + tooltip, offscreen 2x | 2560x1600 | 5.56 % | 0.0000 % (1 px) | 3 |

| Crop (Live 1x unless noted) | differing | over 2 levels | max delta |
|---|---|---|---|
| Text: activity list (402x345) | 8.29 % | 0 | 2 |
| Text: hero name, Cinzel 30 (300x70) | 9.35 % | 0 | 2 |
| Text: vault cell names, one row (1212x24, Vault) | 11.39 % | 0 | 2 |
| Gradient: Den of Evil box (734x65) | 54.79 % | 0.002 % | 3 |
| Gradient: top bar (1280x58) | 6.70 % | 0 | 2 |
| Gradient: life bar | 5.51 % | 0 | 1 |
| Halo around the tooltip (330x290, Vault) | 17.37 % | 0 | 2 |
| Text, 2x (804x690) / gradient box, 2x | 5.85 % / 57.46 % | 0 / 0 | 2 / 2 |

Findings: the text is rasterised by stb_truetype on the CPU, so glyph bitmaps are identical on both OSes; the differences of at most 2 levels come from the GPU's bilinear sampling and float rounding in the shader (the wide soft gradients show the most pixels differing at all, at 1 to 3 levels). That is far tighter than Flutter's Metal-versus-CPU gap (57 to 69 % differing, 10 to 14 % over 2 levels) and looser than Slint's software renderer (0 to 0.002 %). A pixel test with a tolerance of 3 levels would pass across these two machines (U: not tried against a Linux GPU or Mesa on real hardware). The picture is `data/ui-mac-raylib/raylib-live-macwindow.png` (palette-reduced to 256 colours for the size guard; the numbers use the lossless captures), difference at x80 gain in `raylib-live-diff-x80.png`.

## Retina and HiDPI (U for a real panel, V offscreen)

The lab display is 1x, so a real 2x window is not measured (same blocker as the other spikes). The code uses `FLAG_WINDOW_HIGHDPI` and loads fonts at `size * GetWindowScaleDPI()`, drawing in logical 1280x800 units; on this display `dpi=1.0`, render size 1280x800 (V). What was checked: an offscreen render texture of 2560x1600 with a 2x model scale and 2x font atlases renders sharply on both OSes (`raylib-vault-mac2x-topleft-crop.png`) and matches between them as in the table. In raylib 5.5 on macOS the HighDPI path is reported to be fiddly (S, from memory of the project's issue history, not checked here) (logical versus framebuffer coordinates in `GetMousePosition`, `rlViewport`, scissor): this spike scales the scissor by hand and never ran it on a real 2x display (U).

## The glow effect and its cost (V on the Mac; GPU is a coarse figure)

The "flashy" test: on the hovered cell and the tooltip the same fragment shader draws a halo in the rarity colour with a `sin(time)` pulse (soft exponential falloff, faded to zero at the quad edge). Both halo and tooltip are real fragment-shader work, compiled by Apple's GL to Metal at startup (shader load is inside the 125 to 146 ms above). Effects are gated: the clock and the continuous loop run only while the window is focused and a cell is hovered; otherwise the loop goes back to event waiting. GPU figure: `ioreg` "Device Utilization %" of the Apple accelerator, once per second for 20 s (no root, no powermetrics); it is shared with the lab soaks and WindowServer, so values below about 20 % are noise (the static baseline read 1.5, 6.3, 9.1 in three runs). CPU is `getrusage` of the app. `data/ui-mac-raylib/glow.txt`.

| Case (Vault view, 20 s) | CPU of one core | GPU utilisation | frames |
|---|---|---|---|
| Static, no hover, event waiting | 1.5 % (SSE redraws) | 9 % (baseline noise) | 16 |
| Hover, halo animating, focused, vsync loop | **32 %** (6.5 CPU-s / 20 s) | **90 %** | 1297 (65 fps) |
| Same, halo capped with `SetTargetFPS(30)` | 36 % (raylib's frame limiter spins) | 49 % | 486 |
| Hover, effects off (tooltip only, still frame) | 2.1 % | 21 % (tail of the previous run, noise) | 33 |
| Hover, effects on, window unfocused (Finder activated 4 s in) | about 1 % after the pause (0.05 CPU-s per 4 s, SSE wake-ups only) | 17 % at the start, noise | 267, nearly all before the pause |

So the effect works and pauses when unfocused (the budget rule of the decision pack), but a pulsing halo on one cell costs a third of a core and most of the GPU while it runs, because the whole 1280x800 scene is redrawn every frame (immediate mode, about 100 draw calls) and the 30 fps cap does not save CPU since raylib's `SetTargetFPS` busy-waits. The decision pack's gate (at most 3 % of one core with the glow on one rare cell) is **not met** by this implementation; it would take a cached background render texture and drawing only the changed rectangle (U, not built). Occlusion is not detected (only focus).

## Amount of code (V, `count_widgets.sh`; non-blank, non-comment lines)

| What | Raylib (C) | Slint | Flutter |
|---|---|---|---|
| Whole UI: Live + Vault + theme/widgets (no Quests board) | views 150 + tokens 6 + state 22 + text 20 + panel 37 + shader 33 = about 270; with the grid 55 and tooltip 27: **about 350** | 1019 `.slint` (all views but quests) | about 2100 (`live`, `vault`, `widgets/*` incl. 475 lines of icons, `tokens`, `data`) |
| Grid (virtualised rows, hit test, scroll clamp, thumb) | 55 (and no scroll physics: wheel steps of 60 px) | part of `vault.slint` (236) | part of `vault.dart` (433) |
| Tooltip | 27 | part of the above | part of the above |
| API client, SSE, JSON scan | 147 (sockets, HTTP/1.0 reader, key scanner, SSE reader thread, wake-up) | `api.rs` 65 (serde_json, std) | `api.dart` 51 |
| Run harness (flags, timers, bench, RSS) | 156 | `main.rs` + `window.rs` 570 | `bench.dart` + `main.dart` 396 |
| Text input | **0 built**; raylib has none (raygui has a basic box, not used); IME, selection and clipboard would be written by hand | built in | built in |
| Layout | **none**: every coordinate is a literal read off the Flutter screenshot; a resize, a different font or a longer string means editing numbers | flexbox-like | widgets |

The raylib count is smaller because it omits the Quests board and the icon set, has no layout engine and no widget state, and hard-codes positions; it is not a like-for-like saving (the 55 + 27 widget lines also stand on 37 + 33 lines of shape rendering the other two get free). What is not counted: the batching rewrite (about 40 lines, in the grid number) and the two hand-tuned fixes in the text path (the 1.17 size factor, integer snapping).

## Accessibility, platform notes

- **Accessibility: none.** Raylib draws pixels into a GL window; there is no accessibility tree, no VoiceOver, no keyboard focus model, no text selection, no IME (V by inspection of the library; nothing was tried with a screen reader). The browser dashboard would stay the only accessible UI.
- **OpenGL deprecation:** macOS deprecated OpenGL in 2018 and ships it as a translation to Metal (here 4.1 Metal - 91.7). It works on macOS 27 on this Mac, but raylib 5.5 has no Metal backend; the risk is a future macOS dropping it (U, no announced date known here), and Apple's GL is capped at 4.1 (no compute, no newer shader features). Mitigation would be the raylib Metal work or sokol-style rewrites, i.e. owning a backend.
- **Window behaviour not tested:** close button, Cmd-Q, native menu, drag resize, full screen, multiple displays (U; raylib uses GLFW's NSWindow, so the basics exist but the app has no Mac menu bar items of its own).

## Verdict on effort (opinion on the facts above)

Raylib draws the same UI and is the lightest of the three (2 MB bundle, 100 MB RSS, 200 ms to first paint, text rasterised identically on both OSes, one 0.9 MB binary and no extractor change), but **every property the other two toolkits provide has to be written**: layout, icon set, scroll physics, text input, accessibility, damage tracking and idle-power behaviour; and the scroll budget was only met after a batching rewrite. For a UI that must stay mostly idle for 8 hours, look flashy and be maintainable by agents, the work moves from "describe the screen" (Flutter, Slint) to "build a small UI toolkit on top of GL". That fits a fixed-layout dashboard, not the owner's stated direction; the Flutter decision stands (the effects gate in particular is met by neither of the two other approaches without extra work, but Flutter at least has a retained scene).

## Not done (U)

Real 2x window; a Quests board; a compositor-level screenshot (none needed for these numbers); close, Cmd-Q and resize on the real window; powermetrics-level GPU; an 8 h run; a damage-rect or cached-background version of the glow; raylib-go; Developer ID and notarization; Windows.

## Left behind and cleaned (V)

On the Mac: `~/maclab/raylibspike` (150 MB: the raylib 5.5 tarball and source, builds, bundle, fixture binary), remove with `rm -rf ~/maclab/raylibspike`. The fixture server, SSE front and every app run were started by the scripts in the foreground and stopped (`pgrep` on the two ports, `didle-raylib`, `measure_mac` is empty; one `uishots` on another port belongs to another agent and was not touched). Linux scratch: `~/lab-scratch/raylibspike`; the private Xvfb displays were started and reaped by `guirun.sh`.

## Reproduce

Mac: unpack raylib 5.5, `make -C src PLATFORM=PLATFORM_DESKTOP`; in `experiments/raylib-mac` run `fonts.sh` (needs fontTools), `RAYLIB=<dir> ./build.sh`, `./make_app.sh OUT`. Servers: `uishots serve -addr 127.0.0.1:28961` and `sse_front.py --listen 127.0.0.1:28962 --upstream 127.0.0.1:28961` (from `experiments/slint-mac`); then `./didle-raylib --api 127.0.0.1:28962 [--view live|vault] [--hover 450,470] [--shot out.png] [--offscreen 2] [--bench scroll] [--idle 60] [--cont] [--no-effects] [--glow-fps 30]`. `measure_mac.sh paint|idle|scroll|glow` runs the whole set on the Mac. Linux render: `tools/guirun.sh --size 1280x800 -- ./didle-raylib ...` in the app folder.
