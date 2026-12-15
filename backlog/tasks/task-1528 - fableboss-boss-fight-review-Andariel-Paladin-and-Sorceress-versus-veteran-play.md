---
id: TASK-1528
title: >-
  fableboss: boss fight review, Andariel, Paladin and Sorceress versus veteran
  play
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T04:10:00Z'
updated_date: '2026-12-03T04:51:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 695000
card: "fableboss"
no_milestone: "one-off review requested by the coordinator"
branch: agent/fableboss
lane: next
owns:
  - "docs/reviews/"
exclusive: []
contracts: []
result: "Review written: docs/reviews/boss-fight-review-2026-12-03.md (10 important gaps, 8 nits, 4 scenarios, data-first proposal, test plan). Docs only, code trace at origin/main 4df5b675a, nothing run in a game, not verified live. Build-specific parts: none changed; the proposal puts Paladin and Sorceress boss behaviour in internal/combat/classdata/profiles.json rows and boss facts in a boss row. Checks: leakcheck -mode fail 0 hits, tools/ci/doclinks.py, tools/backlog/check.py."
evidence: "docs/reviews/boss-fight-review-2026-12-03.md section 2 (code trace table)"
verified: U
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the coordinator asked how the bot fights an act boss (Andariel first) against what a veteran Normal player does, for the Paladin and the Sorceress default plans. Done when: the review doc exists with ranked gaps, scenarios, data-first changes and a test plan. Consumer: the coordinator's boss-tactic cards (none cut yet).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/reviews/boss-fight-review-2026-12-03.md lists ranked gaps with CONFIRMED or PLAUSIBLE tags, scenarios, data-first changes and a test plan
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
