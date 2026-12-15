---
id: TASK-74510
title: 'neologin: dashboard login cookie survives the file:// hop (SameSite=Lax)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-15T02:11:00Z'
updated_date: '2026-12-15T22:37:00Z'
labels:
  - watch
  - bug
milestone: m-19
dependencies: []
priority: medium
ordinal: 68803000
card: "neologin"
branch: agent/neologin
lane: next
verified: U
evidence: "merged via queue #3285 (commit 7ac4e5c, 2026-12-15); not verified live"
owns:
  - "internal/watch/serve.go"
  - "internal/watch/rebind_test.go"
  - "cmd/didlebundle/uiaddr_test.go"
exclusive: []
contracts: []
result: "Root cause: SameSite=Strict d2dview cookie is not sent on the 303 hop after a cross-site (file) meta-refresh; reproduced headless Chromium+Firefox, fixed with Lax. Not verified in Safari or on a Mac."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 d2dview cookie is SameSite=Lax so the login from the file:// page works
- [x] #2 offline tests: cookie attributes, cross-site login flow, token only in the login file on 3 platforms
<!-- AC:END -->
