---
id: TASK-74363
title: 'uigates9: UI gates cover all nine shell sections'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T05:02:00Z'
updated_date: '2026-12-15T21:24:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 68734000
result: "Gates cover all nine shell sections (progress and video live inside live); full table run on the Mac, all PASS, record in docs/research/ui-gates-2026-12-13.md; pixel refs blessed for hero, characters, orders. Verified live on the lab Mac mini (fixture viewer, not a real bot)."
card: "uigates9"
no_milestone: "owner decided Flutter 2026-12-10; native app UI, parallel to release work"
branch: agent/uifinal
lane: next
verified: U
evidence: "merged via queue #3167 (commit 4dca27c, 2026-12-13); verified live"
owns:
  - "ui/tools/"
  - "docs/research/data/bake-flutter/"
  - "docs/research/ui-gates-2026-12-13.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gates.sh and gates_lib.py cover the nine shell sections; a section that did not run FAILs
- [x] #2 full table run on the lab Mac mini, numbers in docs/research/ui-gates-2026-12-13.md
- [x] #3 INFO pixel refs blessed for hero, characters, orders
<!-- AC:END -->
