---
id: TASK-74597
title: >-
  runlabelblank: the official block prints the run label and skips code_on_main
  for non-official rows
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-16T05:02:00Z'
updated_date: '2026-12-16T05:33:00Z'
labels:
  - bot
  - chore
  - lane-lab
dependencies: []
priority: medium
ordinal: 68852000
card: "runlabelblank"
no_milestone: "earned Act 1 first (owner 2026-12-14); follow-up 7 of docs/probes/earned-andariel-treatment-2026-12-16.md, fix list accepted by owner 2026-12-16"
branch: agent/runlabelblank
lane: now
verified: U
owns:
  - "cmd/d2scenario/official.go"
  - "cmd/d2scenario/official_test.go"
  - "tools/provingground/andyrecert.py"
  - "tools/provingground/andyrecert_test.py"
exclusive: []
contracts: []
result: 'Tested offline, NOT verified live. Shape of results.json unchanged (OfficialRecord is in internal/scenario, not owned, so code_on_main cannot be omitted). For a non-official stop_on row the official block now has label blank (official axis empty, correct), code_on_main taken from label_basis.on_main, and why names the ledger run_label. andyrecert.py prints run_label and writes after start per seed. Consumers: only docs/official-rows.md and two probe docs mention the fields; no code reads them.'
evidence: 'go vet and go test -p 1 ./cmd/d2scenario ok; GOOS=windows go vet ok; andyrecert_test.py ok'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: on seed 6102 (the only earned Andariel kill) results.json showed official.label blank and official.code_on_main false although the real run label is Earned (label_basis on_main true): the official block holds zero values for rows whose id does not start official., and two docs read that as Unverified. Print run_label in the collector output and omit code_on_main for non-official rows. Build-specific: none.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 cmd/d2scenario/official.go: for a non-official row the official block either carries the real run_label or omits label and code_on_main (a documented choice), tools/provingground/andyrecert.py prints run_label and writes-after-start per seed in its summary; a test in cmd/d2scenario covers an official row and a non-official row; tested offline, NOT verified live
- [x] #2 go vet and go test ./cmd/d2scenario -p 1 pass; gofmt clean; tools/preflight-local.sh last line pasted; result lists exactly what changed in the results.json shape (a consumer check: grep for readers of official.label and code_on_main in tools/ and docs/)
<!-- AC:END -->
