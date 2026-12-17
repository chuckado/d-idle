---
id: TASK-74614
title: 'earnedfixes: earned Paladin Andariel run on main with stageretreat and gatekitwait, collect per-seed table (lane-lab request)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T16:15:00Z'
labels:
  - docs
  - chore
  - lane-lab
milestone: m-14
dependencies: []
priority: high
ordinal: 68865000
card: "earnedfixes"
branch: agent/earnedfixes
lane: next
verified: U
owns:
  - "docs/probes/earned-andariel-fixes-2026-12-17.md"
exclusive: []
partial: true
partial_reason: "part 1 (12-16 drain, doc merged); part 2 needs tonight's earned runs (spares 6120-6123, Sorceress 6116-6118)"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: stageretreat and gatekitwait merged 2026-12-16 as 'merged, not verified live'; a behaviour change is Done only with an earned zero-write run (AGENTS.md). Worker host time: owner-approved window until 09:00 2026-12-17; later runs need his word.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 lane-lab ran Paladin seeds on a tip that contains #3388 and #3389 (spares 6120-6123, plus 6108/6109 of the 12-16 drain), results outside the repo, per-seed table with tip, run_label, writes after start, kills
- [ ] #2 the probe doc greps 'boss phase heroLife', 'boss decision kind=hold', 'act gate wall' and says whether each fired; written by a worker the coordinator briefs
<!-- AC:END -->
