---
id: TASK-1653
title: 'slotwhen: attack-slot conditions as data (boss, crowd, immune fallback)'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-04T19:47:00Z'
labels:
  - bot
  - feature
  - lane-bot
milestone: m-6
dependencies: []
priority: high
ordinal: 739000
card: "slotwhen"
branch: agent/skillcards
lane: next
ship: on
evidence: docs/research/skill-usage-review-2026-12-04.md
verified: U
owns:
  - "internal/delivery/slot.go"
  - "internal/combat/rotation.go"
  - "internal/combat/fight.go"
  - "internal/combat/castfirst.go"
  - "internal/combat/affix.go"
  - "internal/combat/classdata.go"
  - "internal/combat/classdata/profiles.json"
  - "docs/combat.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Necromancer-first card: Necromancer needs boss-only curses/attacks (Iron Maiden, Corpse Explosion on crowds) as data. Review gap 6, audit rows 7 to 9, drafted Card B in docs/research/skill-usage-review-2026-12-04.md. Static Field point timing is NOT part of this card (see card sorcstatic, owner decision).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A band entry is a name or an object with when: targetIs boss or elite, crowdWithin n and radius, targetLifeAbovePct per difficulty, maxCastsPerTarget, onlyWhenBlocked (Kolbot slot idea: boss, trash, immune fallback)
- [ ] #2 Sorceress profiles carry the Static Field opener, the immune fallback and the Frost Nova crowd cast as rows with today's numbers; knobs combat.staticCasts, staticFloor*, novaManaFloor keep working; the default Sorceress gets no new skills
- [ ] #3 No skill name left in fight.go, castfirst.go, affix.go, makeSpec
- [ ] #4 Golden test: same decisions as today on the cold Sorceress table; second test on a Necromancer or Paladin boss-only attack row; tests written to fail first
<!-- AC:END -->
