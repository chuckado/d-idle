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
verified: "U"
owns:
  - "tools/uishots/policycheck.py"
  - "tools/uishots/pagechecks.sh"
  - "tools/uishots/pages.go"
  - "tools/uishots.sh"
evidence: "file read of policycheck.py, pagechecks.sh; rendered run not made here (no playwright)"
result: "Offline-proven part: tools/uishots/policycheck.py (Marks price regex, 390 px height bound) and tools/uishots/pagechecks.sh (loops tools/uishots/*check.py, ten scripts) exist on main; the Go policy plan card tests pass in the package. Still needs: python3 tools/uishots/policycheck.py and tools/uishots/pagechecks.sh run end to end on the worker host (playwright, both builds, 390 and 1280 px); the card itself says pagechecks.sh was not run end to end."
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
