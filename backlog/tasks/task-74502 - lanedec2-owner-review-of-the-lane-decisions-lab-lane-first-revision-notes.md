---
id: TASK-74502
title: 'lanedec2: owner review of the lane decisions: lab lane, first revision, notes'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-14T20:31:00Z'
updated_date: '2026-12-14T20:45:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68789000
card: "lanedec2"
branch: agent/lanedec2
lane: now
verified: offline
result: "Owner review of 2026-12-14 recorded: lanedec-01 to 11 results carry KEPT with the notes (first revision; label may become a field with four triggers; ui job required after 20 green runs over 7 days; tooling order); new card lanedec-12 (TASK-74503) records the CHANGED decision (lab lane, lead only; release a category). New placeholders uici-required (TASK-74504) and lanelab (TASK-74505). Tooling chain in dependencies: lanemanifest, lanelink, uici, wirepin; lanemanifest gained acceptance box 5 (optional area field). Proposal header, sections 1, 2, 4 (new 4.1), 7, 9, 10, 13, 14 updated to four session lanes; lab-CLAUDE.md draft added; coordinator drafts and manifest comment updated. docs/decisions.md lines drafted, not filed (box 2 of every lanedec card stays open). The owner is not named in the files: the leak check refuses personal names. Docs and cards only; not verified live."
evidence: "python3 -I tools/backlog/check.py: backlog check: 0 finding(s); python3 -I tools/backlog/board.py: lanelink blocked by lanemanifest, uici blocked by lanelink, wirepin blocked by uici; python3 -I tools/ci/docs_hygiene.py: 0 FAIL."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
  - "docs/research/lane-drafts/"
  - "docs/research/lanes-decisions-lines-draft-2026-12-14.md"
  - "backlog/tasks/task-7446[6-9] *"
  - "backlog/tasks/task-7447[0-6] *"
  - "backlog/tasks/task-74477 *"
  - "backlog/tasks/task-74478 *"
  - "backlog/tasks/task-74480 *"
  - "backlog/tasks/task-74481 *"
  - "backlog/tasks/task-74503 *"
  - "backlog/tasks/task-74504 *"
  - "backlog/tasks/task-74505 *"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner went through the twelve lane decisions one by one on 2026-12-14 and kept eleven with notes and changed one (the lab gets its own lane with a lead session and no workers). The cards, the proposal and the drafts must say what he decided, and the docs/decisions.md lines must be drafted for him to check before the coordinator files them. Consumer: the coordinator (files the decisions.md lines) and the pilot cards lanemanifest, lanelink, uici, wirepin. Done when: the boxes below hold.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cards lanedec-01 to lanedec-12 carry the owner's review (kept or changed, with his notes) in result:, and python3 -I tools/backlog/check.py prints 0 findings
- [x] #2 The tooling cards form the chain lanemanifest, lanelink, uici, wirepin in dependencies: (python3 -I tools/backlog/board.py shows each blocked by the one before)
- [x] #3 docs/research/lanes-decisions-lines-draft-2026-12-14.md has one line per decision in the format of the docs/decisions.md index and says for each whether it needs an ADR and who files it
- [x] #4 The proposal says four session lanes (ui, api, bot, lab) wherever it said three, and docs/research/lane-drafts/lab-CLAUDE.md exists
<!-- AC:END -->
