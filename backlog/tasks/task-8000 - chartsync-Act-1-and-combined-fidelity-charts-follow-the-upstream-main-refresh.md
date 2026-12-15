---
id: TASK-8000
title: 'chartsync: Act 1 and combined fidelity charts follow the upstream-main refresh'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T18:00:00Z'
updated_date: '2026-12-07T18:00:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 800000
card: "chartsync"
no_milestone: "follows the Act 1 and Act 3 to 5 refresh cards (act1refresh, act345refresh)"
branch: agent/chartsync
lane: next
verified: U
owns:
  - "docs/research/data/act1-fidelity-chart.json"
  - "docs/research/data/fidelity-chart-act1-2.json"
  - "tools/research/check_act1_chart.py"
  - "docs/research/fidelity-matrix.md"
evidence: "python3 -I tools/research/build_fidelity_chart.py and the chart checkers (act1, combined, act3, act5) pass"
result: "Act 1 chart: Foul Crow Nest, Fetish, Arach rows now MATCH (0 of 3,000 on upstream main 32caac449): 18 MATCH, 0 DEVIATES, 5 UNTESTED; combined Acts 1, 2, 4 chart rebuilt: 42 MATCH, 3 DEVIATES (Act 2, not re-run), 60 UNTESTED; matrix MA08 and ledger text carry an update line. Docs and data only; no live game."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
The Act 1 refresh card does not edit charts. Bring the Act 1 chart, the combined chart and the matrix rows that name the three Act 1 DEVIATES rows in line with the refresh.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Act 1 chart verdicts for F6, F16, F17 match the refresh; checker tally 18 / 0 / 5
- [x] #2 Combined chart rebuilt with build_fidelity_chart.py and its checker passes
- [x] #3 fidelity-matrix.md rows naming the three DEVIATES rows carry the update
<!-- AC:END -->
