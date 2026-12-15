# Packaging the Flutter UI into the 0.1.10 downloads: plan (2026-12-14)

> status: research, docs only (card ui110plan, TASK-74511). Consumes [ui-all-platforms-scope-2026-12-14.md](ui-all-platforms-scope-2026-12-14.md), [windows-libmpv-licence-2026-12-14.md](windows-libmpv-licence-2026-12-14.md), [ui-build.md](../ui-build.md), [ui-linux-build.md](../ui-linux-build.md), [ui-rc.md](../ui-rc.md). Classic 1.14d bot; the UI is `ui/`, package `didle_ui`, bundle id `com.didle.ui`. Tags: VERIFIED (how) or UNVERIFIED. Nothing was built or run in this card; it is a read of main at 8fd42a02a.

Owner decision 2026-12-14: the Flutter window ships INSIDE the 0.1.10 release downloads. Owner decisions taken as given: Linux uses system libmpv and GTK3; a pinned LGPL ffmpeg for H.264 on Linux and Windows hosts; Mac already has `release/macos/ffmpeg.manifest`; the folder is `bin/didle-ui/` and the executable is named `didle-ui`; Windows unsigned and may follow.

## 1. Where main stands (what the plan starts from)

| Item | State | Tag |
|---|---|---|
| 0.1.9 downloads carry no Flutter app | the workflow has no `flutter` line (job list: `mac`, `mac-sign`, `build`, `sign`, `draft`); `release/` has no UI pin | VERIFIED (read `.github/workflows/didle-release.yml`, grep) |
| Mac: scripts exist, workflow does not use them | `tools/macapp.sh --ui-app APP \| --build-ui` copies the app to `bin/didle-ui.app` of the d.idle.app copy; `tools/macsign.sh` signs a `*.app` found in a bundle dir inside-out; `cmd/didlepack --ui-dir didle-ui.app` (darwin only) puts it in the tar with its symlinks | VERIFIED (read `macapp.sh` lines 10-12, 122-137; `macsign.sh` header; `cmd/didlepack/ui.go`) |
| Mac workflow shape | `mac` builds Go and packs `didle-<v>-darwin-arm64.tar.gz` with `didlepack`; `mac-sign` unpacks it, runs `macsign.sh --notarize --tar`, then `macapp.sh --notarize --dmg` on the SAME unpacked folder (no `--ui-app`, no `--ffmpeg`) | VERIFIED (read lines 122-155, 228-257) |
| Consequence | the app must be in the tar BEFORE `mac-sign` (the updater ships the tar.gz, the dmg is built from it). So the app enters at the `mac` job (`didlepack --ui-dir`), not at `macapp.sh --ui-app`; `macsign` then signs it with the Developer ID | VERIFIED by reading; the combined run is UNVERIFIED |
| Linux/Windows: nothing | `didlepack --ui-dir` errors for `--os` other than darwin; `release/linux` and `release/windows` do not exist | VERIFIED (`ui.go` line 21 error text; `ls release`) |
| Launcher knows the final layout | `uiAppPath`: darwin `bin/didle-ui.app`, windows `bin/didle-ui/didle-ui.exe`, linux `bin/didle-ui/didle-ui`; a plain file there is ignored; Linux runs `CheckLibs` (GTK, libmpv hints in `libcheck.go`) and falls back to the browser when a lib is missing | VERIFIED (read `cmd/didlebundle/uiapp.go`, `libcheck.go` lines 35-38). Scope doc card 1 is therefore done; it still describes the old `didle_ui` name |
| Linux runner exists | `ui/linux/` and `media_kit_libs_linux: 1.2.1` are on main; built 24 MB bundle in 42 s, ran under `tools/guirun.sh`, nine sections rendered | VERIFIED (`ls ui/linux`, `ui/pubspec.yaml`; result text in `ui-linux-build.md`, which I did not re-run) |
| Linux runner still has the old names | `BINARY_NAME "didle_ui"`, `APPLICATION_ID "com.didle.didle_ui"` | VERIFIED (`grep ui/linux/CMakeLists.txt`) |
| Linux crash | `volume_controller` (media_kit_video dependency) aborts the app at start when ALSA has no `default` mixer; only a test workaround exists | VERIFIED as recorded in `ui-linux-build.md` (not re-run) |
| Windows | no `ui/windows`, no machine named | VERIFIED (`ls ui`; scope doc) |
| ffmpeg pins | Mac manifest is a placeholder (`url=https://REPLACE.example/...`, `sha256=REPLACE_...`); none for Linux/Windows; `internal/watch/h264/detect.go` knows VideoToolbox, VAAPI, libx264 only | VERIFIED (read `release/macos/ffmpeg.manifest`; detect.go from the wimpv doc, not re-read) |
| How the app finds the bot | the launcher passes `DIDLE_UI_ADDR` and `DIDLE_UI_TOKEN_FILE` (a path), also writes a per-user `ui-token` and `ui-addr` and removes them on clean exit; the app reads env first, then those files | VERIFIED (read `uiapp.go`, `uiaddr.go` lines 51-69, `ui/lib/data/token.dart` constants) |
| Default behaviour of the launcher | it opens the window whenever the app exists; `DIDLE_NO_UI` set is the only opt-out; there is no opt-in switch | VERIFIED (`openUI` code: `if tokenFile == "" \|\| d.Getenv("DIDLE_NO_UI") != "" ...`) |
| Gap: a started-then-dying UI | `c.Start()` returns on fork, so a window that dies in 200 ms (missing GL, the ALSA abort) is "success" and no browser opens. Linux also has no graphical-session check in `openUI` (`graphicalSession` exists in `tray_linux.go`) | VERIFIED by reading; behaviour not run |
| Release flow | tag `didle-vX.Y.Z`; workflow builds, owner's `app-release` environment signs the manifest, `draft` makes a DRAFT prerelease; gates in `release/gates.json`; 0.1.9 notes say "Flutter Mac app still new; nobody has checked a real download of it end to end" | VERIFIED (read workflow, `release/release.json`, `docs/releases/0.1.9.md`) |

