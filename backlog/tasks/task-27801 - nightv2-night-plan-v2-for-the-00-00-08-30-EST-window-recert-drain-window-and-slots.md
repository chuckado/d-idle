---
id: TASK-27801
title: >-
  nightv2: night plan v2 for the 00:00-08:30 EST window, recert drain window and
  slots
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T14:46:00Z'
updated_date: '2026-12-15T20:42:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 27611000
card: "nightv2"
no_milestone: "owner decision 2026-12-10: new night window"
branch: agent/nightv2
lane: next
verified: U
evidence: "merged via queue #2674 (commit c99cbbe, 2026-12-10); not verified live"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/bossarena.sh"
  - "docs/probes/night-plan-v2-2026-12-10.md"
  - "docs/probes/night-plan-2026-12-10.md"
  - "docs/probes/standin-soak-tonight-2026-12-10.md"
  - "docs/probes/placer-live-2026-12-10.md"
  - "docs/probes/pg-nightly-red-2026-12-10.md"
  - "docs/probes/andyrecert-runbook.md"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/andyrecert.py"
  - "tools/provingground/andyrecert_test.py"
  - "data/seeds/heldout.d/andyrecert.json"
  - "backlog/tasks/task-27520 - andyrecert-G1-recertification-of-Andariel-kills-on-the-shipped-engine-20-control-rows.md"
result: "Drain parametrized (ANDY_WIN_START/END, ANDY_SLOTS, start-by needs, ttl-kill marks not a try), soak launcher moved to 00:00 start ttl 29400, night-plan-v2 written, old window text updated. Offline only: dry runs and bash -n; NOT verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-10, unlimited runs 00:00 to 08:30 EST. Done when: drain and docs match; no run made.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 andyrecert.sh drain takes window start/end and slots from env (defaults 00:00, 08:30, 6)
- [x] #2 night plan v2 written and old window text updated
<!-- AC:END -->
