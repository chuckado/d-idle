---
id: TASK-74513
title: 'ui110a: Linux binary didle-ui, application id com.didle.ui, title d.idle'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T02:25:00Z'
labels:
  - docs
  - chore
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 68803000
card: "ui110a"
branch: agent/ui110a
lane: next
verified: U
evidence: "merge of agent/ui110a on origin/main (07f090d95); checks as stated in result"
result: "Linux runner renamed (BINARY_NAME didle-ui, id com.didle.ui, title d.idle). Built and run on the worker host under guirun: bundle/didle-ui starts, panels render (V). flutter analyze clean; flutter test 396 pass, 23 fail, all goldens without goldens/linux (pre-existing). Mac check not re-run (lock unchanged)."
owns:
  - "ui/linux/CMakeLists.txt"
  - "ui/linux/runner/my_application.cc"
  - "docs/ui-linux-build.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/linux BINARY_NAME didle-ui, APPLICATION_ID com.didle.ui, title d.idle
- [x] #2 flutter build linux gives bundle/didle-ui and it runs under guirun
<!-- AC:END -->
