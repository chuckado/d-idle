# Flutter Mac window spike (card fluttermac, 2026-12-10)

Throwaway spike, not part of the Go module. The Dart slice is the bake-off entry (docs/research/data/bake-flutter) with one change:
the hero and the vault grid come from the bot's real local API (`/api/hero`, `/api/vault`, SSE `/api/events`, `lib/data/api.dart`).
Fonts are not committed (OFL, about 1 MB): `assets/fonts/Inter.ttf` and `Cinzel.ttf` from google/fonts (ofl/inter, ofl/cinzel).
Build: `flutter build macos --release` (Mac) or `flutter build linux --release`. Run: `D2_API=http://127.0.0.1:18941 build/.../didle_ui`.
Env: D2_OFFLINE=1 (fixture), BENCH=vault|shot-live|shot-vault|shot-quests, BENCH_IDLE=1, SHOT_OUT, SHOT_RATIO. Results: docs/research/ui-mac-window-flutter-2026-12-10.md.
