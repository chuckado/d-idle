---
id: TASK-1816
title: 'act1matrix: Act 1 fidelity matrix rows, Andariel rows, chart data'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735000
card: "act1matrix"
no_milestone: "docs follow-up of monfid1 and fidstatic"
branch: agent/act1matrix
lane: next
verified: U
owns:
  - "docs/research/fidelity-matrix.md"
  - "docs/research/data/act1-fidelity-chart.json"
  - "tools/research/check_act1_chart.py"
evidence: "python3 -I tools/research/check_act1_chart.py"
result: "docs only, nothing run live. fidelity-matrix rows MA06 to MA13 updated from the Act 1 audit and night run (15 MATCH, 3 DEVIATES, 5 UNTESTED of 23 families), new Andariel rows MA14 to MA17 from the static and corrected dynamic reviews, ledger.tsv change proposal at the end of the matrix (rule-coverage.md is generated, not edited); chart data docs/research/data/act1-fidelity-chart.json (23 families x 11 layers, kill-share weights) checked by tools/research/check_act1_chart.py. Matrix totals tables not recounted."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Act 1 monster audit (monfid1 plus its night run) and the Andariel static and dynamic reviews changed the verdicts behind rows MA06 to MA13 of the fidelity matrix. Done when: those rows and new Andariel rows carry the audited text, and the chart data of the 23 Act 1 families is checked in with a validator. docs/coverage/rule-coverage.md is generated from docs/coverage/ledger.tsv and is not edited here.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fidelity-matrix MA06-MA13 and the Andariel rows updated from the audits
- [x] #2 chart JSON with 23 families validated by tools/research/check_act1_chart.py
<!-- AC:END -->
