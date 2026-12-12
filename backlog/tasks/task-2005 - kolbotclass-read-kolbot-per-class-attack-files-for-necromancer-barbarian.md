---
id: TASK-2005
title: 'kolbotclass: read kolbot per-class attack files for Necromancer, Barbarian, Druid, Amazon, Assassin'
status: To Do
assignee:
  - pro-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-05T12:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: high
ordinal: 1811000
card: "kolbotclass"
no_milestone: "from the prior art audit (priorartaudit)"
lane: next
owns:
  - "docs/research/priorart/kolbotclass.md"
exclusive: []
contracts: []
branch: "agent/kolbotclass"
result: "docs/research/priorart/kolbotclass.md: all five per-class attack files read in full from a local kolbot clone (restructure, f74106d); answers by class with V/U tags and file lines; proposes P001 to V and two new rows; offline, not verified against the live game."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: register row P001 is a High relevance source we only skimmed or never opened (docs/research/priorart/REGISTER.md). Done when: a note answers the questions below. Read: kolbot libs/core/Attacks/Necromancer.js (about 580 lines), Barbarian.js, Druid.js, Amazon.js, Assassin.js and libs/config/<Class>.js (branch restructure). Questions: curse order, summons, corpse use, trap layout, positioning, the immune fallback, the retreat and dodge step, and the timed and untimed skill pair per class. Rules: docs/process/prior-art-sweep.md. Paraphrase only, no code copied, D2R facts marked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The real files named in the card were read and the note answers each question with V, S or U tags (file and line or URL)
- [x] #2 The note ends with the proposed register row changes (read status, owner, new rows found) and says what was not read
<!-- AC:END -->
