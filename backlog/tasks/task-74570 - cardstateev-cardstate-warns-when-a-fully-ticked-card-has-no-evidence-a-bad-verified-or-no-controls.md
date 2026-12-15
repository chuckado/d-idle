---
id: TASK-74570
title: >-
  cardstateev: cardstate warns when a fully ticked card has no evidence, a bad
  verified, or no controls
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T19:36:00Z'
updated_date: '2026-12-15T20:37:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68835000
card: "cardstateev"
no_milestone: "ops lane chore"
branch: agent/cardstateev
lane: next
verified: offline
evidence: "python3 -I tools/backlog/test_cardstate.py: Ran 14 tests OK; python3 -I tools/backlog/cardstate.py --branch agent/cardstateev printed the new WARN at auto-done lines until evidence: was filled"
result: "merged, offline tests, not verified on a real merge"
owns:
  - "tools/backlog/cardstate.py"
  - "tools/backlog/test_cardstate.py"
  - "AGENTS.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Root cause of ~600 merged-but-open cards (coordinator note 2026-12-15): auto-done's follow-up commit is rejected by the pre-commit check.py closing rule because cards have no evidence:. This makes the worker see it in preflight before branch-ready. The ops-repo change to auto_done.py is not part of this card.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cardstate.py reports one line per card whose boxes are all ticked but whose evidence: is missing or empty, whose verified: is not live|offline|U, or that is a probe/drill/model-check/d2d-measure/gate card with empty controls:, using the same rule and the same date grandfathering as tools/backlog/check.py closing_findings and controls_findings (imported or shared, not copied)
- [x] #2 The new lines are WARN by default and FAIL under CARDSTATE_STRICT, like the result: line; unit tests cover each of the three findings and a grandfathered card
- [x] #3 AGENTS.md says to tick the acceptance criteria and fill result: AND evidence: at the end; new_task.py is NOT changed (no default evidence value)
<!-- AC:END -->
