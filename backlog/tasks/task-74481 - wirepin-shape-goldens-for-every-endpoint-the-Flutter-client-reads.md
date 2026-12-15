---
id: TASK-74481
title: 'wirepin: shape goldens for every endpoint the Flutter client reads'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T19:46:00Z'
updated_date: '2026-12-15T03:46:00Z'
labels:
  - watch
  - feature
  - lane-api
milestone: m-10
dependencies:
  - TASK-74470
  - TASK-74480
priority: medium
ordinal: 68781000
card: "wirepin"
branch: agent/board-20261214b
lane: next
verified: U
result: "Verified offline, not live. botsample.sh samples 17 paths; before: 3 had a golden (config, hero, vault), now all 17 (new: TestContractShapesApp*, 24 app-*.shape files, both rig classes where the reply differs; the allow-list appNoGolden is empty) plus TestContractCoversEveryBotsamplePath, which reads the script and fails for a new path without a golden. Deleting json sinceSec of UptimeView failed: app-uptime-paladin: the reply lost .sinceSec:number (a required path of the contract)."
evidence: "D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./internal/watch (TestContractShape*, TestContractCoversEveryBotsamplePath); 24 app-*.shape goldens on main"
owns:
  - "internal/watch/contract_test.go"
  - "internal/watch/testdata/contract/"
exclusive: []
contracts:
  - "docs/contracts/backend-contract.md"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the additive-only shape goldens cover 3 of the 18 endpoints the client reads, so a reply can lose a field the client parses with every gate green. Step (tests and goldens only, no reply changes): one checkShape call per endpoint of the list in ui/tools/botsample.sh, for both rig classes where the reply differs, goldens written with UPDATE_CONTRACT=1 and read before commit. Rollback: git revert of the merge commit; nothing else depends on it. Green checks, without game tables as in CI: D2_TABLES_DIR=/nonexistent go vet ./internal/watch && D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./internal/watch; tools/preflight-local.sh. ORDER (owner, 2026-12-14): the tooling cards run one at a time, each merged before the next starts: main green first, then lanemanifest, lanelink, uici, wirepin. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 go test ./internal/watch -run TestContractShape passes with D2_TABLES_DIR pointing at a missing directory
- [x] #2 Every endpoint named in ui/tools/botsample.sh has a .shape golden, or result: lists the ones the rig cannot serve and why
- [x] #3 Deleting one field from one reply struct makes the test fail and name the lost path (try it locally, paste the failure line into result:, do not commit it)
<!-- AC:END -->
