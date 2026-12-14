---
status: proposed
date: 2026-12-14
decision-makers: user
---
# 0040: Quest auto-start unlocks at the Andariel kill on Normal

Source: owner popup 2026-12-14, review decision 4 (V, memory d2-project-review-decisions-2026-12-14). Amends [ADR 0036](0036-idle-vs-play-balance.md) item 5 for this one automation.

## Context
ADR 0036 item 5 earns quest auto-start; the shipped rung is Baal killed on Normal (V docs/automation-unlocks.md:10, `data/unlocks/automations.json` row `auto_quests`, `release/features.json` `auto-quests`). The review judged that rung too late: a hero that stalls in Act 1 never gets it (U).

## Decision Outcome
1. Quest auto-start (`auto_quests`: `quests.autoAll` 1, `quests.autoGapMin` 10, `quests.autoDayCap` 24) unlocks when the hero kills Andariel on Normal. The account scope is the same feat counting 3 heroes, as before.
2. The Act 3 to 4 hop exception (autoStart policy `firstKill`, 2026-12-10) is unchanged.

## Consequences
- Amends the Baal gate of ADR 0036 item 5 for this one automation; auto-equip keeps Baal on Nightmare; vault tidy keeps its placeholder rung.
- Less early tapping, one reward fewer at the tail (V review row 4).
- Code is not changed by this ADR: the rung is data (`data/unlocks/automations.json`, a build-flexibility rule: no Go literal). Until the implementing card lands, docs say "decided: Andariel; shipped data: Baal".