## 2. Per platform: where the UI is built

Flutter cannot cross-build, so each OS needs its own host. Two options.

**Option A, build in the protected workflow** (new jobs, owner edits `.github/workflows`):
- `ui-mac` (macos-15) and `ui-linux` (container `debian:13`, the ABI baseline of the bot bundle, VERIFIED workflow comment lines 428-433). Each: pin the SDK, `flutter pub get --enforce-lockfile`, `flutter build ... --release`, upload the app as an artifact; the `mac` and `build` jobs download it and pass `--ui-dir`.
- SDK pin: clone `flutter/flutter` at tag 3.50.3 (`ui/.flutter-version`), then `git rev-parse HEAD` must equal a SHA recorded in `release/ui-pins.json` (new file); refuse a dirty checkout, exactly as `ui/tools/mac.sh` does ("SDK git checkout has local changes", VERIFIED in `ui-build.md`). `subosito/flutter-action` is a third-party action and would need a SHA pin; a plain `git clone` plus SHA check needs no new action (my preference; U that the 1.5 GB clone costs under 5 minutes on a runner).
- Pub packages: run `ui/tools/verify_pubcache.py verify` against a wiped `PUB_CACHE` as the lab Mac does (VERIFIED that the script exists and has a unit test; that it runs unchanged on a Linux runner is U).
- Mac extras: `pod --version || brew install cocoapods` before the build (text already written in `ui-build.md`, VERIFIED); the lab Mac needed pinned gems, hosted runners "normally have it" (S, U).
- Signing and notarisation: unchanged path. The app goes in the tar from `mac`; `mac-sign` re-signs everything inside-out with the Developer ID and notarises the tar content and the dmg (`macsign.sh` handles a `*.app` in the bundle, VERIFIED header). The notarised dmg includes it for free because it is built from the same folder. Linux has no signing; integrity is the signed MANIFEST (VERIFIED, scope doc and workflow).
- Verification in the manifest: `didlemanifest` hashes the whole archive, so the app is covered by the existing signed manifest and SHA256SUMS with no manifest change (VERIFIED by reading that the UI sits inside existing archives; scope doc section 6). Add one provenance line per UI build to the archive's `SOURCE.txt` or `BUILD` (Flutter SHA, `pubspec.lock` sha256, `pubcache-manifest.json` sha256): small `didlepack` change, U.

