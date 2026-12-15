---
id: TASK-2095
title: 'seqend: SQ end tick from MonSeq rows with d2-recon G formulas'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 2095000
no_milestone: "research side card"
card: "seqend"
branch: agent/decompwork
lane: next
verified: offline
owns:
  - "docs/research/priorart/sq-end-tick.md"
evidence: "d2-recon timing.md F2, G2, G3 formulas recomputed in Python for 9, 12, 18, 19 rows: SQ one more than SC every time"
result: "docs/research/priorart/sq-end-tick.md: the 19 against 18 is explained: the sequence end test (+0x48 < 1) has no look ahead, the plain test (+0x48 <= +0x44 + rate) looks one step ahead, so SQ ends one frame after SC for the same count. Row count off by one is refuted (G1, G2). Not run: the fork's mode_rates oracle (fork checkout not on the worker host); rate interaction for SQ is open."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the fidelity open items card. Why: proposed by docs/research/priorart/engine-knowledge-2026-12-05.md (card priorartengine). Done when: explains or refutes 19 against 18.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SQ end tick from MonSeq rows with d2-recon G formulas
- [x] #2 explains or refutes 19 against 18
<!-- AC:END -->
