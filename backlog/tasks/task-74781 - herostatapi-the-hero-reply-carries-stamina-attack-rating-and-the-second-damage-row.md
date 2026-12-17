---
id: TASK-74781
title: 'herostatapi: the hero reply carries stamina, attack rating and the second damage row'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-17T03:19:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-19
dependencies:
  - TASK-74780
priority: medium
ordinal: 68942000
card: "herostatapi"
partial: true
partial_reason: "AC2 fixture half (ui/test/fixtures/hero.json) is lane-ui card 74782; the second damage row is not served (U, empty)"
branch: agent/herostatapi
lane: next
verified: U
result: "merged, not verified live: /api/hero stats gains stamina, maxStamina, attackRating (omitempty); damage2 not served"
evidence: "go test -p 1 ./internal/watch (TestHeroStatsSheetFields, contract shapes), UPDATE_CONTRACT regen additions only"
owns:
  - "internal/watch/hero.go"
  - "internal/watch/herosheet_test.go"
  - "internal/watch/contract_test.go"
  - "internal/watch/testdata/contract/hero-paladin.shape"
  - "internal/watch/testdata/contract/hero-sorceress.shape"
  - "docs/watch-api.md"
exclusive: []
contracts:
  - "docs/watch-api.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Second link of the Hero empty-boxes chain (bot TASK-74780 first, ui card after). The ui lane needs: GET /api/hero, under stats: stamina {cur,max} ints, attackRating int, damage2 {min,max} (or the names the bot card finds); each absent when not read, never zero. Adjust names to the bot result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 GET /api/hero adds optional fields stamina, maxStamina, attackRating (second damage row not served, U); documented in docs/watch-api.md, shape goldens updated
- [ ] #2 python3 -I ui/tools/wirecheck.py stays green with the new paths pinned; fixture ui/test/fixtures/hero.json carries them
<!-- AC:END -->
