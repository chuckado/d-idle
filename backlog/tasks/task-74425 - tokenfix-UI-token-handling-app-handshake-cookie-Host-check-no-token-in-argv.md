---
id: TASK-74425
title: >-
  tokenfix: UI token handling (app handshake, cookie, Host check, no token in
  argv)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T00:20:00Z'
updated_date: '2026-12-15T22:31:00Z'
labels:
  - watch
  - bug
dependencies: []
priority: high
ordinal: 68752000
card: "tokenfix"
no_milestone: "security review follow-up"
branch: agent/tokenfix
lane: next
verified: U
evidence: "merged via queue #3230 (commit ecaaa3c, 2026-12-14); not verified live"
result: "Fixed B1 (app handshake, loopback only), B2 (no token in argv), B3 (derived Strict cookie, Host gate), B5/B6 (launcher cleanup, atomic writes). Go tests and mac.sh check green; no live run, B4/B7/B8 not touched."
owns:
  - "internal/watch/gate_test.go"
  - "cmd/d2dview/main.go"
  - "cmd/didlebundle/background_test.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/openwait.go"
  - "cmd/didlebundle/orphans_test.go"
  - "cmd/didlebundle/uiaddr.go"
  - "cmd/didlebundle/uiaddr_test.go"
  - "cmd/didlebundle/uiapp.go"
  - "internal/watch/http_answer.go"
  - "internal/watch/rebind.go"
  - "internal/watch/rebind_test.go"
  - "internal/watch/serve.go"
  - "internal/watch/serve_test.go"
  - "ui/lib/app.dart"
  - "ui/lib/data/client.dart"
  - "ui/lib/data/hmac.dart"
  - "ui/lib/data/token.dart"
  - "ui/lib/main.dart"
  - "ui/test/token_handshake_test.dart"
  - "docs/contracts/watch-api/vq.md"
exclusive: []
contracts:
  - "docs/contracts/watch-api/vq.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 App sends the token only to a loopback server that proves it (hello), or to an owner-set address
- [x] #2 Launcher removes ui-token and ui-addr on exit and stale start; atomic private writes; browser fallback has no token in argv
- [x] #3 d2dview cookie derived, Strict; loopback Host gate on both listeners
<!-- AC:END -->
