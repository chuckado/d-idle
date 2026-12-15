---
id: TASK-1730
title: 'monfid1: static fidelity audit of every Act 1 monster class (Normal) against game.exe'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-04T19:30:00Z'
updated_date: '2026-12-04T19:30:00Z'
labels:
  - d2d
  - research
dependencies: []
priority: medium
ordinal: 737000
card: "monfid1"
no_milestone: "follows the fidelity line (bossfidelity, fidstatic, fiddyn)"
branch: agent/monfid1
lane: next
verified: U
result: "Static audit plus the night run of 2026-12-04 (V run against fork head c8e3eeeab): think replay 3,000 cases per AI: Zombie, Brute, Blood Hawk, Corrupt Rogue and Lancer, Fallen flee, Fallen Shaman, Blood Raven, Wraith, Skeleton Archer 0 differ (were 649 to 1,820); Arach 923, Fetish 14, Foul Crow Nest 1,018 still differ; monster mode rate 100,000 and get-hit length 110,836 cases 0 differ. 15 MATCH, 3 DEVIATES, 5 UNTESTED of 23 families. Fork branch didle/monfid1-arach (9871b4fef, private remote): 923 to 101, not a proven fix, no PR. Missile flight, pack integration, path and unique effects not run. Not verified live."
evidence: "docs/research/act1-monster-fidelity-2026-12-04.md"
controls: "static audit only: no emulator job, no game, V run counts are those of the cited earlier traces"
owns:
  - "docs/research/act1-monster-fidelity-2026-12-04.md"
  - "tools/emu/mf1_classes.py"
  - "tools/emu/mf1_killmix.py"
  - "tools/emu/mf1_count.py"
  - "tools/emu/mf1_replay.sh"
  - "backlog/tasks/task-1731 - monfid2-static-fidelity-audit-of-every-Act-2-monster-class-Normal-against-game-exe.md"
  - "backlog/tasks/task-1732 - monrange-treat-Fallen-Shamans-Dark-Stalker-and-other-blank-rangedtype-shooters-as-ranged.md"
  - "backlog/tasks/task-1733 - monstand-decide-the-standing-Fallen-knob-StandOK-from-a-live-drill.md"
  - "backlog/tasks/task-1734 - monkite-kite-and-step-back-rules-assume-monsters-that-can-be-out-walked.md"
  - "backlog/tasks/task-1735 - monxp-areaXPPerKill-uses-area-level-instead-of-the-real-per-class-XP.md"
  - "backlog/tasks/task-1736 - monretreat-boss-retreat-rows-and-early-kit-values-are-against-d2d-only.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the gate and soak cards (kill rates, danger). Why: the owner asked whether any Act 1 monster class behaves off game.exe and skews kill rates, danger and gates. Done when: class list from data, one verdict row per family, ranked top 10 with closing steps.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Class list of every Act 1 monster id derived from levels.txt and monstats (data, not memory)
- [x] #2 One verdict row per class family (MATCH / DEVIATES / UNTESTED) with tags and the layer status against the fork head
- [x] #3 Top 10 ranked deviations and untested items with a proposed closing step each
- [x] #4 Plain statement of which monsters could make Normal Act 1 easier or harder than the original
- [x] #5 Act 2 pass opened as follow-on card monfid2
<!-- AC:END -->
