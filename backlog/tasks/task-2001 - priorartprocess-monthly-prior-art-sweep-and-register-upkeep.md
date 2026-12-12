---
id: TASK-2001
title: 'priorartprocess: monthly prior art sweep and register upkeep'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 1816000
card: "priorartprocess"
branch: agent/priorartprocess
partial: true
partial_reason: "REGISTER.md and the reading queue are outside owns; the sweep note proposes the changes; the next sweep card is for the coordinator"
no_milestone: "from the prior art audit (priorartaudit)"
lane: next
owns:
  - "docs/research/priorart/sweep-2026-12.md"
exclusive: []
contracts: []
result: "first sweep note written (docs/research/priorart/sweep-2026-12.md): gh refresh of 43 repos, searches, Arctic Shift titles; not verified live (docs only). REGISTER.md and the reading queue NOT edited (outside owns): changes proposed in the note; next sweep card not created (brief). AC2 open."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the SoloLeveling miss came from survey rows nobody went back to. Done when: the first sweep ran per docs/process/prior-art-sweep.md and wrote the sweep note. The card recurs monthly: copy it as the next card on the first week of each month. The register (docs/research/priorart/REGISTER.md) and the reading queue are updated by the sweep owner at the end of each sweep (the rule: reading cards never edit the register). The first sweep includes Reddit through the Arctic Shift API (P026) and the Phrozen Keep index if TASK-2008 has not run.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Sweep note lists what was searched, what was unreachable, counts by read status before and after, and High rows at M or N
- [ ] #2 REGISTER.md and the reading queue updated; the next sweep card created
<!-- AC:END -->
