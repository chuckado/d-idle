---
id: TASK-74504
title: 'uici-required: promote the ui CI job from non-blocking to required'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T20:31:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74480
priority: low
ordinal: 68791000
card: "uici-required"
branch: agent/uici-required
lane: later
verified: U
owns:
  - ".github/workflows/ci.yml"
  - "docs/ci.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner kept the non-blocking ui job (decision 09) with the note that it must become required at a set point. ENTRY CRITERION (do not start before it holds, no calendar date): the ui job of card uici has 20 consecutive green runs on main spread over at least 7 days, with no red or cancelled run of that job in between (count them with gh run list for the ci workflow and read the ui job of each). Step: remove continue-on-error from the ui job, keep the job-level lane condition, and make the job report success when it is skipped by that condition, so a required check never stays pending; say in docs/ci.md how the queue treats a red ui job. Rollback: git revert of the merge commit puts continue-on-error back. Green checks: tools/ci/scripts.sh; python3 -I tools/ci/test_windows_check.py; the first run after the merge. Done when: the boxes below hold. The number 20 is the proposal's value for the owner's N: the coordinator changes it here if the owner names another.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 result: lists the 20 consecutive green run ids of the ui job and the dates of the first and the last (7 days or more apart)
- [ ] #2 After the merge a deliberately failing flutter test on a throwaway branch pull request shows the ui check red and required (link the run; do not merge it)
- [ ] #3 A diff that touches no ui path still gets a completed ui check, not a pending one (link a run)
<!-- AC:END -->
