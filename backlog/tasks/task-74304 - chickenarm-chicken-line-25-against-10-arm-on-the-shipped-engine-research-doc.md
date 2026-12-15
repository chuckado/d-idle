---
id: TASK-74304
title: >-
  chickenarm: chicken line 25 against 10 arm on the shipped engine (research
  doc)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T06:07:00Z'
updated_date: '2026-12-15T21:16:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 68719000
card: "chickenarm"
no_milestone: "research doc"
branch: agent/chickenarm
lane: next
verified: U
evidence: "merged via queue #3078 (commit 5a0e625, 2026-12-12); not verified live"
owns:
  - "docs/research/chicken-arm-experiment-2026-12-12.md"
exclusive: []
contracts: []
result: "Docs only, nothing run. combat.chickenPct 10 (and 15) is an env arm on the control row via D2SCEN_KNOBS, hash-neutral; must run on a deskpanic-fixed tree (deskpanic not on main yet); PROPOSED rule, commands and label gap in the doc. Not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: price the chicken line (25 against 10) with an env arm. Done when: the plan doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Arm plan, measures, PROPOSED rule, commands and labels documented
<!-- AC:END -->
