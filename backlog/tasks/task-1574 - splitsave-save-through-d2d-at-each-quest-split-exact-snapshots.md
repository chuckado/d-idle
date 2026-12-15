---
id: TASK-1574
title: 'splitsave: save through d2d at each quest split, exact snapshots'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T19:53:00Z'
updated_date: '2026-12-03T20:54:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-14
dependencies: []
priority: medium
ordinal: 720000
card: "splitsave"
branch: agent/splitsave
lane: next
owns:
  - "internal/bot/splitlog.go"
  - "internal/bot/splitlog_test.go"
  - "internal/bot/runner.go"
  - "internal/splits/splits.go"
  - "internal/env/tuning_bot.go"
  - "cmd/d2splits/main.go"
  - "cmd/d2splits/main_test.go"
  - "cmd/d2bot/d2dbackend.go"
  - "docs/splits.md"
  - "docs/research/fork-save-verb-2026-12-03.md"
exclusive: []
contracts: []
result: "bot.saveAtSplit (default 1) calls d2d save at a non-pre split; split line saved=; d2splits snapshot -log lag 0. Offline tests only, not verified live (U). Ships ON: the verb writes the file Save and Exit would write, no state change, only with a d2d control channel and without --no-save; no dark launch needed."
evidence: "split log line saved=; internal/bot TestSplitSave (fake saver, two classes); cmd/d2splits TestSnapshotLagFromLog. verify: live pending, checklist in report"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: a split snapshot lagged up to one save interval behind the split (the .d2s is written only on Save and Exit). d2d has a save control verb, so at a split the bot saves through it and the snapshot is exact. Done when: split line has saved=true and d2splits snapshot -log gives lag 0.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Split line carries saved after the d2d save verb (knob bot.saveAtSplit); d2splits snapshot -log uses lag 0 when saved; offline tests with a fake saver, two classes
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [ ] #1 Tests run and named in result: (the exact commands)
- [ ] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [ ] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
