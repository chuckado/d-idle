---
id: TASK-1531
title: 'weeklyreview: weekly project review 1 (2026-12-03)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T04:15:00Z'
updated_date: '2026-12-03T04:52:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 708000
card: "weeklyreview"
no_milestone: "recurring weekly review, not an initiative"
branch: agent/weeklyreview
lane: now
owns:
  - "docs/reviews/weekly/"
exclusive: []
contracts: []
result: "docs/reviews/weekly/2026-12-03.md written: scorecard of five prior reviews, efficiency, direction, missed items, 30 weekly metrics with commands, top 5 actions, 3 user decisions, rerun appendix. Docs only, no Go, nothing build-specific. Not verified live: no game or lab run; bot facts are read from the probe docs."
evidence: "commands in section 7 of the doc; checks: python3 -I tools/contracts/check.py, python3 -I tools/backlog/check.py, python3 tools/ci/doclinks.py (0 findings in the new file), python3 -I tools/ci/ownscheck.py, go run ./cmd/leakcheck -mode fail"
verified: U
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

First of a weekly series of high-level project reviews; reusable, diffable format. Done when the doc is committed and checks pass. Consumer: the coordinator (next week's review diffs against it).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/reviews/weekly/2026-12-03.md has the seven required sections with every claim tagged CONFIRMED or OPINION
- [x] #2 Metrics table filled from cited commands, unmeasured rows marked
- [x] #3 Rerun appendix lists files and commands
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
