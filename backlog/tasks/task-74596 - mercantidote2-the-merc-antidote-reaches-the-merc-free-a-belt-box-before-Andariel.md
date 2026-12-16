---
id: TASK-74596
title: >-
  mercantidote2: the merc antidote reaches the merc (free a belt box) before
  Andariel
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T04:59:00Z'
updated_date: '2026-12-16T05:43:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68852000
card: "mercantidote2"
no_milestone: "earned Act 1 first (owner 2026-12-14); owner accepted 2026-12-16 the fix plan of docs/probes/earned-andariel-treatment-2026-12-16.md"
branch: agent/mercantidote2
lane: now
verified: U
owns:
  - "internal/combat/mercfield.go"
  - "internal/combat/mercfield_test.go"
exclusive: []
contracts: []
result: "tested offline, NOT verified live: with no free belt column the smallest lesser-kind (mana) column is drunk empty and takes the antidote; healing, rejuv and antidote columns are never touched. Build-specific: none. The d2d verb cmd belt <col> merc and the belt put stay UNVERIFIED live."
evidence: "go vet ./internal/combat; go test -p 1 ./internal/combat (TestGiveMercAntidotesFreesColumn, Sorceress and Paladin); GOOS=windows go vet ./internal/combat"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the earned run 2026-12-15/16 (docs/probes/earned-andariel-treatment-2026-12-16.md, pattern 3 and fix 4): the merc antidote feed runs and stops one step later: 'antidote not given: pack antidote N, no free belt box' on 10 lines in 3 seeds, zero 'gave antidote'. The only kill (6102) had a live merc at all 3 Andariel runs. Build-specific: none (merc logic is class-agnostic; the belt layout decides the box). Owner accepted the fix list; the Act 1 gate stays as is.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 putAntidoteInBelt / antidoteBox in internal/combat/mercfield.go frees or reserves a belt box when none is free (for example the last mana column box, or a reserved box), logs the choice, and never takes a healing column below the belt rule in docs/contracts; a table test with a full belt (4 healing columns) and with a belt holding mana, for the Paladin kit and one other class kit, shows the antidote lands in a box and the belt put and merc feed calls are reached (fake input); tested offline, NOT verified live
- [x] #2 go vet and go test ./internal/combat -p 1 pass; gofmt clean; tools/preflight-local.sh last line pasted; the result says what is build-specific (none) and that the d2d merc feed verb 'cmd belt <col> merc' is still UNVERIFIED live
<!-- AC:END -->
