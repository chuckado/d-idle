---
id: TASK-74366
title: 'uireal: UI smoke against a real Proving Ground bot'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T05:26:00Z'
updated_date: '2026-12-15T21:24:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 68735000
result: "Replies recorded from a real Proving Ground bot (board.sm.stop-cascades, Paladin, seed 11, CHEATED setups) drive new tests (ui/test/realbot_test.dart); one wire-data fault fixed (hero kills shown as 0 without an order); doc ui-real-bot-smoke-2026-12-13.md. The app window itself was not run against that bot (U)."
card: "uireal"
no_milestone: "owner decided Flutter 2026-12-10; native app UI, parallel to release work"
branch: agent/uifinal
lane: next
verified: U
evidence: "merged via queue #3167 (commit 4dca27c, 2026-12-13); not verified live"
owns:
  - "ui/lib/"
  - "ui/test/"
  - "ui/tools/botsample.sh"
  - "docs/research/ui-real-bot-smoke-2026-12-13.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every section parsed from replies recorded from a real bot (Proving Ground, registered seed); tests for each
- [x] #2 wire mismatches found are fixed with a test that fails on the old code
- [x] #3 doc lists per section real data vs empty or error state
<!-- AC:END -->
