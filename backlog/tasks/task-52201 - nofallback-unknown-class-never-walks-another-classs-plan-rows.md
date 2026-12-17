---
id: TASK-52201
title: 'nofallback: unknown class never walks another class''s plan rows'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T02:34:00Z'
updated_date: '2026-12-15T20:55:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies: []
priority: medium
ordinal: 50303000
card: "nofallback"
branch: agent/w-nofallback
lane: next
verified: U
evidence: "merged via queue #2894 (commit 381ceb6, 2026-12-11); not verified live"
result: "6 fallbacks found, 1 fixed (Plan.stepsFor unknown class); old code red at runtime: TestStepsForUnknownClassNoFallback: class \"warlock\": 44 steps, want none; class \"warlock\": Pick found a step (same for empty class). Not verified live. Config hash unchanged (no data change)."
owns:
  - "internal/bot/plan.go"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/plan_farmband_test.go"
  - "docs/research/class-fallback-audit-2026-12-10.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 stepsFor returns no rows for an unknown class
- [x] #2 audit doc lists the fallbacks
<!-- AC:END -->
