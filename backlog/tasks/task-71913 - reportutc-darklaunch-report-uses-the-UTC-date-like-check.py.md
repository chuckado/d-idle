---
id: TASK-71913
title: 'reportutc: darklaunch report uses the UTC date like check.py'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-12T04:42:00Z'
updated_date: '2026-12-15T21:15:00Z'
labels:
  - ops
  - chore
milestone: m-23
dependencies: []
priority: medium
ordinal: 68717000
card: "reportutc"
branch: agent/reportutc
lane: next
verified: U
evidence: "merged via queue #3065 (commit 86c4394, 2026-12-12); not verified live"
owns:
  - "tools/darklaunch/report.py"
  - "tools/darklaunch/test_check.py"
exclusive: []
contracts: []
result: report.py uses check.utc_today() when --today is absent; test_check.py ReportToday fails on the old date.today() code and passes now. Python only, not live.
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: report.py counted dark-launch ages from the local date while check.py uses the UTC date. Done when: report.py and check.py agree on the UTC date without --today, with a test that fails on the old code.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 report.py takes today from the shared UTC helper when --today is not given
- [x] #2 a test fails on the old local-date code and passes now
<!-- AC:END -->

result: report.py uses check.utc_today() when --today is absent; test_check.py ReportToday fails on the old code. Python only, not live.
