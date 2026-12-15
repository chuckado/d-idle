---
id: TASK-25700
title: 'soakstall: progression stalls of the 0.1.5 Mac 8 h soak, gate rows and paired fixes'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T22:30:00Z'
updated_date: '2026-12-08T22:30:00Z'
labels:
  - docs
  - research
  - unverified-live
dependencies: []
priority: medium
ordinal: 735600
card: "soakstall"
no_milestone: "user directive 2026-12-08: re-evaluate all progression gates against prior art; soak evidence for the same gates"
branch: agent/soakstall
lane: next
verified: U
owns:
  - "docs/research/soak-stall-analysis-2026-12-08.md"
evidence: "docs only; computed from the 76 262 bot.log lines of the soak (V), gate numbers read in internal/plandata/admission.json and internal/admit (V), prior art from the registers (S)"
result: "docs/research/soak-stall-analysis-2026-12-08.md: hourly timeline, 3 stall episodes (16:51:56 to 16:58:21 no eligible area: kit floor A16 + 150 s ban; life floor A02 closes Dark Wood side; points unspent: life 49, Fire Bolt 1 at clvl 10), poverty economics, 6 paired treatment arms, exact correction text for the soak record. Not run live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the soak record calls the 8 h gate MET on kills per hour while the bot log shows stalls and a crippled hero. Done when: timeline, stall episodes, responsible gate rows with prior art, proposed fixes and a record correction are written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hourly timeline of the 8 h from bot.log (clvl, areas, kills, potions, gold, trips, chickens, relaunches)
- [x] #2 Stall episodes with start, end and what the bot waited for; the no-eligible-area chain mapped to register rows
- [x] #3 Prior-art equivalent, paired fix per stall, and replacement text for the soak record
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
