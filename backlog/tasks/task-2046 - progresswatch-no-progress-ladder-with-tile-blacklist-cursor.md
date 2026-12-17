---
id: TASK-2046
title: >-
  progresswatch: no progress ladder with tile blacklist, cursor item step and an
  in fight watch
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-15T21:18:00Z'
labels:
  - bot
  - bug
  - lane-bot
dependencies: []
priority: medium
ordinal: 802046
card: "progresswatch"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/progresswatch
lane: next
verified: U
evidence: "merged via queue #3112 (commit 54df8b9, 2026-12-12); not verified live"
result: "Pure ladder state machine in internal/nav/progresswatch.go (blacklist, random step, cursor drop, restart, in-fight watch, exemptions as data), unwired so no bot behaviour change; offline tests only, not verified live."
owns:
  - "internal/nav/progresswatch.go"
  - "internal/nav/progresswatch_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the neo incident (docs/probes/neo-incident-2026-12-05.md on agent/neoincident) was a fight inside a walk inside a fight with 0 attacks for 15 s. Koolo blacklists the last tile of a stuck path, steps randomly when no path exists, drops an item stuck on the cursor after 90 s and restarts after 3 minutes, with exemptions by last action (prior art doc 3.2). Done when: a ladder with those steps exists as a pure state machine with an in fight rule (attacks 0, life falling, hostiles adjacent for N seconds forces fight in place), tested with a wall and eight monsters. Coordinate with the neoincident fix owner; do not edit its files.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 State machine and tests for the ladder
- [x] #2 Scenario: wedged by eight monsters triggers fight in place within the bound, no fight nested deeper than one
- [x] #3 Exemptions list as data
<!-- AC:END -->
