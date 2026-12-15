---
id: TASK-74519
title: 'wirepin2: pin the richer fixture paths in the shape goldens'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-15T02:40:00Z'
labels:
  - watch
  - chore
  - lane-api
milestone: m-10
dependencies:
  - TASK-74481
  - TASK-74482
priority: medium
ordinal: 68804000
card: "wirepin2"
branch: agent/wirepin2
lane: next
verified: U
partial: true
partial_reason: "card created ahead of the work; not started"
result: "not started: card created ahead of the work"
owns:
  - "internal/watch/testdata/contract/"
  - "internal/watch/contract_test.go"
exclusive: []
contracts:
  - "docs/contracts/backend-contract.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: uiwirecheck (TASK-74482) found that the goldens from wirepin (TASK-74481) come from an idle rig while the client's recorded fixtures are richer; 239 fixture paths are ratcheted in ui/tools/wirecheck_known.txt. The ui lane may not edit internal/watch. Step: grow the rig or fixtures (internal/watch/contract_test.go and its helpers) so the richer replies are produced, regenerate the goldens with UPDATE_CONTRACT=1, read the diff, commit. Rollback: git revert of the merge commit. Green checks: D2_TABLES_DIR=/nonexistent go vet ./internal/watch && D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./internal/watch; python3 -I ui/tools/wirecheck.py; tools/preflight-local.sh. Done when: the boxes below hold. Followed by uiwirecheck-empty (ui lane).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The 239 paths listed in ui/tools/wirecheck_known.txt (branch agent/uiwirecheck) are each pinned in a .shape golden, produced by growing the rig or fixtures that generate the goldens (UPDATE_CONTRACT=1, goldens read before commit); the API only grows, no reply field is removed or renamed, no edit to ui/ or the known file
- [ ] #2 python3 -I ui/tools/wirecheck.py exits 0 with an empty wirecheck_known.txt and prints no stale WARN (check with the known file emptied locally, do not commit it)
- [ ] #3 D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 -run 'TestContract' ./internal/watch passes, TestContractCoversEveryBotsamplePath included
<!-- AC:END -->
