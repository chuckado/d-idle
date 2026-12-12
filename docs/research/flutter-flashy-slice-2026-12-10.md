# Flutter "flashy" slice: what it looks like and what it costs (spike, 2026-12-10)

> status: spike result (card flashy, TASK-55100). The owner chose Flutter "for a flashy ui"; this shows the effects and prices them against the gates of [flutter-decision-pack](flutter-decision-pack-2026-12-10.md) section 5b/5c (effects budget, 250 MB RSS, idle CPU). Docs and experiments only; the proper build starts after the 0.1.7 cut. Tags: V = measured or rendered in this run (command named), S = secondary, U = not verified. Code: `experiments/flutter-flashy/` (Dart, YAML, shell, Python; no Go; not in the Go module), grown from `experiments/flutter-mac/` ([ui-mac-window-flutter](ui-mac-window-flutter-2026-12-10.md)). Pictures: `docs/research/data/ui-flutter-flashy/`.

## Pictures (look at these first)

| File | What |
|---|---|
| `data/ui-flutter-flashy/rarity-tooltips.png` | The glow tooltip in 4 rarities (magic, rare, set, unique), 1x, offscreen `flutter_tester` renders with a frozen pulse phase. Top row: fragment-shader glow; bottom row: the layered-blur fallback used when the shader cannot load. |
| `data/ui-flutter-flashy/mac-vault-glow-tooltip.png` | The rare tooltip in the real Mac window (Impeller Metal), captured by the app itself (`RepaintBoundary.toImage`). |
| `data/ui-flutter-flashy/glow-pulse.gif` | 20 frames over about 5 s: the pulse and the shimmer lap (real time). |
| `data/ui-flutter-flashy/slide-vault-to-live.gif` | The Vault to Live slide and fade: the hero header grows and the portrait is carried from 42 to 88 px (about 0.4 s, real time). |
| `data/ui-flutter-flashy/levelup-burst.gif` | Level-up: the XP bar runs to full, the burst plays over the portrait, the level number pops, the bar restarts (150 ms per step). |
| `data/ui-flutter-flashy/mac-window-frames.png` | Four real-window frames: Vault with the glow tooltip, mid-slide, level-up bar full, level 7 with sparks. |

All real-window frames are the app's own render, not a compositor screenshot (no Screen Recording permission, nothing of the lab Mac's desktop was captured).

## What was built (V: it runs in the real window on the lab M4 mini)

