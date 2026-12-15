---
id: TASK-3010
title: 'officialtool: labmac.sh official, one command OFFICIAL rows on the Mac lab, and virtual_min from vtMs'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T16:30:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 2455000
card: "officialtool"
no_milestone: "follows officialcert (TASK-2838)"
branch: agent/officialtool
lane: next
verified: U
owns:
  - "tools/labmac.sh"
  - "tools/mac/official-mac.sh"
  - "cmd/d2scenario/restart.go"
  - "cmd/d2scenario/restart_test.go"
  - "docs/process/mac-lab.md"
evidence: "bash -n; go test ./cmd/d2scenario -run VirtualMin|Restart; M4: engine/data facts read match the officialcert values, bundle to a bare mirror and a clean clone at origin/main checked; M4 was at 5 of 4 slots, no game run"
result: "tools/labmac.sh official ROW --seeds/--seeds-file: dirty tree or HEAD off origin/main refused, bundle (incremental after the first) to a mirror on the Mac, clean clone, engine commit and data version read from the Mac's own records (exit 3 when missing), one attempt per seed, fetch writes ledger.jsonl and results.tsv. virtual_min 0.0 cause found (no pace line in a run under one wall minute) and fixed with a vtMs fallback. NOT verified: a full official run through the new command (M4 busy), the labrun launch line of the driver."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: officialcert needed a by-hand bundle clone and env exports. Done when: one command does it and virtual_min is explained.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 labmac.sh official with guards, bundle clone, facts from real records, ledger on fetch
- [x] #2 virtual_min 0.0 cause found and fixed with a test
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
