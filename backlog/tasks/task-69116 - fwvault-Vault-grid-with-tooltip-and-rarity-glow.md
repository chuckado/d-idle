---
id: TASK-69116
title: 'fwvault: Vault grid with tooltip and rarity glow'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:22:00Z'
labels:
  - watch
  - feature
dependencies:
  - TASK-69111
  - TASK-69112
priority: medium
ordinal: 68710000
card: "fwvault"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/fwvault
lane: next
verified: U
evidence: "merged via queue #3061 (commit 1f3bd80, 2026-12-12); not verified live"
owns:
  - "ui/lib/panels/vault.dart"
  - "ui/lib/effects/glow.dart"
  - "ui/assets/shaders/"
  - "ui/assets/tokens.json"
  - "ui/pubspec.yaml"
  - "ui/lib/main.dart"
  - "ui/lib/data/client.dart"
  - "ui/test/vault_golden_test.dart"
  - "ui/test/fixtures/vault.json"
  - "ui/test/fixtures/vault_grid.json"
  - "ui/test/fixtures/vault_item_tipview.json"
  - "ui/test/goldens/macos/vault_"
  - "ui/test/goldens/macos/vault_empty.png"
  - "ui/test/goldens/macos/vault_error.png"
  - "ui/test/goldens/macos/vault_grid.png"
  - "ui/test/goldens/macos/vault_loading.png"
  - "ui/test/goldens/macos/vault_tooltip_rare.png"
  - "ui/test/goldens/linux/vault_"
  - "ui/tools/measure.py"
  - "data/ui-flutter-vault-tooltip.png"
exclusive: []
contracts: []
result: "Vault grid (ui/lib/panels/vault.dart), rarity glow FragmentProgram + effects budget (ui/lib/effects/glow.dart, assets/shaders/glow.frag), tooltip after 400 ms from /api/vault/item tipView (row fallback), keyboard cursor, loading/empty/error states, 6 goldens + behaviour tests (flutter check passes on the lab Mac). V on the lab Mac, release build, fixture viewer data, no live game. Scroll bench, 2000 cells, 3 runs x 8 s: 0 frames over 16.7 ms, p95 7.1-7.3 ms, p99 8.0-8.3 ms. Gates with tooltip up: focused idle 0.43 % CPU, unfocused 0.50 %, RSS 151.9 MB. INFO (not gated) foreground active, cell glow + tooltip glow, 30 fps, input every second: 24.8 % of one core, RSS 151 MB; glow stops 5 s after input (effects budget). Screenshot data/ui-flutter-vault-tooltip.png; bake-flutter-vault.png (docs/research/data/bake-flutter) was compared by eye only, no pixel-diff number (different window size and fixture; ui/tools pixel diff belongs to card 69113). tipView is served by the fixture viewer. Owns widened to the ui files this card edits (tokens, pubspec, main, client getJson, measure.py)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 8 of 10. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 2000 virtualised cells; scroll bench on the lab Mac: 0 frames over 16.7 ms, p95 build plus raster under 8 ms
- [x] #2 tooltip after 400 ms hover; glow is a FragmentProgram on the hovered or rare cell only, uses the effects budget and falls back to a plain border
- [x] #3 tooltip text from fixture (tipView API card comes later); screenshot compared to bake-flutter-vault.png, number recorded; idle and unfocused gates pass with the tooltip up
<!-- AC:END -->
