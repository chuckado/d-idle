---
id: TASK-53104
title: >-
  w-barb019c: agency fixture and prior-pick Why follow the Barbarian profile
  bands
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T03:18:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: medium
ordinal: 49901000
card: "w-barb019c"
no_milestone: "0.1.9 stack piece 1 of the ordered landing (owner go 2026-12-12)"
branch: agent/land019-p1
lane: next
verified: U
evidence: "merged via queue #3150 (commit 4e07481, 2026-12-13); not verified live"
owns:
  - "internal/agency"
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
  - "backlog/tasks/task-49900 - w-barb019-Barbarian-0.1.9-data-card-farmband-family-Frenzy-kit-gate-row.md"
exclusive: []
contracts: []
result: "Offline, not verified live. Stacked on w-barb019 (extra owns paths are its files, listed so ownscheck passes; merge w-barb019 first). Cause: the Barbarian profile bands moved so agreement.json rows 31-33 were stale (legit golden update, 3 rows) and the prior-pick Why dropped the skipped-skill note (derive.go, text only). effcfg hash 3b452674f857 unchanged."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
TestOffPlan and TestPlannerAgreementFixture failed on w-barb019 tip; fixture regenerated, Why keeps skipped note.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 agency tests pass
<!-- AC:END -->
