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
evidence: docs/research/kolbot-skill-matrix-2026-12-05.md
verified: U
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
- [ ] #3 Holy Shield wear check as a precondition row
- [ ] #4 Bone Armor absorb threshold needs a stat read: card says the stat id is verified or leaves it open
- [ ] #5 Anything that changes uptime ships dark behind a knob with a data/darklaunch row; arena pair before enabling
<!-- AC:END -->
