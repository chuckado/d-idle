# d.idle window (ui/): first release candidate, definition of done

> status: draft, 2026-12-13 (card uirc). Tags: V = read or run this session (source named), S = secondary, U = unverified. An RC is "done" when every row of section 1 is V or has an owner-accepted U. Written by an AI agent; the owner decides.

Sources read: ADR 0038, docs/ui-build.md, ui/DEPENDENCIES.md, docs/research/flutter-app-week-one-plan-2026-12-11.md, ui/tools/README.md, tools/macapp.sh and tools/macsign.sh headers.

## 1. Checklist

| # | Requirement | State |
|---|---|---|
| 1 | Default address is the watch API of `d2bot --watch`, `http://127.0.0.1:8891`, not the d2watch dashboard (8890) | DONE (V: `ui/lib/data/token.dart` `defaultAddr`, fixed by b53cb5860 before this card; test `wire_test.dart` "the default address is the watch API"; the brief's bug was already gone on main) |
| 2 | Token never in argv, URL or disk by the UI; prints `***`; read again after a 401 | DONE (V: tokens.dart `Secret`, `wire_test` "the token travels in the header only") |
| 3 | Token reachable from a Finder launch (no environment): file fallback `DIDLE_UI_TOKEN_FILE`, default `~/Library/Application Support/d.idle/ui-token`, first line, re-read on every call | DONE in the UI (V: `ui/test/rc_test.dart`, 259 tests pass on the lab Mac). The bot side that WRITES this file does not exist (U): BLOCKER B1 |
| 4 | The launcher passes address and token to `bin/didle-ui.app` | NOT DONE (V: no Go code starts didle-ui; `grep DIDLE_UI cmd internal` has no hit). BLOCKER B2 (Go, not my files) |
| 5 | First-run and connection-failed screen with concrete steps | PARTLY: texts and logic in `ui/lib/data/connection.dart` `adviceFor` (V: tests); the screen that shows them is NOT wired, see section 2. BLOCKER B3 |
| 6 | 401 shown as "token refused", not "Bot not reachable" | NOT DONE: `Session.link` has only connecting/ok/offline/contractMismatch (V: session.dart:13) and `LinkBanner` prints "Bot not reachable" for all failures. Needs the hook in section 2. BLOCKER B3 |
| 7 | Reconnect with backoff, contract check on every hello | DONE (V: wire_test, sse_test) |
| 8 | Version/about: BUILD file read from the bundle; `--version` flag; startup stderr line | DONE in code (V: rc_test parse; `AboutInfo.load` in main.dart). An about dialog/Settings row is NOT wired: hook in section 2. Real-bundle read U until B5 is run |
| 9 | Version is the release version: `pubspec.yaml` `0.1.8+1` | DONE (V: file); the version bump per release stays a release-process step (U who edits it) |
| 10 | Bundle identifier and copyright are not `com.example` | DONE as `com.didle.ui`, DECIDED by the owner 2026-12-13 (final; V: `ui/macos/Runner/Configs/AppInfo.xcconfig` and `project.pbxproj` carry it, `ui/tools/mac.sh` sets no id) |
| 11 | Release app builds, is stamped, signed inside-out ad hoc, verifies | Script ready: `ui/tools/mac.sh app` (V: bash -n; not run, console locked, BLOCKER B5). Earlier ad hoc proof of the same pipeline: docs/ui-build.md (V by that card) |
| 12 | .dmg of the app for a stand-alone test | Script ready: `ui/tools/mac.sh dmg` (hdiutil UDZO, prints sha256). Not run (B5) |
| 13 | Developer ID signing and notarization | OWNER STEP, never an agent: docs/ui-build.md "What the owner runs to notarise". BLOCKER B6 (U: nobody has notarized a real bundle with the app inside) |
| 14 | Signed-update extractor admits the app's symlinks and shipped in a release BEFORE the first release carrying didle-ui.app | Code merged (V: ADR 0038 item 7). Release ordering is U: BLOCKER B7 (coordinator) |
| 15 | Gates on the release build: idle and unfocused CPU <= 10 %, RSS <= 250 MB per section | Last numbers S (ADR 0038), fixture data only; re-run `ui/tools/gates.sh` on the RC build; real game feed U. Needs unlocked console (B5) |
| 16 | Licence inventory: THIRD_PARTY.md rows for Flutter, Dart, engine and 24 pub packages | `ui/DEPENDENCIES.md` is the inventory (V by its card); THIRD_PARTY.md rows and the legal reading are OPEN (ADR 0038 item 8). BLOCKER B8 (owner/coordinator) |
| 17 | Fallback when the window is missing or fails | Web dashboard stays (ADR 0038 item 2). Launcher fallback logic U (B2) |
| 18 | Static gate green | `flutter analyze` clean, 259 tests pass (V, lab Mac, this card). `dart format --set-exit-if-changed` FAILS on main for `ui/test/feed_gold_test.dart` (V, not my file): BLOCKER B9 |

## 2. Hook points for files I do not own (app.dart, shell.dart, panels)

- `LinkBanner` (app.dart): for `LinkState.offline` call `adviceFor(kind, addr: services.addr, tokenSet: !token().isEmpty)` from `data/connection.dart` and show `title` plus `steps`; today it prints one fixed line.
- `Session` (data/session.dart, not mine) must keep the last `ApiErrorKind` (add `ApiErrorKind? errorKind`, set from the `ApiError` it already catches) so 401 and 403 reach `adviceFor`; add a Retry action that re-runs the config check now (the token source is re-read each call).
- First run: token empty and `!isLoopbackAddr(addr)`, or the first config check fails with `unauthorized`: show the advice as a full-page state instead of empty panels.
- Settings (panels/settings): add one row `AboutInfo.load().line` and the stamp (read-only text).
- Window title: `AboutInfo.load().version`.

## 3. macOS build and signing story (consistent with docs/ui-build.md and the release scripts)

1. `ui/tools/mac.sh locked` (exit 3 on a locked console: stop and report), then `ui/tools/mac.sh sync`, `UI_MAC_DIR=<private dir> ui/tools/mac.sh app` (or `dmg`): release build, `macsign.sh --stamp-ui` (BUILD file, commit and date from git), `--adhoc-test --app` inside-out sign and verify, result in `$R/dist/d.idle-ui.app` (and `.dmg`); `mac.sh pull-dist FILE DEST` copies it back.
2. Release path: the app travels inside `d.idle.app` as `bin/didle-ui.app` (`tools/macapp.sh --ui-app` or `--build-ui`, `cmd/didlepack --ui-dir`), signed with the rest; the owner notarizes. This card does not change those files.
3. A stand-alone .dmg is for testing only until B6. Gatekeeper behaviour of the ad hoc app on a clean Mac is U.
4. Hardened-runtime entitlements for the Flutter engine: `ui/macos/Runner/Release.entitlements` is `app-sandbox=false` only; whether the engine needs JIT or library-validation exceptions under hardened runtime is U (release/macos/entitlements.plist notes it).

## 4. RC blockers left

B1 token file writer in the bot (or the launcher exports `DIDLE_UI_ADDR`/`DIDLE_UI_TOKEN`); B2 launcher starts didle-ui with them; B3 shell wiring of section 2; B5 run `mac.sh dmg` and the gates with an unlocked console; B6 notarization (owner); B7 release ordering of the extractor; B8 THIRD_PARTY.md and legal reading; B9 format failure of feed_gold_test.dart; B10 closed: the owner decided the bundle id `com.didle.ui` on 2026-12-13 (row 10).
