---
id: TASK-25738
title: 'setupfail: Fable review of setup-caused run failures (register, causes, first cards)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T16:40:00Z'
labels:
  - docs
  - research
milestone: m-24
dependencies: []
priority: high
ordinal: 25618000
card: "setupfail"
branch: agent/setupfail-review
lane: next
result: "Closed by owner chat 'all of them' 2026-12-12 (all criteria evidenced on main): Register of 77 setup-caused failures (31 recent read by the reviewer, 46 older from a sweep), seven root causes, existing rules that did not hold, review of the coordinator proposal and three first cards (effcfg, soaktrip, labdriver). Docs only, nothing run on the lab, not verified live."
owns:
  - "docs/research/setup-failures-fable-review-2026-12-09.md"
exclusive: []
contracts: []
evidence: "docs/research/setup-failures-fable-review-2026-12-09.md (212 lines, sections at lines 7,16,52,107); merge 5935fc201 'Merge agent/setupfail-review'"
verified: offline
closed_by: owner 2026-12-12 chat 'all of them'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
User complaint 2026-12-09: labs, soaks and verifications keep failing for setup reasons. Done when the review doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Failure register with class, cause, cost, source and V/U tags
- [x] #2 Root-cause analysis names the existing rules that did not prevent each class
- [x] #3 Coordinator proposal reviewed; ranked recommendations with what-not-to-build
- [x] #4 First three cards listed with title, owns and size
<!-- AC:END -->
