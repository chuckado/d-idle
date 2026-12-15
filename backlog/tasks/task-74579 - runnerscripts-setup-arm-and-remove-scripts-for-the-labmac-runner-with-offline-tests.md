---
id: TASK-74579
title: 'runnerscripts: setup, arm and remove scripts for the labmac runner, with offline tests'
status: To Do
assignee:
  - credit-runner
created_date: '2026-12-15T22:18:00Z'
labels:
  - ops
  - feature
  - lane-ops
dependencies: []
priority: high
ordinal: 68839000
card: "runnerscripts"
no_milestone: "owner order 2026-12-15 lab runner"
branch: agent/runnerscripts
lane: next
verified: U
owns:
  - "tools/lab-mac-runner-setup.sh"
  - "tools/lab-mac-runner-setup_test.sh"
  - "tools/lab-mac-runner-remove.sh"
  - "tools/lab-mac-runner-remove_test.sh"
  - "docs/process/lab-mac-runner.md"
  - "tools/ci/scripts.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Deliverable 2 of the lab-runner order. Design: docs/process/lab-mac-runner.md (sections 3.1 to 3.9 and 5 are the spec; the owner chose all defaults on 2026-12-15). Nobody runs these on the lab Mac in this card; the coordinator runs them later. Patch doc for the YAML: TASK-74577 (separate card).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 tools/lab-mac-runner-setup.sh has modes install (root, on the lab Mac: daemon, root-owned wrapper, pinned runner tarball with sha256, pf anchor, pinned CocoaPods prefix, home-mode report) and arm (head box: mints a one-job JIT config with gh api, sends it over ssh stdin into the 0700 spool, never on disk or in argv or logs); every mode has --dry-run that prints the commands and changes nothing
- [ ] #2 tools/lab-mac-runner-remove.sh has --disarm (head box: delete pending arm file, drop the stop file, delete labmac runners through the API; exit 0 and no change when nothing is armed) and --purge (root on the lab Mac: boot out and delete the daemon, wrapper, pf anchor, pinned tools, spool, then the standard user); both with --dry-run
- [ ] #3 tools/lab-mac-runner-setup_test.sh and tools/lab-mac-runner-remove_test.sh run offline with a fake ssh and a fake gh on PATH and assert: no token or JIT config in argv, in logs, or in files; dry-run changes nothing; arm refuses a second arm; disarm with nothing armed is a no-op; the host comes only from RUNNER_HOST; shellcheck-clean if shellcheck exists
- [ ] #4 docs/process/lab-mac-runner.md marks the five owner decisions as decided (owner, 2026-12-15, all defaults); the U items stay U; the pinned runner version and sha256 are named with the page they were read from; no real hostname, IP or home path anywhere (leakcheck 0 hits)
<!-- AC:END -->
