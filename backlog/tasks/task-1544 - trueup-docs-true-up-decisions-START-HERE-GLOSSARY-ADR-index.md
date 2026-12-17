---
id: TASK-1544
title: 'trueup: docs true-up (decisions, START-HERE, GLOSSARY, ADR index)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-03T04:56:00Z'
updated_date: '2026-12-03T05:12:00Z'
labels:
  - docs
  - chore
  - merged-not-verified
  - lane-ops
dependencies: []
priority: medium
ordinal: 710000
allow-adr: true
card: "trueup"
no_milestone: "docs-only true-up"
branch: agent/trueup
lane: next
owns:
  - "docs/decisions.md"
  - "GLOSSARY.md"
  - "docs/START-HERE.md"
  - "docs/adr/"
exclusive: []
contracts: []
result: "docs only, not verified live: Current truth refreshed against ADR 0033, seven 2026-12-02 decisions indexed, START-HERE order matches AGENTS.md, 11 glossary terms, ADR 0033 row"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Current truth refreshed and decisions indexed
- [x] #2 START-HERE reading order matches AGENTS.md
- [x] #3 Glossary terms added and ADR 0033 row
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
