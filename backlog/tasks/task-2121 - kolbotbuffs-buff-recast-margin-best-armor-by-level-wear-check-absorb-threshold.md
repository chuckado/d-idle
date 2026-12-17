---
id: TASK-2121
title: 'kolbotbuffs: buff recast margin, best armor by level, wear check, absorb threshold'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-05T18:00:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-6
dependencies: []
priority: medium
ordinal: 745000
card: "kolbotbuffs"
branch: agent/kolbotbuffs
lane: next
ship: on
verified: U
partial: true
partial_reason: "AC1 test is one class, AC2 AC4 AC5 not built"
result: "merged, not verified live (AC3 only). The Holy Shield wear check is a skill row (needsWorn shield, internal/combat/skillrows.go wornOK, profile data), tested for Paladin and a Sorceress row. AC1 has data (marginSec rows on Barbarian buffs, buffLimitM) but its test covers one class; AC2 (armor by skill level), AC4 (Bone Armor absorb stat) and AC5 (dark knob, arena pair) are not delivered."
evidence: "internal/combat/skillrows_test.go TestWornShieldCheck, TestBuffMarginRow; commit 66fc68c5c palskills"
owns:
  - "internal/combat/upkeep.go"
  - "internal/combat/upkeep_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Kolbot recasts a precast buff when its state is gone or under 25 percent of the duration remains (Precast.js:47-50), chooses the cold armor with the most hard points (Skill.js:171-179), casts Holy Shield only with a shield worn (Precast.js:523-539), recasts Bone Armor under 75 percent of its absorb stat (Precast.js:509-514) and casts from the weapon swap slot with the best plus skills (Precast.js:177-212). Ours rebuffs on a lost state with real durations. Matrix rows: docs/research/kolbot-skill-matrix-2026-12-05.md section 4. Done when the criteria are ticked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Recast margin as profile data per buff with a source tag, default today's behaviour; tests on two classes fail first
- [ ] #2 Armor and aura groups can pick by skill level, not only list order
- [x] #3 Holy Shield wear check as a precondition row
- [ ] #4 Bone Armor absorb threshold needs a stat read: card says the stat id is verified or leaves it open
- [ ] #5 Anything that changes uptime ships dark behind a knob with a data/darklaunch row; arena pair before enabling
<!-- AC:END -->
