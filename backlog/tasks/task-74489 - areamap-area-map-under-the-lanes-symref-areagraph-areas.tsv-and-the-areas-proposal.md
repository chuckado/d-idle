---
id: TASK-74489
title: >-
  areamap: area map under the lanes (symref, areagraph, areas.tsv) and the areas
  proposal
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T20:22:00Z'
updated_date: '2026-12-15T00:13:00Z'
labels:
  - ops
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68789000
card: "areamap"
branch: agent/areamap
lane: next
verified: offline
result: "Done offline on the worker host, nothing live (tooling and docs only). tools/areas/symref type-checks the module from source with the standard library and prints 62,649 cross-file references with 0 type errors in 7 s. tools/areas/areagraph.py prints the area map, deterministic Louvain communities (two runs byte-identical), cut lines inside big packages, branch history per area and slice, hot shared files, the scope of an area and a dry run of a physical move. tools/areas/areas.tsv places every bot-lane Go package in one of seven areas and claims the vault slice in the api, core, lab and ui lanes. go vet ./tools/areas/... clean; D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./tools/areas/... ok. Mutation checks: a bot package with no area, a dead manifest line and a line against the lane manifest each fail the test. Proposal: docs/research/areas-proposal-2026-12-14.md. Not verified: whole-repo vet, test and race (the queue's gates)."
evidence: "python3 -I tools/areas/areagraph.py map (head 183c5d9d2 plus this branch): bot/vault 12 packages 20,659 lines; cluster run twice, cmp equal; go test ./tools/areas ok 0.13 s; mutations M4 and M5 in the job log (package internal/zzmut is in the bot lane but in no area; prefix matches no file; lane manifest puts it in lane core)"
owns:
  - "tools/areas/symref/"
  - "tools/areas/areagraph.py"
  - "tools/areas/areas.tsv"
  - "tools/areas/areas.go"
  - "tools/areas/areas_test.go"
  - "tools/areas/area.py"
  - "docs/research/areas-proposal-2026-12-14.md"
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner wants the code base chunked so development is focused (2026-12-14); the lanes plan left a bot lane of 107 packages and about 202k lines. Step (tooling and docs only, no code moves): tools/areas/symref (type-checked symbol references, standard library), tools/areas/areagraph.py (area map, deterministic Louvain clustering, cut lines inside big packages, branch history per area, dry run of a physical move), tools/areas/areas.tsv (the area manifest under the lane manifest), tools/areas (Go package: manifest reader and its checks), tools/areas/area.py (files, pkgs, touched, test), and the proposal. Rollback: git revert of the merge commit; nothing else reads these files. Green checks: go vet ./tools/areas/...; D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./tools/areas/...; tools/preflight-local.sh. Done when: the boxes hold on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 python3 -I tools/areas/areagraph.py map prints one block per area with size, edges and surface, and cluster prints the same communities on two runs (deterministic)
- [x] #2 go test ./tools/areas fails when a bot-lane package has no area, when an areas.tsv line matches no file, and when a line puts a path in another lane than the lane manifest (TestManifestIsWellFormed, TestEveryBotPackageHasAnArea)
- [x] #3 go run ./tools/areas/symref exits 0 with 0 type errors on main
- [x] #4 docs/research/areas-proposal-2026-12-14.md carries the area map, the mechanisms with their numbers, the migration order with entry criteria and what is not verified
<!-- AC:END -->
