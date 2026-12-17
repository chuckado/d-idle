---
id: TASK-74623
title: 'uiherofit: Hero panel scrolls and fits at 800 px window height'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T16:48:00Z'
updated_date: '2026-12-17T03:55:00Z'
labels:
  - watch
  - bug
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68869000
card: "uiherofit"
lane: next
verified: U
owns:
  - "ui/lib/panels/hero_panel.dart"
  - "ui/test/hero_scroll_test.dart"
exclusive: []
contracts: []
result: "no code change: scroll fix merged with uipolish2 (f595d9cc8), hero_scroll_test passes at 300 px; box 2 now run: tools/ci/ui-gates.sh PASS (555 tests, no goldens), ui/tools/gates.sh --fast on the lab Mac PASS (live and vault: CPU 0.10 and 0.00 percent, RSS 139 MB); merged, not verified live on a real game"
evidence: "UI_GATES_NO_GOLDEN=1 tools/ci/ui-gates.sh: ui gates PASS; ui/tools/gates.sh --fast: RESULT PASS (2026-12-17)"
branch: agent/uiherofit2
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/ui-test-howto.md section 6 known gap: hero panel scrolling at 800 px height is untested on the owner's screen; fixture shows the Codex cut at the bottom edge. Done when a test proves it scrolls and fits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 At 800 px window height the Hero panel scrolls to its last line (Codex no longer cut at the bottom edge); widget test in ui/test/hero_scroll_test.dart
- [x] #2 ui/tools/gates.sh --fast and tools/ci/ui-gates.sh green
<!-- AC:END -->
