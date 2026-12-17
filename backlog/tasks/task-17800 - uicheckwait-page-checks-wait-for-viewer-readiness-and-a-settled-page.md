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
verified: U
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
evidence: "pagechecks.sh three runs in a row under load plus one run with the viewer delayed 8 s"
result: "pagechecks.sh polls the viewer (page + JSON route, 60 s) instead of a fixed wait; tools/uishots/uiwait.py gives every check wait_ready, a goto that retries a refused connection, and a settle (text and DOM unchanged for 500 ms, max 5 s) before assertions. Assertions unchanged, no page body touched. Verified under load on the worker host."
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
