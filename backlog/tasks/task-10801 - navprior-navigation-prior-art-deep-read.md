---
id: TASK-10801
title: 'navprior: navigation prior-art deep read (Kolbot, SoloPlay, Koolo, d2mapapi)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T20:30:00Z'
updated_date: '2026-12-07T20:30:00Z'
labels:
  - research
  - docs
dependencies: []
priority: medium
ordinal: 736000
card: "navprior"
no_milestone: "follows slice A/B 2026-12-07"
branch: agent/navprior
lane: next
verified: U
owns:
  - "docs/research/priorart/nav-prior-art-2026-12-07.md"
  - "docs/research/priorart/REGISTER.md"
evidence: "Docs only. Shallow clones of kolbot, kolbot-SoloPlay, SoloLeveling, koolo read; blacha map README via gh; kolbot issues 120, 176, 245, 383, 476 read."
result: "nav-prior-art-2026-12-07.md: how Kolbot moves between areas (parent-table BFS, 16 hop special cases, shallow stuck ladder, failures end by timeout), map generators for offline corpora, and five ideas for d.idle with cost and what we have; register row P074 added. Not verified: d2mapapi source, how Koolo feeds the seed to its generator."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the remaining nav gaps (replan from anywhere, generic stuck ladder, area graph, offline corpus, coverage gate) need prior art read deep. Done when: the note and register row exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/priorart/nav-prior-art-2026-12-07.md with V/S/U tags and the five ideas
- [x] #2 register row with read status
<!-- AC:END -->
