---
id: TASK-74507
title: 'agentsmd-lanes: AGENTS.md wording for lanes: who may edit what'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-14T21:59:00Z'
updated_date: '2026-12-15T19:05:00Z'
labels:
  - docs
  - chore
  - lane-ops
milestone: m-10
dependencies:
  - TASK-74477
  - TASK-74479
priority: medium
ordinal: 68794000
card: "agentsmd-lanes"
branch: agent/agentsmd-lanes
lane: later
verified: U
evidence: "merged via queue #3347 (commit d4aec5c, 2026-12-15); not verified live"
owns:
  - "AGENTS.md"
exclusive: []
contracts: []
result: "AGENTS.md has a Lanes section (pointers to the manifest and lane files, no copied paths) and two one-line changes; merged, not verified live (docs only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: ADR 0044 (lanes, first revision) changes who may edit what (lane leads and workers, the lab lead that writes only cards, the coordinator that never edits code, core as a protected class, the api lane owning the wire contract), and AGENTS.md is the binding rule text; it was deliberately not edited when the ADR was filed. ENTRY CRITERIA (do not start before all hold): the lane manifest is on main (lanemanifest) and the lane files exist for the lanes the text names (laneui-claude at least); the coordinator's brief names AGENTS.md. Step: a short section Lanes in AGENTS.md that points at tools/lanes/lanes.tsv and lanes/<lane>/CLAUDE.md instead of copying paths, plus the one-line changes to Ownership and Where you work. No rule is weakened. Rollback: git revert of the merge commit. Green checks: tools/ci/check.sh --hygiene-only; go run ./cmd/leakcheck -mode fail. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 AGENTS.md has a Lanes section that names the session lanes, says the lab lead writes only cards and results outside the repo, and points at the manifest and the lane files
- [x] #2 The section copies no path list and no number from the manifest (it links to them)
- [x] #3 tools/ci/check.sh --hygiene-only passes
<!-- AC:END -->
