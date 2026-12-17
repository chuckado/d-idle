---
id: TASK-74354
title: 'land019knobs: resource knob count 81 after healPortalPct'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T01:00:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
priority: medium
ordinal: 68732000
card: "land019knobs"
no_milestone: "0.1.9 stack landing (land019, owner go 2026-12-12)"
branch: agent/land019-p6
lane: next
verified: U
evidence: "merged via queue #3160 (commit 2ca3afb, 2026-12-13); not verified live"
owns:
  - "cmd/d2bot/resource_test.go"
exclusive: []
contracts: []
result: "cmd/d2bot TestResourceKnobsRegistered expects 81 resource.* knobs after potionA added resource.healPortalPct (stack019 step 16; red at 80 after the merge). Package tests green locally at nice 19 on the worker host; offline only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 piece tests green on the worker host
<!-- AC:END -->
