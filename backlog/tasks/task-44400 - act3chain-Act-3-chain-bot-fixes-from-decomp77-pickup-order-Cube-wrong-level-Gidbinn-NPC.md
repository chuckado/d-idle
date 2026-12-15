---
id: TASK-44400
title: 'act3chain: Act 3 chain bot fixes from decomp77 (part pick-up order, Flail radius, Cube from stash, wrong-level object error, Gidbinn to Ormus)'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T23:00:00Z'
updated_date: '2026-12-10T23:00:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 4440000
card: "act3chain"
no_milestone: "bot-only fixes for the Act 3 chain risks that decomp77 ranked; no new feature"
branch: agent/w-act3chain
lane: next
verified: U
owns:
  - "internal/task/act2.go"
  - "internal/task/act3.go"
  - "internal/task/act3_test.go"
  - "internal/task/openandtake_test.go"
  - "internal/bot/task.go"
  - "internal/bot/act3chain_test.go"
  - "internal/quest/dialog.go"
  - "internal/talk/tables.go"
  - "data/questboard/act3.json"
  - "cmd/d2bot/objects.go"
  - "cmd/d2bot/objects_wronglevel_test.go"
  - "data/stepgrounds/steps.json"
  - "docs/probes/quest-step-catalogue.md"
  - "internal/watch/testdata/quests/awaiting-paladin.json"
  - "internal/watch/testdata/quests/awaiting-sorceress.json"
  - "internal/watch/testdata/quests/next-alldone-paladin.json"
  - "internal/watch/testdata/quests/next-alldone-sorceress.json"
  - "internal/watch/testdata/quests/next-level-paladin.json"
  - "internal/watch/testdata/quests/next-level-sorceress.json"
  - "internal/watch/testdata/quests/offers-paladin.json"
  - "internal/watch/testdata/quests/offers-sorceress.json"
  - "internal/watch/testdata/quests/offers-ether-paladin.json"
  - "internal/watch/testdata/quests/offers-ether-sorceress.json"
  - "internal/watch/testdata/quests/running-paladin.json"
  - "internal/watch/testdata/quests/running-sorceress.json"
exclusive: []
contracts: []
evidence: "docs/research/decomp77-act3-chain-2026-12-10.md B1, B3, B4, B6, B8; offline fakes only"
result: "B4: openAndTake picks up first, clicks only when nothing lies there. B3: the Flail pick-up radius is 60 (table questPickupRadius, U). B6: the Cube counts in pack, stash and cube slot. B8: findNear fails at once with a named wrong-level error from quest.ObjLevels (V run decomp77). B1 partly: the Gidbinn is g33 (not d33) and bladeNodes talks to Ormus; the board data data/questboard/act3.json now hands in to Ormus too (giver, handInStep ormus, steps; not hashed: effcfg stays bfaf8094fdc6; test TestGidbinnBoardHandInIsTheHandlersNPC). NOT done: the guardian-pack kill step (the game needs it for the drop, decomp77 Q8, but the pack's monster name is U, no data row). Red-before: see commit message. Not verified live."
---

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Part pick-up order and Flail radius (B3, B4), tests fail on the old code at runtime
- [x] #2 Cube read from stash and cube slot (B6)
- [x] #3 Wrong-level object search fails with a named error (B8)
- [x] #4 Gidbinn code g33 and Ormus hand-in in code; board data and guard kill reported, not changed (B1)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
