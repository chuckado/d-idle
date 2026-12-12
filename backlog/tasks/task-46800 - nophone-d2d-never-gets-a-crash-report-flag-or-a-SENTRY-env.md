---
id: TASK-46800
title: 'nophone: d2d never gets a crash-report flag or a SENTRY env'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - bot-fix
  - bot
milestone: m-14
dependencies: []
priority: medium
ordinal: 468000
card: "nophone"
branch: "agent/w-nophone"
owns:
  - "internal/d2dinput/crashenv.go"
  - "internal/d2dinput/crashenv_test.go"
  - "internal/d2dinput/lifecycle.go"
  - "cmd/didlebundle/plan.go"
  - "cmd/didlebundle/nophone_test.go"
exclusive: []
contracts: []
result: "d2dinput.ScrubCrashEnv drops SENTRY_* and D2D_CRASH_NOTES from the env of the d2d child (Process.Start) and from the bundle plan env. Tests: TestStartScrubsSentryEnv (fake d2d dumps its env; red before: 'd2d child env carries SENTRY_'), TestBundleNeverEnablesCrashReports (red before: 'd2bot env carries SENTRY_DSN=x'; also pins D2DArgs without --send-crash-reports/--enable-crash-test), TestScrubCrashEnv. Not verified live. Guard 3 (empty launcher DSN) lives only in the private d2d fork (apps/launcher/CMakeLists.txt:17-19, option D2D_SENTRY_DSN, non-empty cache default); fork patch for the owner: change that line's default value to an empty string, i.e. set(D2D_SENTRY_DSN \"\" CACHE STRING ...); commit and push to the private remote the same day."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: S. Guards 1 and 2 of docs/research/phone-home-audit-2026-12-10.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Test pins D2DArgs and plan args without crash flags
- [x] #2 d2d child env and plan env scrubbed of SENTRY_* and D2D_CRASH_NOTES, tests fail on the old code
- [x] #3 Exact fork patch for the empty launcher DSN written in the result
<!-- AC:END -->
