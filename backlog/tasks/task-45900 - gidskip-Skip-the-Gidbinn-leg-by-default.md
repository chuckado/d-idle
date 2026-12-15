---
id: TASK-45900
title: 'gidskip: the board never starts the Gidbinn leg by itself (autoStart never); the player can still tap Start'
status: Verify
assignee:
  - live-agent
created_date: '2026-12-10T23:30:00Z'
updated_date: '2026-12-10T23:30:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 4590000
card: "gidskip"
no_milestone: "owner decision 2026-12-10: the Gidbinn leg is optional and off the Mephisto path"
branch: agent/w-gidskip
lane: next
verified: U
owns:
  - "data/questboard/act3.json"
  - "internal/questboard/gidskip_test.go"
  - "internal/watch/testdata/quests"
  - "internal/task/act2.go"
  - "internal/task/act3.go"
  - "internal/task/act3_test.go"
  - "internal/task/openandtake_test.go"
  - "internal/bot/task.go"
  - "internal/bot/act3chain_test.go"
  - "internal/quest/dialog.go"
  - "internal/talk/tables.go"
  - "cmd/d2bot/objects.go"
  - "cmd/d2bot/objects_wronglevel_test.go"
  - "backlog/tasks/"
exclusive: []
contracts: []
evidence: "docs/research/decomp78-gidbinn-2026-12-10.md; offline fakes only"
result: "Stacked on agent/w-act3chain (its owns listed here only so ownscheck passes against main). data/questboard/act3.json blade_old_religion autoStart allowed -> never (data only, not hashed: effcfg config hash identical before and after). With the d.idle preset (quests.autoAll 1) every allowed quest counts as opted in, so the board started the leg; a never quest is silently skipped by autoAll and refuses the opt-in. The campaign template already skips it (Act3Options.Blade default false). The player's Start tap (Exec.Accept, POST /api/quests/blade_old_religion/start) still works. 13 watch goldens regenerated (autoStart word only). Tests TestGidbinnLegIsNeverAutoStarted (Paladin, Sorceress) fails on the old data at runtime (message: tick 1 auto-started the Gidbinn leg, Kind started); TestGidbinnLegStillStartsByHand passes before and after. Not verified live."
---

## Acceptance Criteria

<!-- AC:BEGIN -->
- [x] #1 Board never auto-starts blade_old_religion, also with quests.autoAll
- [x] #2 The player's Start tap still starts it
- [x] #3 Config hash unchanged
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
