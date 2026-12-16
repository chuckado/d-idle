---
id: TASK-74663
title: 'uiresp2: window class, centering, caps (shell only)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T18:59:00Z'
updated_date: '2026-12-16T20:14:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68893000
card: "uiresp2"
no_milestone: "responsive layout cards, owner GO 2026-12-16"
branch: agent/uiresp2
lane: next
verified: U
owns:
  - "ui/lib/panels/shell.dart"
  - "ui/lib/layout/window_class.dart"
  - "ui/lib/theme/tokens.json"
  - "ui/test/window_class_test.dart"
  - "ui/test/goldens/linux/live_unlocks_1280.png"
  - "ui/test/goldens/linux/live_unlocks_800.png"
  - "ui/test/goldens/linux/shell_collapsed_1280.png"
  - "ui/test/goldens/linux/shell_narrow_1000.png"
  - "ui/test/goldens/macos/live_unlocks_1280.png"
  - "ui/test/goldens/macos/live_unlocks_800.png"
  - "ui/test/goldens/macos/shell_collapsed_1280.png"
  - "ui/test/goldens/macos/shell_narrow_1000.png"
exclusive: []
contracts: []
result: "merged, not verified live (widget tests only). Class numbers are named constants in window_class.dart because ui/lib/theme/tokens.json does not exist; 4 linux goldens regenerated (shell_collapsed_1280, shell_narrow_1000, live_unlocks_1280/800), 4 macos goldens regenerated on the lab Mac (flutter test --update-goldens, headless, no window); vault_golden_test fails on the Mac independently of this card (Vault untouched)."
evidence: "flutter test (full ui suite, all pass except macos-only goldens not run here); flutter analyze lib/layout lib/panels/shell.dart test/window_class_test.dart: no issues. owns widened, approved by the coordinator 2026-12-16"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Shell only. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 (and section 13 addendum). Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 WindowClass provider; content Align(topCenter) with per-type cap; sidebar thresholds from the section 11 table; widget tests at 700/900/1300/1800 px
<!-- AC:END -->
