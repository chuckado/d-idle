---
id: TASK-74490
title: 'areavault-rules: import rules for the closed area bot/vault with a shrinking allow list'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-14T20:23:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74489
priority: medium
ordinal: 68790000
card: "areavault-rules"
branch: agent/areavault-rules
lane: next
verified: U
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
- [ ] #1 go test ./tools/areas passes on main with the 8 edges of allow.tsv
- [ ] #2 Adding an import of d2lod-bot/internal/town to a file of internal/vault makes TestClosedAreasKeepTheirImportRules fail and name the edge (rule 1)
- [ ] #3 Adding an import of d2lod-bot/internal/vaultkeep to a file of internal/combat makes it fail and name the edge (rule 2)
- [ ] #4 Deleting the import behind an allow.tsv line without deleting the line makes it fail (the list only shrinks)
<!-- AC:END -->
