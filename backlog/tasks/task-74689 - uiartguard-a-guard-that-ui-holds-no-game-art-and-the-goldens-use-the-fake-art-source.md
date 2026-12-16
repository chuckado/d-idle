---
id: TASK-74689
title: 'uiartguard: a guard that ui/ holds no game art and the goldens use the fake art source'
status: Queued
assignee:
  - credit-runner
created_date: '2026-12-16T21:41:00Z'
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
updated_date: '2026-12-16 22:18'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/research/ui-game-art-source-2026-12-16.md (uiartsrc, AC3 card 3) under the owner's art rule 2026-12-16 (docs/ui-rc.md): art from the game files may be read at runtime from the user's own data into a local cache, never in the repo, fixtures or goldens. Check what tools/ci/check.sh, cmd/leakcheck and tools/ci/ownscheck.py already enforce before writing anything new; add only the ui-specific gap as a test. Should land before uiarthero merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A Dart test (ui/test/art_guard_test.dart) fails when ui/ holds a game-art file type (.dc6 .dcc .dt1 .mpq .pl2 .dat) or an image under ui/assets outside a named allowlist (the d.idle icon and non-game fonts/shaders), and when a golden test builds an ArtCache with a real network ArtSource instead of the fake; it passes on main today; the result says what tools/ci/check.sh and leakcheck already forbid (check.sh already rejects .dc6/.dcc/.dt1 anywhere and art images under internal/watch/web, */web/art, */cache/art) so nothing is duplicated
<!-- AC:END -->
