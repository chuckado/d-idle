---
id: TASK-1538
title: >-
  bossstage: boss encounter rows as data, staging portal before the pull and a
  boss chicken line
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T04:32:00Z'
updated_date: '2026-12-03T05:12:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 709000
card: "bossstage"
no_milestone: "follow-up of the fableboss review G1 G2 G10"
branch: agent/bossstage
lane: next
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/encounter_test.go"
  - "internal/boss/run.go"
  - "cmd/d2bot/boss.go"
  - "internal/combat/bossrow_test.go"
  - "docs/boss-staging.md"
exclusive: []
contracts: []
result: "Offline only, not verified live. internal/boss/encounters.json (Andariel enabled, Duriel and Mephisto stubs), runner stage/retreat/boss chicken line, FightTuner in cmd/d2bot; duel sim for Paladin and Sorceress shaped heroes. Build-specific data: encounters.json (boss side). The adapter Stager (cast portal without entering, heal/refill/return) is NOT built: the row is inert live until it is."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: review G1 G2 G10 (leave-game overrides the boss script, no portal before the pull, tactics not data) plus the user's staging practice of 2026-12-02. Done when: the Andariel row drives the runner offline for two builds; the adapter Stager is the follow-up (docs/boss-staging.md).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 encounters.json row for Andariel (staging, portal before pull, retreat line, boss chicken line) loaded by boss name, no boss or class literal in Go
- [x] #2 runner opens a portal at staging before the pull, retreats through it under the retreat line, leave-game only as last resort; capped trips
- [x] #3 offline sim for Paladin and Sorceress shaped heroes passes; Duriel and Mephisto stubs carry the user's staging text
- [x] #4 vet, go test -short of internal/boss internal/combat cmd/d2bot, tools/ci/check.sh
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
