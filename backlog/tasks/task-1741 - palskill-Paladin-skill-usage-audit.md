---
id: TASK-1741
title: 'palskill: Paladin skill usage audit (left and right skill, auras, Zeal, build)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-04T19:00:00Z'
updated_date: '2026-12-04T19:30:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735000
card: "palskill"
no_milestone: "owner question 2026-12-04, audit only"
branch: agent/palskill
lane: next
verified: U
owns:
  - "docs/research/paladin-skill-usage-audit-2026-12-04.md"
evidence: "V from clip frames (2,222 state lines), 4 clip bot logs, 3 earned Paladin bot logs, 32 bossbehaviour arena logs, skills.txt/Weapons.txt/MonStats.txt via cmd/mpqcat; no new game run"
result: "docs/research/paladin-skill-usage-audit-2026-12-04.md: left was Attack only before clvl 12 (by design, avoid Sacrifice), Zeal 60 to 70 percent of casts from clvl 12; auras flap Holy Fire/Might on trash but Might is up for the whole boss fight; three ranked changes and an arena experiment plan for seeds 620-627 (not run). Offline audit, not verified live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner suspects the Paladin skills are used wrongly (left click always a normal swing, one aura). Done when: the doc says what the bot does, with evidence, and ranks changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Audit doc with evidence, ranked recommendations and an experiment plan (nothing run)
<!-- AC:END -->
