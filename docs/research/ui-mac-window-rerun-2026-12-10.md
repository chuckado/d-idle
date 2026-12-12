# Slint vs Flutter in a real Mac window, re-run with the console unlocked (2026-12-10)

> status: measurement (card macrerun, branch agent/macrerun). Re-runs what the locked console blocked in [ui-mac-window-slint-2026-12-10.md](ui-mac-window-slint-2026-12-10.md), [ui-mac-window-flutter-2026-12-10.md](ui-mac-window-flutter-2026-12-10.md) and the owner-steps list of [ui-fair-pixel-compare-2026-12-10.md](ui-fair-pixel-compare-2026-12-10.md). Tags: V = measured here (command in `data/ui-mac-rerun/results.txt`), U = not measured. Code: small additions in `experiments/slint-mac/src/window.rs`, `experiments/flutter-mac/{lib,macos}`, picture script `experiments/macrerun/pics.py`. Data: `data/ui-mac-rerun/`.

## Setup (V)

Lab M4 mini only, over ssh, nothing on the owner's MacBook, no desktop screenshots. Console session unlocked (`IOConsoleLocked` No, no `CGSSessionScreenIsLocked`), display awake, 1920x1080 **at 1x** (backing scale 1.0, 100 Hz). Release builds, arm64, same fixture API as the first spikes (`uishots serve` plus the SSE front, GETs only). The lab soaks were running on the Mac (load 2 to 3 of 10 cores), so latencies are slightly pessimistic. Flutter 3.50.3 Impeller on Metal; Slint 1.19.1 software renderer (the default) and FemtoVG (OpenGL), both in the real winit window.

## Result table (V unless marked)

| | Slint software | Slint FemtoVG | Flutter (Metal) |
|---|---|---|---|
| Paced scroll, frame interval p50 / p95 (5 s, 2000 cells) | not observable (see below); Slint's own counter says 100 fps, one repaint per vsync | 9.9 / 13.4 ms (run B: 9.9 / 13.7) | 10.0 / 13.2 ms (3 runs: 13.2 to 13.6) |
| Render cost per scrolled frame | p50 4.4 to 4.5, p95 4.5 to 4.6 ms (`take_snapshot` per frame, includes the copy out) | p50 3.5 to 3.8, p95 5.3 to 5.6 ms (same method) | build+raster p50 4.7 to 4.9, p95 7.3 to 7.4 ms; 0 to 2 frames over 16.7 ms in 3 runs |
| RSS, live view, 60 s, API+SSE | 114.1 MB flat from 10 s | 114.5 MB flat | 142 to 146 MB for 35 s, then 120 to 126 MB (a collection) |
| RSS after scroll | 120 MB (137 MB after the resize steps) | 136 to 146 MB, 140 to 153 MB at idle end | 145 to 151 MB |
| First paint | first redraw 116 to 143 ms after `main`; window on screen 142 to 168 ms after spawn | window on screen 292 to 327 ms | `main` to first frame 19 to 27 ms; exec to first frame 193 to 234 ms (median 223) |
| Idle CPU | 0.13 to 0.20 % (10 s) | 0.14 % | 0.00 % offline, 1.0 % with a 2 s SSE re-fetch |
| Window pixels vs Linux offscreen, % differing / over 2 levels | Live 0 / 0; Vault+tooltip 0.002 / 0 | Live 69.1 / 5.6; Vault 65.1 / 8.4 | Live 69.0 / 14.1; Vault+tooltip 57.6 / 10.2; Quests 63.3 / 12.0 |
| Real 2x (Retina) | not measured (no HiDPI display, see below) | not measured | not measured |

Reading it: the two toolkits tie on pacing (the display is 100 Hz and both hold it; p95 13 ms is the same jitter in both, probably the compositor). Slint software is the cheapest in memory and startup and is bit-exact across OSes. Flutter costs about 25 to 30 MB more and starts about 100 ms later at the first visible frame; neither matters for this UI. The GPU paths (FemtoVG, Impeller) draw edges and text differently from the CPU golden, so "identical across OSes" holds only for Slint's software renderer.

## What was measured how

- **Paced scroll.** The first spikes got one paint because the console was locked. Now frames are paced by the display. Slint on macOS paints from a `CADisplayLink` that calls `draw()` directly, so the winit `RedrawRequested` hook of the first harness only ever sees the first frame; frame intervals come from `Window::set_rendering_notifier` (`AfterRendering`), which the software renderer refuses (`Unsupported`, V). So Slint software has no per-frame interval, only the 100 fps counter (`SLINT_DEBUG_PERFORMANCE=refresh_lazy,console`) and the snapshot cost; FemtoVG has both. Flutter's interval is raster finish to raster finish from `FrameTiming` (wall clock, the same quantity as the notifier), plus build and raster time. The first-spike Flutter table used cost only; the cost numbers did not change (p50 4.0 to 4.6 then, 4.7 to 4.9 now under more load).
- **RSS.** `ps -o rss` every 5 s for 60 s after start, live view with the SSE feed (`--quit-ms 62000` for Slint, `BENCH=live BENCH_IDLE=1` for Flutter).
- **First paint.** Slint: `wintool launch` x5 per renderer (window server's view and the app's own first redraw). Flutter: `measure.py`, 5 cold starts.
- **Screenshots.** Screen Recording is not granted to the ssh chain (`CGPreflightScreenCaptureAccess` false, `screencapture -l` fails, V). I did not touch that setting. So every picture is the toolkit's own frame of the real window (Slint `take_snapshot`, Flutter `RepaintBoundary.toImage`): content only, no chrome, no compositor and no colour management (U whether the compositor changes pixels; unchanged conclusion from the uifair doc, step 6 stays open).
- **Pixel comparison** on lossless originals, `pngdiff.py` / `pixdiff.py`; pictures in `data/ui-mac-rerun/pics/` are palette-reduced (the numbers are not). Slint Quests was not compared (no lossless Linux reference kept; Live and Vault were). Flutter compared with the offline fixture (same data as the Linux golden) with the tooltip on the same cell (`cell-<tooltipIndex>`).

