---
id: TASK-67302
title: 'longrows: default-off LONG-RUN switch for recert rows past 08:30'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T21:42:00Z'
updated_date: '2026-12-15T21:08:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 64606000
card: "longrows"
no_milestone: "tooling follow-up"
branch: agent/longrows
lane: next
verified: U
evidence: "merged via queue #2991 (commit c5d336b, 2026-12-11); not verified live"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
  - "tools/night.sh"
  - "docs/process/long-rows-switch-2026-12-11.md"
exclusive: []
contracts: []
result: "Switch built, default OFF, offline tests pass (andyrecert_drain_test.sh, night_test.sh); not run live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 default refuses a window end after 08:30; override needs the owner confirm
- [x] #2 doc lists three owner options
<!-- AC:END -->
