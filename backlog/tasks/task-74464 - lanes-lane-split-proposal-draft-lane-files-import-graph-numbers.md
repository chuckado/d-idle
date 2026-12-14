---
id: TASK-74464
title: 'lanes: lane split proposal, draft lane files, import-graph numbers'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T19:38:00Z'
updated_date: '2026-12-14T20:11:00Z'
labels:
  - docs
  - research
milestone: m-10
dependencies: []
priority: high
ordinal: 68764000
card: "lanes"
branch: agent/lanes
lane: now
verified: offline
result: "Proposal docs/research/lanes-proposal-2026-12-14.md with plan corrections, lane classes, numbers, pilot, how to run it, sources and 12 questions, all answered by the owner on 2026-12-14 (recorded as decisions in section 14 and in the lanedec cards); draft manifest and lanegraph.py reproduce the numbers (0 unmatched files, 10 layering violations); draft lane files for ui, api, bot, core and the coordinator; 11 decision cards, 8 pilot cards, 4 placeholders created. Research and card batch only: no lane is live, nothing is enforced. Not verified live (no game involved); the workspace tool commands and the Linux run of the Flutter tests are unverified, listed in section 16."
evidence: "python3 -I docs/research/lane-drafts/lanegraph.py on agent/lanes: files no rule matches: 0; layering violations among internal/ packages: 10 edges; code branches: 1499. Backlog.md timings from a throwaway clone (board export 0.8 s off, 42.7 s on). Five headless claude runs for the CLAUDE.md loading rules."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
  - "docs/research/lane-drafts/"
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner asked to split d.idle into session lanes (UI, bot, backend, coordinator) without a rewrite and wants every point of the plan checked against the code and the tool docs first. Consumer: lanetags and the lane pilot cards (lanemanifest, laneui-claude, lanedec-01..). Done when: the proposal names the lane boundaries with numbers a script reproduces, the plan corrections, the pilot and the open questions for the owner.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/lanes-proposal-2026-12-14.md gives lane path lists, file counts and the cross-lane import edges, each tagged V or U
- [x] #2 python3 -I docs/research/lane-drafts/lanegraph.py reproduces the numbers from the draft manifest and reports zero unmatched files
- [x] #3 The proposal has Plan corrections, Sources, How to run it and OPEN QUESTIONS FOR THE OWNER sections
- [x] #4 Draft lane CLAUDE.md files and the coordinator runbook draft exist under docs/research/lane-drafts/
<!-- AC:END -->
