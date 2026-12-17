---
id: TASK-74795
title: >-
  ladderrwnote: soak-gates and run-labels say baselines up to 2026-12-16 ran
  with items.ladderRunewords 0
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T03:48:00Z'
updated_date: '2026-12-17T06:31:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 68945000
card: "ladderrwnote"
no_milestone: "doc line for coordinator"
branch: agent/ladderrwnote
lane: next
ship: on
result: "merged; doc only (one line in soak-gates.md and run-labels.md); nothing to verify live"
evidence: docs only; python3 -I tools/ci/docs_hygiene.py clean
verified: U
owns:
  - "docs/process/soak-gates.md"
  - "docs/process/run-labels.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-16, doc only, after the dark-ledger cards.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one line in each doc: baselines taken up to 2026-12-16 (including the 12-16 earned Andariel drain, deaths 41/37, boss-run 44/36) ran with items.ladderRunewords 0; from the merge of ladderrw on, d2d starts get --ladder-runewords unless a scenario sets the knob to 0; comparisons across that line must say so
- [x] #2 tools/preflight-local.sh clean
<!-- AC:END -->
