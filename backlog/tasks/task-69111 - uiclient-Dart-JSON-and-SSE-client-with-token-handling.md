---
id: TASK-69111
title: 'uiclient: Dart JSON and SSE client with token handling'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:20:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies:
  - TASK-69108
priority: medium
ordinal: 68706000
card: "uiclient"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/uiclient
lane: next
verified: U
partial: true
partial_reason: "client layer done and tested on the lab Mac (unknown fields, schema-too-new error, SSE reconnect and gap detection, token rules, 401 re-read); the update-the-app screen, the hero-switch gap window and the live/model wiring of vault and quests live in ui/lib/state and ui/lib/app.dart, which this card does not own"
result: "Dart client in ui/lib/data: typed models (hero, glance, uptime, vault, quests, log, alerts), contract negotiation, SSE parser plus reconnecting stream (backoff, jitter, server retry, cursor via Last-Event-ID, gap on hello), error mapping, 401 re-read once. 49 flutter tests pass on the lab Mac with check; six mutations (token in URL, version check, CRLF, cursor, 401 retry, schema) each fail a test. Not verified against the live API or the real viewer port."
evidence: "2026-12-16 audit on main (offline, not live): AC1 ui/test/api_client_test.dart (golden replies via loopback; unknown fields ignored; schemaTooNew), ui/test/wire_test.dart (link state contractMismatch), ui/test/rc_test.dart (adviceFor older-than-bot text). AC2 stays open: reconnect is covered by ui/test/sse_test.dart and api_client_test.dart (Last-Event-ID after a server drop) but the bounded hero-switch gap window has no test. Flutter tests not re-run in this audit."
owns:
  - "ui/lib/data/"
  - "ui/test/fixtures/"
  - "ui/test/api_client_test.dart"
  - "ui/test/sse_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 4 of 10. Dart tests run on the lab Mac (not the worker host, not the small box: 4 GB). Fixtures from the real handlers; the real viewer port is optional. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 reads hero, vault and quests from the fake uishots server and renders models; unknown fields ignored (test); schema higher than known renders an update-the-app state (test)
- [ ] #2 SSE: re-fetch on change, reconnect after a server restart within a test, a hero switch gap treated as expected for a bounded time
- [x] #3 token from the environment (DIDLE_UI_TOKEN, DIDLE_UI_ADDR proposed names), never argv, never written to disk; a 401 re-reads the token once then shows not-connected (test)
- [x] #4 flutter analyze, dart format --set-exit-if-changed and flutter test exit 0 on the lab Mac
<!-- AC:END -->
