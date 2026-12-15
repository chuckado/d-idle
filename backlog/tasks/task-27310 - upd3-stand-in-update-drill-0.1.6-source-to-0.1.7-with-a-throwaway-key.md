---
id: TASK-27310
title: 'upd3: stand-in update drill (0.1.6 source, throwaway key, 0.1.7) on Linux'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T15:00:00Z'
updated_date: '2026-12-10T15:00:00Z'
labels:
  - docs
  - research
milestone: m-14
dependencies: []
priority: low
ordinal: 27310000
card: "upd3"
branch: agent/upd3
lane: next
ship: on
evidence: "tools/updatedrill.sh run against a loopback mirror; record in the probe doc"
verified: U
owns:
  - "docs/probes/update-drill-standin-2026-12-10.md"
exclusive: []
contracts: []
result: "Docs only: docs/probes/update-drill-standin-2026-12-10.md records the update drill with a STAND-IN client (0.1.6 source, throwaway key, stub d2d) to a stand-in 0.1.7 on Linux: all six assertions pass once the staged update is applied by a start. The shipped 0.1.6 binary and release key are NOT exercised. Nothing published."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the shipped 0.1.6 client trusts only the embedded release key, so the update path cannot be drilled before publish. Done when: a stand-in client built from the tag with a throwaway key has been driven through update and rollback and the record says what it does and does not prove.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 probe doc with the build recipe, the run, the results and the limits, labelled STAND-IN
<!-- AC:END -->
