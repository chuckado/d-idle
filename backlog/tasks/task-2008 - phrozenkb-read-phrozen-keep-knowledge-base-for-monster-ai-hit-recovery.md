---
id: TASK-2008
title: >-
  phrozenkb: read Phrozen Keep knowledge base for monster AI, hit recovery and
  formulas
status: Done
assignee:
  - pro-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-12T15:53:00Z'
labels:
  - docs
  - research
dependencies: []
priority: high
ordinal: 1814000
card: "phrozenkb"
no_milestone: "from the prior art audit (priorartaudit)"
lane: next
owns:
  - "docs/research/priorart/phrozenkb.md"
result: "Closed by owner popup 2026-12-12 (all criteria evidenced on main): Fetched the raw Phrozen Keep KB pages (index plus MonStats, MonStats2, Formulae, Missile Distance and others); no AI, aggro or hit recovery article exists; two decomposition candidates (aidel, threat); register changes proposed in the note. Not verified live; forum and AI Compendium not read."
branch: agent/phrozenkb
exclusive: []
contracts: []
evidence: "docs/research/priorart/phrozenkb.md; merge 'Merge agent/phrozenkb' eb659b834"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: register row P003 is a High relevance source we only skimmed or never opened (docs/research/priorart/REGISTER.md). Done when: a note answers the questions below. Read: Phrozen Keep KB index and the monster AI, aggro, hit recovery, missile and damage threads (headless browser on the worker host if curl is blocked; read only). Questions: which write-ups exist for 1.14d, what they say that our tables or the monster fidelity cards contradict, and which are worth a decomposition check. Rules: docs/process/prior-art-sweep.md. Paraphrase only, no code copied, D2R facts marked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The real files named in the card were read and the note answers each question with V, S or U tags (file and line or URL)
- [x] #2 The note ends with the proposed register row changes (read status, owner, new rows found) and says what was not read
<!-- AC:END -->
