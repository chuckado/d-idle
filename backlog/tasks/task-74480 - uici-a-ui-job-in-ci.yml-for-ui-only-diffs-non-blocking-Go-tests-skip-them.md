---
id: TASK-74480
title: 'uici: a ui job in ci.yml for ui-only diffs, non-blocking; Go tests skip them'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-14T19:46:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74474
  - TASK-74478
priority: medium
ordinal: 68780000
card: "uici"
branch: agent/uici
lane: next
verified: U
partial: true
partial_reason: "boxes 1 and 2 need a real GitHub run (link the run); no push is possible from the agent. First-run expectations are in docs/ci.md."
result: "ui job (needs changes, continue-on-error, Flutter cloned at ui/.flutter-version, goldens excluded) and a ui-only skip of the Go test steps are in ci.yml; wiring test tools/ci/ui-gates.sh --check-workflow fails on the old tree and passes now. NOT verified on GitHub: no run exists yet; first-run expectations are in docs/ci.md. Promotion is card uici-required, not done."
owns:
  - ".github/workflows/ci.yml"
  - "docs/ci.md"
  - "tools/ci/ui-gates.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: no workflow runs Flutter today, and a ui-only push runs the whole Go test job for nothing. Step: (1) the scope step of the test job treats ui/ and experiments/ like docs (skip the Go steps when nothing else changed); (2) a new job ui runs tools/ci/ui-gates.sh on ubuntu-latest when the diff touches ui/, with the SDK cloned at the tag in ui/.flutter-version (no third-party action), continue-on-error: true (owner decision 2026-12-14: non-blocking at first). It becomes REQUIRED at a set point (owner note 2026-12-14): after 20 consecutive green runs of this job on main over at least 7 days, card uici-required (TASK-74504) removes continue-on-error; docs/ci.md states that criterion. It is a job-level condition inside the one workflow, never an on.paths filter (a skipped workflow leaves a required check pending). Unknown until run: whether the golden tests pass on Linux fonts; if they do not, tag them and say so in result:. Rollback: git revert of the merge commit; nothing else depends on it. Green checks: tools/ci/scripts.sh; python3 -I tools/ci/test_windows_check.py (it parses ci.yml); the first run of the new job on the merge commit, linked in result:. ORDER (owner, 2026-12-14): the tooling cards run one at a time, each merged before the next starts: main green first, then lanemanifest, lanelink, uici, wirepin. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 A push that changes only ui/ shows the ui job run and the Go test steps skipped (link the run)
- [ ] #2 A push that changes only internal/ shows the ui job skipped and the Go test steps run (link the run)
- [x] #3 A failing flutter test does not turn main red while the job is non-blocking (continue-on-error is set; say so in docs/ci.md with the promotion rule)
- [x] #4 The Windows gate still reads the test-windows package list from ci.yml (python3 -I tools/ci/test_windows_check.py passes)
<!-- AC:END -->