**Option B, build on the lab and feed in a pre-built artifact**:
- Mac on the lab Mac mini (`ui/tools/mac.sh app`, VERIFIED to work with a clean verified pub cache, 31 s), Linux on the worker host in a `debian:13` container (`tools/container-build.sh` exists, U whether it fits; the Linux build so far was on the host's own toolchain, glibc not checked against 2.41).
- It must reach the workflow somehow: an owner uploads the artifact (a GitHub release asset or workflow artifact) and a committed pin file (`release/ui-pins.json`: URL, sha256) names it; the workflow downloads and checks the hash before `didlepack --ui-dir`. The workflow still needs a download step, so B does NOT avoid the owner's workflow edit.
- Mac signing: the lab build is ad hoc; `mac-sign` strips and replaces it with the Developer ID (U that `macsign.sh` re-signs an already ad hoc signed app with `--force`; the doc says it signs inside-out, not what it does with an existing signature). The `BUILD` stamp is computed without `_CodeSignature`, so re-signing is stamp-neutral (VERIFIED, `ui-build.md`).
- Weakness: the binary is not rebuilt from the tag in CI, so the release is no longer "built from this commit" (the `sign` job checks the tag still points at the built commit, VERIFIED line 620-625); a pre-built UI breaks that story unless the pin records the commit it was built from.

## 3. Native libraries and licences (Mac and Linux)

- Mac: `media_kit_libs_macos_video` 1.1.4 ships 23 frameworks (libmpv with FFmpeg, LGPL; configure line checked with `strings`, VERIFIED per `ui-build.md` / `DEPENDENCIES.md` 2c as cited by the scope doc, not re-run). Real Developer ID launch with library validation is UNVERIFIED (the ad hoc case fails dyld; `ui-build.md` has a one-key fallback). Licence texts and source pointers for those frameworks in the shipped bundle: OPEN, owner's legal read (`ui-rc.md` row 16 and blocker 4; the Plex OFL text is also not yet reaching the bundle, blocker 5).
- Linux: the app does not ship libmpv (media_kit README, S from the scope doc; fetched there 2026-12-14). Runtime needs `libgtk-3.so.0` and `libmpv.so.2` from the distro; `libcheck.go` already names them and the launcher falls back to the browser when absent (VERIFIED, code read). No LGPL source offer for libmpv (we do not redistribute it); the NOTICE only names the dependency. The Flutter engine and the three Flutter-side `.so` files in the bundle fall under the existing Flutter rows of THIRD_PARTY.md (U that those rows cover Linux).
- Linux glibc: the UI bundle must be built in `debian:13` and pass the existing ABI check extended to `bin/didle-ui/**/*.so` (the check loops over every shipped `.so`, VERIFIED comment lines 428-433; its extension to the UI path is U).
- ffmpeg for the bot's H.264 stream (separate process, so only that binary's licence matters, VERIFIED `release/macos/ffmpeg.manifest` comment and `docs/ffmpeg-packaging.md` via the wimpv doc): Mac needs the manifest filled (arm64 LGPL, VideoToolbox, no libx264). Linux and Windows need a pinned BtbN `lgpl` build (candidate, strings-checked, VERIFIED in the wimpv doc; the encoders actually working is U because the binary was never run) PLUS a Go change: `detect.go` does not know libopenh264, NVENC, QSV or AMF, and the LGPL build has no libx264, so on Linux only VAAPI would work today. This is the owner's decision-2 item and it is NOT needed for a window: without ffmpeg the live panel falls back to MJPEG, VERIFIED on the Mac only (`h264-app-2026-12-13.md` as cited by the scope doc).
- Windows (for the later wave): libmpv from `media_kit_libs_windows_video` 1.0.11 is LGPL-flavoured (VERIFIED in the wimpv doc by `strings`); SHA-256 pin plus a flag check in CI; ANGLE contains a Microsoft `d3dcompiler_47.dll` whose redistribution terms are the owner's read (U).

## 4. Launcher: what 0.1.10 needs

