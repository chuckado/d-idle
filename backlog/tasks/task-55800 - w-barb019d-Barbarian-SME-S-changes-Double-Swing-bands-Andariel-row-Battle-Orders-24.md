---
id: TASK-55800
title: 'w-barb019d: Barbarian SME review S changes (Double Swing bands, Andariel row, Battle Orders 24)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-11T05:00:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: medium
ordinal: 55801000
card: "w-barb019d"
no_milestone: "fix on the held 0.1.9 Barbarian stack"
branch: agent/land019-p7
lane: next
verified: U
evidence: "merged via queue #3161 (commit 0f60479, 2026-12-13); not verified live"
owns:
  - "data/gearTiers/barbarian.json"
  - "data/seeds/heldout.d/andyrecert.json"
  - "internal/agency/derive.go"
  - "internal/agency/testdata/agreement.json"
  - "internal/bot/actgate.go"
  - "internal/bot/plan_farmband_test.go"
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/cls_profiles_test.go"
  - "internal/combat/gearcheck.go"
  - "internal/combat/gearcheck_test.go"
  - "internal/combat/profileid_test.go"
  - "internal/combat/testdata/tablerotations.golden.txt"
  - "internal/gear/dualwield_test.go"
  - "internal/gear/fixture_test.go"
  - "internal/gear/gear.go"
  - "internal/gear/gear_test.go"
  - "internal/gear/schema1_test.go"
  - "internal/gear/tables.go"
  - "internal/plandata/actgates.go"
  - "internal/plandata/actgates.json"
  - "internal/plandata/actgates_test.go"
  - "internal/plandata/build-barbarian_melee_normal30.json"
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband_test.go"
  - "internal/plandata/guidefix_palbar_test.go"
  - "internal/scenario/geartier_attack.go"
  - "internal/scenario/geartier_attack_test.go"
  - "internal/scenario/testdata/tier_attack_allowlist.json"
  - "tools/provingground/andyrecert.py"
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_test.py"
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/golden/setup-played.tsv"
  - "tools/provingground/scenarios/levelfresh.json"
  - "tools/provingground/scenarios/tiers.json"
exclusive: []
contracts: []
result: "Offline, not verified live; HELD 0.1.9, hash changes (effcfg 3b452674f857 -> 06d044269a8a). Stacked on w-barb019, w-barb019b, w-barb019c (c merged in). S changes 1, 2, 4 of docs/research/barb-data-sme-review-2026-12-10.md: Double Swing is the pair-rule skill already (gear.SkillHandsOK, V) so the data now keeps Bash until tier T18 (main_attack 1-17 Bash, profile band 18); Andariel Barbarian row 16/15, life 260, 6 potions, 3 antidotes, two weapons, still provisional; Battle Orders at clvl 24, Frenzy from 25 (owner decision Battle Orders first; the kit rows T24/T30 already hold two one-handers, Frenzy is cast from 25; the gearTiers note text still says Frenzy from 24, outside owns). NOT applied: change 3 (Double Swing points into Axe Mastery), U items 5-9: open for the owner/SME. Golden rows changed: agency agreement row 31, tablerotations (Barbarian default and sololeveling_barbarian_start share the profile band)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Apply the standard-knowledge changes of the Barbarian SME review on the held stack.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 plandata, agency, bot, combat, scenario, buildlint tests pass
<!-- AC:END -->
