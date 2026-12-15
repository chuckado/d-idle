---
id: TASK-3400
title: 'runlabeldocs: run labels (Unverified/Verified/Earned) in decisions and glossary'
status: Verify
assignee:
  - pro-runner
created_date: '2026-12-06T18:00:00Z'
updated_date: '2026-12-06T18:00:00Z'
labels:
  - docs
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 735000
card: "runlabeldocs"
no_milestone: "follows runlabels"
branch: agent/runlabeldocs
lane: next
verified: U
allow-adr: true
owns:
  - "docs/decisions.md"
  - "GLOSSARY.md"
evidence: "tools/preflight-local.sh (see commit); docs only"
result: "Two decisions.md Current-truth bullets (labels, Earned requirements) and GLOSSARY entries Unverified, Verified, Earned, OFFICIAL/EXPLORATORY, citing docs/process/run-labels.md (branch agent/slbuilds, queue 2319). Docs only, not run live."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-06 on run labels needs its index line and glossary terms. Done when: both files carry them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 decisions.md has the two 2026-12-06 bullets
- [x] #2 GLOSSARY.md defines Unverified, Verified, Earned, OFFICIAL/EXPLORATORY
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
