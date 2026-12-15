---
id: TASK-67602
title: 'drynote: dry-run scratch folder and stale claim dirs note for the night'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-11T22:08:00Z'
updated_date: '2026-12-15T21:08:00Z'
labels:
  - docs
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 67301000
card: "drynote"
branch: agent/drynote
lane: next
verified: U
evidence: "merged via queue #2992 (commit 05e21c5, 2026-12-11); not verified live"
result: "Note written; claim leak reproduced (SIGPIPE on a piped dry run) and the one-line trap fix tested on a scratch copy, not applied. Not verified live."
owns:
  - "docs/process/night-dry-runs-note-2026-12-11.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Note names the scratch command and the stale-claim check
<!-- AC:END -->
