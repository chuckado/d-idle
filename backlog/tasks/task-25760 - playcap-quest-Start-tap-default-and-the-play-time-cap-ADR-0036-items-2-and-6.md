---
id: TASK-25760
title: >-
  playcap: quest Start tap default and the play-time cap (ADR 0036 items 2 and
  6)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-09T20:51:00Z'
updated_date: '2026-12-09T21:34:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
dependencies: []
priority: high
ordinal: 25628000
card: "playcap"
no_milestone: "0.1.6 feature card of ADR 0036"
branch: agent/playcap
lane: next
ship: on
evidence: "log line 'play-time cap: N min without a player action' and GET /api/playcap in the app"
verified: U
result: "Play-time cap (data/playcap, 60 min, ON in the app; lab never parks): one clock from the player's last accepted dashboard POST, parks the hero idle in town at the cap, stored quest resumes on the next action, Needs-you row 'Parked: waiting for you' (launcher notifies once), GET /api/playcap. The quest Start tap is already the default (quests.autoAll 0). Not verified live. Release note: 'Your hero now checks in after an hour without you: it waits in town until you tap Start or any order.' Follow-up: Grind zone order, stay-in-safe-zone mode, Resume button in the panel."
owns:
  - "internal/playcap"
  - "data/playcap"
  - "internal/watch/playcapapi.go"
  - "internal/watch/playcapapi_test.go"
  - "internal/watch/funwire.go"
  - "internal/watch/testdata/glancepanels"
  - "internal/bot/playcap.go"
  - "internal/bot/playcap_test.go"
  - "internal/bot/goal.go"
  - "internal/bot/runner.go"
  - "cmd/d2bot/playcapwire.go"
  - "cmd/d2bot/playcapwire_test.go"
  - "cmd/d2bot/glancewire.go"
  - "cmd/d2bot/behaviors.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/ladder.go"
  - "docs/playcap.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ADR 0036 items 2 and 6 (the choices are the player's; the hero checks in after an hour). Done when: the cap parks and resumes, the dashboard says so, tests pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Play-time cap clock with fake-clock tests (parks once, a player action resets, auto-start does not, off and lab never park)
- [x] #2 Runner parks the hero in town (idle) at the cap and resumes the stored quest on the next action; two classes
- [x] #3 Dashboard: GET /api/playcap, Resume route, Needs-you row Parked: waiting for you (launcher notifies once); DOM golden
- [x] #4 Quest Start tap is the default (quests.autoAll off) confirmed; Grind zone order listed as follow-up
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
