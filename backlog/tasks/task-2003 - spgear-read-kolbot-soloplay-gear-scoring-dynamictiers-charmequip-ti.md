---
id: TASK-2003
title: 'spgear: read Kolbot-SoloPlay gear scoring (DynamicTiers, CharmEquip, tier files)'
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
ordinal: 1809000
card: "spgear"
branch: agent/spgear
no_milestone: "from the prior art audit (priorartaudit)"
lane: next
owns:
  - "docs/research/priorart/spgear.md"
exclusive: []
contracts: []
result: "Note docs/research/priorart/spgear.md: DynamicTiers.js read whole, ItemOverrides equip loop and 3 Config tier blocks read, CharmEquip and Mercenary only partly (listed). Offline, no live run. Owner rule respected: score usable as advisor only."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: register row P006 is a High relevance source we only skimmed or never opened (docs/research/priorart/REGISTER.md). Done when: a note answers the questions below. Read: libs/SoloPlay/Functions/DynamicTiers.js, CharmEquip, NTIPOverrides and the per-build tier .nip files. Questions: per stat weights per class and merc, slot rules (sockets, runewords, never replace), tie breaks, how the score drives auto-equip, and what part is usable for our advice text and respec scoring. Rules: docs/process/prior-art-sweep.md. Paraphrase only, no code copied, D2R facts marked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The real files named in the card were read and the note answers each question with V, S or U tags (file and line or URL)
- [x] #2 The note ends with the proposed register row changes (read status, owner, new rows found) and says what was not read
<!-- AC:END -->
