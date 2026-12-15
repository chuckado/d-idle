---
id: TASK-65208
title: '66000: gatesdesign2: correct merc wiring facts in farm gates design note'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T19:06:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 64602000
card: "66000"
no_milestone: "docs correction of a merged note, no initiative"
branch: agent/gatesdesign2
lane: next
verified: U
result: "docs-only correction, not run live (V: cited lines read on the probe branch and main). Records the mercUp() unknown-as-dead gap."
owns:
  - "docs/research/farm-gates-extension-design-2026-12-11.md"
exclusive: []
contracts: []
evidence: "docs/research/farm-gates-extension-design-2026-12-11.md on origin/main"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the merged gates design note (#2956) said task.MercAlive has no production assignment; it is assigned in cmd/d2bot (d2dwire.go:100, mercwire.go:158). Done when: the note carries the corrected wiring facts and the mercUp() unknown-as-dead gap.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Design note states task.MercAlive is assigned in production with file:line
- [x] #2 Design note records unknown-read-as-dead gap in mercUp()
<!-- AC:END -->

