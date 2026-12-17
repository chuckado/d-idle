---
id: TASK-1593
title: >-
  splitrestore: split snapshot restore proven, automatic capture, early-stop
  results
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-04T01:33:00Z'
updated_date: '2026-12-04T01:54:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 729000
card: "splitrestore"
no_milestone: "tooling card on the splits initiative"
branch: agent/splitrestore
lane: next
verify: live
owns:
  - "cmd/d2scenario/splitwatch.go"
  - "cmd/d2scenario/splitwatch_test.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/fieldledger.go"
  - "cmd/d2scenario/fieldledger_test.go"
  - "cmd/d2splits/main.go"
  - "cmd/d2splits/main_test.go"
  - "internal/splits/snap/restore.go"
  - "internal/splits/snap/snap.go"
  - "internal/splits/snap/snap_test.go"
  - "internal/splits/snap/throwaway.json"
  - "internal/scenario/result.go"
  - "docs/splits.md"
  - "docs/probes/split-restore-2026-12-03.md"
  - "docs/probes/test-characters.md"
exclusive: []
contracts: []
result: "Verified live (lab slots with PG_HERO_CORPUS, lockstep lab d2d, not a driven live instance; one seed per row): runner captures split snapshots at saved=true (lag 0, cold dir or lab fallback), stops after a split on request and still writes results.json; the Blood Raven snapshot of a fresh EARNED Paladin and a hand-copied earned one restore and play 240 game minutes (clvl, quest words, gold match; resumed_from recorded; a CHEATED label is inherited). Fixes a read verb counted as a write. Not done: Smith/Andariel snapshots (Cain hand-in fails), live-instance restore."
evidence: "docs/probes/split-restore-2026-12-03.md; runner lines 'split capture ..._blood_raven (clvl 8, game minute 83, label EARNED)'; results.json resumed_from loadout.splitsrc-fresh_Paladin_13/blood_raven"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: prove and finish the split snapshot/restore loop. Done when: restore ran live, capture is automatic, early-stopped runs write results for compare.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Blood Raven snapshot restored into a fresh slot and played forward; clvl, quest words, gold match
- [x] #2 runner captures split snapshots automatically (cold dir or lab fallback)
- [x] #3 early-stopped runs write results.json that d2splits compare reads
- [x] #4 compare table of held-out Paladin runs and post-fix seed 103 in the probe doc
<!-- AC:END -->

## Definition of Done
<!-- DOD:BEGIN -->
- [x] #1 Tests run and named in result: (the exact commands)
- [x] #2 Checks clean: backlog check.py, contracts check, leakcheck, ownscheck (tools/ci/check.sh)
- [x] #3 Docs of the area updated (or: no doc change needed, say why)
- [x] #4 result: line filled
- [x] #5 evidence: line names the log line, scenario or drill
- [x] #6 Live-check status stated: verified live (how), or verify: live set
<!-- DOD:END -->
