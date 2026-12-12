# Slint in a real Mac window: measured on the lab Mac (2026-12-10)

> status: spike result for the owner's side-by-side with Flutter (card TASK-51201, branch agent/slintmac). Follows [bake-off-slint-2026-12-10.md](bake-off-slint-2026-12-10.md) (same UI, same fixture). Code: `experiments/slint-mac/` (not part of the Go module). Pictures and raw lines: `data/ui-mac-slint/` (the 2x pictures are the top-left 1280x800 crops of the 2560x1600 renders, to stay under the repo size guard). Tags: V = measured here with the command shown, U = not measured or inferred.

## What was built and run

- The bake-off UI (Live hero view, Vault grid of 2000 virtualised items with the hover tooltip, quest strip and quest board; 1208 lines of `.slint`) plus a real window and a std-only API client (`src/api.rs`, `src/window.rs`). Slint 1.19.1, Rust, winit backend, software renderer (FemtoVG selectable with `SLINT_RENDERER=femtovg`).
- **Built on the lab Mac** (M4 mini, arm64, macOS 27.0.1, Homebrew Rust): `cargo build --release --features window`, 57 s for the first build there (V). Not cross-built.
- **Fed by the real local API (read-only)**: the Go fixture viewer `tools/uishots serve` (the real `internal/watch` handlers, frozen fixture; cross-built `GOOS=darwin GOARCH=arm64`) answers `GET /api/hero` and `/api/vault` (two pages of 100, the server's cap: `limit=500` returns "bad limit", V). The viewer has no event stream, so `sse_front.py` (stdlib) forwards GETs unchanged and answers `GET /api/events` in the framing copied from `internal/watch/http_view.go` (hello, then one `change` with `id` and `{"schema":"watch.event/1","seq":N}` every 2 s). The UI re-reads `/api/hero` on each change and applies it on the UI thread; the log shows `SSE change seq=N applied` every 2 s over the whole run (V). The fixture hero is static, so the picture does not move (`--wobble` makes life vary; not run). Not from the API, typed in as in the bake-off: the 2000-item repeat of the 140 vault items, kills, XP rates, quest list, log lines. No write endpoint is called.
- Display: LG FHD 1920x1080 at 1x (`NSScreen.backingScaleFactor` 1.0, V). **The console session was locked** (`ioreg` `CGSSessionScreenIsLocked` true, V); nothing here unlocked it.

## Measured on the Mac (V)

| Item | Result | How |
|---|---|---|
| Window | opens, 1280x800 physical at scale 1 (winit `Resized 1280x800` at 154 ms), content correct | `--window --bench`; snapshots below |
| Close / quit | `CloseRequested` (the close-button path) ends the event loop, exit status 0 (V, dispatched in-process). Apple-event quit of the bundle (`osascript ... to quit`) ends the process (V). A real click on the red button and Cmd-Q were not done (U: locked session, no accessibility permission) | `--bench` end; `open` + `osascript` |
| First paint, real window, software | first `RedrawRequested` 114 to 123 ms after `main` (5 warm runs; 166 ms once); window visible in the window server 137 to 146 ms after spawn (warm), **477 ms on the first launch after the build** | `wintool launch` x6 (`data/ui-mac-slint/results.txt`) |
| First paint, FemtoVG (OpenGL) | first redraw 271 to 277 ms, window visible 289 to 295 ms | same |
| First frame, headless raster (layout, visible rows, full 1280x800 raster) | Live 11.9 ms, Vault 9.8 to 10.6 ms, Quests 9.4 ms; at 2x (2560x1600) Live 17.2 ms, Vault 16.3 ms | `didle-slint --view V --api ...` |
| Memory (RSS), real window, software | 109.4 MB after start, 115.2 MB after the Vault scroll, 115.3 MB after 10 s idle. FemtoVG: 110 MB at start, 133 MB after the scroll | `ps -o rss` from inside the app |
| Memory, headless | 34.2 MB peak at 1x, 55.7 MB at 2x (the buffer is 16 MB at 2x) | `/usr/bin/time -l` |
| Idle CPU | 0.02 to 0.10 % (0.002 to 0.010 CPU-s over 10 s, Live view, window open, SSE connected) | `getrusage` in the app |
| Size | binary 17.4 MB (stripped, window + software + FemtoVG + AccessKit, fonts embedded); `d.idle-ui.app` 17.0 MB on disk, 8.28 MB zipped | `ls -l`, `du -sk`, `ditto -c -k` |
| Scroll, render cost per frame (headless raster, full repaint, 300 frames) | 1x p50 2.69 ms, p95 2.79 ms, max 3.73 ms; 2x p50 8.76 ms, p95 8.96 ms, max 9.42 ms | `BENCH_SCROLL=1 SCALE=1|2` |
| Scroll, the real window's own renderer (`take_snapshot` per scrolled frame, 300 frames) | 1x p50 4.76 ms, p95 4.89 ms, p99 7.72 ms, max 25 ms | `--bench` (`SNAPSCROLL`) |
| Retina 2x | headless 2560x1600 render correct and equal to Linux (below). The real window at `SLINT_SCALE_FACTOR=2` was clamped by macOS to 1920x928 on this 1x display (snapshot 1920x928, 156 to 172 MB RSS, p50 7.19 ms, p95 7.40 ms) | `--window` with the override |

### What could not be measured: paced scroll and the compositor picture

Because the session is locked, the window gets one paint and no more: the scripted 5 s scroll saw one `RedrawRequested` (`SCROLL frames=1`), and `screencapture -l <window id>` of my own window fails with "could not create image from window" (exit 1). So **frame pacing in a presented window (p50/p95 of frame-to-frame intervals) and a title-bar screenshot are U**. What stands in for them: the render cost per frame above (headless and the window renderer's snapshot path; both far under a 16.7 ms frame at 1x and 2x) and window snapshots by the framework's own `Window::take_snapshot()` (content only, no chrome). The harness is ready: after unlocking the console session run, in `experiments/slint-mac` on the Mac, `SLINT_RENDERER=software ./wintool launch out/sc.png 2500 target/release/didle-slint --window --api 127.0.0.1:28942 --bench --snap-dir out`; `SCROLL ... p50_ms p95_ms` is then the paced number and `sc.png` the `screencapture -l` capture. A second blocker for a real Retina check: the lab display is not HiDPI (U whether a 2x panel behaves like the headless 2x render; the override path is clamped as above).

## Pixel difference, Mac vs Linux (V)

Same fixture, same binary source, Linux x86-64 headless render vs the Mac real-window snapshot (`take_snapshot`, so no window chrome to mask). Tool `experiments/slint-mac/pngdiff.py`; "over 2" means a channel differs by more than 2 levels.

| View | size | pixels differing | by more than 2 levels |
|---|---|---|---|
| Live | 1280x800 | 0 (0 %; the optimised PNGs are byte-equal) | 0 |
| Vault with the tooltip (real pointer-move event into the window) | 1280x800 | 20 of 1,024,000 (0.0020 %), max delta 1 | 0 |
| Quest board | 1280x800 | 0 | 0 |
| Live, Mac headless vs Linux headless, 2x | 2560x1600 | 1 of 4,096,000, delta 1 | 0 |
| Vault, same, 2x | 2560x1600 | 0 | 0 |

The real software-rendered window is pixel-equal to the headless render on the Mac (same 20 pixels as the headless comparison); the 20 differing pixels are the vector-icon edges already found in the bake-off. FemtoVG was not compared (it rasterises differently: bake-off 65 % of pixels).

## Bundle and signing (V)

`experiments/slint-mac/make_app.sh` builds `d.idle-ui.app` the way `tools/macapp.sh` builds `d.idle.app` (Info.plist with the same keys, `NSHighResolutionCapable`, `LSMinimumSystemVersion` 15.0, PkgInfo) and signs inside out, ad hoc with the hardened runtime:

- `codesign --verify --deep --strict --verbose=2 d.idle-ui.app`: "valid on disk", "satisfies its Designated Requirement" (V). `flags=0x10002(adhoc,runtime)`, Mach-O thin arm64, no entitlements needed for the run.
- `open -n -W d.idle-ui.app --args --window --api ... --bench` launches it from the bundle and runs the full bench to a clean exit (V).
- A plain Mach-O under `Resources/bundle/bin/` would be signed by `tools/macsign.sh` like the other binaries (read in `docs/research/native-ui-mac-bundle-2026-12-10.md`; not run here). Developer ID signing and notarization were not tried (no identity on the lab Mac, U).

## Verdict for this half

The window works on the Mac with the real API and pixels equal to Linux, at 17 MB, about 115 MB RSS (headless is 34 MB; the rest is probably window machinery: winit, AccessKit, the surface, U), 0.1 % idle CPU, a first paint near 120 ms. Open: paced scroll and a compositor-level picture need an unlocked console session; Retina behaviour needs a HiDPI display. Slint's UI stays a second program in Rust next to the Go core (bake-off section "How a Go core would talk to it").

## Reproduce

Fonts are not in git (`experiments/slint-mac/fonts/fontprep.py` makes them; same set as the bake-off). On the Mac: `PATH=/opt/homebrew/bin:$PATH cargo build --release --features window`; `swiftc -O wintool.swift -o wintool`; start `./uishots serve -addr 127.0.0.1:28941` and `python3 sse_front.py --listen 127.0.0.1:28942 --upstream 127.0.0.1:28941`; then `./target/release/didle-slint --window --api 127.0.0.1:28942 [--bench --snap-dir DIR | --quit-ms N]`, or `--view live|vault|quests [--hover 807,450] --out X.png` headless (`SCALE=2` for 2x). Choose ports other than 18941/18942 when another agent's fixture runs on the Mac (it did). Stop the two servers afterwards (done here: none left).
