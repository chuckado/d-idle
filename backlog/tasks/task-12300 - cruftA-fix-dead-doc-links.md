---
id: TASK-12300
title: 'cruftA: fix dead doc links from the 2026-12-07 cruft audit'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T17:00:00Z'
updated_date: '2026-12-07T17:00:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: low
ordinal: 735000
card: "cruftA"
no_milestone: "audit follow-up, tier A"
branch: agent/cruftA
lane: next
verified: U
owns:
  - "docs/process/grill-queue-2026-11-11.md"
  - "docs/grills/0005-automation-ladder/prebrief.md"
  - "docs/probes/paladin-hammer-rerun2-2026-11-30.md"
evidence: "link checker over git ls-files '*.md' (relative links outside code fences): 11 dead before, 3 left"
result: "Fixed 8 dead relative links (6 ADR links in the grill queue now point at the in-document ADR drafts, cards.md -> BACKLOG.md, one unmerged probe note named as text). Not changed: FORK-README.md LICENSE link (the draft is copied to the fork root, where it is valid) and 2 literal ... placeholders in language-audit-2026-12-04.md (quoted text). Offline link check only."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the cruft audit (ops repo docs/audits/cruft-2026-12-07.md, item 1.1) found 11 dead links. Done when: fixable links resolve.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fixable dead relative links point at existing targets, no content rewrite
<!-- AC:END -->
