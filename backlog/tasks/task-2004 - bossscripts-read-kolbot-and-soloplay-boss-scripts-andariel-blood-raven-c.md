---
id: TASK-2004
title: 'bossscripts: read kolbot and SoloPlay boss scripts (Andariel, Blood Raven, Countess, Summoner, Radament, Duriel, Mephisto)'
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
ordinal: 1810000
card: "bossscripts"
no_milestone: "from the prior art audit (priorartaudit)"
lane: next
owns:
  - "docs/research/priorart/bossscripts.md"
exclusive: []
contracts: []
branch: agent/bossscripts
result: "docs/research/priorart/bossscripts.md: 11 boss scripts read in local clones (kolbot f74106d, SoloPlay cf741fd), tagged V/S/U, register row proposals included; fight logic in the generic Attack layer not read; offline, no live verification."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: register row P007 is a High relevance source we only skimmed or never opened (docs/research/priorart/REGISTER.md). Done when: a note answers the questions below. Read: kolbot libs/scripts Andariel.js, Countess.js, Summoner.js, Radament.js, Duriel.js, Mephisto.js (branch restructure) and SoloPlay libs/SoloPlay/Scripts bloodraven.js, summoner.js, radament.js, mephisto.js (andariel.js and duriel.js already read). Questions: stand points, opener, back-off and leave lines, pack handling, escort and poison rules, preconditions and gates, how the hero is kitted before the fight. Rules: docs/process/prior-art-sweep.md. Paraphrase only, no code copied, D2R facts marked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The real files named in the card were read and the note answers each question with V, S or U tags (file and line or URL)
- [x] #2 The note ends with the proposed register row changes (read status, owner, new rows found) and says what was not read
<!-- AC:END -->
