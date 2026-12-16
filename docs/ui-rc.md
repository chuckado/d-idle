# d.idle window (ui/): first release candidate, definition of done

> status: re-derived 2026-12-13 (card uirc2) from origin/main b36379383; first written by card uirc. Tags: V = read or run this session (source named), S = secondary, U = unverified. An RC is "done" when every row of section 1 is V or has an owner-accepted U. Written by an AI agent; the owner decides.

Sources read for the re-derivation: docs/probes/ui-real-bot-2026-12-13.md (card uireal2), ui-window-run-2026-12-13.md (uiwindow), ui-qa-marionette-2026-12-13.md (uiqa), docs/ui-go-side.md, docs/ui-vault.md, docs/ui-test-howto.md, ui/DEPENDENCIES.md, THIRD_PARTY.md, and a read of the code on main (grep of ui/lib, git log, `git tag --contains`). Nothing was run on a Mac or with a game in this card (docs only).

## 1. Checklist

State: DONE, PARTLY or OPEN. Tag: V = verified (how), U = not verified.

| # | Requirement | State | Evidence |
|---|---|---|---|
| 1 | Default address is the watch API of `d2bot --watch`, `http://127.0.0.1:8891` | DONE V | `ui/lib/data/token.dart` `defaultAddr`; the launcher passes the real per-run port in `DIDLE_UI_ADDR` and writes `ui-addr` (docs/ui-go-side.md; `go test -p 1 ./cmd/didlebundle`) |
| 2 | Token never in argv, URL or disk by the UI; prints `***`; re-read after a 401 | DONE V | `wire_test` "the token travels in the header only"; the launcher passes only a file path (ui-go-side.md) |
| 3 | Token reachable from a Finder launch: file fallback, first line, re-read on every call | DONE V | `ui/test/rc_test.dart`; the writer exists now (row 4) |
| 4 | The launcher starts `bin/didle-ui.app` with address and token file, writes the token file and `ui-addr`, browser fallback, `DIDLE_NO_UI` opt-out | DONE as unit-tested code V, real launch U | docs/ui-go-side.md (`TestOpenUIDarwin`, `TestOpenUIOptOutAndOthers`, modes 0600/0700). The packaged launcher against a real window is U (ui-real-bot record, "Mac and launcher checks") |
| 5 | First-run and connection-failed screen with concrete steps | DONE V | Banner with steps and Retry wired in `ui/lib/app.dart` (`adviceFor(session.errorKind, ...)`); seen in a real window: closed port banner and Retry (`docs/ui/window-rc/banner-closed.png`), probe ui-window-run section 4; marionette run: banner on server stop and recovery within 16 s (ui-qa-marionette "Pass") |
| 6 | 401 shown as "token refused", not "Bot not reachable" | DONE V | Session keeps `errorKind` (`ui/lib/data/session.dart`); banner "The bot refused the access token ..." seen in a window (`banner-wrongtoken.png`) and by marionette. The Live card wording under it was fixed by uiqafix (`ui/lib/panels/live.dart` uses `adviceFor`; V by code read, U that the window shows it) |
| 7 | Reconnect with backoff, contract check on every hello | DONE V | `wire_test`, `sse_test`; marionette: recovery after server restart. Client contract is 1.5 (`client.dart`), the "newer API" hint finding of uiqa is fixed |
| 8 | Version/about: BUILD file, `--version`, startup line, Settings row, title | DONE V | `main.dart` passes `AboutInfo.load().line` to the shell (About row); the dist app printed `d.idle window 0.1.8 (ae91bc222)` (ui-window-run section 1). Settings row seen in the window shots |
| 9 | Version is the release version in `pubspec.yaml` (`0.1.8+1`) | PARTLY V | File says 0.1.8+1. Who bumps it per release is U (release process) |
| 10 | Bundle id and copyright not `com.example` | DONE V | `com.didle.ui`, owner decision 2026-12-13; `ui/macos/Runner/Configs/AppInfo.xcconfig`, `project.pbxproj` |
| 11 | Release app builds, is stamped, signed inside-out ad hoc, verifies | DONE V (ad hoc) | `ui/tools/mac.sh app` run on the lab Mac: `codesign --verify --strict --deep` valid, app starts (ui-window-run section 1; fix: `env -u CI` around macsign). Rebuild from the final main U |
| 12 | .dmg for a stand-alone test | DONE V | `mac.sh dmg`; current path, size and sha256 in docs/ui-test-howto.md (uitestkit3). Gatekeeper behaviour of the ad hoc app on a clean Mac U |
| 13 | Developer ID signing and notarization | OPEN, owner step | docs/ui-build.md "What the owner runs to notarise". Nobody has notarized a bundle with the app inside (U). Hardened-runtime entitlements for the engine U |
| 14 | Signed-update extractor admits the app's symlinks and ships BEFORE the first release carrying didle-ui.app | PARTLY | Extractor code (task-69110) is in tag `didle-v0.1.8` and not in v0.1.7 or older (V: `git tag --contains 267807b89`). Whether v0.1.8 is a published release, and that the first release with the app is after it, is U (coordinator) |
| 15 | Gates on the release build: idle and unfocused CPU <= 10 % without live video, <= 25 % while the live video plays (owner 2026-12-13, ADR 0043 proposed), RSS <= 250 MB | DONE V on fixture data for the no-video gate; the video number is U until `ui/tools/gates.sh` has a video scenario (measured 38 % focused and 50 % unfocused before agent/uivideocpu) | `ui/tools/gates.sh` PASS, nine sections, CPU 0.10 to 0.70 %, RSS 131.5 to 144.0 MB (ui-window-run section 3, on ae91bc222, before uivault/uipolish). Re-run on the RC tree U; a real game picture decoding in the window U (row 20) |
| 16 | Licence inventory and THIRD_PARTY rows | PARTLY | Flutter, engine, Dart and the pub packages had rows already; this card adds the font, the shipped-package list and the dev-only line (THIRD_PARTY.md). The legal reading is OPEN, owner (row marked `OWNER: legal reading`). The font's licence text is not yet in the app bundle (see blocker 5) |
| 17 | Fallback when the window is missing or fails | DONE as code V | Browser opens when no app, `DIDLE_NO_UI`, or start error (ui-go-side.md). A real failure of a real app start U |
| 18 | Static gate green | PARTLY | Last Mac `mac.sh check`: analyze clean, tests +303 ~1 -4: four `shell_golden_test` cases failed on the Mac and `feed_gold_test.dart` was unformatted (ui-real-bot, at 89c21c65e). uiwindow later ran `check` green on 308 tests. State on b36379383 U: run `ui/tools/mac.sh check` |
| 19 | Vault: item art, tab grid, actions, mouse | PARTLY | Grid, art, footprints, missing-art look, keyboard: docs/ui-vault.md; actions Sell/Equip/Identify enable state seen (marionette). uiqafix fixed click selection (V by commit e92f5c082, not re-seen in a window). Success paths of Sell, Equip, Identify, Repair, Order, quest Start are U (fixture gaps); art against a real bot with a game install U. The attach-mode bot answered 404 for `/api/vault` and `/api/characters` (ui-real-bot finding 1, cause not investigated) |
| 20 | Live video | PARTLY | Wire: a real bot stream measured at 25.01 fps, 0 gaps over 80 ms, Python on the worker host and Dart on the Mac (ui-real-bot). Decode and render of a real game picture in the Flutter window: owner-confirmed on the Neo 2026-12-16 in the 0.1.10 UI (updated and clean install), informal, no capture, not a measured run |
| 21 | Marionette QA pass | DONE V (found, then fixed) | ui-qa-marionette: 27 pass, 13 fail (P1 1, P2 4, P3 8), 9 not tested; the P1 and most P2/P3 were addressed by uiqafix and uipolish (merged). Not re-run after the fixes (U). Marionette is a debug-only entrypoint (`lib/main_marionette.dart`), not in the release |
| 22 | Real bot, data sections and actions | PARTLY | Live bot on i4: all routes the app reads answered real data, pause/resume 200, SSE events (ui-real-bot, V by curl). The window against that bot was never run (console locked then): U. Fullscreen and keyboard in a real window U (ui-window-run section 4) |

