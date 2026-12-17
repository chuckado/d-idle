---
id: TASK-64601
title: 'precheck: one GO/NO-GO command for the night start'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T18:31:00Z'
updated_date: '2026-12-15T21:03:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 62607000
card: "precheck"
branch: agent/precheck
lane: next
verified: U
evidence: "merged via queue #2954 (commit 4314611, 2026-12-11); not verified live"
owns:
  - "tools/night-precheck.sh"
  - "tools/night-precheck_test.sh"
exclusive: []
contracts: []
result: "tools/night-precheck.sh: 20 checks in 8 groups, GO/NO-GO table, exit 1 on NO-GO, --quiet, --json; PATH-shim test all ok; real run at 13:30 printed the table; not verified at night."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/night-precheck.sh prints a GO/NO-GO table of the 8 night checks, exits non-zero on NO-GO, with --quiet and --json
- [x] #2 tools/night-precheck_test.sh covers GO and each NO-GO reason with PATH shims
<!-- AC:END -->
