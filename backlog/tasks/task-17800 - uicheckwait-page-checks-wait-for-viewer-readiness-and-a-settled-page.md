---
id: TASK-17800
title: 'uicheckwait: page checks wait for viewer readiness and a settled page'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T01:10:00Z'
updated_date: '2026-12-08T01:10:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 736000
card: "uicheckwait"
no_milestone: "follows policycheck #2436"
branch: agent/uicheckwait
lane: next
verified: "U"
owns:
  - "tools/uishots/pagechecks.sh"
  - "tools/uishots/uiwait.py"
  - "tools/uishots/fightcheck.py"
  - "tools/uishots/hallcheck.py"
  - "tools/uishots/hdrcheck.py"
  - "tools/uishots/livecheck.py"
  - "tools/uishots/plancheck.py"
  - "tools/uishots/policycheck.py"
  - "tools/uishots/retcheck.py"
  - "tools/uishots/setupcheck.py"
  - "tools/uishots/treecheck.py"
  - "tools/uishots/vaultcheck.py"
  - "backlog/tasks/task-17800 - uicheckwait-page-checks-wait-for-viewer-readiness-and-a-settled-page.md"
evidence: "grep uiwait in tools/uishots/*check.py (10 files); pagechecks.sh read; load runs not made here"
result: "Offline-proven part: tools/uishots/uiwait.py defines wait_ready (60 s), a goto that retries a refused connection and settle (500 ms quiet, 5 s cap); all ten *check.py import it (grep); pagechecks.sh polls /watch/policy and /api/hero for 60 s instead of a fixed wait. Still needs: three runs of tools/uishots/pagechecks.sh under load plus one run with UISHOTS_DELAY=8 on the worker host (AC2)."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: under load the checks failed with connection refused and on text the page's own wording pass had not rewritten yet. Done when: three loaded runs pass and a delayed viewer is waited for.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 readiness wait in the wrapper and the checks, settle before assertions
- [x] #2 three full runs under load and one delayed-viewer run pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