## Design principle: game look

Owner decision 2026-12-16, relayed by the coordinator (the owner's words, quoted): "the hero panel should display very similar to how it displays in game"; "for most displays with an in-game counterpart" that look is the default; deviate only where our function needs it. The decision itself is recorded in docs/decisions.md by the coordinator, not by this card.

Art rule (owner 2026-12-16): art and textures extractable from the game files MAY be used, but NEVER shipped in the repo. The app reads them at runtime from the user's own local game data into a local cache. No extracted art in the repo, in test fixtures or in goldens.

Coordinator reading, NOT the owner's words (the owner has not said this): the same rule holds for release downloads, so nothing extracted is in them either; the app shows placeholders when the game data is missing; the extractor is code only.

Surfaces with an in-game counterpart, and the card that follows each (slug, card id). "No card yet" means the board has none today.

| Surface | Card that follows it |
|---|---|
| Hero / character screen | uiherofit (TASK-74623, fit at 800 px); art source: uiartsrc (TASK-74633, spike) |
| Inventory and stash (paper doll, grid) | uiart (TASK-74378) and uivault (TASK-74398) cover Vault item art; the in-game inventory and stash look itself: no card yet |
| Skills | uiskills (TASK-74649, real skills); game tab names: uiskilltabs (TASK-74660), with skilltabnames (TASK-74658) and skilltabapi (TASK-74659) |
| Belt | no card yet |
| Merc | uimercwords (TASK-74639) and mercfieldsui (TASK-74645) for the Hero merc lines; the in-game merc screen look: no card yet |
| Quest log | uiquests (TASK-71918, read-only Quests section; not styled after the game) |
| Waypoints | no card yet |
| Automap | no card yet |
| Life and mana orbs | no card yet |

Related cards that touch the same surfaces: uichars (TASK-74626, characters), uibuilds (TASK-74630, build view), uiwords (TASK-74627, wording). Where a row says "no card yet", the coordinator files one; this card does not.

## 2. Wiring status of the hooks of the first draft

All five hooks of the first draft are wired on main (V: grep of `ui/lib`): `LinkBanner` calls `adviceFor` (`app.dart:450`), `Session.errorKind` exists (`session.dart:53`), the About row takes `AboutInfo.load().line` (`main.dart:62`), the Live card uses the same advice (`live.dart:123`). The title bar version and a first-run full-page state were not checked (U).

## 3. macOS build and signing story and signing story (consistent with docs/ui-build.md and the release scripts)

1. `ui/tools/mac.sh locked` (exit 3 on a locked console: stop and report), then `ui/tools/mac.sh sync`, `UI_MAC_DIR=<private dir> ui/tools/mac.sh app` (or `dmg`): release build, `macsign.sh --stamp-ui` (BUILD file, commit and date from git), `--adhoc-test --app` inside-out sign and verify, result in `$R/dist/d.idle-ui.app` (and `.dmg`); `mac.sh pull-dist FILE DEST` copies it back.
2. Release path: the app travels inside `d.idle.app` as `bin/didle-ui.app` (`tools/macapp.sh --ui-app` or `--build-ui`, `cmd/didlepack --ui-dir`), signed with the rest; the owner notarizes. This card does not change those files.
3. A stand-alone .dmg is for testing only until B6. Gatekeeper behaviour of the ad hoc app on a clean Mac is U.
4. Hardened-runtime entitlements for the Flutter engine: `ui/macos/Runner/Release.entitlements` is `app-sandbox=false` only; whether the engine needs JIT or library-validation exceptions under hardened runtime is U (release/macos/entitlements.plist notes it).

## 4. RC blockers left, in order

1. Real game video in the window (rows 20, 22): run the app against a live bot with `--watch-video` and measure decode and frames shown per second, CPU with video running (the gate numbers are fixture-only). Also the Vault with art and the Characters section against an attach-mode bot (404 finding). Needs the lab Mac console unlocked and a live instance; checklist: docs/ui-test-howto.md and `ui/tools/realbot2.sh`.
2. Developer ID signing and notarization (row 13): owner step, with the extractor-safe layout of `bin/didle-ui.app` inside `d.idle.app`; then the hardened-runtime entitlement question (U).
3. Release ordering (row 14): confirm `didle-v0.1.8` (extractor) is published and that the first release carrying `didle-ui.app` comes after it (coordinator).
4. Licence reading (row 16): the OWNER legal-reading line in THIRD_PARTY.md, including the open items in ui/DEPENDENCIES.md section 5 (combined work under GPL-3.0-or-later, the CC BY-SA hangul file in `characters`, trademark).
5. Ship the Plex OFL text: `pubspec.yaml` lists the three font files and `assets/tokens.json` only; `ui/assets/fonts/OFL-IBMPlexSans.txt` is not a declared asset and no `LicenseRegistry.addLicense` call exists (V: grep of `ui/lib` and `pubspec.yaml`), so the licence text does not reach the bundle (OFL condition 2). Not in this card's files: ui/ code or pubspec owner to add it, then check the About or NOTICES view shows it.
6. Re-run `ui/tools/mac.sh check` and `gates.sh` and rebuild the dmg from the final main (rows 11, 15, 18); the four shell golden failures on the Mac need a verdict.
7. Bump the version in `pubspec.yaml` per release (row 9).
