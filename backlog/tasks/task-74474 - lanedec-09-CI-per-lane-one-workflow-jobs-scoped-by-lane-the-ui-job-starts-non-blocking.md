---
id: TASK-74474
title: 'lanedec-09: CI per lane: one workflow, jobs scoped by lane; the ui job starts non-blocking'
status: Proposed
assignee:
  - user
created_date: '2026-12-14T19:44:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68774000
card: "lanedec-09"
branch: agent/lanedec-09
lane: waiting-owner
lane_note: "owner decision 09: CI per lane: one workflow, jobs scoped by lane; the ui job starts non-blocking"
verified: U
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 09 of the lane split, waiting for the owner. Question and recommendation: How does CI run per lane? Recommendation: keep one ci.yml and scope JOBS (not workflows) by the lanes a diff touches, from the manifest. Add a ui job (pub get with the lockfile enforced, format, analyze, test) that is non-blocking at first (owner decision 2026-12-14); skip the heavy Go test job for a ui-only diff. Go lanes keep the whole-repo job: one module, and a core change can break any package. The merge queue gets a ui-only class next to docs-only (ops repo). Evidence: No workflow runs Flutter today (grep -l flutter .github/workflows: nothing); ui gates run only on the lab Mac (ui/tools/mac.sh). GitHub documents that a workflow skipped by a paths filter leaves a required check pending. ci.yml already skips the Go test job for docs and cards by a regex that does not list ui/. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section OPEN QUESTIONS FOR THE OWNER, item 9). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [ ] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
