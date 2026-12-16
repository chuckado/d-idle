---
id: TASK-74607
title: 'wirecheckspace: wirecheck.py reads a golden path whose key contains a space (loadout .sealed.not immune)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T15:37:00Z'
labels:
  - watch
  - bug
  - lane-ui
dependencies: []
priority: low
ordinal: 68857000
result: "superseded by wirelines (TASK-74545, 0bf9ebbeb): wirecheck.py reads goldens per line, so the key with a space parses; python3 -I ui/tools/wirecheck.py prints 14 pinned, 0 UNPINNED, 0 bad paths on main; not verified live"
evidence: "origin/main f383b4135: wirecheck output above; lane-api re-ran it on a detached checkout"
card: "wirecheckspace"
no_milestone: "unblocks wirepin2 (api lane)"
branch: agent/wirecheckspace
lane: next
verified: U
owns:
  - "ui/tools/wirecheck.py"
  - "ui/tools/test_wirecheck.py"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-api reports TASK-74519 wirepin2 is at 238 of 239 pinned; the last path loadout .sealed.not immune cannot be read because wirecheck.py splits on whitespace. Done when the tool reads it, then wirepin2 pins the path.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/tools/wirecheck.py parses a path with a space in a key and reports it pinned or unpinned correctly
- [x] #2 python3 -I ui/tools/wirecheck.py still prints 0 UNPINNED, 0 bad paths
<!-- AC:END -->
