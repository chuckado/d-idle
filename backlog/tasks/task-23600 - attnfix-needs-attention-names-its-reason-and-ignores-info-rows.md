---
id: TASK-23600
title: 'attnfix: needs-attention names its reason and ignores info rows'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-08T12:00:00Z'
updated_date: '2026-12-08T12:00:00Z'
labels:
  - ops
  - chore
  - unverified-live
  - lane-ship
dependencies: []
priority: medium
ordinal: 735000
card: "attnfix"
no_milestone: "follows the bundle status line"
branch: agent/attnfix
lane: next
verified: U
owns:
  - "cmd/didlebundle/monitor.go"
  - "cmd/didlebundle/monitor_test.go"
  - "cmd/didlebundle/state.go"
  - "cmd/didlebundle/status.go"
  - "cmd/didlebundle/status_test.go"
  - "docs/standalone-bundle.md"
evidence: "go test ./cmd/didlebundle ok (two classes); not reproduced on a running bundle"
result: "attention counted every row of /api/glance needs, including sev info rows (points to spend, farm reset option, respec, sell prompt), so a healthy install said needs-attention. Now only warn/danger rows count and notify; state.json and status --json carry attention_items [{id,text,hint}], reason names the first, text status prints them. Not verified on a real bundle or the dashboard band."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: healthy installs reported needs-attention with no reason. Done when: info rows do not raise the level and real items are named.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 info rows do not count; warn/danger rows are named in status (text and json)
- [x] #2 documented in docs/standalone-bundle.md
- [ ] #3 live check on a real bundle (not run)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
