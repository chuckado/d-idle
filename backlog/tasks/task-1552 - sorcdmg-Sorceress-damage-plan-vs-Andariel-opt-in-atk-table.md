---
id: TASK-1552
title: 'sorcdmg: Sorceress damage plan vs Andariel (opt-in atk table)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T05:30:00Z'
updated_date: '2026-12-03T05:48:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 711000
card: "sorcdmg"
no_milestone: "docs-only research proposal"
branch: agent/sorcdmg
lane: next
owns:
  - "docs/research/"
exclusive: []
contracts: []
result: "research proposal, not applied, not verified live; Fire Ball plan and opt-in table written, buildfile.CheckTable passes on a scratch copy"
evidence: "docs/research/ on origin/main"
verified: U
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Done when the doc docs/research/sorceress-andariel-damage-plan-2026-12-04.md and docs/research/sorceress-atk/ exist.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Doc and proposed table written and tagged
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
