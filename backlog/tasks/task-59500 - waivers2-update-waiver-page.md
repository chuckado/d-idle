---
id: TASK-59500
title: >-
  waivers2: update the 0.1.7 waiver page with the owner decisions and the real
  G3 evidence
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
ordinal: 59500000
card: "waivers2"
no_milestone: "0.1.7 cut decision page"
branch: agent/waivers2
lane: next
verified: U
evidence: "merged via queue #2913 (commit 4cd27d3, 2026-12-11); not verified live"
owns:
  - "docs/process/cut-0.1.7-waivers-2026-12-11.md"
  - "backlog/tasks/task-58800 - waivers-0.1.7-stable-waiver-decision-page-and-release-note-text.md"
exclusive: []
contracts: []
result: "docs/process/cut-0.1.7-waivers-2026-12-11.md: records owner decisions 2026-12-11 (G1 and stand-in halves of G2, G3 waived; G5 hard gate), G3 real evidence (run C 48/48, 9/9) and the gate table after prep2. Docs only; not verified live."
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
