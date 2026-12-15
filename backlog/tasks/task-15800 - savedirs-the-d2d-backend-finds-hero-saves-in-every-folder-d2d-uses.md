---
id: TASK-15800
title: 'savedirs: the d2d backend finds hero saves in every folder d2d uses'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-07T23:40:00Z'
updated_date: '2026-12-07T23:40:00Z'
labels:
  - bot
  - bug
  - unverified-live
dependencies: []
priority: high
ordinal: 735100
card: "savedirs"
no_milestone: "release-blocking fix of d.idle 0.1.5 (Mac Characters page)"
branch: agent/savedirs15800
lane: next
wireframe: n/a
verified: U
owns:
  - "internal/enginesave/"
  - "cmd/didlebundle/savedir.go"
  - "cmd/didlebundle/known_windows.go"
  - "cmd/didlebundle/known_other.go"
  - "cmd/didlebundle/main.go"
  - "cmd/didlebundle/wizard.go"
  - "cmd/didlebundle/winfix2_test.go"
  - "cmd/d2bot/d2dsaveroots.go"
  - "cmd/d2bot/d2dsaveroots_test.go"
  - "cmd/d2bot/charwire.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/d2dloadsave.go"
  - "cmd/d2bot/ladder.go"
  - "cmd/d2bot/savedexp.go"
  - "cmd/d2bot/savedexp_test.go"
  - "cmd/d2bot/savesafewire.go"
  - "cmd/d2bot/supportwire.go"
  - "internal/watch/web/characters.js"
  - "internal/watch/charactersui_test.go"
evidence: "go vet + go test -p 1 of internal/enginesave, cmd/didlebundle, cmd/d2bot, internal/watch (node stub-DOM test ran) on the worker host; GOOS=windows go vet of enginesave and didlebundle"
result: "Release bug 0.1.5 (Mac: Characters page said No saves yet with a hero in <data>/save): the d2d backend searched only <instance>/d2d and $XDG_DATA_HOME. New internal/enginesave holds the one list (EngineDirs and the Documents lookup moved from cmd/didlebundle): with D2D_USER_DIR set only <dir>/save (d2d reads nothing else); without it <instance>/d2d, <data>/save, <data>/config/d2d/save, <data>/instances/*/d2d, $XDG_CONFIG_HOME/d2d/save, $XDG_DATA_HOME, ~/Library/Preferences/d2d/save (macOS), Documents/My Games/d2d/save (Windows, also USERPROFILE and OneDrive). Fixed with it: the Characters desk, the supervisor's switch check, the saved exp reader, the support bundle's save, the save-safety repair/backup/disk guard and classForStart (they read <home>/config/d2d/save, so in the app a restart after a crash could create a new hero over the saved one). Setup opens by itself only after a list call that answered. Not build-specific. NOT verified live: no run on the Mac."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: on the owner's MacBook (d.idle 0.1.5) the Characters page said No saves yet although the hero was saved in the app's data/save. Done when: every d2d-backend reader of the save folder uses one root list that covers each system and layout, with tests per layout.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 one save-root list (internal/enginesave) used by the launcher and the bot, tests per layout (Mac bundle, Linux, Windows, lab instance, two folders, nothing found) for a Paladin and a Sorceress name
- [x] #2 the saved exp reader, the save-safety guard, classForStart, the supervisor switch and the support bundle use it
- [x] #3 the Setup page does not open by itself on a failed or no_save_dir list (node stub-DOM test)
- [ ] #4 live: on the Mac app the Characters page lists the saved hero
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
