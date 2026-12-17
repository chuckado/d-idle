---
id: TASK-44100
title: 'baalrestart: answer the character select difficulty box (decomp76 B1, B2)'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-10T20:00:00Z'
updated_date: '2026-12-10T20:00:00Z'
labels:
  - bot
  - bot-fix
  - merged-not-verified
  - lane-bot
dependencies: []
no_milestone: "decomp76 follow-up fix, held"
priority: high
ordinal: 441000
card: "baalrestart"
branch: agent/w-baalrestart
verified: U
owns:
  - "internal/d2dinput/difficultybox.go"
  - "internal/d2dinput/difficultybox_test.go"
  - "internal/d2dinput/lifecycle.go"
  - "internal/d2denv/proc.go"
  - "internal/d2denv/env.go"
  - "internal/d2denv/env_test.go"
  - "internal/d2denv/okdifficulty_test.go"
  - "cmd/d2bot/d2dbackend.go"
  - "backlog/tasks/task-44100*"
exclusive: []
wireframe: n/a
contracts: []
evidence: "go vet and go test -p 1 internal/d2dinput internal/d2denv cmd/d2bot at nice 19; go run ./cmd/effcfg --app --check = bfaf8094fdc6; fakes only, no game"
result: "HELD, not queued (changes how every managed d2d start of a hero with progression >= 5 behaves). B1: okDifficulty accepts the box names (normal, nightmare, hell) and refuses unknown ones; the hop no longer fails at the door. B2: d2dinput.LoadSaved (used by d2denv.Proc.Start and d2dinput.Process.Start) reads the save's progression byte and, only when it is >= 5 (classic 4) after Return and the state is not ingame, sends the pick key from data (d2dinput.DifficultyKeys r/n/h, S: d2d code read; game.exe hotkeys U); pick = the requested hop target or the hero's last played difficulty; Hell only from progression 10, else an ErrUnsupported before any key. Below 5, no save dir, or an unreadable save: Return only, as before. Build-specific: none (class independent; tests Sorceress and Paladin). Not verified live: the screen name during the box and the keys are U. Red-before (shims: LoadSaved ignoring the plan, okDifficulty Normal only): TestLoadSavedDifficultyBox fails 6 of 8 subtests, e.g. 'keys [Return], want [Return n]' and 'err <nil>, want error true'; TestOkDifficulty fails 'nightmare: input: not supported by this backend: unknown difficulty'. Start-path firing: only d2denv.Proc.Start / d2dinput.Process.Start with Class<0 (saved hero at character select), SaveDir set (managed d2d), save readable, header progression byte (low 5 bits) >= 5 (classic 4). A Normal Act 1-2 hero has progression 0 so it only sends Return, as before."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
decomp76 findings B1 and B2: every restart of a hero past Baal hangs at the difficulty box.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fake char select shows the box from progression 5 and not below; Sorceress and Paladin tests pass
- [x] #2 New tests fail at runtime on the old behaviour (recorded in the result)
- [x] #3 vet and tests of the changed packages pass; effcfg hash bfaf8094fdc6
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
