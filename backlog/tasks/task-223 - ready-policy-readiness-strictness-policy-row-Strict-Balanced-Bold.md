---
id: TASK-223
title: 'ready-policy: readiness strictness policy row (Strict, Balanced, Bold)'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-11-09T14:27:00Z'
updated_date: '2026-11-10T16:54:00Z'
labels:
  - watch
  - feature
  - fidelity
  - parked
  - lane-api
milestone: m-25
dependencies:
  - TASK-214
priority: low
ordinal: 172000
card: "ready-policy"
owns:
  - "internal/watch/funwire.go"
exclusive: []
contracts: []
lane: parked
lane_note: "status Deferred (no result line)"
result: "Not delivered; the two boxes were unticked because no code backs them. The card owns internal/watch/funwire.go, which only mounts the readiness route (funwire.go:145-146 field, :774-775 handler); no Strict/Balanced/Bold readiness policy row or knob exists in internal/ or data/. The nearest thing is a different dial in data/questboard/readiness.json:3-7 (cautious/balanced/bold, defaultDial balanced). Parked (Deferred) until a Nightmare character exists. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S

Source: docs/research/player-power.md Part 3.4 (TASK-214 follow-up). Player-chosen margin shift like the stance row. Done when the row exists and the default changes nothing.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 "Readiness strictness" policy row with per-class knob values; default changes nothing
- [ ] #2 Build flexibility: checks, floors and boss rows are data (per class and difficulty), no class or skill literal in Go; tests run with Paladin and Sorceress; an unknown class or table is an error naming it
<!-- AC:END -->

## Implementation Notes

<!-- SECTION:NOTES:BEGIN -->
Parked in the 2026-11-10 true-up: Normal Act 1 does not need the readiness rows (beta review section 8); revisit when a Nightmare character exists.
<!-- SECTION:NOTES:END -->
