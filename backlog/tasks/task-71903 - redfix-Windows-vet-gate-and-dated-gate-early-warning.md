---
id: TASK-71903
title: 'redfix: Windows vet gate and dated-gate early warning'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T03:42:00Z'
updated_date: '2026-12-15T21:14:00Z'
labels:
  - ops
  - chore
milestone: m-10
dependencies: []
priority: medium
ordinal: 68715000
card: "redfix"
branch: agent/redfix
lane: next
verified: U
evidence: "merged via queue #3057 (commit 56e6bca, 2026-12-12); not verified live"
result: "GOOS=windows vet and test-compile gate (tools/ci/windows-check.sh, baseline windows-skip.txt, tested) and dated-gate WARN (expiring.py, tested) wired in hygiene, preflight and report.py. Not verified live (no game involved); hash unchanged bfaf8094fdc6."
owns:
  - "tools/ci/windows-check.sh"
  - "tools/ci/windows-skip.txt"
  - "tools/ci/test_windows_check.py"
  - "tools/darklaunch/expiring.py"
  - "tools/darklaunch/test_expiring.py"
  - "tools/darklaunch/report.py"
  - "tools/ci/check.sh"
  - "tools/preflight-local.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Items b1 and c of docs/process/red-main-prevention-2026-12-11.md. Done when both run in preflight and have tests that fail on the old code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 windows-check.sh fails on a new Windows vet or compile error (baseline file for known ones)
- [x] #2 expiring.py warns about dated gates within 72 h, wired as WARN in hygiene and a line in report.py
<!-- AC:END -->
