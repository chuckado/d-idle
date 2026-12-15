---
id: TASK-16300
title: 'uibuildreview: design review of the build pages (Setup plan step, Policy plan card, Skills tabs)'
status: Done
assignee:
  - live-agent
created_date: '2026-12-08T04:50:00Z'
updated_date: '2026-12-08T04:50:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 736000
card: "uibuildreview"
no_milestone: "one-off review for the wireframe line"
branch: agent/buildpagesreview
lane: next
verified: U
owns:
  - "docs/research/ui-build-pages-review-2026-12-07.md"
evidence: "fixture viewer (tools/uishots serve, origin/main ebda1f185) + headless Chromium at 390 and 1280 px, Sorceress and Paladin; pictures in ~/.cache/uiaudit/build-review"
result: "docs/research/ui-build-pages-review-2026-12-07.md: 12 ranked problems with picture evidence, five redesigns (wireframe artifact linked in the doc), missing backend fields per endpoint, seven build cards with sizes and non-overlapping ownership, five owner decisions with recommendations. Review only, no code changed. Fixture data only; not verified live, no contrast or screen-reader pass."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner finds the build pages weak and wants a design review before they are rebuilt. Done when: the review doc is committed with ranked problems, redesign wireframes, backend gaps, build order and owner decisions.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Build pages rendered at 390 and 1280 px for Sorceress and Paladin and judged as a new player
- [x] #2 Top 12 problems, five redesign wireframes, backend gaps, build order and owner decisions written
<!-- AC:END -->
