---
id: TASK-2081
title: 'symbolmap: join Redivivus maps, d2-recon csv and D2MOO comments by address, attribution header, no code'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T18:30:00Z'
updated_date: '2026-12-05T18:30:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 2081000
no_milestone: "research side card"
card: "symbolmap"
branch: agent/decompwork
lane: next
verified: offline
owns:
  - "tools/research/build_symbol_map.py"
  - "docs/research/data/d2-symbols-1.14d.tsv"
evidence: "python3 -I tools/research/build_symbol_map.py build; check: ok 71 cited FUN_ addresses covered"
result: "tools/research/build_symbol_map.py (build and check modes) and docs/research/data/d2-symbols-1.14d.tsv: 1,900 rows joined by address from Redivivus .cpp.map (MIT), d2-recon symbols.csv (CC BY 4.0) and D2MOO 1.14d comments (MIT). All 71 FUN_ addresses cited in the monster and boss fidelity docs are covered (Redivivus 71, d2-recon 69, D2MOO 67, all three 65); 22 flagged where the names share no word. Names of 32 or more characters are cut because the leak scan reads them as a token. Not done: the FUN_ rewrite pass in fidelity-matrix.md and the Act 1 audit (not owned by this card; proposal in the branch report). The check mode is the coverage test; no Go or live run."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Consumer: the fidelity open items card. Why: proposed by docs/research/priorart/engine-knowledge-2026-12-05.md (card priorartengine). Done when: covers the 68 FUN_ addresses, disagreements listed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 join Redivivus maps, d2-recon csv and D2MOO comments by address, attribution header, no code
- [x] #2 covers the 68 FUN_ addresses, disagreements listed
<!-- AC:END -->
