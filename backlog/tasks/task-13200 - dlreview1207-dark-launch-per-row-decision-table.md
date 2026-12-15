---
id: TASK-13200
title: 'dlreview1207: dark-launch per-row decision table'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T20:00:00Z'
updated_date: '2026-12-07T20:30:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 735000
card: "dlreview1207"
no_milestone: "ledger hygiene, one-off proposal"
branch: agent/dlreview1207
lane: next
verified: U
owns:
  - "docs/process/darklaunch-review-2026-12-07.md"
evidence: "tools/preflight-local.sh; python3 -I tools/darklaunch/check.py (darklaunch ok); python3 -I tools/darklaunch/report.py --state ''"
result: "docs/process/darklaunch-review-2026-12-07.md: one row per ledger file (54), counts, cap status, five owner-judgement rows. Proposal only: no knob, default, date or row changed. 0 ENABLE (no evidence), 12 EXTEND, 7 REMOVE (already retired), 25 GRADUATE (already default-on, stale), 10 KEEP by_design. Not verified live (docs only)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner approved a propose-then-approve-once method for the dark-launch rows (2026-12-07). Done when: a per-row decision table exists and nothing else changed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Per-row table for every data/darklaunch row with default, criteria, evidence, recommendation, risk, new date
- [x] #2 Counts, cap status and the five owner-judgement rows
<!-- AC:END -->
