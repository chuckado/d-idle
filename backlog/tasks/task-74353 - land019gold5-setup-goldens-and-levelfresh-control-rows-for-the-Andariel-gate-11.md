---
id: TASK-74353
title: >-
  land019gold5: setup goldens and levelfresh control rows for the Andariel gate
  11
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-13T01:00:00Z'
updated_date: '2026-12-15T21:23:00Z'
labels:
  - bot
  - chore
dependencies: []
priority: medium
ordinal: 68733000
card: "land019gold5"
no_milestone: "0.1.9 stack landing (land019, owner go 2026-12-12)"
branch: agent/land019-p5
lane: next
verified: U
evidence: "merged via queue #3158 (commit fe79d32, 2026-12-13); not verified live"
owns:
  - "tools/provingground/golden/setup-banked.tsv"
  - "tools/provingground/scenarios/levelfresh.json"
exclusive: []
contracts: []
result: "Andariel gate default 11 (deathrules R4): 41 setup-banked golden rows regenerated with setup-golden -write on current main (hash-only); levelfresh control rows pin quests.andarielGateLevel 0 (deathrules review fix plus stack019 step 14). Offline only, not verified live."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 piece tests green on the worker host
<!-- AC:END -->
