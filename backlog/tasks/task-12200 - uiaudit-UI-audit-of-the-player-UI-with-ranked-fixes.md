---
id: TASK-12200
title: 'uiaudit: UI audit of the player UI, ranked fixes and wireframe build order'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T21:40:00Z'
updated_date: '2026-12-07T21:40:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735000
card: "uiaudit"
no_milestone: "one-off audit for the wireframe line"
branch: agent/uiaudit
lane: next
verified: U
owns:
  - "docs/research/ui-audit-2026-12-07.md"
evidence: "fixture viewer (tools/uishots serve) + headless Chromium at 390 and 1280 px, 19 pages; pictures in ~/.cache/uiaudit"
result: "docs/research/ui-audit-2026-12-07.md: 19 findings with severity and wireframe mapping, top-15 ranked fixes, build order of the six wireframe screens with sizes and non-overlapping file ownership. Fixture data only; no live run, no contrast or screen-reader pass."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner wants today's UI audited before the wireframe screens are built. Done when: the audit doc is committed with a ranked fix list and build order.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Pages rendered at 390 and 1280 px and walked as a new player
- [x] #2 Ranked top-15 fix list and build order with file ownership written
<!-- AC:END -->
