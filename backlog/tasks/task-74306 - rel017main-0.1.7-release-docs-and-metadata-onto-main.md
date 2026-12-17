---
id: TASK-74306
title: 'rel017main: 0.1.7 release docs and metadata onto main'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T13:54:00Z'
labels:
  - docs
  - chore
  - lane-ship
dependencies: []
priority: medium
ordinal: 68719000
card: "rel017main"
no_milestone: "release bookkeeping"
branch: agent/rel017main
lane: next
verified: U
evidence: "merged via queue #3081 (commit d33ff4f, 2026-12-12); not verified live"
owns:
  - "release/release.json"
  - "release/gates.json"
  - "docs/releases/0.1.7.md"
  - "docs/probes/waiver-G1-0.1.7-2026-12-11.md"
  - "docs/probes/waiver-G2-0.1.7-2026-12-11.md"
  - "docs/probes/mac-soak-0.1.6-rc-bound-2026-12-11.md"
  - "docs/probes/update-drill-real-2026-12-11-macos.md"
result: "Brought the 0.1.7 notes, G1/G2 waivers, Mac soak and update drill evidence, the release.json bump (0.1.7, seq 8, stable) and the G1-G3 gate edits onto main. Not verified live (docs only)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: step J, main carries the published 0.1.7 release docs and metadata. Done when: the files are on main; gates.json keeps main's ship_digest fields.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Release files from release/0.1.7-prep4 on main
<!-- AC:END -->
