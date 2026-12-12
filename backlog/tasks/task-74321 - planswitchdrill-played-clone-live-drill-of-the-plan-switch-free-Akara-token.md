---
id: TASK-74321
title: 'planswitchdrill: played-clone live drill of the plan switch (free Akara token)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-12T16:20:00Z'
labels:
  - bot
  - drill
milestone: m-19
dependencies: []
priority: medium
ordinal: 68722000
card: "planswitchdrill"
branch: agent/planswitchdrill
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/planswitch-drill-2026-12-NN.md"
  - "data/darklaunch/respec.planSwitch.json"
exclusive:
  - "instance:i1"
  - "d2d-control-socket"
contracts: []
partial: true
partial_reason: "card only; the live drill needs a night window and a free hidden instance"
result: "card created; drill not run; needs a night window and a free hidden instance (owner go for the night)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Live run on a hidden instance (instance:i1 is a PROPOSAL: Palli in tools/instances.conf; confirm it is free) with a played clone hero and an UNUSED Normal respec token (never the canary, never CHEATED): lock plan A, press Switch on plan B, word 41 goes 0x2002 to 0x2001, base skills zero then re-spent per plan B
- [ ] #2 CRUTCH RULE: writes after start 0 (d2cheat ledger --since-run); no memory writes after the start, setup writes declared in the run record
- [ ] #3 Evidence file docs/probes/planswitch-drill-2026-12-NN.md with the readbacks and the ledger line
- [ ] #4 Decide the respec.planSwitch row enable criteria from the evidence (flip lab default or extend review_by 2026-12-18 to 2026-12-25); same drill also informs respec.driver
<!-- AC:END -->
