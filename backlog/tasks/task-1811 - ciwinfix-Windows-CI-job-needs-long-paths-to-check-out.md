---
id: TASK-1811
title: 'ciwinfix: Windows CI job needs long paths to check out'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-05T15:09:00Z'
labels:
  - ops
  - bug
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 1804000
card: "ciwinfix"
branch: agent/ciwinfix
lane: next
verified: U
evidence: "CI run 47532076146, job test-windows: checkout error 'unable to create file backlog/tasks/task-1225 ...' (path too long)"
result: "The test-windows job added by wintests failed at checkout on windows-latest because two backlog card file names exceed the Windows path limit; a first step now sets git core.longpaths so the checkout works. Not run on GitHub until pushed."
controls: "free: a one-line workflow setting; the run after the push is the check"
owns:
  - ".github/workflows/ci.yml"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the test-windows job checks out and runs on windows-latest
<!-- AC:END -->
