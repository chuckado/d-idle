---
id: TASK-74713
title: 'uireplaychunk: replay.py decodes chunked POST bodies'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T02:37:00Z'
updated_date: '2026-12-17T03:00:00Z'
labels:
  - watch
  - bug
  - lane-ui
milestone: m-19
dependencies:
  - TASK-74638
priority: low
ordinal: 68933000
card: "uireplaychunk"
branch: agent/uireplaychunk
lane: next
verified: U
result: "replay.py decodes chunked and Content-Length POST bodies; characters_replay_test.dart drives the app's HttpLiveApi again (ok and refuse green). Verified against replay.py over loopback only, not live."
evidence: "flutter test test/characters_replay_test.dart (3 pass; the new chunked test fails on the old replay.py); flutter test whole ui suite 562 pass; python3 -I ui/tools/wirecheck.py clean; ui/tools/test_replay.py OK"
owns:
  - "ui/tools/replay.py"
  - "ui/test/characters_replay_test.dart"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Found by uicharsui2 (tip 94c64d22a): HttpLiveApi.send posts chunked, replay.py reads only Content-Length, so every verb answers no character named. Ships ON. Follow-up idea only, not now: a Mac scenario window run (mac.sh fake-start has no replay.py or scenario option).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 ui/tools/replay.py do_POST reads a Transfer-Encoding: chunked body as well as Content-Length; test posts both
- [x] #2 characters_replay_test.dart uses HttpLiveApi again instead of the Content-Length ActionApi workaround
<!-- AC:END -->
