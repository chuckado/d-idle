---
id: TASK-19905
title: 'reachtriage: charstats from the extracted table and triage of the reach flags'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T16:00:00Z'
labels:
  - bot
  - model-check
  - merged-not-verified
milestone: m-21
dependencies:
  - TASK-19904
priority: medium
ordinal: 18204000
card: "reachtriage"
branch: agent/reachtriage
lane: next
verified: U
result: "internal/reach/charstats.json is now generated from the extracted charstats.txt (go run ./cmd/reachcheck -gen-charstats TSV; TestCharstatsMatchExtract; VERIFIED gains, base stats and StatPerLevel for all 7 classes; one S row corrected: Assassin ManaPerMagic 7). Level 1 life and mana are NOT charstats columns and stay S (Sorceress V). docs/probes/reachtest-triage-2026-12-08.md triages the 131 known flags: 39 REAL, 92 GEAR-DEPENDENT (60 life gear allowance, U), the planner tests floors against live max life with gear; proposed fixes only, none applied. Offline, not verified live."
controls: TODO
owns:
  - "internal/reach"
  - "cmd/reachcheck"
  - "docs/probes/reachtest-triage-2026-12-08.md"
  - "backlog/tasks/task-19904 - reachtest-offline-check-that-every-build-table-reaches-the-road-life-floors.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the reachtest class table was hand-written (S) and its 131 known flags were not triaged. Done when: gains come from the extracted charstats table and every flag has a verdict.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 charstats.json generated from the extracted charstats.txt with a generator and a golden test, tagged VERIFIED with the source
- [x] #2 triage doc with a verdict per flag and proposed data fixes for the REAL ones (not applied)
- [x] #3 reach tests green, two classes in the generator test
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
