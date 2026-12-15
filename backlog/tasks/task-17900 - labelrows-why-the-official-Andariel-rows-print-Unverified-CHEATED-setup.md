---
id: TASK-17900
title: 'labelrows: why the official Andariel rows print Unverified CHEATED setup (diagnosis and proposal)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T12:00:00Z'
updated_date: '2026-12-08T12:00:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: medium
ordinal: 735000
card: "labelrows"
no_milestone: "diagnosis only, no code"
branch: agent/labelrows
lane: next
verified: U
owns:
  - "docs/probes/official-rows-label-2026-12-08.md"
evidence: "ledger.jsonl and cheats.jsonl of Sorceress seed 9300 on the M4 read; internal/scenario/setup.go and runlabel.go read; no code run"
result: "Diagnosis in docs/probes/official-rows-label-2026-12-08.md: not a classifier bug; the town rows write level, purse, belt, merc, quests, waypoints beyond the gear tier, so CHEATED by the written definition; labels-and-claims.md line 22 conflicts with section 1. Owner decision A/B/C proposed. No code changed. Not verified live (read-only)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: all 36 official Andariel cells print Unverified. Done when: cause and a proposal are written down.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 doc names the writes, quotes the rules, classifies the cause
- [x] #2 proposal and owner decisions listed
<!-- AC:END -->
