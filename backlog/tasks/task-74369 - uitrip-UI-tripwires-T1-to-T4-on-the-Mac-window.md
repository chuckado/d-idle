---
id: TASK-74369
title: 'uitrip: UI tripwires T1 to T4 on the Mac window'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-13T05:48:00Z'
result: "T1 to T4 run on the Mac or marked not testable in docs/research/ui-tripwires-2026-12-13.md: no text fields exist (T1), 36 section draws at ratios 1 to 2 clean (T2), semantics tree names (T3), CPU with four busy loops (T4). VoiceOver, IME and a real 2x window not tested."
labels:
  - docs
  - probe
  - T0
  - lane-ui
dependencies: []
priority: medium
ordinal: 68738000
card: "uitrip"
no_milestone: "owner decided Flutter 2026-12-10; native app UI, parallel to release work"
branch: agent/uifinal
lane: next
verified: U
controls: "free: UI window measurement on the lab Mac mini, no game; conditions are listed per row in the doc"
owns:
  - "docs/research/ui-tripwires-2026-12-13.md"
  - "ui/test/tripwire_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 T1 to T4 run or marked not testable, V/U tags
<!-- AC:END -->