## Window vs offscreen, and why Flutter is 60 percent (V)

| Flutter view | window (Metal) vs Linux CPU golden | window (Metal) vs Mac CPU golden | Mac CPU golden vs Linux CPU golden |
|---|---|---|---|
| Live | 69.0 / 14.1 % | 68.3 / 12.7 % | 3.1 / 2.8 % |
| Vault+tooltip | 57.6 / 10.2 % | 56.7 / 8.5 % | 3.8 / 3.4 % |
| Quests | 63.3 / 12.0 % | 62.6 / 10.7 % | 3.0 / 2.7 % |

The third column reproduces the uifair numbers (3 to 4 %). The first two columns are equal, so the large figure is the **Metal GPU path against the CPU path, not Mac against Linux**: the same Mac gives 57 to 68 % against its own CPU render. It sits at shape and glyph edges and shadows (`pics/flutter-live-diff.png`: red outlines of every card, bar and glyph; flat fills and gradients are clean), max channel delta about 100 on the Mac pair, over 10 levels about 3 to 5 % of pixels. The picture looks the same to the eye. What this means for a golden-based test: a Flutter golden test is only meaningful on one rasteriser; a window screenshot test needs its own goldens from the GPU path, and a Linux GPU would be needed to say whether Linux GPU matches Mac GPU (U, not tried). Slint's software window is pixel-equal to the offscreen render; its FemtoVG path differs from the software render by 65 to 69 % (the bake-off figure again), so choose the software renderer if cross-OS identity matters.

## Retina 2x (U)

No 2x display. Checked the Mac for a virtual-display tool (BetterDisplay, DeskPad, displayplacer, `brew list --cask`): none installed, and I did not install one or touch display settings. Creating a virtual display through the private CoreGraphics API from a helper would be a new tool on the owner's machine, so not done. What exists, all offscreen or an override and not a Retina measurement: Slint headless 2x render equal to Linux (first spike); Flutter 2x golden differs 1.8 to 2.3 % (uifair); Slint in the window with `SLINT_SCALE_FACTOR=2` gets clamped to 1920x928 on this 1x display, FemtoVG scroll interval there p50 10.1 / p95 12.6 ms, RSS 149 MB (software at scale 2 was not paced, no interval available). Unmeasured: real HiDPI window, scale-change when dragging between displays.

## Interactivity on the real window (V, via the toolkits' own hooks)

| Check | Slint | Flutter |
|---|---|---|
| Hover tooltip on the Vault grid | pointer event dispatched into the window, tooltip drawn (`pics/slint-vault-macwindow.png`) | synthetic pointer into the tooltip cell, tooltip drawn 400 ms later (`pics/flutter-vault-macwindow.png`) |
| Resize | `Window::set_size` 1000x640, 1600x900, 1280x800: window reports exactly that, layout reflows, repaint within 600 ms (`pics/slint-resize-1000x640.png`) | `NSWindow.setContentSize` to the same three sizes: Flutter metrics follow, layout reflows (`pics/flutter-resize-1000x640.png`) |
| Close / quit | `CloseRequested` dispatched, event loop ends, exit 0 | `performClose` (the red button's path), process exits 0, nothing left |

Not done (U): a real mouse click on the red button, Cmd-Q and a drag of the window edge. They need Accessibility or a pointer injector for the ssh chain; I did not use `osascript`/System Events because a missing permission pops a dialog on the owner's screen. The hooks above run the same code the events reach.

## What this changes

Nothing about the verdict facts of the two spikes except: pacing is now measured and equal; Slint software has no per-frame interval hook; Flutter's cross-OS difference is a GPU-versus-CPU effect (so a Flutter window will never match a CPU golden); memory and first paint figures hold in a presented window.

## Left behind and cleaned (V)

On the Mac: the fixture server and the SSE front were started for this and stopped (`pgrep` for them, the two apps and `wintool` is empty); the lab soaks were not touched. Scratch stays under `~/maclab/slintmac/rerun`, `~/maclab/flutterspike/rerun` and `~/maclab/uifair/fl2` (a few MB; the disk is at 98 %, remove them when done). No process of this run is left.

## Reproduce

Slint (Mac): `cd ~/maclab/slintmac`, servers as in the first doc, then `SLINT_RENDERER=femtovg ./target/release/didle-slint --window --api 127.0.0.1:28942 --bench --snap-dir DIR` (prints `SCROLL`, `RESIZE`, `RSS`); `--quit-ms 62000` plus a `ps` loop for RSS. Flutter (Mac): `flutter build macos --release`, `python3 tools/measure.py BIN` with `D2_API`; `BENCH=vault` for the scroll (prints `interval_us`), `BENCH=interact D2_OFFLINE=1 SHOT_DIR=DIR D2_RESIZE=1 D2_AUTOCLOSE=9.5 BIN` for hover, resize and close, `BENCH=shot-live|shot-quests D2_OFFLINE=1 SHOT_OUT=F BIN` for the other shots. Linux goldens: `flutter test --update-goldens test/golden_test.dart`. Pictures: `python3 experiments/macrerun/pics.py data/ui-mac-rerun GOLDENS_DIR`.
