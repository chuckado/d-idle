---
id: TASK-38102
title: 'classaudit-assassin: class audit of the Assassin (docs only)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T19:02:00Z'
updated_date: '2026-12-15T20:45:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 34211000
card: "classaudit-assassin"
no_milestone: "owner class-readiness audit, docs only"
branch: agent/audit-assassin
lane: next
verified: U
evidence: "merged via queue #2737 (commit 2522737, 2026-12-10); not verified live"
owns:
  - "docs/research/class-audit-assassin-2026-12-10.md"
exclusive: []
contracts: []
result: "Docs only, offline, not verified live. buildlint mutation test: 16 of 17 injected Assassin mutations caught; B5 stat quests allow 15 free points at clvl 2 (missed); no rule for the per-skill cap clvl >= reqlevel + points held, which both default Assassin tables break (37 points, d2d rules.cpp:1513; the repo contradicts itself on whether the game has the cap). Trap planner proven only on a CHEATED clvl 30 hero. Fire Blast and Dragon Flight name bug in combat/rules.go. Six ordered cards, 5 worker-host nights."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Mutation test of buildlint rules B1-B7 for the Assassin reported
- [x] #2 Plan data, skill fidelity and earned-Andariel gap list with ordered cards written, claims tagged V/S/U
<!-- AC:END -->
