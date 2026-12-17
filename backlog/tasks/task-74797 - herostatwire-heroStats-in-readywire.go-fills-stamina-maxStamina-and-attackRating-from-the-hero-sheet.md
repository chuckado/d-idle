---
id: TASK-74797
title: >-
  herostatwire: heroStats in readywire.go fills stamina, maxStamina and
  attackRating from the hero sheet
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-17T04:47:00Z'
updated_date: '2026-12-17T05:42:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-19
dependencies:
  - TASK-74781
priority: low
ordinal: 68946000
card: "herostatwire"
branch: agent/herostatwire
lane: next
verified: U
owns:
  - "cmd/d2bot/readywire.go"
  - "cmd/d2bot/readywire_test.go"
exclusive: []
contracts: []
result: 'merged, not verified live. heroStats fills Stamina, MaxStamina and AttackRating from the sheet (nil when absent); AttackRating is whatever HeroSheet.AttackRating holds (raw stat 19 until card herostatar).'
evidence: 'go test ./cmd/d2bot TestFillSheetStats (helper fillSheetStats; Sorceress and Paladin, with and without)'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator order 2026-12-16: lane-api's herostatapi (TASK-74781) serves stamina/maxStamina/attackRating only if the bot fills them. Build the branch after 74781 is on main or stack on agent/herostatapi. Consumer: ui card 74782.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 inside 'if sh, ok := runner.Sheet(); ok {' heroStats sets Stamina and MaxStamina when sh.HasStamina and AttackRating when sh.HasAttackRating, using the real field names of watch's heroStats from herostatapi (74781); an absent stat stays absent (nil/omitted), never a zero; test on two builds (Sorceress and Paladin) with and without the stats; ships ON
- [x] #2 result says merged, not verified live (no live screen comparison); not a play change, may merge at any time once 74781 is on main
<!-- AC:END -->
