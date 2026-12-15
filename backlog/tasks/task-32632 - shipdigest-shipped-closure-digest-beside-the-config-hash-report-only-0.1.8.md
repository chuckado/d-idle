---
id: TASK-32632
title: 'shipdigest: shipped-closure digest beside the config hash, report-only (0.1.8)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-10T17:26:00Z'
labels:
  - ops
  - feature
  - gate
milestone: m-23
dependencies:
  - TASK-32631
priority: high
ordinal: 31012000
card: "shipdigest"
branch: agent/shipdigest
lane: next
ship: on
evidence: tools/didle-gate-check.sh prints the ship_digest line (WARN on mismatch, exit code unchanged); go run ./cmd/effcfg --app --check prints the unchanged config hash
verified: U
controls: TODO
owns:
  - "internal/effcfg/"
  - "cmd/effcfg/"
  - "release/gates.json"
  - "tools/didle-gate-check.sh"
  - "tools/didle-gate-check_test.sh"
  - "docs/process/effective-config.md"
  - "docs/process/ship-digest.md"
exclusive: []
contracts: []
updated_date: '2026-12-15 20:45'
result: "Offline only, not live. effcfg --digest/--short/--digest-diff, warnings no longer hashed, gate check prints a report-only ship digest line (ship_digest and ship_digest_blocking=false in gates.json; key named ship_digest, not shipped_digest). Config hash bfaf8094fdc6 before and after, golden untouched. rc 1767faa24 = 96788aa88162, main 6a3001545 = 534d601f4d0d, 21 differing files (docs/process/ship-digest.md). AC4: the 7 files of the 0.1.7 cut doc are a subset, main has moved."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: release evidence is bound to the config hash, which covers 96 of 247 embedded data files and no Go code (docs/research/config-scope-2026-12-10.md section 1.3); main differed from the soaked rc in 7 shipped files with an equal hash. Do not widen config_hash (it would orphan evidence bound to bfaf8094fdc6 and still miss code). Report-only first: no bot knob, the risk control is that the gate check only warns. Done when the boxes hold and no package other than internal/effcfg changes in the shipped closure.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 go run ./cmd/effcfg --app --digest prints code and data digests of the shipped closure (go list -deps of cmd/d2bot, cmd/didlebundle, cmd/d2dview: non-test Go, embedded files, data/overlay/didle-v1, release/features.json, release/fork-pins.json) with a per-package list; the digest is not a field of Config
- [x] #2 config hash unchanged: go run ./cmd/effcfg --app --check prints the same hash before and after (bfaf8094fdc6 today) and internal/effcfg/testdata/lab-default.golden.json is byte-identical
- [x] #3 test on a copied tree: one changed byte in internal/boss/encounters.json, data/questboard/act3.json and one non-test Go file each change the digest and name the package; a changed _test.go, doc or backlog file does not
- [x] #4 effcfg --digest-diff A B lists the shipped paths that differ between two commits (1767faa24 against cf7282d0d gives the 7 files of docs/process/didle-cut-0.1.7-from-rc.md section 3)
- [x] #5 warnings are not hashed: D2BOT_RUN=x go run ./cmd/effcfg --app prints the clean-shell hash (today it prints 97f090d74ef5); test added
- [x] #6 tools/didle-gate-check.sh prints WARN on a ship_digest mismatch and exits as before (report-only); its test covers match and mismatch; the blocking flip is a later owner decision
<!-- AC:END -->
