---
id: TASK-2007
title: 'kooloroutes: read Koolo leveling routes and paladin_leveling.go (D2R, Go)'
status: Done
assignee:
  - pro-runner
created_date: '2026-12-05T12:00:00Z'
updated_date: '2026-12-12T15:54:00Z'
labels:
  - docs
  - research
dependencies: []
priority: high
ordinal: 1813000
card: "kooloroutes"
no_milestone: "from the prior art audit (priorartaudit)"
lane: next
owns:
  - "docs/research/priorart/kooloroutes.md"
result: "Closed by owner popup 2026-12-12 (all criteria evidenced on main): Read Koolo (2023 clone, head 91a04550a) leveling.go, leveling_act1 to act5.go, paladin_leveling.go and the two pickit_leveling files; note docs/research/priorart/kooloroutes.md answers act step order, bail-outs (almost none), the Paladin Holy Fire to respec at 21 to Blessed Hammer plan, and differences from our table. D2R facts marked. 2026 fork and other class files not read. Docs only, not run in game; no cards created."
exclusive: []
branch: agent/kooloroutes
contracts: []
evidence: "docs/research/priorart/kooloroutes.md; merge 'Merge agent/kooloroutes' 025fd96c7"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: register row P008 is a High relevance source we only skimmed or never opened (docs/research/priorart/REGISTER.md). Done when: a note answers the questions below. Read: dulingzhi/koolo internal/run/leveling_act1.go to leveling_act5.go, leveling.go, internal/character/paladin_leveling.go, config/pickit_leveling. Questions: per act step order and bail-outs, per level skill and attack choices of the Paladin, what differs from our act progression table and Paladin plan; mark D2R-only facts. Rules: docs/process/prior-art-sweep.md. Paraphrase only, no code copied, D2R facts marked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The real files named in the card were read and the note answers each question with V, S or U tags (file and line or URL)
- [x] #2 The note ends with the proposed register row changes (read status, owner, new rows found) and says what was not read
<!-- AC:END -->
