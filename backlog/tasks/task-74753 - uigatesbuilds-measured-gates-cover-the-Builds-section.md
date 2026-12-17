---
id: TASK-74753
title: 'uigatesbuilds: measured gates cover the Builds section'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T03:16:00Z'
updated_date: '2026-12-17T03:55:00Z'
labels:
  - watch
  - bug
  - lane-ui
milestone: m-19
dependencies: []
priority: low
ordinal: 68941000
card: "uigatesbuilds"
branch: agent/uigatesbuilds
lane: next
verified: U
owns:
  - "ui/tools/gates_lib.py"
  - "ui/tools/gates.sh"
  - "ui/tools/test_gates.py"
exclusive: []
contracts: []
result: "gates_lib.py SECTIONS and gates.sh secs now include builds; python3 -I ui/tools/test_gates.py: 17 OK (the sections test failed before); not run on the lab Mac"
evidence: "python3 -I ui/tools/test_gates.py"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by the uidelivered check: test_sections_match_the_app failed, builds was missing from the measured gates.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SECTIONS in gates_lib.py and the secs list in gates.sh name every shell.dart section including builds; test_gates.py passes
<!-- AC:END -->
