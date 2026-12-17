---
id: TASK-15200
title: 'policycheck: Policy page fixture check script and one command for all page checks'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-07T21:00:00Z'
updated_date: '2026-12-07T21:00:00Z'
labels:
  - watch
  - chore
  - merged-not-verified
  - lane-api
dependencies: []
priority: medium
ordinal: 735100
card: "policycheck"
wireframe: n/a
no_milestone: "UI audit 2026-12-07 verification pass"
branch: agent/policycheck
lane: next
verified: U
owns:
  - "tools/uishots/policycheck.py"
  - "tools/uishots/pagechecks.sh"
  - "tools/uishots/pages.go"
  - "tools/uishots.sh"
evidence: "tools/uishots/policycheck.py on the fixture server, sorceress and paladin, 390 and 1280 px: 4 of 4 ok (page 1,318 px at 390 px without lock lines)"
result: "policycheck.py (header, no sideways scroll, 44 px, no questions, denylist, plan card name + style + proof, locked options with price, 390 px height bound 1,400) and tools/uishots/pagechecks.sh (all *check.py on both builds). Real defect fixed in pages.go: the Paladin fixture never mounted the Policy page (no tuner connected); the fixture now has a no-op tuner and two locked repair options. Necromancer: no fixture (serve takes sorceress or paladin). Fixture pictures only, pagechecks.sh itself not run end to end."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Policy page was the one page without a fixture check script. Done when: policycheck.py passes for Sorceress and Paladin and one command runs all page checks.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 policycheck.py passes at 390 and 1280 px for Sorceress and Paladin
- [x] #2 tools/uishots/pagechecks.sh runs every page check
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
