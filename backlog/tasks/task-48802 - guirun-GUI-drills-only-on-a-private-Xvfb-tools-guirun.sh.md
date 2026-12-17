---
id: TASK-48802
title: 'guirun: GUI drills only on a private Xvfb (tools/guirun.sh)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T00:55:00Z'
updated_date: '2026-12-11T01:12:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-ops
milestone: m-23
dependencies: []
priority: medium
ordinal: 47001000
card: "guirun"
result: "tools/guirun.sh + guirun_test.sh (fakes, passes) + docs/process/gui-drill-isolation.md. Not verified with a real Xvfb or toolkit."
branch: agent/guirun
lane: next
ship: on
evidence: tools/guirun_test.sh passes
verified: U
owns:
  - "tools/guirun.sh"
  - "tools/guirun_test.sh"
  - "docs/process/gui-drill-isolation.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 tools/guirun.sh runs a command on its own Xvfb (>=90) with a scrubbed env
- [x] #2 tools/guirun_test.sh passes without a display
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
