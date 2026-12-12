# Flutter tripwire probes: text input, 2x scaling, glow under load (2026-12-11)

> status: measurement only (card tripprobe). The tripwire list in [flutter-tripwires-and-gates-2026-12-11.md](flutter-tripwires-and-gates-2026-12-11.md) is offered, not approved; nothing here decides anything. Tags: V = measured or tested in this run, U = unverified. Machine: the lab Mac mini (M4, 10 cores), release build, Impeller Metal, display 1920x1080 at 1x (device pixel ratio 1.0; no retina display is attached).

Code: base is origin/main merged with agent/uishell and agent/uilive (clean merge). Probe code is off by default: its own entry point `ui/lib/probe/probe_main.dart` (build with `-t`), widget `ui/lib/probe/probe_app.dart`, tests `ui/test/probe_text_test.dart` and `ui/test/probe_scale_test.dart`, Mac-side runner `ui/tools/probe_run.py`. No Go change, no product file changed.

| Probe | Method | Result | Verdict |
|---|---|---|---|
| T1 text input | EditableText in the Settings section. Framework tests simulate what the macOS embedder sends over the text-input channel on the macOS target platform. Real keyboard and IME were not driveable: `osascript` keystrokes are refused (error 1002, no Accessibility grant) and no other key injector exists on the Mac. | V (simulated channel, 5 tests pass): typing with accents, ZWJ emoji family and a 1000-character run lose nothing; pinyin composition range set then committed; Cmd+A, Cmd+C, Cmd+X, Cmd+V (multi-line paste), Cmd+Z, Option+Left word jump, Cmd+Left line start, Option+Shift+Right select. U: real IME, dead keys, native key repeat, selection toolbar and drag-select. Oddity (U): the first Option+Left sent right after `enterText` landed at offset 0, not at the previous word; with one plain Left first it gave the right word. Not reproduced with a real keyboard, so it may be harness-only. | unclear (framework half not hit; native IME unmeasured) |
| T2 scaling | (a) 4 window sizes (800x560, 1000x640, 1280x800, 1600x900) at ratios 1, 1.5, 2 in widget tests: text rects compared across ratios, overflow errors, pixel run across the 1 px sidebar divider. (b) Real window through the runner's resize steps (1280x800, 1000x640, 1600x900, back), each captured offscreen at ratios 1, 1.5, 2 and native. | V: logical layout identical across the three ratios at all 4 sizes; no overflow or layout exception. V divider (1 logical px): at 1x one pixel; at 2x two full pixels; at 1.5x one full pixel plus one faint neighbour (about 25 % blend: `140c0a` over `0c0c0a`), the line is 1.5 physical px and anti-aliased, as expected, not doubled or clipped; identical in the test binding and in the real window. The real window native ratio was 1.0, so true retina rendering, mixed-DPI drag and the glow shader at other ratios are U (the glow here is a painter, not a fragment shader). Screenshots are captures of the probe app on fake data (nav letters and an empty text field), no private data. Glyph clipping was only checked as "no overflow exception" and by eye on the 2x capture ([picture](data/flutter-tripwire/win_1000x640_2x.png), [1280](data/flutter-tripwire/win_1280x800_2x.png)). | not hit in what ran (ratio 1.5 and 2 were simulated on a 1x display via offscreen capture and the test binding, not a retina panel); unclear for real retina |
| T4 glow under load | Probe app, focused, window 1280x800. 20 s of synthetic input (`noteInput` every 100 ms, standing in for a moving pointer), then 15 s of none. Four perl busy loops (alarm 150 s, killed by pid) for "load". Budget on = policy defaults (stop 5 s after input, 30 fps cap); budget off = glow idle limit of a day, 60 fps cap. CPU = cputime of the app pid over the phase, share of one core. Raw summaries: [glow_summary.json](data/flutter-tripwire/glow_summary.json). | V, table below. Budget stops the glow 4.95 s (no load) and 4.94 s (load) after the last input; settled idle CPU 1.0 % with the budget, 15.8 to 18.0 % without. Foreground active CPU 15.5 to 17.8 %, RSS about 148 MB. Frame p95 1.2 to 1.4 ms (build plus raster), max 1.5 to 1.9 ms, 0 frames over 16.7 ms, with and without load. | not hit under the load tried (4 busy loops on 10 cores left the app uncontended, so this is a weak test of "under load"; heavier or game-sized load and real pointer input are U). Gate figures quoted from the tripwire list: idle 1.0 % <= 10 %, RSS 148 MB <= 250 MB |

Glow detail (one run each; 10 cores, 4 loops added about 4 of them):

| Load | Budget | Active CPU | Settled idle CPU | Frames in 20 s active | p95 / max ms | over 16.7 ms | Glow stopped after input |
|---|---|---|---|---|---|---|---|
| none | on | 17.7 % | 1.0 % | 2020 | 1.35 / 1.83 | 0 | 4.95 s |
| none | off | 17.8 % | 18.0 % | 2020 | 1.39 / 1.79 | 0 | never |
| 4 loops | on | 15.5 % | 1.0 % | 2020 | 1.18 / 1.48 | 0 | 4.94 s |
| 4 loops | off | 15.9 % | 15.8 % | 2020 | 1.29 / 1.55 | 0 | never |

## Findings worth a look (U causes)

1. **The 30 fps glow cap does not reduce frames or CPU.** Frames per second while the glow runs are 101 in all four rows (2020 in 20 s), and CPU is the same with the 30 fps cap and with 60. The glow's ticker skips repaints under the cap but the ticker still schedules a frame every vsync, so the engine runs the frame pipeline each time. Cause not proven (U); a fix would stop the ticker and schedule at the interval with a timer. The owner's foreground numbers are not a gate, but this is the lever for them.
2. Frame count at 101 per second on a 1x 1080p display suggests the virtual display refreshes faster than 60 Hz (U, refresh rate not read).
3. Load barely moved the numbers: with 10 cores, 4 busy loops leave the app uncontended. Heavier load (the game on the same Mac) was not tried.
4. Frame time here is build plus raster of the app only; compositor-level dropped frames (vsync misses) are not visible from `FrameTiming` totals alone.

## Not done, and a checklist for the owner or a Mac session with Accessibility granted

- Real text input: with the probe built (build with `flutter build macos --release -t lib/probe/probe_main.dart`; the Settings field is on screen in either mode, so launch with `PROBE_OUT=<dir> PROBE_MODE=scale`, which exits after about 9 s, or edit the runner to wait) type in the Settings field: Japanese IME composition, dead keys (Option+e then a), large paste, Cmd+Z, emoji picker (Ctrl+Cmd+Space), drag select, double-click word select, 1000 characters typed fast.
- Real retina and mixed DPI: run the same window on a retina display and drag it to a 1x display; compare the divider and text edges with the 2x capture here.
- Pointer-driven glow: move the mouse in the window instead of synthetic input, confirm the stop 5 s after the last move.

## Reproduce

On the Mac: `ui/tools/mac.sh sync`, then `flutter build macos --release -t lib/probe/probe_main.dart` in the synced `ui/`, then `python3 tools/probe_run.py build/macos/Build/Products/Release/didle_ui.app run/probe load on` (arguments: load|noload, on|off). Scale: launch the app with `PROBE_MODE=scale D2_RESIZE=1 PROBE_OUT=<dir>` through `open -n --env`. Tests: `flutter test test/probe_text_test.dart test/probe_scale_test.dart`.
