---
id: TASK-1549
title: 'uxreview: UI/UX and first-experience review as a stranger meets it'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-03T05:23:00Z'
updated_date: '2026-12-03T05:52:00Z'
labels:
  - docs
  - research
dependencies: []
priority: medium
ordinal: 711000
card: "uxreview"
no_milestone: "one-off review, feeds the user's decisions"
branch: agent/uxreview
lane: next
owns:
  - "docs/reviews/"
exclusive: []
contracts: []
result: "Review doc docs/reviews/ux-review-2026-12-03.md: findings ranked important or nit, tagged CONFIRMED or OPINION, with effort; top 10 quick wins; 8 open decisions. Docs only, no code. NOT verified live: pages were served on loopback from the simulated runner and the watch package test rigs, the launcher ran in a scratch folder with fake helpers, headless browser only; no real game picture, art, inventory, skills or policy page was seen. Not build-specific. Tests: none (docs); checks: backlog check.py, contracts check.py, leakcheck -mode fail."
evidence: "docs/reviews/ux-review-2026-12-03.md section 0 (what was run)"
verified: U
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Stranger's-eye review of install, wizard, dashboard, idle loop, vault, onboarding text and boss quest surfacing. Done when the doc is committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/reviews/ux-review-2026-12-03.md: ranked findings tagged CONFIRMED or OPINION with suggestions and effort
- [x] #2 top 10 quick wins and open design decisions for the user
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
