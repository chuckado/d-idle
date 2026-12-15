---
id: TASK-74490
title: >-
  areavault-rules: import rules for the closed area bot/vault with a shrinking
  allow list
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T20:23:00Z'
updated_date: '2026-12-15T00:40:00Z'
labels:
  - ops
  - chore
  - lane-ops
  - merged-not-verified
milestone: m-10
dependencies:
  - TASK-74489
priority: medium
ordinal: 68790000
card: "areavault-rules"
branch: agent/areavault-rules
lane: next
verified: offline
result: "Done offline, nothing live. tools/areas/rules.tsv closes bot/vault (may import core and itself); tools/areas/allow.tsv lists the 8 edges that break that today, each with a reason; tools/areas/rules_test.go (go/parser over import lines, production and test files, no subprocess, 0.13 s) fails on a new edge and on a stale line. go vet ./tools/areas clean; D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 ./tools/areas ok. Mutation checks run: a file in internal/vault importing internal/town fails with rule 1; a file in internal/combat importing internal/vaultkeep fails with rule 2; an allow line with no edge fails. The test is blocking as written: owner question areadec-06. Not verified: whole-repo gates."
evidence: "go test ./tools/areas: ok; mutation M1 'new import edge across a closed area: internal/vault -> internal/town rule 1', M2 'internal/combat -> internal/vaultkeep rule 2', M3 'allow.tsv: internal/vault -> internal/nav no longer exists ... delete the line'"
owns:
  - "tools/areas/rules.tsv"
  - "tools/areas/allow.tsv"
  - "tools/areas/rules_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: a chunk is only a chunk while its edges are known. Step (a test and two data files, no code moves): tools/areas/rules.tsv names bot/vault as a closed area that may import only core and itself; tools/areas/allow.tsv lists the 8 edges that break that today (2 outbound, 6 inbound from bot libraries); tools/areas/rules_test.go fails on a new edge and on a stale line. It reads imports with go/parser (no go list, no subprocess), production and test files. It runs in the whole-repo go test, so it is blocking: the owner question in card areadec-06 is whether that is right during the pilot. Green checks: go vet and D2_TABLES_DIR=/nonexistent go test -short -count=1 -p 1 on the packages named; tools/preflight-local.sh. Rollback: git revert of the merge commit. Packages: ./tools/areas. Done when: the boxes hold on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 go test ./tools/areas passes on main with the 8 edges of allow.tsv
- [x] #2 Adding an import of d2lod-bot/internal/town to a file of internal/vault makes TestClosedAreasKeepTheirImportRules fail and name the edge (rule 1)
- [x] #3 Adding an import of d2lod-bot/internal/vaultkeep to a file of internal/combat makes it fail and name the edge (rule 2)
- [x] #4 Deleting the import behind an allow.tsv line without deleting the line makes it fail (the list only shrinks)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
