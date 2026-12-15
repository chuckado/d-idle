---
id: TASK-74494
title: 'areavault-pilot: before and after record of the bot/vault area pilot'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T20:23:00Z'
updated_date: '2026-12-15T05:53:00Z'
labels:
  - docs
  - research
  - lane-bot
milestone: m-10
dependencies:
  - TASK-74493
priority: medium
ordinal: 68794000
card: "areavault-pilot"
branch: agent/areavault-pilot
lane: next
verified: offline
result: "Done offline, nothing live (docs only). docs/probes/area-pilot-vault-2026-12-14.md: the baseline (162 files and 20,659 lines in scope against 2,899 and 204,155 for the lane; 17 packages compiled against; 12 s of own tests; 8 listed edges; 22 of 109 branches fully inside the slice in 30 days) with the command for each number, the proof that behaviour is unchanged, and the eleven-line table the coordinator fills in after ten vault cards. Every number was printed by the named command on this branch. The after column is empty on purpose."
evidence: "areagraph.py scope bot/vault; areagraph.py slices (vault 109 branches, 22 fully inside, 48 with at most 2 files outside, 49 % of files inside); area.py test bot/vault 12 s 183 MB"
owns:
  - "docs/probes/area-pilot-vault-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner wants to know that the chunking helped, with numbers, before the next area is cut. Step (docs only): the baseline record of the pilot, taken from main on 2026-12-14 with the tools of card areamap, and the table of what is measured after ten vault cards went through the area. Rollback: git revert. Green checks: tools/preflight-local.sh. Done when: the boxes hold on main.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/area-pilot-vault-2026-12-14.md gives files and lines in scope before and after, test time, packages compiled against, and the share of vault branches that stayed inside the slice, each with the command that prints it
- [x] #2 Every number in it is reproduced by the named command on main (python3 -I tools/areas/areagraph.py scope bot/vault; history --area bot/vault; area.py test bot/vault)
- [x] #3 It lists what is measured only after cards are worked through the area (the go or no-go table) and who measures it
<!-- AC:END -->
