---
id: TASK-74494
title: 'areavault-pilot: before and after record of the bot/vault area pilot'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-14T20:23:00Z'
labels:
  - docs
  - research
  - lane-bot
milestone: m-10
dependencies:
  - TASK-74489
priority: medium
ordinal: 68794000
card: "areavault-pilot"
branch: agent/areavault-pilot
lane: next
verified: U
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
- [ ] #1 docs/probes/area-pilot-vault-2026-12-14.md gives files and lines in scope before and after, test time, packages compiled against, and the share of vault branches that stayed inside the slice, each with the command that prints it
- [ ] #2 Every number in it is reproduced by the named command on main (python3 -I tools/areas/areagraph.py scope bot/vault; history --area bot/vault; area.py test bot/vault)
- [ ] #3 It lists what is measured only after cards are worked through the area (the go or no-go table) and who measures it
<!-- AC:END -->
