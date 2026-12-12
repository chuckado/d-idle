# Building and measuring ui/ (the Flutter window)

> status: current (card uisdk, TASK-69108, first slice). Plan: [flutter-app-week-one-plan](research/flutter-app-week-one-plan-2026-12-11.md). Tags: V = run on the lab Mac this session.

`ui/` is the Flutter project `didle_ui` (own `pubspec.yaml` and `pubspec.lock`, no `.go` files, outside the Go module). It is a read-only client of the bot's local watch API. GUI work runs only on the lab Mac mini, never on the worker host, a desktop or a laptop.

## What the first slice does (V)
- `lib/data/client.dart`: `/api/config`, `/api/hero`, `/api/glance`, `/api/uptime`, SSE `/api/events` (`change`). `checkContract` accepts a server of the same major whose `contractMin` is at most the client's 1.2; anything else shows "Update needed" and no data.
- `lib/state/live_model.dart`: check contract, load, re-fetch 150 ms after each `change`, reconnect after 2 s, a quiet stream is re-read every 30 s.
- `lib/panels/hero_panel.dart`: hero status panel, placeholder art only (a class letter on a disc). No animation: an idle window draws no frames.
- `assets/tokens.json`: colours, spacing, radii, type sizes, motion durations as data; an unknown token is an error.
- Env: `D2_API` (default the watch port), `D2_TOKEN` (never argv), `SHOT_OUT` (write one PNG of the window with the app's own render tree, then exit).

## Commands (V, from the repo root)
- `ui/tools/mac.sh sync | check | build | fake-start | shot NAME.png | pull-shot NAME DEST | measure | fake-stop` (needs `~/.config/d2lab/labmac.env`; the shared SDK is the one the spike installed under the Mac's `maclab/flutterspike/flutter`, pinned in `ui/.flutter-version`).
- `check` = `flutter pub get --enforce-lockfile && dart format --set-exit-if-changed . && flutter analyze && flutter test`.
- Fake data source: the repo's fixture viewer `go run ./tools/uishots serve` (cross-built `GOOS=darwin GOARCH=arm64` into the Mac's `maclab/flutterslice1/bin/uishots`), behind `ui/tools/ssproxy.py` which adds the `change` event stream. Never a live game.
- Golden: `ui/test/goldens/<os>/hero_panel.png`, per OS (test font is Ahem, so it pins layout and colours, not glyphs). Regenerate with `flutter test --update-goldens test/hero_panel_golden_test.dart`.
- The tooling drives the Mac through `ssh` and `rsync` directly: `tools/labmac.sh` has no `ui` kind (kinds: run, bossarena, staged), so a `ui` kind in the ops repo is still to be requested.

## Gates (owner 2026-12-11)
Idle and unfocused CPU at most 10 percent, RSS at most 250 MB, release build, `ui/tools/measure.py` (exit 1 on a breach). Foreground active use is measured, never a gate. Numbers of the last run: see the card result.

## Shipping didle-ui.app in the bundle (card uisign, TASK-69118)
Optional and OFF by default: nothing below runs unless asked, `tools/macapp.sh` without `--ui-app`/`--build-ui` prints the same plan as before (V: diff of `--dry-run` output against main, only the checkout path differs), and no Go file of the bot changed (`go run ./cmd/effcfg --app --check` prints bfaf8094fdc6 before and after, V). The browser dashboard stays the default window.

Layout (decision, U until the owner agrees): `bin/didle-ui.app`. It sits under `bin/` because `bin` is already in every installed launcher's update allow-list and swap; a new top-level name would need an extractor change. The update extractor must be the card-3 one (darwin admits in-bundle symlinks) before any release carries this.

Pipeline on the lab Mac (ad hoc only, V on 2026-12-11; no real identity, key or notarisation credential was used):
1. `cd ui && flutter build macos --release` (or `ui/tools/mac.sh build`).
2. `tools/macsign.sh --stamp-ui [--version V] [--commit C] [--date D] didle-ui.app` writes `Contents/Resources/BUILD`: `version=`, `commit=` (`-dirty` when the tree is), `date=` (commit date, so the file is reproducible) and `stamp=sha256:...` over every file, mode and link of the app WITHOUT `_CodeSignature` and BUILD: a UI-only change at an equal VERSION changes it, re-signing does not (Go test `TestUIStamp`, runs the script with fakes). Stamp BEFORE signing: the Flutter output verifies, but any added file breaks its seal (`docs/research/flutter-codesign-recipe-2026-12-10.md`).
3. `tools/macsign.sh --adhoc-test --app didle-ui.app` signs inside-out: loose dylibs, then `*.xpc`/`*.appex`, then each `*.framework` as a bundle (`App.framework`, `FlutterMacOS.framework`), then the app, then `codesign --verify --strict --deep`. Never `--deep` when signing. `--verify-app` is the verify alone. Without `--adhoc-test` the same code signs with `MACSIGN_IDENTITY` (hardened runtime, timestamp); that path is U here.
4. Either `cmd/didlepack --os darwin --ui-dir didle-ui.app ...` (copies the app with its symlinks to `bin/didle-ui.app`; `--tar` keeps them as tar symlink entries, checked with `didleupdate.SafeLinkTarget` and confined to the app; zip and every other symlink still refuse), or `tools/macapp.sh --ui-app didle-ui.app` / `--build-ui` (stamps, copies into the app's bundle copy as `bin/didle-ui.app`, the bundle `BUILD` then covers it, the app is signed with the rest).

Mac result (V, lab Mac mini M4, scratch dir removed afterwards): the Flutter release app (18.8 MB) stamped and signed ad hoc verifies; `go test -c` darwin build of `TestUIAppRoundTripCodesign` (`D2_UI_APP=<app> ./didlepack.test -test.run TestUIAppRoundTripCodesign`) packed it with didlepack, extracted it with `didleupdate.ExtractTarGz` (links admitted) and `codesign --verify --strict --deep` on the extracted `bin/didle-ui.app` exited 0; appending a line to the extracted `BUILD` made the same verify fail (tamper control). `macapp.sh --adhoc-test --ui-app` produced a `d.idle.app` whose outer and embedded app both verify; a one-file change of the UI app at VERSION 0.1.0 gave a different bundle BUILD.

NOT verified: notarisation, Gatekeeper on a quarantined or clean machine, launching the extracted app, the update drill on the owner's Neo (the owner's drill is separate), a real Developer ID identity, universal (Intel) builds, the release workflow carrying the app (no workflow was changed).

## What the owner runs to notarise (never done by an agent)
With the Developer ID identity and notary keychain profile on a Mac:
1. `ui/tools/mac.sh build` or `cd ui && flutter build macos --release`; `tools/macsign.sh --stamp-ui ui/build/macos/Build/Products/Release/didle_ui.app`.
2. `MACSIGN_IDENTITY="Developer ID Application: ..." tools/macsign.sh --app didle_ui.app` (or let `MACSIGN_IDENTITY=... MACSIGN_NOTARY_PROFILE=... tools/macapp.sh --ui-app didle_ui.app --notarize --dmg BUNDLE_DIR` sign and notarise the whole `d.idle.app`).
3. For a stand-alone app: `ditto -c -k --keepParent didle_ui.app ui.zip`, `xcrun notarytool submit ui.zip --keychain-profile P --wait`, `xcrun stapler staple didle_ui.app`, `xcrun stapler validate didle_ui.app`, `spctl -a -vvv -t exec didle_ui.app`; pack the stapled app with `didlepack --ui-dir` afterwards so the ticket travels inside the archive.
