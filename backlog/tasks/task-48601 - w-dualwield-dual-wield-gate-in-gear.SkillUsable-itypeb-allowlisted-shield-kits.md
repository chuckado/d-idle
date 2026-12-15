---
id: TASK-48601
title: >-
  w-dualwield: dual-wield gate in gear.SkillUsable (itypeb), allowlisted shield
  kits
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T00:50:00Z'
updated_date: '2026-12-15T20:54:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 47001000
card: "w-dualwield"
no_milestone: "decomp80 code half, held for 0.1.8/0.1.9"
branch: agent/w-dualwield
lane: next
verified: U
evidence: "merged via queue #2888 (commit 401e4a7, 2026-12-11); not verified live"
owns:
  - "internal/gear"
  - "internal/combat/gearcheck.go"
  - "internal/combat/gearcheck_test.go"
  - "internal/scenario/geartier_attack.go"
  - "internal/scenario/geartier_attack_test.go"
  - "internal/scenario/testdata/tier_attack_allowlist.json"
exclusive: []
contracts: []
result: "Offline, not verified live. gear.SkillUsable now applies the game pair rule (itypeb, V run decomp80) via gear.SkillHandsOK; combat dualWield map removed; scenario.CheckTierMainAttack + allowlist (4 Barbarian rows: T10/T18/T24 Double Swing, T30 Frenzy). Red-before (itypeb check disabled): gear TestSkillUsableNeedsBothHands, combat TestDualWieldSkillsNeedAPair and TestGearFilterBarbarianDoubleSwing (axe + buckler: [Frenzy Double Swing Bash]), scenario TestCheckTierMainAttackNamedError (Barbarian/T24: <nil>, want ErrTierCannotCast) and TestTierMainAttackCastable (stale entries). Schema-1 cache: built-in fallback by skill id (133, 140, 147) with a one-line log, never weaker than main; red-before on the tip: TestSchema1CacheKeepsTheDualWieldGate (Frenzy with a shield passed). Re-extract the gear tables (tablesSchema 2, cmd/d2tables) for itypeb to exist; effcfg hash bfaf8094fdc6 unchanged; hash-neutral, 0.1.8 Group 1 candidate."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 gear.SkillUsable has the itypeb pair rule (Frenzy, Double Swing, Double Throw) from the tables
- [x] #2 combat dualWield literal map removed, driven by the skill table
- [x] #3 tier main-attack validator with allowlist for the shipped Barbarian shield kits
- [x] #4 red-before recorded; per-package vet and tests; effcfg hash unchanged
<!-- AC:END -->
