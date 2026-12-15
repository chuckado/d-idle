---
id: TASK-7701
title: 'fetishaura: FetishAura differential (game.exe applies nothing, d2d equal)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T15:00:00Z'
updated_date: '2026-12-07T15:00:00Z'
labels:
  - docs
  - research
  - fidelity
dependencies: []
priority: medium
ordinal: 770100
card: "fetishaura"
no_milestone: "follows the Act 3 fidelity audit"
branch: agent/fetishaura
lane: next
verified: U
owns:
  - "docs/research/act3-fetish-aura-2026-12-07.md"
  - "tools/emu/fa_aura.py"
  - "tools/emu/fa_rate.sh"
evidence: "tools/emu/run-on-worker.sh fa_aura.py DIFF nat|host|patch (1,008 natural and hostile pairs, 0 state applied; patched 72 of 168); fa_rate.sh 30 cases 0 differ"
result: "FetishAura (skill 177, FUN_005ce670) is dead code in game.exe: its hostile and allied filters contradict, so no fetish ever gets the attackrate state; d2d's omission is equal. No deviation, no PR candidate. If it worked: stat 68 100 -> 115 / 120 / 125 (+15 to +25 percent attack speed) on fetish1..5 and fetishblow1..5, d2d's rate function already equal (0 of 30). Emulator only, no game; the shaman's cast animation (D2) and other state 0x19 callers are U."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Act 3 fidelity audit risk #1 (FetishAura) had no differential. Done when: the function run natively, verdict written.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 differential fa_aura.py and fa_rate.sh run on the worker host
- [x] #2 trace doc with verdict, deviation list, drill recipe
<!-- AC:END -->
