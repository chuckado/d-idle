---
id: TASK-2641
title: 'solidstatus: Paladin and Sorceress Andariel status on main 2026-12-06 (11 and 12 of 12)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T15:23:00Z'
labels:
  - docs
  - probe
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 2453000
card: "solidstatus"
no_milestone: "status probe"
branch: agent/solidstatus
lane: next
verified: live
result: "Fresh runner-judged arena cells on origin/main 2c5295ec7, same M4 host, writes after start 0: Paladin clvl 18 11 of 12 (62 to 100), Sorceress clvl 18 12 of 12 (74 to 100); the one Paladin miss is a nav stall (never started the boss run). Kit-solid arena evidence only, not an official row. Table of all earlier probes and release-gate gaps in docs/probes/solid-status-2026-12-06.md."
controls: TODO
owns:
  - "docs/probes/solid-status-2026-12-06.md"
  - "data/seeds/heldout.d/solidstatus.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 status table written
- [x] #2 fresh 12-seed cells run, runner judged
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
