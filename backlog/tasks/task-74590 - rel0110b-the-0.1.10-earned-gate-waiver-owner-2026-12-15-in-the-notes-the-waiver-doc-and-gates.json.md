---
id: TASK-74590
title: >-
  rel0110b: the 0.1.10 earned-gate waiver (owner 2026-12-15) in the notes, the
  waiver doc and gates.json
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T03:46:00Z'
updated_date: '2026-12-16T04:06:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 68847000
card: "rel0110b"
no_milestone: "owner decision 2026-12-15: the 0.1.9 earned-gate waiver carries over to 0.1.10"
branch: agent/rel0110b
lane: now
verified: U
owns:
  - "docs/probes/waiver-G1-0.1.10-2026-12-15.md"
  - "docs/releases/0.1.10.md"
  - "release/gates.json"
exclusive: []
contracts: []
result: "Waiver doc written, notes and G1 updated; not verified live (docs/json only). Stale 0.1.9 wording left in gates.json: G2 title 'not run for 0.1.9 yet', G3 same, G4 same, G5 'Update path drill ... (0.1.8 to 0.1.9' and its files glob update-drill-real-0.1.9-*; top-level soaked_version 0.1.9 is intentional."
evidence: "bash tools/didle-gate-check.sh didle-v0.1.10 runs, G1 MET (waived); leakcheck 0 hits"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner popup 2026-12-15 ~22:30 EST on the 0.1.10 rc: the earned Act 1 gate (5 of 10 Andariel kills) is not met and the waiver CARRIES OVER like 0.1.9 (the rc is a test version; say it plainly). rel0110 (TASK-74589, merged #3370) left 'OWNER DECISION NEEDED' in docs/releases/0.1.10.md and gates.json G1 still pointing at the 0.1.9 waiver. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/waiver-G1-0.1.10-2026-12-15.md exists in the style of docs/probes/waiver-G1-0.1.9-2026-12-14.md: owner decision 2026-12-15 via popup (answer: carry the 0.1.9 waiver over), what the gate required, the evidence that exists (earned Paladin runs: 0 of 2 baseline 12-14; 0 of 2 judged with P1 only 12-15; with P2-P4 on in a lab config not the shipping default: seed 6102 GREEN, 6101 RED, 6103 RED, 6104 RED, 6100 VOID, 6105 unfinished at the window end: take counts from files you read, docs/probes/earned-andariel-recert-2026-12-15.md for the P1-only run and say NOT VERIFIED for the P2-P4 numbers unless a results doc exists on main), that the rc is a test version, and that stable needs the gate or a new owner decision
- [x] #2 docs/releases/0.1.10.md: the OWNER DECISION NEEDED line is replaced by a plain statement that the owner waived the earned gate for this rc on 2026-12-15 (link to the waiver doc), the rest unchanged; release/gates.json: G1's files entry points at the new waiver doc and its title says WAIVED for 0.1.10 (owner 2026-12-15); G2-G5 wording is NOT touched but a note in the card result lists their stale 0.1.9 mentions; bash tools/didle-gate-check.sh didle-v0.1.10 still runs; leakcheck and tools/preflight-local.sh clean
<!-- AC:END -->
