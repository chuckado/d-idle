---
id: TASK-1530
title: >-
  fabledesign: act-by-act progression design (readiness, advance, failure,
  earned automation, staged plan)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T04:14:00Z'
updated_date: '2026-12-03T05:12:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 695000
card: "fabledesign"
no_milestone: "design input for palandy, palact2data, actmetrics and epic-act2"
branch: agent/fabledesign
lane: now
owns:
  - "docs/research/act-progression-design-2026-12-02.md"
exclusive: []
contracts: []
result: "Design doc written (docs only, nothing run, not verified live): 11 ranked findings on the three unconnected progress drivers, one act gate table plus one readiness word with reasons, advance policy ask / auto when ready / lab proxy, attempt ledger and retry rule, prior art read from kolbot-SoloPlay and koolo sources and the Botty README, 8 slices with a Proving Ground row each, 7 open user decisions. Build-specific part: none in Go; per-build overrides are proposed as rows of the act gate table. No tests apply (docs only)."
evidence: "docs/research/act-progression-design-2026-12-02.md"
verified: U
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Design doc with ranked findings, readiness and failure model, prior art with verified citations
- [x] #2 Staged plan with one Proving Ground row per slice, risks and open user decisions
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
