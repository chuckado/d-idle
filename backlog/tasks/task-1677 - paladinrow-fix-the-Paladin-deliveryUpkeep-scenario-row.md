---
id: TASK-1677
title: 'paladinrow: fix the Paladin deliveryUpkeep scenario row'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-04T21:00:00Z'
labels:
  - bot
  - bug
  - lane-lab
milestone: m-6
dependencies: []
priority: medium
ordinal: 747000
card: "paladinrow"
branch: agent/paladinrow
verify: live
verified: U
evidence: "docs/probes/delivery-upkeep-scenario-2026-12-04.md (branch agent/dlcheck): Paladin 0 combat buff lines in 10 of 10 runs, both knob arms"
owns:
  - "tools/provingground/scenarios/readycombat.json"
  - "internal/scenario/skillid_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the dark-launch scenario row rc.buffs-stay-up.paladin (tools/provingground/scenarios/readycombat.json) asserts at least one `combat buff` log line, but the hammerdin build cast 0 buffs in 10 of 10 runs with combat.deliveryUpkeep at 0 and at 2, so both arms are RED on a scenario/build mismatch, not a knob effect. Evidence: docs/probes/delivery-upkeep-scenario-2026-12-04.md (branch agent/dlcheck). The build table lists Holy Shield (internal/plandata/build-paladin_hammerdin_guide.json) and the row sets one point in skill 117, yet it was never cast; why is unverified (U). Concentration is the aura the build does use.

Done when: the Paladin row asserts only the buff or aura the Paladin build owns, read from the profile and not a literal; the Paladin and Sorceress rows are green 5 of 5 seeds on the Mac lab with combat.deliveryUpkeep=2; and a generic test in internal/scenario/skillid_test.go checks that every scenario's asserted buff or aura exists in its class build table. The Sorceress row stays as it is.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Paladin row asserts only the buff or aura the Paladin build owns, derived from the profile, not a literal
- [ ] #2 Paladin and Sorceress rows green 5 of 5 seeds on the Mac lab with combat.deliveryUpkeep=2 (live, not run yet)
- [ ] #3 Generic test in internal/scenario/skillid_test.go: every scenario's asserted buff or aura exists in its class build table, for Paladin and Sorceress
<!-- AC:END -->
