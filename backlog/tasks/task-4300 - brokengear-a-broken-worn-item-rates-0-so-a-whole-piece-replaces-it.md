---
id: TASK-4300
title: 'brokengear: a broken worn item rates 0, so a whole piece replaces it'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-06T21:00:00Z'
updated_date: '2026-12-06T21:00:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
  - lane-bot
dependencies: []
priority: high
ordinal: 739500
card: "brokengear"
no_milestone: "bug found in the earned Paladin run seed 2601"
branch: agent/armorrebuy
lane: next
verified: U
owns:
  - "internal/leveler/equip.go"
  - "internal/leveler/broken_test.go"
  - "docs/research/earned-defence-collapse-2026-12-06.md"
evidence: "go test -p 1 ./internal/leveler ok (Paladin and Sorceress); job 20261206-183352-61d8d-c306c6 log timeline in docs/research/earned-defence-collapse-2026-12-06.md"
result: "Cause (log of job 20261206-183352-61d8d-c306c6): worn armor wore out with no repair (manual repair mode, no Repair now press in a Proving Ground run) and the leveler rated broken pieces at full value, so the corpse put the same broken set back and nothing replaced it; seven worn slots read defence 5 from clvl 17. Now Leveler.gearState rates a worn item at durability 0 as 0 (pinned slots untouched) and drops broken pack items, so Equip wears a whole spare and the gear shop buys a replacement. Class-free, no knob, no build-specific data. Offline only (Paladin and Sorceress tests); NOT verified live: re-run the earned Paladin seed 2601 and watch def at zone entry. Repair of unattended earned runs is left open for the user (docs/research/earned-defence-collapse-2026-12-06.md)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the earned Paladin (seed 2601) fell from defence 58 to 5 between clvl 10 and 17 wearing all seven armor slots: durability ran out (no repair: the player's manual mode, nobody presses Repair now in a Proving Ground run) and the leveler rated broken pieces at full value, so no spare or vendor piece replaced them. Done when: a broken worn item rates 0 and a whole piece replaces it, for two classes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Broken worn item rated 0, broken pack item never planned (Paladin and Sorceress test)
- [x] #2 Timeline and cause written in docs/research/earned-defence-collapse-2026-12-06.md
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
