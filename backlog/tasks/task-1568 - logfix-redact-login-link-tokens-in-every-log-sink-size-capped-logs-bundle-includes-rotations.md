---
id: TASK-1568
title: >-
  logfix: redact login-link tokens in every log sink, size-capped logs, bundle
  includes rotations
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T13:52:00Z'
updated_date: '2026-12-03T14:28:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 717000
card: "logfix"
no_milestone: "bundle soak follow-up, no milestone"
branch: agent/logfix
lane: next
result: "Not verified live (offline). Token redaction now shared in internal/logx (RedactWriter) and applied to launcher child logs, fleet d2bot.log, bot.log and stdout; d2bot prints the login link only to a terminal; child and bot logs rotate at 10 MiB x 3 files (0600); support bundle reads the rotated files too. Tests: go test -p 1 ./internal/logx ./internal/fleet ./cmd/didlebundle ./cmd/d2bot."
evidence: "docs/probes/bundle-linux-soak-2026-12-03.md: d2bot.log line 9 token, 1.8 MB/h growth"
owns:
  - "internal/logx/"
  - "internal/fleet/bot.go"
  - "internal/fleet/bot_test.go"
  - "cmd/didlebundle/execrun.go"
  - "cmd/didlebundle/redact.go"
  - "cmd/didlebundle/orphans_test.go"
  - "cmd/d2bot/main.go"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/play.go"
  - "cmd/d2bot/supportwire.go"
  - "cmd/d2bot/logsink_test.go"
  - "docs/ops/logs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Login-link tokens are redacted in d2bot.log, bot.log, stdout and the launcher child logs (tests, two sinks)
- [x] #2 Link is printed only to a terminal; otherwise the address without the token
- [x] #3 Child and bot logs rotate at 10 MiB x 3 files; support bundle includes rotated files
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
