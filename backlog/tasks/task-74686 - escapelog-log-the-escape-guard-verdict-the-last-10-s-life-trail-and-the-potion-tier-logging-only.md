---
id: TASK-74686
title: >-
  escapelog: log the escape-guard verdict, the last-10 s life trail and the
  potion tier (logging only)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T21:22:00Z'
updated_date: '2026-12-16T22:28:00Z'
labels:
  - bot
  - bug
  - lane-bot
milestone: m-19
dependencies: []
priority: medium
ordinal: 68911000
card: "escapelog"
branch: agent/escapelog
lane: next
verified: U
owns:
  - "internal/combat/safety.go"
  - "internal/combat/safety_test.go"
  - "internal/combat/castguard_test.go"
  - "internal/bot/autopsy.go"
  - "internal/bot/autopsy_test.go"
  - "internal/bot/observe.go"
  - "internal/combat/fighter.go"
  - "internal/combat/reflex.go"
  - "internal/combat/escapelog.go"
  - "cmd/d2bot/adapters.go"
exclusive: []
contracts: []
result: "merged, not verified live. Logging only: Decide and every threshold unchanged."
evidence: "go test -p 1 ./internal/combat ./internal/bot on the worker host; TestEscapeBlockedNamesGuardAndLeavesDecideAlone, TestAutopsyLifeTrailAndPotionTiers (Sorceress and Paladin)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: docs/probes/deathsum-2026-12-16.md (36 of 39 deaths end with lastSafety drink-life, TP scroll in the kit, no portal cast; melee cast guard suspected, U). Measurement first: rides in the next earned runs (Sorceress 00:00). Do not change chicken thresholds. The behaviour card (escape earlier / portal despite melee) is cut afterwards from the data. Owns list is a first guess, the worker narrows it to what the change needs (docs/probes doc only to correct its U tag if the log settles it, otherwise drop).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 when the safety layer wants to escape (portal/chicken) and does not, one log line names the guard that blocked (melee cast guard or other), hero life, enemies adjacent and whether a portal scroll is in the kit
- [x] #2 the character died line (or a line next to it) carries the per-second life trail for the last 10 s and the potion tier drunk; logging only, no behaviour or threshold change; tests for two builds (Sorceress and Paladin); card result says merged, not verified live
<!-- AC:END -->
