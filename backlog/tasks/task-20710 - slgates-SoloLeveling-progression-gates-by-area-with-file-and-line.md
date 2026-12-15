---
id: TASK-20710
title: 'slgates: SoloLeveling progression gates by area with file and line'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T11:00:00Z'
updated_date: '2026-12-08T11:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 736000
card: "slgates"
no_milestone: "user directive 2026-12-08: trust prior art on progression gates"
branch: agent/slgates
lane: next
verified: U
owns:
  - "docs/research/priorart-sololeveling-gates-2026-12-08.md"
evidence: "docs only: local read-only clone of SoloLeveling e938a70, file and line cited per row, file read-status table in the doc; no game run"
result: "About 110 rows in four areas (roads, bosses and kits, combat and safety, town economy gear respec and allocation) with rule, file:line, our equivalent and confidence; the ten most surprising rules; a read-status table (cube, runeword and 21 final build files not read). New findings over the two earlier SoloLeveling docs include the gold-gated Teleport, the belt-empty town trip trigger, the potion pickup difficulty filter and a likely double penalty subtraction in the Andariel and Baal resist tests. Not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: user directive 2026-12-08 to re-evaluate all progression gates against prior art. Done when: every gate-like rule in SoloLeveling is a row with file and line, and the read status of each file is stated.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Rows by area A to D with rule, file:line, our equivalent, confidence
- [x] #2 Read-status table per file and a top-10 surprising rules summary
<!-- AC:END -->
