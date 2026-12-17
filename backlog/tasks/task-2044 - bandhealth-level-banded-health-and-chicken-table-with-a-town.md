---
id: TASK-2044
title: 'bandhealth: level banded health and chicken table with a town line separate from the quit line'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 802044
card: "bandhealth"
no_milestone: "prior art follow-up from priorartother; the coordinator picks the milestone"
branch: agent/bandhealth
lane: next
verified: U
owns:
  - "internal/combat/bandhealth.go"
  - "internal/combat/bandhealth.json"
  - "internal/combat/bandhealth_test.go"
exclusive: []
contracts: []
partial: true
partial_reason: "AC2 is a lab arena A/B; the table, lookup and tests are in, the fighter wiring is outside owns (see result)"
result: "merged, not verified live. internal/combat/bandhealth.{go,json} table keyed by clvl band and difficulty, default row changes nothing, lookup errors on unknown clvl or difficulty. NOT wired: SafetyInput.Tune is built in internal/combat/fighter.go (outside owns); patch after the safetyRule line: if r, err := bandHealth.Lookup(p.Level, p.Difficulty); err == nil { in.Tune = r.Apply(in.Tune) } else { log it }. Class-agnostic by construction (level and difficulty only)."
evidence: "go test -p 1 -run Band ./internal/combat; GOOS=windows go vet ./internal/combat"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Koolo keys heal, rejuvenation, chicken, a separate town line and merc lines by clvl and difficulty (heal 40 then 85 at clvl 4, chicken 7 then 30 at clvl 24; prior art doc 3.2). Ours is one drink line (55) and one chicken line (25). Done when: a data table keyed by clvl band and difficulty feeds the existing knobs, with today's values as the default row, and an arena A/B at clvl 8 and 16 reports deaths per 100 fights and potions used.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Table with default row equal to today's knobs; lookup test with unknown clvl or difficulty as an error
- [ ] #2 Arena A/B record, two builds (partial: true; partial_reason: lab run, not done offline. Scenario: arena fights at clvl 8 and 16, Sorceress and Paladin, default row vs a banded row; signals: deaths per 100 fights, potions used)
- [ ] #3 Result says what was verified live (nothing before the owner opens it)
<!-- AC:END -->
