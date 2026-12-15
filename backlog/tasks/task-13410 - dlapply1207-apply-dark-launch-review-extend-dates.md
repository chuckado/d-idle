---
id: TASK-13410
title: 'dlapply1207: apply the dark-launch review (9 extend dates)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T22:00:00Z'
updated_date: '2026-12-07T22:30:00Z'
labels:
  - ops
  - chore
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 735100
card: "dlapply1207"
no_milestone: "ledger hygiene, owner-approved 2026-12-07"
branch: agent/dlapply1207
lane: next
verified: U
owns:
  - "data/darklaunch/bot.arbiterControl.json"
  - "data/darklaunch/bot.arbiterFamilies.json"
  - "data/darklaunch/bot.checkpointEnable.json"
  - "data/darklaunch/combat.missileDodge.json"
  - "data/darklaunch/combat.standOK.json"
  - "data/darklaunch/items.advisor.json"
  - "data/darklaunch/loot.rulesEngine.json"
  - "data/darklaunch/quests.stepExec.json"
  - "data/darklaunch/town.plan.json"
exclusive: []
contracts: []
evidence: "python3 -I tools/darklaunch/check.py (darklaunch ok); tools/preflight-local.sh"
result: "Applied docs/process/darklaunch-review-2026-12-07.md: 9 of 12 EXTEND rows got the table's review_by (graduate_by moved to the same date); dark count 3 before and after (cap 5, 0 overdue). 25 GRADUATE and 7 REMOVE rows are already default-on/retired: rule 4 keeps them as history, no change. 10 by_design untouched. BLOCKED 3 EXTEND dark rows (bot.corpseSpiralRun 12-14, combat.antidoteNormal 12-15, merc.earlyHireLevel 12-15): check.py fails any review_by over 3 days after dark_since, so the table dates cannot be applied without relaxing that check; left at 12-08/09/09. merc.earlyHireLevel is owner 'owner', and the cap counts only owner coordinator rows by design (dark-launch.md rule 3, Cap): not counted, documented; counting it would make 3 of 5, within the cap. quests.stepExec stays default 0. Judgement rows unchanged for the owner: arbiterControl/Families, town.plan and loot.rulesEngine stage splits, savePoint trio, checkpointEnable/missileDodge/standOK, respec.driver and merc.earlyHireLevel. Not verified live (data only)."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner approved the review table on 2026-12-07. Done when: the EXTEND dates that the ledger check accepts are applied and nothing else changed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 EXTEND dates applied for rows the check accepts
- [x] #2 Dark count and cap accounting reported
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
