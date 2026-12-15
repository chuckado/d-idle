---
id: TASK-1590
title: >-
  govlabels: labels and claims page, SOLID glossary forms, held-out seeds,
  dark-launch cap and graduation dates
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T01:11:00Z'
updated_date: '2026-12-04T01:38:00Z'
labels:
  - docs
  - chore
  - merged-not-verified
milestone: m-24
dependencies: []
priority: medium
ordinal: 728000
card: "govlabels"
branch: agent/govlabels
lane: next
allow-adr: true
owns:
  - "docs/process/labels-and-claims.md"
  - "GLOSSARY.md"
  - "docs/decisions.md"
  - "data/seeds/"
  - "data/darklaunch/"
  - "data/darklaunch-cap.json"
  - "docs/process/dark-launch.md"
exclusive: []
contracts: []
result: "Labels page, SOLID glossary forms, held-out seed register with check.py, decisions line, dark-launch cap 6 (4 dark rows plus 2), graduate_by 2026-12-10 on the 10 enabled rows. Docs and data only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 labels-and-claims page written
- [x] #2 SOLID glossary forms and held-out seed register with validator
- [x] #3 dark-launch cap and graduation dates set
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
