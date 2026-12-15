---
id: TASK-1517
title: >-
  orphanfix: didle orphans after kill -9, token out of logs, run dir cleanup,
  --data after the word
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-02T16:31:00Z'
updated_date: '2026-12-03T23:39:00Z'
labels:
  - bot
  - bug
  - merged-not-verified
milestone: m-24
dependencies: []
priority: medium
ordinal: 706000
card: "orphanfix"
branch: agent/orphanfix
lane: next
owns:
  - "cmd/didlebundle/"
  - "cmd/d2dview/"
  - "internal/d2denv/"
  - "docs/standalone-bundle.md"
exclusive: []
contracts: []
result: "Fixes the monitoring drill bugs (docs/probes/monitoring-drill-2026-12-02.md): (1) Linux orphans: bot keeps Pdeathsig SIGTERM (V real kill -9 test), tap gets none on purpose (the bot saves through it); orphans.go finds leftovers of this data folder by program name + DIDLE_DATA env + start time, status lists them (exit 5, JSON orphans), stop and the next start end them bot first then d2d then tap, start refused naming pids if they survive; (2) per-run socket folder removed at a clean exit; (3) login link not written to didle.log (HideLink when stdout is not a terminal) and ?t= tokens redacted from child logs; (4) --data accepted after status/stop/open. Verified offline: fakes, real subprocess tests on Linux, -race, vet linux/windows/darwin. Follow-up 2026-12-03 (Linux soak 0.1.4): d2d gets Pdeathsig from a pinned thread (internal/d2denv/spawn.go, V real kill -9 test), the tap exits itself 150 s after its launcher died (cmd/d2dview/parentwatch.go, V fake clock); next-start sweep stays. Not verified live: a real d2d/d2bot after kill -9 (does the bot finish its save on Pdeathsig SIGTERM; does d2d autosave survive a sweep SIGKILL), Windows unchanged."
evidence: "go test -race -p 1 ./cmd/didlebundle: TestPdeathsigKill9, TestRealScanAndSweep, TestStatusAndStopWithOrphans, TestStartEndsOrphansOrRefuses, TestCleanStopRemovesRunDirAndLeaksNoToken, TestRedactWriter"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Linux: bot gets Pdeathsig, tap does not; stale children of this data folder are found by program, DIDLE_DATA and start time and ended in the stop order by stop and at start (start refused with pids if they survive); status lists orphans
- [x] #2 Login link never written to didle.log or child logs; status --json, state.json, last-exit.json carry no token
- [x] #3 Per-run socket folder removed at a clean exit
- [x] #4 status/stop/open accept --data after the word
- [x] #5 Tests (fakes, pid reuse, real kill -9 and real scan on Linux), vet linux/windows/darwin, docs/standalone-bundle.md updated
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
