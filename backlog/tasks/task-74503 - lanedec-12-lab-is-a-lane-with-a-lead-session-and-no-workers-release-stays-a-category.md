---
id: TASK-74503
title: 'lanedec-12: lab is a lane with a lead session and no workers; release stays a category'
status: Done
assignee:
  - user
created_date: '2026-12-14T20:31:00Z'
labels:
  - docs
  - research
  - lane-ops
milestone: m-10
dependencies: []
priority: high
ordinal: 68790000
card: "lanedec-12"
branch: agent/lanedec-12
verified: offline
result: "DECIDED, CHANGED from the proposal's recommendation (which was no lane for lab or release). The LAB gets its OWN lane with a lead session and NO workers. It runs checks against main, keeps run results OUTSIDE the repo, and when it finds a bug it files a card to the lane that owns that code; it never fixes anything itself. RELEASE stays a plain category (path class ship) with no session. Consequences: four session lanes (ui, api, bot, lab); core and release have none. The lab lead may write only run results (outside the repo) and cards; it edits no tracked file other than card files. The lab path class of the manifest (runner, drills, emulator tools) keeps the lane-lab label for cards that change that tooling, and those cards are worked by a worker the coordinator briefs, not by the lab lead. The lab is not part of the ui pilot. Owner reviewed 2026-12-14 (one by one, relayed by the coordinator): CHANGED as above. The first answer of the same day (popup: no separate lab or release lanes) is superseded for lab. The docs/decisions.md line is drafted in docs/research/lanes-decisions-lines-draft-2026-12-14.md; the coordinator files it; box 2 stays open until it is filed. FILED 2026-12-14 by card lanesfile (TASK-74506): docs/decisions.md index line, approved by the owner as written."
evidence: "Proposal section 3.4: 165 of 312 branches that touch the lab class stay inside it; bot+lab was the second most crossed pair (95 branches in 30 days) before scenario rows and verdicts were classed as commons. The 2026-12-13 red main (run 49068369337, job test, gear: tables not extracted) is the kind of failure a check of main in both table modes finds."
owns:
  - "docs/research/lanes-proposal-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: structural decision 12 of the lane split (question 12 of the proposal had no card of its own; the owner changed its answer on 2026-12-14, see result:). Question: are lab and release lanes? Consumer: the placeholder card lanelab and the lab lane draft docs/research/lane-drafts/lab-CLAUDE.md. Done when: the answer is in result: and the coordinator filed the docs/decisions.md line.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The owner's answer is written in result: with its date and source (chat or popup)
- [x] #2 The coordinator filed the one-line entry in docs/decisions.md, or result: says why no entry is needed
<!-- AC:END -->
