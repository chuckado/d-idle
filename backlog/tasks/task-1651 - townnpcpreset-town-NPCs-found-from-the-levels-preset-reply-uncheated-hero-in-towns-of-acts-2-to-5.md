---
id: TASK-1651
title: 'townnpcpreset: town NPCs found from the level''s preset reply, uncheated hero in towns of acts 2 to 5'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-04T19:14:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 738000
card: "townnpcpreset"
no_milestone: "follow-up of the navreview card"
branch: agent/townnpc
lane: next
verified: U
owns:
  - "docs/probes/town-npc-presets-2026-12-04.md"
  - "docs/probes/townnpc/"
  - "internal/town/npcpreset.go"
  - "internal/town/npcpreset_test.go"
  - "internal/town/testdata/townnpc/"
  - "internal/town/acts.go"
  - "internal/town/npc.go"
  - "internal/town/seed_test.go"
exclusive: []
contracts: []
result: "Probe V; fix NPCPresets (merged); navbot landed the d2dworld call. Uncheated live row on the Mac M4: 0 writes after start, Ormus 255 and Alkor 254 dialogs opened and shop chores done from the preset with an empty unit table, tome quest word done by play; the runner verdict was RED only from a wrong assert of mine (fixed in the row), the green rerun was refused by the Mac capacity guard. Repair and Act 2 not run. Larzuk and Anya (Act 5) park with ErrNoNPCPreset (fork read needed)."
evidence: "docs/probes/town-npc-presets-2026-12-04.md"
controls: "claim: town NPC positions are in the level preset reply before rooms are up (label S until read); measured event: debug levelmonsters reply per act town, no rooms-up verb; entry: fresh throwaway hero, debug goto <town> only (position setup, CHEATED position: mechanics only); seeds: 11; judge: runner verdict on the uncheated drill row; can fail: test red on the recorded reply before the fix; rule: pass = NPC found and chore done with writes after start 0"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Act 3 town NPCs exist only once their room is up; the drills hide this with the setup verb. Done when an uncheated hero finds them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Probe: per act town, which NPCs exist and whether the replies carry positions, without a setup verb (table in docs/probes/town-npc-presets-2026-12-04.md)
- [x] #2 Fix: NPC positions from the reply, data in the town tables, tests red first on a recorded reply, two acts' towns
- [ ] #3 Verify uncheated: a hero in the Act 3 town shops, repairs, hands in a quest without the setup verb, writes after start 0
<!-- AC:END -->
