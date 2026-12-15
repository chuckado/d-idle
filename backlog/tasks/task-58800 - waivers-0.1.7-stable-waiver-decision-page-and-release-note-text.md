---
id: TASK-58800
title: 'waivers: 0.1.7 stable waiver decision page and release-note text'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T14:30:00Z'
updated_date: '2026-12-15T20:57:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: high
ordinal: 58800000
card: "waivers"
no_milestone: "0.1.7 cut decision page"
branch: agent/waivers
lane: next
verified: U
evidence: "merged via queue #2907 (commit 24b9f92, 2026-12-11); not verified live"
owns:
  - "docs/process/cut-0.1.7-waivers-2026-12-11.md"
exclusive: []
contracts: []
result: "docs/process/cut-0.1.7-waivers-2026-12-11.md: per-gate state and waiver wording for G1, G2, G3, G5, the G1 options (a waive, b delay, c second rc; recommends a with the wording in the doc), the Known limits text for docs/releases/0.1.7.md, the ordered owner commands adjusted for waivers and 5 morning decisions. Docs only, nothing build-specific; release/gates.json, docs/releases/0.1.7.md and tags untouched; not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-11: stable 0.1.7 ships with a written waiver of the stand-in soak progression gates, the fix goes to 0.1.8. Prepare the decision page and release-note text; the owner runs the commands later. Done when the doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 the doc gives, per gate G1/G2/G3/G5, the exact state, whether a waiver is needed, the ADR 0037 mechanism and plain waiver wording
- [x] #2 the doc lists the G1 options with pros and cons and one recommendation
- [x] #3 the doc holds the Known limits release-note text, the adjusted command list and at most 5 owner decisions
<!-- AC:END -->
