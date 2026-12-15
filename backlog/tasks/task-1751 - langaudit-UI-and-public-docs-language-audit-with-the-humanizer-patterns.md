---
id: TASK-1751
title: 'langaudit: UI and public-docs language audit with the humanizer patterns'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-04T18:00:00Z'
updated_date: '2026-12-04T18:00:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 735000
card: "langaudit"
no_milestone: "owner request 2026-12-04, one-off read-only audit"
branch: agent/langaudit
lane: next
verified: offline
owns:
  - "docs/research/language-audit-2026-12-04.md"
evidence: "grep of the string tables and web files, the README and player docs, and the didle-v0.1.4 release body; test and golden matches found by grep -rF over the repo (offline, read only)"
result: "docs/research/language-audit-2026-12-04.md: humanizer audit of the player-facing UI language (part A) and the public docs (part B), per-source tell counts, before/after examples, safe vs risky split, ranked edits and cost. No source file was edited."
controls: "free: a read-only audit, nothing is measured, no knob or run is compared (docs/process/variable-control.md does not apply)"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked for a humanizer pass over the language players and contributors read. Done when: the audit doc is committed and no other file changed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Audit doc with per-source tell counts, before/after examples, safe vs risky split and ranked edits
<!-- AC:END -->
