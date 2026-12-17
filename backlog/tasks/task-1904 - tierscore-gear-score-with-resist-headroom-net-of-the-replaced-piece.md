---
id: TASK-1904
title: 'tierscore: gear score with resist headroom net of the replaced piece (SoloLeveling idea)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T20:00:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
  - lane-bot
dependencies: []
priority: medium
ordinal: 763000
card: "tierscore"
no_milestone: "follows sololeveling research"
branch: agent/gearscore
lane: later
verified: offline
result: "internal/gearscore: pure Score(item, hero, replaced) and Gain with weights.json (roles caster/melee/merc, classes sor nec dru pal bar ass ama, all U). Resists count only to the raw cap (75 plus max-resist bonus minus the difficulty penalty) measured on the hero total minus the replaced piece; unmet str/dex/level scores 0; sockets and runewords note and score 0; unknown class or slot errors. Tests with Sorceress and Paladin. Not wired anywhere: the existing internal/advisor is the rune and cube advisor, a gear advisor does not exist yet (card 213). Also fixes docs/research/andariel-chain-needs.md: fire, not lightning, is Andariel's weakest resist."
evidence: "internal/gearscore/score_test.go; go test ./internal/gearscore (offline, no live run)"
controls: "offline unit tests only; weights are U tuning guesses; nothing wired"
owns:
  - "internal/gearscore/score.go"
  - "internal/gearscore/score_test.go"
  - "internal/gearscore/weights.json"
  - "docs/research/andariel-chain-needs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: SoloLeveling scores resist only up to the cap minus what the hero has after removing the piece in that slot (Functions/DynamicTiers.js lines 205-260). That answers "how we measure one piece of gear against another" for the advisor and the later Gear Sets unlock (docs/gear-policy.md, player decides). Done when: a pure scoring function with per class weight data exists. Bugs to avoid: the overwritten bonus (lines 189-190) and the fixed 175 cap. Weights are ours, from our own tiers, not copied.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pure function score(item, hero, slot, weights) with weights as data
- [x] #2 a capped resist scores zero for a second ring, a replacement scores its net (fixtures, 10 per class)
- [x] #3 two classes (Paladin, Sorceress)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
