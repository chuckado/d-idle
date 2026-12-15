---
id: TASK-71920
title: 'softarm: softened-rules arm on the shipped engine (research doc)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T04:58:00Z'
updated_date: '2026-12-15T21:16:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: medium
ordinal: 68717000
card: "softarm"
branch: agent/softarm
lane: next
verified: U
evidence: "merged via queue #3073 (commit 8e513f9, 2026-12-12); not verified live"
owns:
  - "docs/research/softened-arm-experiment-2026-12-12.md"
exclusive: []
contracts: []
result: "Docs only, nothing run. R1 (route.kitRelaxMin), R4 (quests.andarielGateLevel), R11 (bot.repeatSiteEscalate) are knob-testable on pin e882f88b with no hash change; R2, R3 (code) and R5 (quest data) are not. Arm plan, merge line and commands in the doc; not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: test the death-rules design without the 0.1.9 hash change. Done when: the plan doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc names which of R1..R11 are knob-testable on pin e882f88b and which need code
- [x] #2 Arms, seeds, measures, merge criterion and exact row JSON and command lines for one night, not run
<!-- AC:END -->
