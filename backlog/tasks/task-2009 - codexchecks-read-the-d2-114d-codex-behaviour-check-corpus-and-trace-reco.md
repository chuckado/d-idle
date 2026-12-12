---
id: TASK-2009
title: 'codexchecks: read the d2-114d-codex behaviour check corpus and trace recorder'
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
ordinal: 1815000
card: "codexchecks"
no_milestone: "from the prior art audit (priorartaudit)"
lane: next
branch: agent/codexchecks
owns:
  - "docs/research/priorart/codexchecks.md"
result: "Closed by owner popup 2026-12-12 (all criteria evidenced on main): Note docs/research/priorart/codexchecks.md: check format (script, no expected values), corpus counts from the tree, licences (MIT tools, CC BY 4.0 checks), about 20 combat checks, ten rebuild candidates for card 2259. Read through the GitHub API only; nothing run, no clone, nothing copied. Not verified live."
exclusive: []
contracts: []
evidence: "docs/research/priorart/codexchecks.md; merge 'Merge agent/codexchecks' 86812f05b"
verified: offline
closed_by: owner popup 2026-12-12
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: register row P009 is a High relevance source we only skimmed or never opened (docs/research/priorart/REGISTER.md). Done when: a note answers the questions below. Read: Nugwa628/d2-114d-codex traces/checks and tools/trace-recorder. Questions: check file format, how many cover Normal Act 1 monsters, skills and combat, licence and content limits (decompiler output stays out of our notes), and which ten checks could run against our fork now. Rules: docs/process/prior-art-sweep.md. Paraphrase only, no code copied, D2R facts marked.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The real files named in the card were read and the note answers each question with V, S or U tags (file and line or URL)
- [x] #2 The note ends with the proposed register row changes (read status, owner, new rows found) and says what was not read
<!-- AC:END -->
