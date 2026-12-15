---
id: TASK-74368
title: 'uifixture: fixture viewer serves quests and codex, refs re-blessed'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T05:43:00Z'
updated_date: '2026-12-15T21:24:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 68737000
result: "tools/uishots answers /api/quests without a Referer (running variant) and /api/codex (recorded real reply); Go test TestNativeAppRoutesAnswer; all nine gate refs re-blessed from a Mac window capture. Verified on the Mac window."
card: "uifixture"
no_milestone: "owner decided Flutter 2026-12-10; native app UI, parallel to release work"
branch: agent/uifinal
lane: next
verified: U
evidence: "merged via queue #3167 (commit 4dca27c, 2026-12-13); not verified live"
owns:
  - "tools/uishots/"
  - "docs/research/data/bake-flutter/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the fixture viewer answers quests and codex for the native app; test
- [x] #2 all nine gate refs show real content, re-blessed
<!-- AC:END -->
