---
id: TASK-74623
title: 'uiherofit: Hero panel scrolls and fits at 800 px window height'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T16:48:00Z'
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
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/ui-test-howto.md section 6 known gap: hero panel scrolling at 800 px height is untested on the owner's screen; fixture shows the Codex cut at the bottom edge. Done when a test proves it scrolls and fits.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 At 800 px window height the Hero panel scrolls to its last line (Codex no longer cut at the bottom edge); widget test in ui/test/hero_scroll_test.dart
- [ ] #2 ui/tools/gates.sh --fast and tools/ci/ui-gates.sh green
<!-- AC:END -->
