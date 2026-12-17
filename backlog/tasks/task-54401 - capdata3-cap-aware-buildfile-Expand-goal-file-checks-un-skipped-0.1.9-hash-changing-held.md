---
id: TASK-54401
title: >-
  capdata3: cap-aware buildfile Expand, goal-file checks un-skipped (0.1.9,
  hash-changing, held)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T03:53:00Z'
updated_date: '2026-12-15T21:22:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: medium
ordinal: 36904000
card: "capdata3"
no_milestone: "owner cap fix for 0.1.9"
branch: agent/land019-p2
lane: later
verified: U
evidence: "merged via queue #3152 (commit 2785bcf, 2026-12-13); not verified live"
result: "buildfile.Expand defers a point above the game.exe cap (plandata.SkillCapClvl, also used by the B8 lint) to the first legal level, no pull-forward, honours after-gates and prerequisites. Druid fire guide and poison nova goal-file row equality un-skipped (old Expand failed both: rows differ from the goal file expansion); their tables re-tagged/reordered inside rows only (cumulative skill levels identical). effcfg --app a8b1369c3e0e -> 9ccf1f068457 (table rows feed the hash). Frenzy goal-file check and the agency round trip skip tables the lint still finds above the cap. Not verified live. HELD for 0.1.9."
owns:
  - "internal/buildfile/"
  - "internal/plandata/"
  - "internal/buildlint/lint.go"
  - "internal/agency/buildrules_test.go"
  - "docs/plan/data/"
  - "internal/buildlint/allowlist.json"
  - "data/build-cap-ratchet.json"
  - "internal/agency/testdata/agreement.json"
  - "internal/leveler/"
  - "internal/points/tables_test.go"
  - "internal/combat/testdata/"
  - "backlog/tasks/task-41301 - capdata-legal-per-skill-cap-for-hammerdin-x3-and-sorceress_normal30_atk-0.1.8-do-not-queue.md"
  - "backlog/tasks/task-54002 - capdata2-reorder-the-remaining-plan-tables-to-the-game.exe-skill-cap-0.1.9-hash-changing-held.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Follow-up of capdata2: Expand was not cap-aware, so goal files expanded to illegal early spends and two goal-file checks were skipped. Done when Expand equals the reordered tables and the checks run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Expand defers points above the game.exe per-skill cap via one shared helper (plandata.SkillCapClvl)
- [x] #2 druid fire guide and poison nova goal-file row equality un-skipped and green
- [x] #3 combat, leveler, points, scenario, bot, agency packages green
<!-- AC:END -->
