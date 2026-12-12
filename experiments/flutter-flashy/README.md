# Flutter flashy slice (card flashy, TASK-55100, 2026-12-10)

Spike on top of `experiments/flutter-mac/` (same fixture, API client and views): rarity glow tooltip (fragment shader with a blur fallback),
animated page transitions with a carried hero portrait, hero status header with smooth bars and a level-up particle burst, and one effects budget
(pauses unfocused and after 5 s idle, "reduced effects" switch and the OS reduce-motion flag). Results and pictures: docs/research/flutter-flashy-slice-2026-12-10.md.

Not part of the Go module. Fonts are not committed (OFL): `assets/fonts/Inter.ttf` and `Cinzel.ttf` from google/fonts (ofl/inter, ofl/cinzel).
Tests and goldens: `flutter test --update-goldens test/flashy_test.dart`. Mac: `tools/mac.sh sync|build|bench` (needs the lab ssh alias in `~/.config/d2lab/labmac.env`),
`tools/measure_flashy.py` runs on the Mac, `tools/sheet.py` makes the contact sheet and GIFs (Pillow).
Env: D2_API, D2_OFFLINE, FLASHY_REDUCED=1, FLASHY_GLOW_FPS (0 = every vsync, default 30), BENCH=flashy|flashy-hold|flashy-frames, CYCLE, NOPOKE, SHOT_DIR.
