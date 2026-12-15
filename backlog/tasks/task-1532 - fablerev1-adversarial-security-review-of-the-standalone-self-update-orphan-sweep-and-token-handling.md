---
id: TASK-1532
title: >-
  fablerev1: adversarial security review of the standalone self-update, orphan
  sweep and token handling
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T04:19:00Z'
updated_date: '2026-12-03T04:51:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 708000
card: "fablerev1"
no_milestone: "one-off review, findings feed follow-up cards"
branch: agent/fablerev1
lane: next
owns:
  - "docs/reviews/"
exclusive: []
contracts: []
result: "Review doc written: 20 ranked findings (9 important). Top: the published rc release is rejected by every client (channel/tag mismatch, V against the public feed), the real archive layout is refused by the extractor (V), rc cannot move to rc2 or stable (V), a reused pid in a stale state.json blocks background starts (V). Reproduced with throwaway tests (go test -p 1 -run TestZZReview ./internal/didleupdate/ ./cmd/didlebundle/, deleted afterwards). No product code changed. Not verified live (no game, no Windows run)."
evidence: "docs/reviews/ on origin/main"
verified: U
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Read-mostly adversarial review of internal/didleupdate, cmd/didlebundle (update, orphan sweep, supervision, token and autostart handling), the didle-release workflow and release/. Done when the review doc is committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Review doc docs/reviews/standalone-security-review-2026-12-03.md written with ranked findings, each tagged CONFIRMED or PLAUSIBLE with file:line and a failure scenario
- [x] #2 No product code changed
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [ ] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
