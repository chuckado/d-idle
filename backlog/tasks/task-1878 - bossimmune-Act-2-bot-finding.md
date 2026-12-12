---
id: TASK-1878
title: 'bossimmune: Superunique immunities (Coldworm, Fangskin) may not be detected: AffixResists uses a different rule than the game'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-05T13:00:00Z'
updated_date: '2026-12-05T13:00:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 739000
card: "bossimmune"
no_milestone: "from the Act 2 fidelity bot findings"
lane: next
owns:
  - "internal/combat/affix.go"
  - "internal/combat/bossimmune_test.go"
exclusive: []
contracts: []
result: "Closed by owner popup 2026-12-12: premise weak, resistsOf uses the live stat list first and AffixResists is only the fallback; the two-immunity cap matches docs/probes/fid/fid-boss-mods.md; not verified live."
evidence: "docs/probes/fid/fid-boss-mods.md; internal/combat/affix.go resistsOf"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
internal/quest/act2.go:136-144 names Coldworm (lives on level 3) and Fangskin as targets. Both are superuniques with Cold or Lightning Enchanted plus Magic Resistant, so Coldworm is cold immune in Normal (I). AffixResists (internal/combat/affix.go:21, uniqmods B4) uses a different immunity rule from the game, so a Sorceress cold build may not detect the immunity and spend the fight on an immune boss. Verify against the superunique rows and the umod init oracle (V run equal for inits), then fix the rule from data. Source: act2-monster-fidelity-d-bosses B5. Build flexibility: the fix is data (a row or field in the monster table, plan data or combat profile), never a monster name or class check in Go; unknown rows return an error that names the row; test against the default Sorceress and one other build.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 AffixResists computes the resist from the superunique and umod rows by the game's rule (cap and immunity), unit test for Coldworm and Fangskin
- [ ] #2 The bot skips or swaps the skill against an immune boss through the existing immunity path, tested for the Sorceress and one other build
- [ ] #3 The card result says what is verified live and what is not
<!-- AC:END -->
