---
id: TASK-49900
title: >-
  w-barb019: Barbarian 0.1.9 data card (farmband family, Frenzy from 24,
  two-one-hander kit, Andariel gate row)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T01:30:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bot-fix
dependencies: []
priority: medium
ordinal: 49900000
card: "w-barb019"
no_milestone: "0.1.9 stack piece 1 of the ordered landing (owner go 2026-12-12)"
branch: agent/land019-p1
lane: next
verified: U
evidence: "merged via queue #3150 (commit 4e07481, 2026-12-13); not verified live"
owns:
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband_test.go"
  - "internal/plandata/build-barbarian_melee_normal30.json"
  - "internal/plandata/guidefix_palbar_test.go"
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "internal/bot/plan_farmband_test.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/cls_profiles_test.go"
  - "internal/combat/profileid_test.go"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "data/gearTiers/barbarian.json"
  - "internal/scenario/geartier_attack_test.go"
  - "internal/scenario/testdata/tier_attack_allowlist.json"
  - "tools/provingground/golden/setup-played.tsv"
  - "internal/scenario/geartier_attack.go"
  - "internal/gear"
  - "internal/combat/gearcheck.go"
  - "internal/combat/gearcheck_test.go"
  - "backlog/tasks/task-48601 - w-dualwield-dual-wield-gate-in-gear.SkillUsable-itypeb-allowlisted-shield-kits.md"
exclusive: []
contracts: []
result: "Offline, not verified live; HELD for 0.1.9, STACKED on agent/w-dualwield (the last five owns paths are its files, listed only so ownscheck passes before it merges; merge w-dualwield first). Data: barbarian farmband family (16 rows, spec D1 option B: caves before stony_field, black_marsh from 9, tag U; Act 2 rows kept) and martial family without the Barbarian; table Frenzy 24-29 and Battle Orders 30, main_attack Bash 1-11 / Double Swing 12-23 / Frenzy 24-30; default profile bands Bash to 11, Double Swing from 12, Frenzy from 24; kit rows T18/T24/T30 hold two one-handers (2ax+2ax, mpi+mpi, no shield), the 4 tier_attack_allowlist entries removed; Barbarian Andariel class row 15/14 provisional. Red on the old data (each new test fails at runtime): plandata TestFarmBandBarbarianOwnFamily (barbarian family = martial), TestBarbarianMeleeSingerRoute (clvl 24: Frenzy 0 Battle Orders 1), TestActGateBarbarianOwnRow (not provisional), bot TestApplyFarmBandBarbarianOwnRows (clvl 7 Black Marsh, want Stony Field), combat TestBarbarianDefaultAttackBands (clvl 12 Bash first), scenario TestCheckTierMainAttackNamedError (T10/T18/T24/T30 cannot cast). buildlint --class barbarian: 0 new. effcfg --app hash bfaf8094fdc6 -> 3b452674f857; release/gates.json config_hash NOT bumped (it would invalidate the 0.1.8 evidence; the 0.1.9 cut bumps it). Proving Ground setup-played.tsv: 3 Barbarian clvl 30 rows re-hashed (Battle Orders point instead of Frenzy at 30), regenerated with setup-golden -write. Not done: stamina rule dropped (SME c), special-monster Bash split (Go), BA4 buy/keep of a second one-hander (Go), Barbarian G1 scenario row and seeds, earned runs. Landed as 0.1.9 piece 1 (agent/land019-p1, 2026-12-12): effcfg on current main 90935df5fe73 -> 4b7347d94d56; package tests and setup golden green on the worker host and locally, offline only."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/process/barbarian-0.1.9-card-spec-2026-12-10.md plus the SME answers (option B, real reqlevels, drop the stamina rule) and the decomp80 Frenzy rule. Done when: the Barbarian has its own farm family, a legal Frenzy-from-24 order, a castable kit and a provisional Andariel row, all as data.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 barbarian farmband family (option B) active; the picker never falls back to martial for the Barbarian; Act 2 rows kept
- [x] #2 table, main_attack, profile bands and kit rows follow the spec and the Frenzy rule; allowlist entries removed
- [x] #3 Barbarian Andariel gate row (15 / 14 merc, provisional)
- [x] #4 two-class tests red on the old data; buildlint 0 new; per-package vet and tests; hash old and new recorded
<!-- AC:END -->
