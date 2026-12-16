---
id: TASK-74664
title: 'uiresp3: Live and Hero reflow and caps'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T19:00:00Z'
updated_date: '2026-12-16T20:39:00Z'
labels:
  - bot
  - feature
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74663
priority: medium
ordinal: 68894000
card: "uiresp3"
branch: agent/uiresp3
lane: next
verified: U
owns:
  - "ui/lib/panels/live.dart"
  - "ui/lib/panels/hero_panel.dart"
  - "ui/test/uiresp3_widths_test.dart"
  - "ui/test/goldens/linux/hero_panel.png"
  - "ui/test/goldens/macos/hero_panel.png"
  - "ui/test/goldens/linux/shell_wide_1600.png"
  - "ui/test/goldens/macos/shell_wide_1600.png"
exclusive: []
contracts: []
partial: true
partial_reason: "six sizes are widget tests, no window screenshots; uiresp9 delivers the matrix"
result: "merged, not verified live. Live and Hero are centered (Padding) and capped by contentCap(WindowClass, cards); the fixed 460 is gone (460 stays only as the width under an unbounded parent)."
evidence: "flutter test (hero_*, live_*, uiresp3_widths_test) 63 pass; flutter analyze clean; linux hero_panel.png and shell_wide_1600.png regenerated; macos hero_panel.png and shell_wide_1600.png regenerated on the lab Mac (headless); vault_golden_test fails on the Mac independently (card uivaultgold). owns widened, approved by the coordinator 2026-12-16 (shell_wide_1600 goldens added by the lead after the Linux and Mac runs showed them changing; coordinator told)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Not a hot file, but one UI worker at a time. Source: docs/research/ui-responsive-layout-2026-12-16.md section 11 and section 13 addendum. Owner GO 2026-12-16. Game-look principle (docs/ui-rc.md): labels, order, terms follow the game; no Blizzard art, text names only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Live and Hero centered and capped by window class; fixed 460 removed; no clipping at the minimum width; screenshots at six sizes
<!-- AC:END -->
