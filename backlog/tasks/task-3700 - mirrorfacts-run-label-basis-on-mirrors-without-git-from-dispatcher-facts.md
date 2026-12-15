---
id: TASK-3700
title: 'mirrorfacts: run label basis on mirrors without .git from dispatcher facts'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T19:00:00Z'
updated_date: '2026-12-06T19:00:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 737000
card: "mirrorfacts"
no_milestone: "follows runlabel2 (TASK-3600)"
branch: agent/mirrorfacts
lane: next
verified: U
owns:
  - "internal/scenario/mirrorfacts.go"
  - "internal/scenario/runlabel.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/mirrorfacts_test.go"
  - "tools/mirrorfacts.sh"
  - "tools/labmac.sh"
  - "tools/labwin.sh"
  - "docs/process/run-labels.md"
  - "docs/process/mac-lab.md"
  - ".gitignore"
evidence: "go vet and go test -p 1 internal/scenario and cmd/d2scenario on the worker host; TestMirrorFactsVerified/DirtyAndOffMain/Tampered (real repo + origin, script run, tree copied without .git); labrun --dry-run of the labmac plan"
result: "Ordinary Mac and Windows lab runs (no .git in the mirror) now get a label basis: tools/mirrorfacts.sh writes MIRROR_FACTS.json (commit, clean, on origin/main, register hash, facts hash) at launch, labmac.sh run and labwin.sh run send it, runBasis reads it when no git root exists and checks the register files against the hash. Dirty, off-main, unregistered, edited-register and edited-facts cases stay Unverified with the reason in label_basis.note. Residual limits (facts are a statement, not a signature; the run can rewrite the file) are in docs/process/run-labels.md. Verified by fixture tests and a no-run dry check, not by a live Mac run."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the Mac lab mirrors the tree without .git, so every ordinary run printed Unverified even with a registered seed and a tree equal to a main commit. Done when: the basis is computable there without weakening it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 labmac.sh run and labwin.sh run ship MIRROR_FACTS.json from tools/mirrorfacts.sh (never claims clean or on_main it did not see)
- [x] #2 runBasis reads it without a git root and verifies the register hash; dirty, off-main, unregistered seed, edited register and edited facts stay Unverified with a reason; two classes tested
- [x] #3 docs/process/run-labels.md states the residual limits
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
