---
id: TASK-74583
title: >-
  runnerredfix: main CI red from the lab-mac-runner tests (ulimit value and
  shellcheck findings)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T00:44:00Z'
updated_date: '2026-12-16T01:13:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: high
ordinal: 68842000
card: "runnerredfix"
no_milestone: "main red"
branch: agent/runnerredfix
lane: next
fixes: main-red
verified: offline
owns:
  - "tools/lab-mac-runner-setup.sh"
  - "tools/lab-mac-runner-setup_test.sh"
  - "tools/lab-mac-runner-remove.sh"
  - "tools/lab-mac-runner-remove_test.sh"
result: "merged, offline: tests and shellcheck 0.11.0 clean on the head box and under a 63000 process limit; not verified on the CI runner until main goes green"
evidence: "bash tools/lab-mac-runner-setup_test.sh and -remove_test.sh ok with shellcheck on PATH (venv shellcheck-py 0.11.0); shellcheck -x on the four files rc 0; the same test under ulimit -u 63000 ok; tools/ci/scripts.sh prints no lab-mac FAIL (the nobody-traced lines come from tools/credit/test_credit.py); the log of run 49678414773 listed the original findings"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CI run 49678414773 on main 20e3de7ef, job test, step Scripts: (1) runjob dies with 'cannot set ulimit -u 200000' because the test overrides LMR_NPROC above the CI hard limit; (2) shellcheck (installed on the CI runner, not on the head box) reports SC2016, SC2010, SC1090, SC2209, SC2034, SC2030/31, SC2015. The 'a: nobody traced it' lines of the same step come from tools/credit/test_credit.py (expected output of a negative test), not from this.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/lab-mac-runner-setup_test.sh passes on the CI runner: the test no longer asks for a process limit above the runner's hard limit
- [x] #2 shellcheck -x on tools/lab-mac-runner-setup.sh, tools/lab-mac-runner-remove.sh and both _test.sh files has no findings (same invocation as the tests use); no safety assertion is weakened
<!-- AC:END -->
