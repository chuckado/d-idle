---
id: TASK-71911
title: 'potionA: potion policy A, heal-only trips stop burning portal scrolls'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-12T04:28:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 25638000
card: "potionA"
no_milestone: "held 0.1.9 stack branch"
branch: agent/land019-p6
lane: next
ship: on
evidence: town trip log lines with reason 'heal-only' fewer; scrolls bought per hour
verified: U
result: "Held 0.1.9 branch, default ON (resource.healPortalPct 35): a heal-only trip (life reason only, kit fine) portals only below 35 percent life; above it walks near town, else carries on. Offline only: worker-host go test of internal/resource and internal/env passes, not verified live; the death-rate gate is the recert run. effcfg --app hash 1a70554341c7. No overlap with the deathrules route/road guard files."
owns:
  - "internal/resource/town.go"
  - "internal/resource/tuning.go"
  - "internal/resource/policy_test.go"
  - "internal/env/tuning_resource.go"
  - "docs/knobs.md"
  - "docs/resource.md"
exclusive: []
contracts: []
knob:
  - "resource.healPortalPct"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: potion policy A (owner 2026-12-11): 1,438 of 3,373 visits were heal-only. Done when: the rule and knob are in, tests red on the old rule, hash recorded.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 heal-only trip rule with knob resource.healPortalPct (35), two-build test red on old code
- [x] #2 knob table and effcfg hash recorded
<!-- AC:END -->
