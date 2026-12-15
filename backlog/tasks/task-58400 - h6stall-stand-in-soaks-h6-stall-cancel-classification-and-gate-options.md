---
id: TASK-58400
title: >-
  h6stall: stand-in soaks h6 stall, cancel classification and gate options
  (0.1.6 rc)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T13:40:00Z'
updated_date: '2026-12-15T20:56:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: high
ordinal: 58400000
card: "h6stall"
no_milestone: "soak evidence diagnosis"
branch: agent/h6stall
lane: next
verified: U
evidence: "merged via queue #2904 (commit 63edcb0, 2026-12-11); not verified live"
owns:
  - "docs/probes/standin-soaks-h6-stall-2026-12-11.md"
exclusive: []
contracts: []
result: "docs/probes/standin-soaks-h6-stall-2026-12-11.md (addendum to h6diag): Blood Raven attempts ended by the bot's own safety town portal are classified cancelled-from-outside (brEnd refunds, attempt.Classify Void/Harness), so G looped 8 uncounted attempts; E's two counted chickens raised the wait to clvl 12 and the board closed the chunk at 05:54. F vs G: same bundle/cfg/harness, fight variance only. Recommends fix + one stand-in rerun per platform. Docs only, nothing build-specific; not verified live (read from run files and source)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Read-only follow-up to h6diag: code cause of the uncounted Blood Raven attempts, per-hour pace of run E, F vs G difference and the 0.1.7 gate options. Done when the doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the doc cites log lines with timestamps for runs E, G, F, C and the source lines of the cancel classification
- [x] #2 the doc lists the gate options for G2/G3 stand-in evidence with for/against and a recommendation
<!-- AC:END -->
