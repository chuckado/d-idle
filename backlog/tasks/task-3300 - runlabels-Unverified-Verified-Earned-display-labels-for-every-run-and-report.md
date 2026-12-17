---
id: TASK-3300
title: 'runlabels: Unverified, Verified and Earned display labels for every run and report'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-06T22:00:00Z'
updated_date: '2026-12-06T22:30:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-lab
dependencies: []
priority: medium
ordinal: 3300000
card: "runlabels"
no_milestone: "owner decision 2026-12-06 on run labels"
branch: agent/slbuilds
lane: next
verified: U
owns:
  - "internal/scenario/runlabel.go"
  - "internal/scenario/runlabel_test.go"
  - "internal/scenario/result.go"
  - "internal/scenario/ledger.go"
  - "cmd/d2scenario/run.go"
  - "docs/process/run-labels.md"
  - "docs/process/labels-and-claims.md"
  - "docs/cheats.md"
evidence: "go vet and go test -p 1 ./internal/scenario ./cmd/d2scenario ok on the worker host at nice 19; offline only"
result: "Display labels Unverified, Verified (kit), Earned (play) derived from setup tag, writes after start, runner verdict, seed register, tree state and equip policy (resource.gearDecisions, leveler.gearScore); printed in d2scenario report and the ledger line (run_label); OFFICIAL/EXPLORATORY stays a separate suffix; internal enums unchanged. Offline tests only, not verified on a live run."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-06 replaces the run words with Unverified, Verified and Earned. Done when: docs/process/run-labels.md defines them, results and reports print the derived label, tests cover both labels and the OFFICIAL axis.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/run-labels.md with definitions, mapping from the old enums and the rules
- [x] #2 reports and the ledger print the derived label, internal enums unchanged
- [x] #3 tests: Verified kit run, Earned fresh run, Unverified cheated or unregistered, OFFICIAL axis orthogonal
- [x] #4 definition docs updated (labels-and-claims, cheats); AGENTS.md, decisions, ADRs, GLOSSARY untouched
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
