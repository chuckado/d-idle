---
id: TASK-50400
title: 'mercsell: merc hire route and the vault sell prompt (research)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-10T23:30:00Z'
updated_date: '2026-12-10T23:30:00Z'
labels:
  - ops
  - drill
dependencies: []
priority: medium
ordinal: 5040000
card: "mercsell"
no_milestone: "one-off research note"
branch: agent/mercsell
lane: next
verified: U
owns:
  - "docs/research/merc-and-sellprompt-2026-12-10.md"
exclusive: []
contracts: []
controls: "docs only; no game, no code"
evidence: "docs/research/merc-and-sellprompt-2026-12-10.md"
result: "Merc hire is a bot step (free Rogue claim, Act 2 hire at 1000 gold), no API route; vault:sellprompt is repair-driven, off unless loot.vaultSellPrompt is 1, sells only unpinned low/magic vault records. Docs only, not run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Establish how a hero gets a mercenary and what the vault:sellprompt need does, for the player stand-in design.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Note answers merc hire route, policy and cost with file:line
- [x] #2 Note answers the sell prompt flow and gives a recommendation
<!-- AC:END -->
