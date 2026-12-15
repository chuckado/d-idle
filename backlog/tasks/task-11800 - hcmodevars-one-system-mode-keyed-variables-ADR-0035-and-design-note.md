---
id: TASK-11800
title: 'hcmodevars: one system, mode-keyed variables (ADR 0035 and design note)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T21:30:00Z'
updated_date: '2026-12-07T21:30:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 735100
card: "hcmodevars"
no_milestone: "owner correction 2026-12-07, docs only"
branch: agent/hcmodevars
lane: next
verified: U
allow-adr: true
owns:
  - "docs/adr/0035-one-system-mode-keyed-variables.md"
  - "docs/adr/0034-no-live-questions.md"
  - "docs/adr/README.md"
  - "docs/decisions.md"
  - "docs/deathspiral.md"
  - "docs/design/mode-keyed-variables-2026-12-07.md"
  - "docs/design/player-questions-review-2026-12-05.md"
  - "docs/research/priorart/corpse-retrieval-prior-art-2026-12-07.md"
evidence: "owner correction 2026-12-07 (brief, verbatim in ADR 0035); code reads at origin/main cited in the design note"
result: "ADR 0035 amends the ADR 0034 hardcore parity: one difficulty-agnostic routing, plan, executor and decision system; per-mode values of existing variables (chicken, retreat, potion floors, portal versus leave, boss risk lines) as mode-keyed data rows resolved at character load; the death consequence branch stays. Index lines in docs/decisions.md (Current truth and ADR list) and docs/adr/README.md; status banners on ADR 0034, docs/deathspiral.md, the questions review 4.5 and the corpse prior-art note. Design note docs/design/mode-keyed-variables-2026-12-07.md: where the variables are read today, the mode flag today, the overlay mechanism, ten first hardcore rows with S starting values, evidence and cost, eight follow-up cards. Docs only: no code or data value changed, nothing run live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner corrected the 2026-12-05 hardcore rule on 2026-12-07: one system for both modes, but hardcore may change variables such as the chicken lines. Done when: an ADR states the corrected rule, the superseded sentences carry banners, and a design note lists the variables, the mechanism and the follow-up cards.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ADR 0035 written (amends 0034 hardcore parity), indexed in docs/decisions.md Current truth and the ADR lists
- [x] #2 Status banners on ADR 0034 and docs/deathspiral.md (and the review and prior-art notes) without rewriting history
- [x] #3 Design note with variables, mode flag, mechanism, first hardcore rows (S), evidence, cost and sized follow-up cards
- [x] #4 No code or data value changed
<!-- AC:END -->
