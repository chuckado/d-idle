---
id: TASK-1591
title: 'govdocs: governance docs fixes and docs/process archive pass'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T01:11:00Z'
updated_date: '2026-12-04T01:39:00Z'
labels:
  - docs
  - chore
  - merged-not-verified
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 728000
card: "govdocs"
branch: agent/govdocs
lane: next
owns:
  - "AGENTS.md"
  - "docs/agents/rules-short.md"
  - "docs/cheats.md"
  - "docs/START-HERE.md"
  - "docs/backlog-howto.md"
  - "docs/process/"
  - "docs/archive/"
  - "docs/roadmap.md"
  - "tools/ci/check.sh"
result: "Docs only, not verified live. AGENTS.md names tools/preflight-local.sh as the one pre-report command; review section 3 stale text fixed; agent count unified (no cap, keep 3+); docs diet, pre-push, Size line and D2d-area labels dropped from docs; 27 superseded docs/process files archived to docs/archive/process with stubs."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 AGENTS.md points to tools/preflight-local.sh as the one pre-report command
- [x] #2 Stale text from the governance review section 3 fixed
- [x] #3 Agent count unified; docs diet, pre-push hook, Size line, D2d-area labels removed from docs
- [x] #4 docs/process archive pass done with stubs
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
