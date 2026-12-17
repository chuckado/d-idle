---
id: TASK-74755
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
  - TASK-74754
priority: medium
ordinal: 68942000
card: "herostatapi"
branch: agent/herostatcards
lane: next
verified: U
owns:
  - "internal/watch/hero.go"
  - "internal/watch/hero_test.go"
  - "internal/watch/testdata/contract/hero-paladin.shape"
  - "internal/watch/testdata/contract/hero-sorceress.shape"
  - "docs/watch-api.md"
  - "ui/test/fixtures/hero.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Second link of the Hero empty-boxes chain (bot TASK-74754 first, ui card after). The ui lane needs: GET /api/hero, under stats: stamina {cur,max} ints, attackRating int, damage2 {min,max} (or the names the bot card finds); each absent when not read, never zero. Adjust names to the bot result.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 GET /api/hero adds optional fields (additive, absent when the bot does not read the value): stamina and maxStamina, attackRating, and the second damage row; names and JSON paths documented in docs/watch-api.md, shape goldens updated
- [ ] #2 python3 -I ui/tools/wirecheck.py stays green with the new paths pinned; fixture ui/test/fixtures/hero.json carries them
<!-- AC:END -->
