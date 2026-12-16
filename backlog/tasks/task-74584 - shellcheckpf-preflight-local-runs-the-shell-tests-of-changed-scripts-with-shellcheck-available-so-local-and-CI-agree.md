---
id: TASK-74584
title: >-
  shellcheckpf: preflight-local runs the shell tests of changed scripts with
  shellcheck available, so local and CI agree
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-16T00:52:00Z'
updated_date: '2026-12-16T01:00:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 68842000
card: "shellcheckpf"
no_milestone: "follow-up of main red 2026-12-15"
branch: agent/shellcheckpf
lane: next
verified: U
owns:
  - "tools/preflight-local.sh"
  - "tools/ci/shellcheck-ensure.sh"
  - "tools/ci/shellcheck-ensure_test.sh"
  - "tools/ci/scripts.sh"
result: "tools/ci/shellcheck-ensure.sh (system shellcheck, else pinned shellcheck-py 0.11.0.1 wheel in a cache venv, else a loud SKIPPED on stderr, exit 0) and a fail-safe preflight-local.sh step that runs the changed _test.sh files (and siblings of changed .sh) with it on PATH. Verified offline, not live."
evidence: "bash tools/ci/shellcheck-ensure_test.sh (ok, fake pip and fake PATH); real run installed the wheel once into the cache venv, second call 3 ms; tools/preflight-local.sh on this branch runs the step; bite proof in a scratch worktree: appended an unquoted echo to tools/lab-mac-runner-setup.sh, preflight FAILED the shell-tests step with the shellcheck SC findings (scratch branch removed). verified: offline"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Main went red 2026-12-15 (run 49678414773) because the lab-mac-runner tests skipped shellcheck on the head box (not installed) while the CI runner has it, and a process-limit override that only the CI limit exposed. Coordinator request: make preflight-local.sh run shellcheck through a pinned pip wheel in a scratch venv when no system shellcheck exists, or say SKIPPED loudly. Reference for the wheel: pip install shellcheck-py (0.11.0 worked on the head box).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/ci/shellcheck-ensure.sh prints the path of a shellcheck binary: the system one if present, else a pinned PyPI wheel (shellcheck-py, exact version pinned in the script) in a venv under the user cache dir, created once; when it cannot get one it prints a loud SKIPPED line on stderr and exits 0 with no path
- [x] #2 tools/preflight-local.sh gets a step that, for every changed (vs the base) tools/**/*_test.sh and for every changed script that has a sibling <name>_test.sh, runs that test with the ensured shellcheck on PATH and fails when the test fails; with no shellcheck it prints SKIPPED loudly (never silent); the step is fail-safe: an ensure error never fails preflight by itself
- [x] #3 tools/ci/shellcheck-ensure_test.sh covers the system-present, wheel-fallback (fake pip) and SKIPPED paths offline; preflight-local.sh on this branch ends clean; no wall-clock ceiling in the test
<!-- AC:END -->
