---
id: TASK-69127
title: 'extractreview: security review of the update extractor symlinks (TASK-69110)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T01:43:00Z'
updated_date: '2026-12-12T01:43:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 68705000
card: "extractreview"
no_milestone: "review doc for TASK-69110"
branch: agent/extractreview
lane: next
verified: U
evidence: "merged via queue #3035 (commit 07e8ceb, 2026-12-12); not verified live"
owns:
  - "docs/probes/extract-links-security-review-2026-12-11.md"
exclusive: []
contracts: []
result: "Security review of uiextract 43db8533c: SAFE TO MERGE; extraction runs after signature and hash checks; 5 low/info notes, no change required; adversarial tests run offline on Linux (go test -p 1 ./internal/didleupdate ./cmd/didleapp ok), not verified on macOS (cites the extractmac APFS probe)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Review doc with verdict, findings ranked with file refs and exploit sketch or why not
- [x] #2 Adversarial cases run as tests in a scratch worktree
<!-- AC:END -->
