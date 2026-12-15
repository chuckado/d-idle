---
id: TASK-1551
title: 'arenarun: boss arena sweeps and the boss.retreat knob'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T05:28:00Z'
updated_date: '2026-12-03T08:28:00Z'
labels:
  - bot
  - probe
  - dark
  - merged-not-verified
milestone: m-14
dependencies: []
priority: medium
ordinal: 712000
card: "arenarun"
branch: agent/arenarun
lane: next
ship: dark
result: "boss.retreat knob (default 0, dark row) added; arena row rebuilt (quest board chunk, full life, duel, try-anyway tapper, scrolls); bug fixed: monster with the player id dropped from targets; 16 cells x 3 seeds run on the lab d2d (not the live game): Paladin clean kills with retreat on 12/12 seed-cells vs 7/12 off; Sorceress no kill at 16/18, retreat on not better than off. Proposal: caster gate not supported at 16, see docs/probes/bossarena-sweep-2026-12-03.md. Not verified in the live game; all rows CHEATED mechanics only."
evidence: "docs/probes/bossarena-sweep-2026-12-03.md; go test -p 1 ./cmd/d2scenario ./cmd/d2bot ./internal/env ./internal/scenario ./internal/combat"
owns:
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2bot/bossstage_test.go"
  - "cmd/d2scenario/bossarena.go"
  - "internal/env/tuning_boss.go"
  - "data/darklaunch/boss.retreat.json"
  - "docs/knobs.md"
  - "docs/probes/bossarena-sweep-2026-12-03.md"
  - "docs/process/boss-arena.md"
  - "cmd/d2scenario/bossarena_test.go"
  - "cmd/d2scenario/run.go"
  - "internal/scenario/scenario.go"
  - "internal/scenario/setup.go"
  - "internal/combat/target.go"
  - "internal/combat/affix_test.go"
  - "cmd/d2scenario/tap.go"
  - "backlog/tasks/task-1560 - dark-boss.retreat-ledger-mirror.md"
exclusive:
  - "d2d-lab-binary"
contracts: []
knob:
  - "boss.retreat"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 boss.retreat knob (default 0, dark-launch row, knobs.md) switches the staged retreat
- [x] #2 Paladin and Sorceress arena sweeps run, table in docs/probes/bossarena-sweep-2026-12-03.md
- [x] #3 readiness level proposal for actgates
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [ ] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [ ] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
