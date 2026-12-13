---
id: TASK-47000
title: 'nextprs: next upstream PR candidates after Fire Hit 1034 (survey)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - d2d
  - d2d-measure
milestone: m-18
dependencies: []
priority: medium
ordinal: 47000000
card: "nextprs"
branch: agent/nextprs
lane: next
controls: "free: docs-only survey of decomp docs (no emulator run, no game)"
result: "Closed by owner chat 'all of them' 2026-12-12 (all criteria evidenced on main): docs/research/next-upstream-prs-2026-12-10.md: survey of decomp50 to decomp79 deviations; none has a PR candidate yet; best next is decomp76 D1 (Baal kill credit per player, game side V run, d2d side V read, needs a two-player world test), then decomp78 D1+D2 (Gidbinn trigger and pack size); batching = one PR per mechanism, siblings bundled; worker brief outlines for the top two; docs only, not verified live"
owns:
  - "docs/research/next-upstream-prs-2026-12-10.md"
exclusive: []
contracts: []
evidence: "docs/research/next-upstream-prs-2026-12-10.md (88 lines, sections at lines 9,17,45,51); merge 2185a1f10 'Merge agent/nextprs'"
verified: offline
closed_by: owner 2026-12-12 chat 'all of them'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: after the Fire Hit fix merged upstream, pick the next proven d2d-vs-game deviation worth a PR. Done when: a table of candidates with evidence level, file:line, size, verifier state, a ready/not-worth verdict, batching advice and a worker brief outline exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 survey doc with V/S/I/U tags, candidates ranked, brief outline for the top two
<!-- AC:END -->
