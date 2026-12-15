---
id: TASK-23100
title: 'clockmask: mask the state reply clock= token in ReplyHash'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-08T21:00:00Z'
updated_date: '2026-12-08T21:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 737000
card: "clockmask"
no_milestone: "follows the PR 1019 audit"
branch: agent/clockmask
lane: next
verified: offline
owns:
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_test.go"
  - "backlog/tasks/task-23100 - clockmask-mask-clock-token-in-ReplyHash-state-replies.md"
evidence: "go test ./internal/d2dctl/... ok; TestReplyHashMasksStateClock"
result: "ReplyHash drops the ' clock=<n>' token (upstream PR 1019) from state lines, so journals from older and newer d2d binaries compare equal; replies without the token and other verbs hash as before. Offline only."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the state reply gains clock= with upstream PR 1019; ReplyHash hashes the line, so cross-binary journal compares would mismatch. Done when: tests show the mask and zero diff for old replies.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 clock= masked in state replies, other verbs and old replies unchanged, tests pass
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
