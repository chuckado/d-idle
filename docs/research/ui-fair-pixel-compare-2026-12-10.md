# Fair Mac vs Linux pixel comparison, Slint and Flutter (2026-12-10)

> status: measurement (card uifair, branch agent/uifair). Corrects the Flutter number in `ui-mac-window-flutter-2026-12-10.md` (agent/fluttermac, not yet merged), which compared a Mac Metal render with a Linux software-GL render. Slint half: `ui-mac-window-slint-2026-12-10.md` (agent/slintmac). Tags: V = measured here with the command shown, S = secondary or inferred from how the engines are built, U = not verified. No live window on any desktop: Linux runs headless, the Mac was driven over ssh (offscreen, console session untouched).

## Method (V)

Same fixture (the frozen `tools/uishots serve` data; Flutter reads `assets/data/fixture.json`), same 1280x800 and 2560x1600 sizes, same renderer class on both OSes:

- **Slint**: the software renderer on both (`didle-slint --view live|vault|quests [--hover 807,450]`, `SCALE=2` for 2x), Linux x86-64 build and the Mac arm64 build from the same source (agent/slintmac `experiments/slint-mac`). Slint embeds its fonts (Fira Sans, Fira Figures, Cinzel).
- **Flutter**: the **offscreen golden path**, `flutter test --update-goldens test/golden_test.dart` (the bake-off's own golden test, view 1280x800 at pixel ratio 1; `experiments/uifair/golden2x_test.dart` is the same at 2560x1600, ratio 2), Flutter 3.50.3 on both. `flutter_tester` rasterises on the CPU with no GPU or window, so it is the software-class path on Linux and on Mac. The bundled `Inter.ttf` and `Cinzel.ttf` are loaded explicitly (the test loads them, system fonts are not used for the Latin text). Does Flutter have a software renderer in a real window? Not on the Mac (Impeller on Metal only, V from the Flutter spike); the Linux embedder has `--enable-software-rendering` (U, not run). So the golden path is the only like-for-like route.
- Determinism check (V): the Linux goldens rerun twice are byte-identical, so every difference below is Mac against Linux, not noise.
- Metrics exactly as the bake-off (`pixdiff.py`, `pngdiff.py`): % of pixels differing at all, % differing by more than 2 levels in any channel, plus % over 10. Both renders are the toolkit's own picture without window chrome, so the chrome mask is empty by construction (nothing to mask).
- Tools: `experiments/uifair/fairmake.py` (all metrics, the files below), `fairdiff.py` (crop metrics). The Slint and Flutter source trees are the other branches' (not copied).

## The fair table (V)

| Toolkit | View | Size | Differing | By more than 2 levels | By more than 10 |
|---|---|---|---|---|---|
| Slint (software) | Live | 1x | 0 % | 0 % | 0 % |
| Slint | Vault + tooltip | 1x | 0.0020 % (20 px, max delta 1) | 0 % | 0 % |
| Slint | Quest board | 1x | 0 % | 0 % | 0 % |
| Slint | Live / Vault | 2x | 0 % (1 px, delta 1 / 0 px) | 0 % | 0 % |
| Flutter (golden, CPU) | Live | 1x | 3.14 % | 2.82 % | 1.83 % |
| Flutter | Vault + tooltip | 1x | 3.83 % | 3.41 % | 2.50 % |
| Flutter | Quest board | 1x | 3.01 % | 2.68 % | 1.68 % |
| Flutter | Live / Vault | 2x | 1.75 % / 2.34 % | 1.60 % / 2.11 % | 1.29 % / 1.78 % |

The earlier 64 to 80 % for Flutter was the GPU-versus-software-GL mismatch (V: here, with both sides software, it is 3 to 4 %). The earlier Slint 0 to 20 px stands (V, re-measured).

## Text crop and gradient crop (V)

Crops (x,y,w,h at 1x): text = a block of body text on a flat card (Live activity log 870,320,370,340; Vault tooltip 520,415,295,260; Quests step list 773,280,460,110); gradient = the empty top bar 400,0,560,60 (all views) and, on Quests, the empty page background 740,620,520,170.

| Crop | Slint differing / over 2 | Flutter differing / over 2 / over 10 |
|---|---|---|
| Live text | 0 / 0 | 8.99 % / 8.08 % / 4.92 % |
| Vault tooltip text | 0 / 0 | 11.94 % / 10.93 % / 9.85 % |
| Quests text | 0 / 0 | 4.94 % / 4.42 % / 2.87 % |
| Top-bar gradient (all views) | 0 / 0 | 0 / 0 / 0 |
| Quests background gradient | 0 / 0 | 0 / 0 / 0 |

So in Flutter essentially all of the 3 to 4 % is glyph pixels (max channel delta up to 249 on a stroke edge), and flat fills and gradients are identical on both OSes. The heatmaps show the rest: a few vector-icon strokes (Short Bow, Large Shield, the "?" badges) and the tooltip's shadow edge (V, `flutter-vault-diff.png`). Raw lines: `data/ui-fair/metrics.txt`.

### Fonts: what each toolkit bundles (V from the trees)

- **Flutter**: `assets/fonts/Inter.ttf` and `Cinzel.ttf` (declared in `pubspec.yaml`; the code treats both as variable fonts, token comment in `lib/theme/tokens.dart`). The same files on both OSes. System fonts only for fallback glyphs (U: not exercised, all fixture text is Latin).
- **Slint**: `FiraSans-{Regular,Medium,SemiBold}.ttf`, `FiraFigures-{Regular,SemiBold}.ttf` (Fira Sans with tabular figures baked in) and `Cinzel-{SemiBold,Bold}.ttf`, embedded in the binary (`fonts/fontprep.py`).
- Consequence for "identical text is the owner's top rule": within one toolkit the font files are identical on Mac and Linux, so differences are the rasteriser's alone. Slint rasterises text itself, which is why it is bit-exact across OSes (V). Flutter hands glyphs to the platform font backend (S: FreeType on Linux, CoreText-style Skia scaler on Mac; not confirmed from the engine here), hence the glyph edge differences. The two toolkits also use different Latin faces (Inter vs Fira Sans), so Flutter and Slint text never match each other even on one OS: that is a design choice in the bake-off fixtures, not a toolkit limit (U whether the owner wants one face).

## Remaining differences by cause

| Cause | Where | Evidence | Tag |
|---|---|---|---|
| Glyph rasterisation: hinting, antialiasing and weight (stem darkening) of the platform font backend | Flutter text, all of the 3 to 4 % | text crops 5 to 12 % differing, gradients 0 %; Slint bit-exact with its own rasteriser | V (effect), S (named backends) |
| Vector icon edge antialiasing | Slint: 20 px, delta 1, Vault only; Flutter: a handful of strokes | `slint ... vault` and the Flutter heatmap | V |
| Tooltip shadow blur edge | Flutter Vault only | heatmap | V |
| Gradient banding | none in this like-for-like run (0 % in every gradient crop). It was the cause of the earlier 64 to 80 %, from Linux software GL against Mac GPU | gradient crops | V |
| Colour management and ICC on the Mac | not present: both pictures are the toolkits' own sRGB buffers; a real window goes through the Mac compositor and the display profile, which no offscreen path shows | needs a window screenshot (owner steps below) | U |
| GPU path (Impeller Metal vs software) | not covered here: only the software class is compared; a real Mac Flutter window uses Metal | the earlier 74 % figure suggests the GPU path draws differently, but that comparison was also against software GL | U |
| Retina scale handling in a real window | 2x offscreen is covered (rows above); a real HiDPI window is not | | U |

## Pictures (V)

`docs/research/data/ui-fair/`, 1280x800 each; `-mac` and `-linux` are the renders (palette-reduced without dither to stay under the repo size guard, so they band slightly; all numbers above come from the lossless originals), `-diff` shows pixels differing by more than 2 levels in red over a dimmed Mac picture (no chrome to mask). The 2x files (`-2x-`) are the top-left 1280x800 crops of the 2560x1600 renders, metrics are for the full picture. For Slint the diff pictures are black with no red: that is the result.

| Files | Caption |
|---|---|
| `flutter-live-{mac,linux,diff}.png` | Flutter Live view; red = glyph edges everywhere |
| `flutter-vault-{mac,linux,diff}.png` | Flutter Vault with the hover tooltip; red = text, tooltip shadow edge, a few icons |
| `flutter-quests-{mac,linux,diff}.png` | Flutter Quest board; red = text only |
| `slint-live-{mac,linux,diff}.png` | Slint Live view, no differing pixel |
| `slint-vault-{mac,linux,diff}.png` | Slint Vault with tooltip, 20 faint pixels |
| `slint-quests-{mac,linux,diff}.png` | Slint Quest board, no differing pixel |
| `flutter-live-2x-*`, `flutter-vault-2x-*`, `slint-live-2x-*`, `slint-vault-2x-*` | the same at pixel ratio 2, top-left crop |
| `metrics.txt` | every number in this doc |

## Steps for the owner: the real Retina and the paced scroll (all owner actions)

1. **Unlock the lab Mac console** (the session is locked, `CGSSessionScreenIsLocked` true, V per both spikes): log in at the Mac's screen or via screen sharing once and leave it unlocked and awake. Without it neither toolkit gets more than one paint, so no paced scroll.
2. **Retina**: the only display (LG 1920x1080) is 1x. Attach a HiDPI display or a virtual 2x display (HDMI dummy plug set to a scaled resolution, or Displays settings on a Retina MacBook; the MacBook Neo is a Retina Mac, U that it can host the run). Check `NSScreen.backingScaleFactor` prints 2.
3. **Screen Recording for screencapture over ssh**: System Settings > Privacy & Security > Screen & System Audio Recording: add and enable the app the ssh session runs under (Terminal or the sshd-keepalive wrapper; `screencapture -l <id>` currently fails with "could not create image from window", V in both spikes). Quit and reopen that app after enabling. This is the owner's click, not ours.
4. **Or skip the permission** and use each toolkit's in-app screenshot of the live window: Slint `Window::take_snapshot()` (already in the harness, `--bench --snap-dir`, content only), Flutter `RepaintBoundary.toImage` (the spike's `D2_` capture). These show the toolkit's frame, not the compositor's: they answer "does the 2x window render match" but not colour management.
5. **Re-run** (commands from the two spike docs): Slint `SLINT_RENDERER=software ./wintool launch out/sc.png 2500 target/release/didle-slint --window --api 127.0.0.1:PORT --bench --snap-dir out` in `experiments/slint-mac` on the Mac; Flutter `python3 measure.py <binary>` plus the scripted 5 s scroll. Then `python3 experiments/uifair/fairmake.py ROOT OUT` after dropping the Mac and Linux pictures into `ROOT/<toolkit>-{mac,linux}/{live,vault,quests}.png`.
6. Also compare the compositor screenshot against the in-app one to isolate colour management (the one cause above that no offscreen run can show).

## Reproduce

Linux: `flutter test --update-goldens test/golden_test.dart` in the Flutter spike tree (copy without `build/`); `cargo build --release` in `experiments/slint-mac` (no features, headless), `tools/uishots serve -addr 127.0.0.1:PORT` as the source, then the `didle-slint --view` lines above. Mac: the same over ssh with the existing SDK and binaries; the uishots server and the Mac scratch dir `~/maclab/uifair` were created for this and the server stopped (the scratch copy of the Flutter tree, about 2 MB without build, is left; remove with `rm -rf ~/maclab/uifair`, and `~/maclab/slintmac/out/fair`).
