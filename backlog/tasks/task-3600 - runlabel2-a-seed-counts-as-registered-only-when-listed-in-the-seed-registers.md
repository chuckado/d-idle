---
id: TASK-3600
title: 'runlabel2: a seed counts as registered only when listed in the seed registers'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-06T18:30:00Z'
updated_date: '2026-12-06T18:30:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
  - lane-lab
dependencies: []
priority: medium
ordinal: 736000
card: "runlabel2"
no_milestone: "follows runlabels (TASK-3300)"
branch: agent/slbuilds
lane: next
verified: U
owns:
  - "internal/scenario/runlabel.go"
  - "internal/scenario/runlabel_test.go"
  - "cmd/d2scenario/run.go"
  - "cmd/d2scenario/official_test.go"
  - "docs/process/run-labels.md"
evidence: "go vet and go test -p 1 internal/scenario and cmd/d2scenario; TestRunBasisSeedRegisterFromCheckout (real temp git repo, listed seed registers, unlisted four-digit seed does not, no git root registers nothing)"
result: "The run label counts a seed as registered only when a `seeds` key (any depth) of data/seeds/heldout.json or heldout.d/*.json lists it; the 1000-and-up range no longer registers it (Unverified, reason 'seed not registered'). OFFICIAL axis keeps its range rule. The basis is read from the git root of the runner's checkout, so a lab host needs a real checkout (a bare mirror is Unverified anyway). Verified by fixture tests, not by a live lab run."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner decision 2026-12-06, the 'or at least 1000' clause let almost any four-digit seed pass. Done when: only listed seeds are registered for the label.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 SeedRegistered counts only listed seeds (nested per-class lists included); tests for listed, unlisted four-digit, two classes, OFFICIAL axis unchanged
- [x] #2 docs/process/run-labels.md updated; lab-host basis path checked by a fixture test
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