Today (VERIFIED above) the launcher already finds the window, passes the address and token path, publishes `ui-token`/`ui-addr`, and falls back to the browser when the app is missing, a lib is missing (Linux) or `Start` fails. For an rc whose downloads contain the app, the smallest safe additions (card L1, Go, `cmd/didlebundle`, size S):
1. Linux: no UI attempt without `DISPLAY` or `WAYLAND_DISPLAY` (reuse `graphicalSession`), so a server install still opens nothing or the browser as before.
2. Liveness: after `Start`, wait about 3 s (fake clock in the test); if the child exited, log one line and open the browser. This covers the ALSA abort and a missing GL context. Mac `open -a` returns at once, so there it can only check that the `open` call succeeded (U how to see a crash; leave Mac as is).
3. A knob `DIDLE_UI=app|browser|auto` (or the existing `DIDLE_NO_UI`): recommended default for the rc is `auto` (window when present) because the point of the release is to put the window in front of testers; the browser stays one env var or setting away. If the owner wants the rc to open the browser first, the single-line alternative is to default to `browser` and tell testers to set `DIDLE_UI=app` (U which they prefer; this is an owner choice, flagged in section 9).
4. Exe name: set `BINARY_NAME "didle-ui"` in `ui/linux/CMakeLists.txt` (Flutter's Linux template builds the executable from `BINARY_NAME`; hyphens are fine in a CMake target, U until built) and `APPLICATION_ID "com.didle.ui"`. That avoids a rename step in CI; the alternative is `mv didle_ui didle-ui` in the staging step (VERIFIED trivial, but then the GTK application id and window class differ from the file name). Mac keeps `didle_ui.app` renamed by `ditto ... didle-ui.app` as `macapp.sh` does today (VERIFIED, line 129-136).
5. Linux crash fix (decision, not code): either set a harmless `ALSA_CONFIG_PATH` for the child in the launcher (a bundled file with `ctl.!default { type hw card 1 }` is the tested workaround, but it hides a real mixer on a normal desktop, U), or drop `volume_controller` through a pubspec override with a stub (touches `ui/pubspec.yaml`, U that nothing in `media_kit_video` needs it), or patch the plugin constructor in the Linux runner (a small C++ catch). Recommend the liveness fallback (item 2) PLUS the stub override tried first; whichever lands, the drill in section 6 must reproduce the failure and the fix on a box with no sound server.

How the app finds the bot, per OS (VERIFIED, `uiapp.go` read): Mac token default `~/Library/Application Support/d.idle/ui-token` is built into the app; Linux `$XDG_CONFIG_HOME/d.idle/ui-token` or `~/.config/d.idle/ui-token` and Windows `%APPDATA%\d.idle\ui-token` are launcher choices that work only because the launcher also sets `DIDLE_UI_TOKEN_FILE` (an app started by double-click on Linux or Windows would not find the token: U, acceptable because the app is started by the launcher, and a Linux desktop entry for the app is out of scope). The Mac `open -a` path sets the two variables with `--env` (needs macOS 10.15, S from the man page).

## 5. Folder layout, rename and update implications

- Layout: `bin/didle-ui/` holds `didle-ui`, `lib/` (engine `libflutter_linux_gtk.so`, `libapp.so`, plugin `.so`) and `data/` (assets, `icudtl.dat`); on Mac `bin/didle-ui.app`. `bin` is already in every installed launcher's update allow-list, so no extractor allow-list change (VERIFIED, `uiapp.go`/`ui.go` comments; `ui-linux-build.md`).
- `didlepack` needs a Linux (tar) branch: `--ui-dir` today requires `--os darwin` and checks `Contents/Info.plist`. New rule: for linux and windows the dir is a Flutter bundle folder, copy it to `bin/didle-ui/`, refuse any symlink (the Linux bundle has none, U), keep exec bits (VERIFIED that the tar path keeps modes for `d2d`, line 154-155 of the workflow; for the UI folder U). This is scope card 3, Go, M.
- Update: the updater swaps `bin/` as part of the folder swap; the extractor already refuses unsafe links (VERIFIED in 0.1.9 notes "refuses unsafe links") and the Mac app symlinks were admitted by task-69110 (VERIFIED: in tag `didle-v0.1.8`, per `ui-rc.md` row 14). That 0.1.9 is published before the first release carrying the app is a coordinator check; installs on 0.1.8 or older cannot take a tar with app symlinks unless they have that extractor (U which rc testers are on 0.1.9).
- MANIFEST: asset names stay `didle-<v>-darwin-arm64.tar.gz`, `-linux-x86_64.tar.gz`, `-windows-x86_64.zip`; `tools/didle-release-files.sh` needs no new top-level asset (VERIFIED, scope doc). Size grows: Mac 18.8 MB without video, 44.7 MB with the 23 frameworks (VERIFIED, `ui-build.md` and the h264-app doc, cited); Linux about 24 MB (VERIFIED, `ui-linux-build.md`). `unpacked.txt` and the manifest size fields are computed from the folder, so they follow automatically (VERIFIED, lines 150, 233-236).
- Windows: running UI locks DLLs, so the child must be in the Windows Job Object before it can ship (scope doc item 5; U).

## 6. Evidence and gates before publishing an rc

Existing gates (`release/gates.json`, owner waived G1 for 0.1.9) are untouched. New, for the UI:

| # | Gate | Who | Tag today |
|---|---|---|---|
| E1 | `workflow_dispatch` with `dry_run=true` on the release branch builds `ui-mac` and `ui-linux`, the tars contain the app, the existing "Verify what was built" step is green | CI (needs the owner's workflow edit) | UNVERIFIED |
| E2 | Mac: `macsign.sh --audit` clean, `codesign --verify --strict --deep` on the app inside the tar, `spctl` accepts the dmg, `stapler validate` | CI plus owner | UNVERIFIED (ad hoc case VERIFIED on the lab Mac) |
| E3 | Mac: a REAL signed, notarised dmg installed on a Mac that has never seen the project, launched from `d.idle.app`, a window with the nine sections and live data from a running bot, and video if an ffmpeg is pinned | OWNER (needs the Developer ID build and a Mac console) | UNVERIFIED, owner step |
| E4 | Linux: tar extracted on two clean distros (one Debian 13, one without libmpv or GTK expectations), launcher opens the window, a box with no libmpv falls back to the browser or MJPEG, a box with no sound server does not abort silently | lab (`tools/guirun.sh`, private Xvfb) plus a real desktop for GL | window under llvmpipe VERIFIED once; the rest UNVERIFIED |
| E5 | Update drill: 0.1.9 rc install updates to the 0.1.10 rc and the window still starts from the new `bin/didle-ui*` | owner's machine | UNVERIFIED (the 0.1.8 to 0.1.9 drill was not run either, per the 0.1.9 notes) |
| E6 | CPU and RSS gates (10 percent idle, 25 percent with video, 250 MB) re-measured on the CI-built Mac app with `ui/tools/measure.py`; Linux numbers INFO only under software GL | lab Mac | Mac VERIFIED on a lab build, CI build UNVERIFIED; the video number is open (`ui-rc.md` row 15) |
| E7 | Licence readings: FFmpeg/libmpv frameworks, Plex OFL text in the bundle, `THIRD_PARTY.md` rows, combined-work reading | OWNER (legal) | OPEN (`ui-rc.md` row 16, blockers 4 and 5) |
| E8 | A video-less rc is acceptable: if no ffmpeg is pinned the notes must say "live video is the old stream" | owner decision | n/a |

The rc notes must say for each platform what was and was not run on a real download, in the 0.1.9 style (VERIFIED, `docs/releases/0.1.9.md`).

## 7. Ordered cards

Sizes: S = one short agent session, M = about two, L = a machine or a decision plus iteration. OWNER = a step only the owner can do (protected workflow, secrets, signing, legal, a real Mac).

| # | Card (proposed name) | What | Size | Who | Depends |
|---|---|---|---|---|---|
| 1 | ui110-linux-names | `BINARY_NAME didle-ui`, `APPLICATION_ID com.didle.ui`, window title in `ui/linux`; decide the volume_controller fix; Linux `flutter test` and `analyze`; Mac `check` re-run for the lock | S | agent (worker host SDK) | none |
| 2 | ui110-launcher | section 4 items 1-3: graphical-session check, 3 s liveness fallback, `DIDLE_UI` knob, tests with the existing `RunUI` seam | S | agent (Go) | none |
| 3 | ui110-pack-linux | `didlepack --ui-dir` for linux/windows folders to `bin/didle-ui/`, no links, modes kept, provenance line, tests | M | agent (Go) | 1 |
| 4 | ui110-pins | `release/ui-pins.json` (Flutter SHA, expected lock sha256), a check script, optional `tools/ui-ci-check.sh` used by both jobs | S | agent | none |
| 5 | ui110-ci-text | exact YAML for `ui-mac` (artifact `didle-ui-mac`), `ui-linux` (debian:13 container, apt packages from `ui-linux-build.md`, ABI check extension), the `mac` and `build` changes, variable `DIDLE_UI_PACK` default OFF | M | agent prepares, OWNER applies (protected path) | 3, 4 |
| 6 | ui110-mac-ffmpeg | fill `release/macos/ffmpeg.manifest` with a real arm64 LGPL build, pass `--ffmpeg` in the workflow, add the licence/source line | M | OWNER decides the pin (ui-build.md step 1); agent edits | none |
| 7 | ui110-dry-run | run `workflow_dispatch dry_run=true`, fix what CI shows, record the run | M | OWNER triggers, agent fixes | 5 |
| 8 | ui110-linux-drill | two distros under guirun, fallback table, no-sound-server case, a run on a real GPU desktop | L | lab agent plus owner for the real GPU | 3 |
| 9 | ui110-signed-launch | real Developer ID notarised build, install, launch, nine sections, video if pinned | M | OWNER only | 7 (and `DIDLE_MAC_SIGN` on) |
| 10 | ui110-notes-gates | add the UI rows to `docs/releases/0.1.10.md` and `release/gates.json` wording; licence reading closed | S | agent plus OWNER (legal) | 8, 9 |
| 11 | ui110-linux-ffmpeg | pinned LGPL ffmpeg for Linux plus `detect.go` branches (libopenh264, NVENC, QSV), manifests, `didlepack --ffmpeg` use | L | agent; OWNER decision already taken | not needed for the window |
| 12 | Windows wave | `ui/windows`, licence checks of the DLL, Job Object, a Windows machine, bot-on-Windows drill (scope cards 6-10) | L | needs a named Windows machine | may follow 0.1.10 |

Parallel start: 1, 2, 4 and 6 can run on day one; 3 follows 1; 5 needs 3 and 4; the first owner step is applying 5, the second is E3.

## 8. Options and recommendation

Smallest path to a 0.1.10 rc whose Mac dmg AND Linux tar.gz contain a working window: cards 1, 2, 3, 4, 5, 7, 9 and the Linux part of 8, with H.264 ffmpeg (6, 11) as a second tier that does not gate the window. Option A (build in the workflow) versus Option B (lab-built artifact):

| | A: CI builds | B: lab builds, pinned artifact |
|---|---|---|
| Owner workflow edit | yes (2 jobs + passes) | yes (a download step), so no saving |
| Built from the tag | yes | no unless the pin records the commit |
| Mac signing | Developer ID in `mac-sign`, same as the rest | same, after a re-sign |
| Linux ABI | `debian:13` container, matches the bundle baseline | host toolchain, glibc risk |
| Repeatable by the owner | yes, a dry run | needs the lab machines and an upload |
| Risk | first-time CI Flutter and cocoapods build, SDK clone time | a hand step per release, drift between lab and tag |

Recommendation: Option A for both OS, with the new jobs `continue-on-error` and the pack steps behind `DIDLE_UI_PACK` for the first dry run, then required for the rc once E1 is green. Reason: B needs the same protected workflow edit as A, so it saves the owner nothing, and it gives up "built from the tag by CI" plus the `debian:13` ABI guarantee for a binary that will be signed with the Developer ID and shipped through a signed manifest; A has the larger first-run risk, but that risk is exactly what a `dry_run` dispatch tests without publishing, and the lab Mac keeps its role as the place where E3 and E6 are measured. Keep B as the fallback only for the Mac if hosted-runner cocoapods or media_kit builds prove unstable, recording the build commit in the pin.

## 9. Open questions for the owner

1. Launcher default for the rc: window when present (recommended) or browser until the drill passes?
2. Is video in the rc required (then the Mac ffmpeg pin is on the critical path: card 6) or is MJPEG acceptable for 0.1.10 on all three OS?
3. How to treat the `volume_controller` abort: stub override, runner patch or launcher env? (card 1 needs the choice)
4. Apply the YAML from card 5 and provide Developer ID secrets plus `DIDLE_MAC_SIGN` for the dry run (the Mac UI cannot be notarised without them).
5. Which machine is the Linux real-GPU target for E4, and is "Debian 13 plus one other distro" the right drill pair?
6. Confirm the order: Windows UI after 0.1.10 (no named Windows machine; the licence check of the DLL is cleared in the wimpv doc but the bot-on-Windows drill is not).
7. Legal reading of the shipped frameworks and the font text (`ui-rc.md` blockers 4 and 5) before the first public download.
