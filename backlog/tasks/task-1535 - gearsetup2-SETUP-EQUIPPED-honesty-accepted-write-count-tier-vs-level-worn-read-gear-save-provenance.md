---
id: TASK-1535
title: >-
  gearsetup2: SETUP-EQUIPPED honesty (accepted-write count, tier vs level, worn
  read, gear-save provenance)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T04:26:00Z'
updated_date: '2026-12-03T05:12:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 708000
card: "gearsetup2"
no_milestone: "follow-up of gearsetup, same milestone family"
branch: agent/gearsetup2
lane: next
allow-adr: true
ship: on
evidence: go test ./internal/scenario -run GearTier|WornEnd|LabPlayed|WriteNeeds; go test ./cmd/d2scenario -run Journal|Accepted|Worn
owns:
  - "cmd/d2scenario/"
  - "internal/scenario/"
  - "data/gearTiers/"
  - "docs/cheats.md"
  - "docs/adr/0033-setup-equipped.md"
  - "docs/process/test-heroes.md"
  - "tools/hero-kit/"
exclusive: []
result: "F1 F2 F4 F5 of the 2026-12-03 review fixed offline: accepted writes counted from the d2dctl journal (town starts), write needs refuse SETUP-EQUIPPED/EARNED, GearTier.Clvl enforced with a staged from_save form, worn set read at start and end and compared with the table, gear saves cannot be declared lab-played, case bug fixed. Tests: go test ./internal/scenario ./cmd/d2scenario, unittest tools/hero-kit. NOT verified live (give q7, equip requirements, items slot/q attrs, journal on the fork are U)."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the 2026-12-03 Fable review (docs/reviews/solid-methodology-review-2026-12-03.md, branch agent/fablerev2) found the SETUP-EQUIPPED promise unmeasured: the write count was refusals only, the tier was not tied to the hero level, the worn set never read back, and a gear save could be declared lab-played. Done when: F1, F2, F4, F5 are fixed with tests and ADR 0033 / docs/cheats.md say what the code does. Findings F3, F6 to F9 are follow-ups, not in this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 writes after start counts accepted mutating commands (journal) on town starts; gear-tier rows with write needs are not SETUP-EQUIPPED/EARNED
- [x] #2 GearTier.Clvl enforced; staged from_save + gear_tier allowed from an EARNED save at or above the tier level
- [x] #3 worn set read at runstart and at end, compared with the tier, recorded in the result and ledger
- [x] #4 a save that went through a gear verb can never be declared lab-played/EARNED; case bug fixed
- [x] #5 ADR 0033 and docs/cheats.md true to the new behaviour; checks clean
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
