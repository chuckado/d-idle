---
id: TASK-74559
title: >-
  hashpinship: release/gates.json config_hash matches the current main effcfg
  (7b7012c6c52b)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-15T15:35:00Z'
updated_date: '2026-12-15T22:41:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 68829000
card: "hashpinship"
no_milestone: "owner order 2026-12-15"
branch: agent/hashpin
lane: next
verified: U
evidence: "merged via queue #3340 (commit bbe0fbe, 2026-12-15); verified live"
owns:
  - "release/gates.json"
exclusive: []
contracts: []
result: "text/config only, nothing verified live; go run ./cmd/effcfg --app printed hash 7b7012c6c52b on this tree (12-15)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the pinned effective app config hash d7bdc011c09b no longer matches main: go run ./cmd/effcfg --app prints 7b7012c6c52b (only tables_hash changed, 12-15 prep). Owner ordered the update 2026-12-15. Done when the boxes hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 release/gates.json config_hash is 7b7012c6c52b and go run ./cmd/effcfg --app prints the same on the branch tip
<!-- AC:END -->