1. **Rarity glow tooltip** (`lib/effects/glow.dart`, `assets/shaders/glow.frag`). A `FragmentProgram` paints a halo, a bright rim and a shimmer that travels round the card; the halo breathes. Colours are the existing rarity tokens, strength per rarity is data (magic 0.62, rare 0.8, set 0.9, unique 1.0, crafted 0.9; plain items get no glow). The shader compiles and renders on Impeller Metal (V, real window) and in `flutter_tester` on Linux (V, the goldens). If it fails to load, a three-layer blur glow takes over (V: the bottom row of the sheet is that path, forced). The tooltip also enters with a 220 ms fade, rise and scale.
2. **Transitions** (`lib/main.dart`). Pages slide 7 % of the width and fade (340 ms), in the direction of the tab order; the outgoing page leaves the other way. The hero header is one widget in the shell: on Live it is large, on Vault and Quests it is compact, and the portrait, name and bars are carried between the two states by one controller (460 ms) instead of being rebuilt: a hero-style shared element. (Flutter's `Hero` widget only works across routes, which this shell does not use; this is the same effect without a navigator.)
3. **Hero header** (`lib/widgets/hero_header.dart`). Life, mana and XP bars fill with an eased tween (900 ms); the level number pops when it changes. **Level-up** (`lib/effects/particles.dart`): the XP bar runs to full, 54 sparks, a ring and a flash play over the portrait for 1.5 s in one `CustomPaint`, the level ticks up, the bar restarts. Trigger: the SSE event `level`, or the "Level up" chip in the top bar (and a "Hit" chip that drops life, to show the life bar). The fixture API has no `level` event (U for the real server): the spike's `tools/ssproxy.py` can emit one synthetically (`ssproxy.py UP PORT PERIOD LEVEL_EVERY`), and the log line `LEVELUP burst=true why=on` appeared for each synthetic SSE `level` event in a focused 14 s run (V, 4 events with `LEVEL_EVERY=2`), and the burst frames in the GIF come from the same code path.
4. **Effects budget** (`lib/effects/budget.dart`), one object every effect reads: effects run only while the window is focused (`AppLifecycleState.resumed`), the user touched the app within 5 s (pointer or key), and "reduced effects" is off. "Reduced" is the switch in the top bar OR the OS flag (`MediaQuery.disableAnimations`). When it says no: the glow timer stops (no frame is requested; the last frame stays), the burst does not play, bars snap instead of tweening, pages cross-fade 120 ms without sliding, tooltips appear without the entrance. The state is shown in the top bar ("effects on / idle / unfocused / reduced").

Tests (V, `flutter test test/flashy_test.dart`, 11 pass): 8 tooltip renders (4 rarities x shader and blur), the budget rules (idle after 5 s, poke wakes, reduce and unfocus stop it, OS flag), "the glow schedules no frame when unfocused or idle" (fake clock), and a widget test that a page switch and a level-up work.

## Measurements on the lab Mac (V; lab M4 mini only, release build, Flutter 3.50.3, Impeller Metal, display 1920x1080 at 100 Hz)

Setup: `uishots serve` fixture API (own port) behind `tools/ssproxy.py` (SSE `change` every 2 s, no `level` events in the steady runs); the console was not locked (checked first); every run is a real window started with `open -n` and brought to the front with `osascript` (an ssh-started window is not frontmost and the budget then correctly reads "unfocused": that is how the first attempt was noticed). The Mac was lightly loaded (load average 2 to 4, lab soaks). Scenarios (`python3 tools/measure_flashy.py APP.app SCENARIO...` on the Mac, 60 s settle, RSS from `ps -o rss`, CPU from `ps -o time` over 30 s, power and WindowServer from `top -l 2 -s 5 -stats pid,command,cpu,mem,power -pid PID`, second sample):

| Scenario | RSS MB (gate 250) | CPU, % of one core | top "power" (Energy Impact) | WindowServer CPU % (top, 5 s) | Frames per 5 s |
|---|---|---|---|---|---|
| plain: Live view, SSE only, idle after 5 s | 145 | 0.87 | 0.9 | 0.8 | n/a |
| idle: Vault, glow tooltip up, no input (budget "idle") | 151 | 1.10 | 1.1 | 1.2 | 2 to 3 (the SSE re-fetch) |
| unfocused: Finder in front, pointer pokes continue | 149 | 1.27 | 1.4 | 1.0 | 2 to 3 |
| reduced effects, page cycle + SSE | 162 | 3.70 | 3.8 | 3.8 | 5 to 38 (transitions) |
| glow, 30 fps cap (default), pointer active on the tooltip | 148 | 18.97 | 18.0 | 18.6 | 156 |
| glow, every vsync (`FLASHY_GLOW_FPS=0`) | 150 | 46.63 | 46.1 | 48.4 | 505 |
| everything on: glow 30 fps + page switch every 6 s + level-up every 15 s | 176 | 18.33 | 28.5 | 28.3 | 22 to 290 |

A first pass with the vsync glow and the same everything-on loop gave 30.3 % CPU and RSS 170 (V, same command, earlier build). RSS stays 145 to 176 MB after 60 s and 170 to 185 MB inside the frame-time phases: far below the 250 MB gate; the decision pack's 120 to 151 MB baseline grows by about 20 to 30 MB with effects (V; the 8 h growth check is not run, U).

**Frame times** (`BENCH=flashy`, 5 s phases, `FrameTiming` build+raster per frame, three runs; the numbers below are run 1, the other two are within 0.2 ms at p50/p95):

| Phase | Frames | p50 total | p95 total | p99 | max | Over 16.7 ms |
|---|---|---|---|---|---|---|
| glow tooltip hovered (30 fps) | 172 | 4.2 ms | 4.8 ms | 8.3 | 9.0 | 0 |
| glow tooltip + 4 page transitions | 216 | 3.7 ms | 6.0 ms | 13.6 | 16.3 | 0 (runs 2, 3: 1 frame, 18 to 19 ms) |
| 6 page transitions only | 347 | 3.4 ms | 5.6 ms | 11.2 | 12.0 | 0 |
| level-up burst (3 s) | 222 | 2.5 ms | 3.3 ms | 5.7 | 7.3 | 0 |
| idle, tooltip up, no input (5 s) | 2 | n/a | n/a | n/a | n/a | 0 |
| reduced effects, hovering (5 s) | 16 | 3.7 ms | 13.3 ms | n/a | 13.3 | 0 |

The spikes in the transition rows are `build`, not raster (build p99 9 to 15 ms when the Vault's 2000-cell grid is built as it slides in; raster p99 about 5 ms). For comparison the scroll test of the spike had p95 7.0 to 7.8 ms (V, MF); these effects are in the same range.

**Pause rules, measured.** Focused and active: 505 frames per 5 s with the vsync glow, 156 with the 30 fps cap. After `osascript` activates Finder: the same app drops to 2 to 3 frames per 5 s within one 5 s window and `budget=unfocused`; activating the app again: back to full rate (V, `FRAMES` lines of `BENCH=flashy-hold`). With no input for 5 s the budget reads "idle" and the next 5 s hold 2 frames (V). The OS reduce-motion flag read `false` on the lab Mac and was not toggled (U that Flutter maps the macOS setting; the test sets it by hand).

**GPU / power.** `powermetrics` needs root here (`sudo -n` asks for a password): skipped, as the brief says. Instead: `top`'s `power` column (Apple's Energy Impact score, no root) and the WindowServer's CPU (it composites the window each frame). They move together with the frame rate: about 0.45 to 0.6 % CPU in the app and about the same in WindowServer per 1 fps of continuous redraw at this window size. The Energy Impact score is a heuristic, not watts (S).

## The cost, in one table

| Effect | Cost while it runs | Cost when the budget says no | Verdict |
|---|---|---|---|
| Item tooltip glow (shader) | 19 % of one core at 30 fps (47 % if every vsync), about the same again in WindowServer; no extra memory worth naming | 0 frames | Over the pack's gate "3 % of one core with the glow on one rare cell" while the pointer is moving; inside it at rest (1.1 %) because the 5 s idle rule stops the pulse |
| Page transitions + header carry | 0.46 s of 70 fps; build spike up to 15 ms when the Vault builds; p95 under 6 ms | cross-fade 120 ms | Fine |
| Smooth bars | negligible (part of the frames above) | snap | Fine |
| Level-up burst | 74 fps for 3 s, p95 3.3 ms | skipped | Fine, rare event |
| Memory | +20 to 30 MB over the 140 MB baseline (145 to 176 MB at 60 s) | n/a | Inside 250 MB |
| Bundle | shader asset a few KB; `.app` still 21.4 MB (V, `flutter build macos --release`) | n/a | Fine |

## What this means for the gates (proposals; I edit no contract)

1. The pack's "at most 3 % of one core with the glow on one rare cell" (5b) is not met during pointer activity (19 %). It is met at rest: because the glow stops 5 s after the last input, the steady-state number is the idle row (1.1 %). Either restate the gate as two numbers (at rest at most 1.5 %, active hover at most 25 % of one core and no continuous frames after the idle rule), or make the glow settle after two breaths (about 8 s of motion) so even active hovering costs little. The code has the knob in one place (`glowFps`, `FLASHY_GLOW_FPS`; 15 fps would roughly halve the 19 %, U not measured).
2. The 30 fps timer was worth it: vsync glow is 2.5 times the CPU of the 30 fps glow for a pulse nobody can tell apart (S, visual judgement). Keep "no continuous frames when nothing animates" as written: V, 2 to 3 frames per 5 s idle or unfocused.
3. The 250 MB gate holds with margin in every scenario (V).
4. WindowServer pays about as much as the app for each redraw; any future full-window effect (ambient background, blur) would double that bill. Keep the rule "no `BackdropFilter` over the whole window".

## Known rough edges (not fixed, spike)

- The level-up burst is clipped by the window edge and the top bar (the portrait sits near the top-left corner); a real build would give it a larger overlay layer.
- During the slide the compact and large header states overlap for a few frames (the bars cross the name); acceptable at 0.46 s, visible in `slide-vault-to-live.gif`.
- The Live view lost about 140 px of height to the header; its activity log scrolls instead of showing all six lines at 1280x800.
- The `level` SSE event is synthetic; the real watch server sends only `change` (V MF, API inventory), so a real level-up must be derived from the hero's `level` field changing between two fetches (U, not built).
- Transitions are not gated by the idle rule (they are user-triggered); only continuous effects are.
- Windows, Linux GPU, Retina (2x shader cost scales with pixels), VoiceOver on the new widgets: not tried (U).

## Reproduce

```
# goldens and tests (Linux, Flutter 3.50.3 SDK; fonts Inter and Cinzel are not committed, see experiments/flutter-flashy/README.md)
cd experiments/flutter-flashy && flutter test --update-goldens test/flashy_test.dart
python3 tools/sheet.py goldens test/goldens ../../docs/research/data/ui-flutter-flashy/rarity-tooltips.png
# Mac (lab mini through the lab ssh alias; the build and the SDK live under ~/maclab/flutterspike)
tools/mac.sh sync && tools/mac.sh build
python3 tools/measure_flashy.py build/macos/Build/Products/Release/didle_ui.app on off idle glow glow-vsync unfocused plain
open -n --stdout OUT --env BENCH=flashy --env D2_API=http://127.0.0.1:PORT didle_ui.app    # frame-time phases
open -n ... --env BENCH=flashy-frames --env SHOT_DIR=DIR ...                                  # frames for the GIFs
```

Left on the Mac: `~/maclab/flutterspike/flashy` (611 MB with the build); my fixture server and proxy were stopped by pid, nothing of mine runs. Remove with `rm -rf ~/maclab/flutterspike/flashy` when finished.
