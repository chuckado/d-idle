---
id: TASK-74474
title: 'lanedec-09: CI per lane: one workflow, jobs scoped by lane; the ui job starts non-blocking'
status: Done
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
verified: offline
result: "DECIDED. One workflow with jobs scoped by the lanes a diff touches; a non-blocking ui job first; Go lanes keep the whole-repo job; a ui-only queue class later in the ops repo. Reason: one Go module, and a path-filtered workflow leaves a required check pending. Owner answered 2026-12-14 (popup, relayed by the coordinator): accepted the recommendation. Owner reviewed 2026-12-14 (one by one, relayed by the coordinator): KEPT, with a note: the non-blocking ui job gets a set point where it becomes REQUIRED. Criterion (no calendar date): 20 consecutive green runs of the ui job on main over at least 7 days, no red or cancelled run in between; then card uici-required (TASK-74504) removes continue-on-error. The 20 is the proposal's value for the owner's N. The docs/decisions.md line is drafted in docs/research/lanes-decisions-lines-draft-2026-12-14.md for the owner to check; the coordinator files it (agents may not edit that file); box 2 stays open until it is filed. FILED 2026-12-14 by card lanesfile (TASK-74506): docs/decisions.md index line, approved by the owner as written."
evidence: "grep -l flutter .github/workflows: no file; ci.yml test job skips docs and cards by a regex that does not list ui/; GitHub docs on skipped required checks (read 2026-12-14)."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 09 of the lane split (answered by the owner on 2026-12-14, see result:). Question and recommendation: How does CI run per lane? Recommendation: keep one ci.yml and scope JOBS (not workflows) by the lanes a diff touches, from the manifest. Add a ui job (pub get with the lockfile enforced, format, analyze, test) that is non-blocking at first (owner decision 2026-12-14); skip the heavy Go test job for a ui-only diff. Go lanes keep the whole-repo job: one module, and a core change can break any package. The merge queue gets a ui-only class next to docs-only (ops repo). Evidence: No workflow runs Flutter today (grep -l flutter .github/workflows: nothing); ui gates run only on the lab Mac (ui/tools/mac.sh). GitHub documents that a workflow skipped by a paths filter leaves a required check pending. ci.yml already skips the Go test job for docs and cards by a regex that does not list ui/. Consumer: the lane pilot cards (see docs/research/lanes-proposal-2026-12-14.md, section 14, item 9). Done when: the owner answered and the coordinator wrote the answer into result: with the date. Agents may not edit docs/decisions.md: the coordinator files the index line there after the answer.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
