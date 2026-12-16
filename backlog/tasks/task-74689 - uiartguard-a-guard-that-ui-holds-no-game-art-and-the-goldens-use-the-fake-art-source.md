---
id: TASK-74689
title: >-
  uiartguard: a guard that ui/ holds no game art and the goldens use the fake
  art source
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T21:41:00Z'
updated_date: '2026-12-16T22:33:00Z'
labels:
  - bot
  - chore
  - lane-ui
milestone: m-19
dependencies: []
priority: high
ordinal: 68913000
card: "uiartguard"
branch: agent/uiartguard
lane: next
verified: U
owns:
  - "ui/test/art_guard_test.dart"
exclusive: []
contracts: []
result: "merged, not verified live. ui/test/art_guard_test.dart: no .dc6/.dcc/.dt1/.mpq/.pl2/.dat/.d2 under ui/ (generated platform dirs and third_party skipped), no raster image under ui/assets or ui/lib (allowlist empty: the icon is in linux/runner, goldens are test output), pubspec assets only tokens.json, assets/fonts/, assets/shaders/, no HttpArtSource in golden tests (allowlist vault_tabs_test.dart: in-process fake bot, its golden cells use generated _MapArt). Already forbidden by check.sh: .dc6/.dcc/.dt1/.mpq/.d2s anywhere, art images under internal/watch/web, */web/art, */cache/art; this adds .pl2/.dat/.d2, images in ui/assets and ui/lib, the pubspec assets list and the golden art-source rule."
evidence: "planted assets/planted.DC6, lib/planted.png and test/zz_golden_test.dart using HttpArtSource: flutter test test/art_guard_test.dart failed 2 tests naming each; removed, passes; plus an in-file test of the check functions."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/research/ui-game-art-source-2026-12-16.md (uiartsrc, AC3 card 3) under the owner's art rule 2026-12-16 (docs/ui-rc.md): art from the game files may be read at runtime from the user's own data into a local cache, never in the repo, fixtures or goldens. Check what tools/ci/check.sh, cmd/leakcheck and tools/ci/ownscheck.py already enforce before writing anything new; add only the ui-specific gap as a test. Should land before uiarthero merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A Dart test (ui/test/art_guard_test.dart) fails when ui/ holds a game-art file type (.dc6 .dcc .dt1 .mpq .pl2 .dat) or an image under ui/assets outside a named allowlist (the d.idle icon and non-game fonts/shaders), and when a golden test builds an ArtCache with a real network ArtSource instead of the fake; it passes on main today; the result says what tools/ci/check.sh and leakcheck already forbid (check.sh already rejects .dc6/.dcc/.dt1 anywhere and art images under internal/watch/web, */web/art, */cache/art) so nothing is duplicated
<!-- AC:END -->
