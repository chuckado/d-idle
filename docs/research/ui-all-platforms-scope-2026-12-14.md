# Shipping the Flutter UI on macOS, Linux and Windows: scope (2026-12-14)

> status: research, docs only (card uiscope, TASK-74453). Updates [flutter-windows-linux-plan-2026-12-12.md](flutter-windows-linux-plan-2026-12-12.md), which predates the H.264 player (it says "no plugin packages"; that is no longer true). Tags: VERIFIED (how) or UNVERIFIED. Classic 1.14d bot; the UI is `ui/`, package `didle_ui`, bundle id `com.didle.ui`.

Owner constraints taken as given (2026-12-10 to 2026-12-14, `docs/decisions.md`, ADR 0038/0043): read-only client of the local watch API; natively drawn, no Electron or webview; H.264 through media_kit; CPU gate 10 % without live video and 25 % with it, RSS 250 MB; GUI work only on the lab Mac mini or a private Xvfb through `tools/guirun.sh`; Windows unsigned; every release includes Mac.

## 0. Summary

- Only macOS exists. VERIFIED (`ls ui`: `assets lib macos test tools`; no `linux/` or `windows/`; `ui/pubspec.yaml` lists `media_kit_libs_macos_video` only).
- The biggest new cost is not the runner folders, it is **video libraries**: Linux uses the system libmpv (distro package, so a new system dependency), Windows downloads a prebuilt libmpv plus ANGLE at build time whose licence flavour is UNVERIFIED. Both need the browser/MJPEG fallback to stay the safe path.
- The bundle launcher already has the hook (`cmd/didlebundle/uiapp.go`), but its Linux and Windows layout assumption (one file `bin/didle-ui[.exe]`) does not fit a Flutter bundle (a folder with libs and data). A one-card Go fix is needed before any Linux or Windows UI can be launched.
- Release CI has no Flutter job except `mac`; Linux and Windows UI builds need new jobs (Flutter cannot cross-build).
- Recommended: Linux first (the lab can test it under Xvfb), Windows second (needs a Windows machine), both shipped OFF by default behind the existing browser-dashboard default until a drill passes.

## 1. What exists today

| Item | State | Tag |
|---|---|---|
| Flutter SDK pin | 3.50.3 (`ui/.flutter-version`), Dart `^3.14.2` | VERIFIED (read) |
| Runner folders | `ui/macos/` only (Podfile, Runner.xcodeproj) | VERIFIED (`ls ui/macos`) |
| Plugins | `media_kit 1.2.6`, `media_kit_video 1.3.1`, `media_kit_libs_macos_video 1.1.4` (all exact pins); dev: `marionette_flutter` (debug only) | VERIFIED (`ui/pubspec.yaml`) |
| Assets | `tokens.json`, bundled IBM Plex Sans (OFL), shader `glow.frag` | VERIFIED (pubspec) |
| Mac shipping | `bin/didle-ui.app` in the darwin tar.gz and the notarized dmg; ad hoc signing proven on the lab Mac, Developer ID path is the `mac-sign` job | VERIFIED (`docs/ui-build.md`, workflow lines 176-270) |
| Launcher hook | `uiAppPath`: `bin/didle-ui` plus `.app` (darwin) or `.exe` (windows), nothing on Linux; `DIDLE_NO_UI=1` or a missing file or a start error returns false and the caller opens the browser | VERIFIED (`cmd/didlebundle/uiapp.go`, read) |
| Token handoff | launcher passes `DIDLE_UI_ADDR` and `DIDLE_UI_TOKEN_FILE` (path only) and writes a per-user copy: Mac path is the app's built-in default, Linux (`$XDG_CONFIG_HOME` or `~/.config/d.idle/ui-token`) and Windows (`%APPDATA%\d.idle\ui-token`) are launcher choices the app only follows through the env var | VERIFIED (uiapp.go comment, read) |
| Server H.264 | `internal/watch/h264`: one shared ffmpeg, fMP4 or TS over HTTP, MJPEG stays the fallback; `/api/config` `video.h264` advertises it | VERIFIED (read `args.go`, `docs/research/h264-app-2026-12-13.md`) |
| ffmpeg for the bot on Linux/Windows | only `release/macos/ffmpeg.manifest` exists; nothing pins an ffmpeg for the other two bundles | VERIFIED (`ls release`; grep of `cmd/didlebundle` finds no ffmpeg); whether those bundles can serve H.264 today is UNVERIFIED |
| Gates | CPU and RSS measured on the lab Mac with `ui/tools/measure.py` (ps cputime) | VERIFIED (`docs/ui-build.md`) |

## 2. macOS arm64 (exists)

Remaining, none of it new platform work:
- Notarize the real app: `mac-sign` job is OFF until `DIDLE_MAC_SIGN` and the Developer ID secrets exist (owner step). The H.264 frameworks (20 nested, 44.7 MB app) pass the ad hoc `--audit`; real Developer ID launch with library validation is UNVERIFIED (`docs/ui-build.md` says so).
- Pin the real arm64 LGPL ffmpeg in `release/macos/ffmpeg.manifest` (VERIFIED: the manifest exists, the pin is the owner's step per `ui-build.md`).
- Intel Mac: not built (media_kit libs are arm64 only in the measured app). Out of scope, stated so.
- Not in the release CI yet: `.github/workflows/didle-release.yml` job `mac` builds the Go bundle; the `ui-build.md` text says the Flutter app is not yet in the workflow ("no workflow was changed"), so a `flutter build macos` step plus `pod --version || brew install cocoapods` is still owed (VERIFIED: `ui-build.md`; workflow grep finds no `flutter` line).

## 3. Linux x86_64

### Exists vs missing
- Missing: `ui/linux/` (generate with `flutter create --platforms=linux .`, then review CMake and GTK files); `media_kit_libs_linux` in pubspec; any Linux build, test or gate run.
- Plugin support: media_kit supports GNU/Linux (VERIFIED: media-kit README table, fetched 2026-12-14 from raw.githubusercontent.com/media-kit/media-kit/main/README.md). `media_kit_libs_linux` is MIT and "necessary for initialization"; **it does not ship libmpv**: "System shared libraries from distribution specific user-installed packages are used by-default" (`sudo apt install libmpv-dev mpv`, same README).
- System libs at runtime: GTK 3 (`libgtk-3-0 libblkid1 liblzma5`, VERIFIED: docs.flutter.dev/platform-integration/linux/building per the 12-12 plan, not refetched) plus libmpv (`libmpv2` on current Debian/Ubuntu, package name UNVERIFIED, check on the target). The bot's own Linux bundle already depends on system X11/Wayland/audio libs (VERIFIED: `cmd/didlebundle/libcheck.go` hint table), so a system dependency is accepted practice; `libcheck.go` is the place to add `libgtk-3.so.0` and `libmpv.so.2` hints.
- Licensing: libmpv comes from the user's distro (usually GPL-built with ffmpeg and x264). We do not redistribute it, so no LGPL source offer for Linux; the notice only names the dependency. Trade-off: behaviour varies by distro mpv version (UNVERIFIED, test two distros). The alternative, bundling our own LGPL libmpv/ffmpeg build, is a large separate card (build matrix, glibc baseline, source offer) and is not recommended first.
- ABI: bundle is built for Debian 13 (glibc 2.41, GLIBCXX 3.4.33) and checked by the "Check the Linux ABI" step (VERIFIED: workflow line 435 and `docs/self-update-didle.md` via the 12-12 plan). Build the UI in the same `debian:13` container and extend the objdump check to `bin/didle-ui/**/*.so`. Engine lib compatibility with that baseline is UNVERIFIED.
- Layout and launcher: a Flutter Linux release is a folder (`didle_ui`, `lib/`, `data/`). `uiAppPath` on Linux returns `bin/didle-ui` with no suffix and `Stat`s it; a folder passes `Stat` but `exec.Command(dir).Start()` fails, which falls back to the browser (VERIFIED by reading the code, behaviour not run). Fix: look for `bin/didle-ui/didle_ui` on Linux and `bin/didle-ui/didle_ui.exe` on Windows, keep the macOS `.app`. Exec bit and no-symlink behaviour of the updater extractor: UNVERIFIED (read `internal/didleupdate/extract.go` mode handling, 12-12 plan U).
- Browser fallback: unchanged. Start order in the launcher: no `DISPLAY` and no `WAYLAND_DISPLAY` (`graphicalSession` already exists in `tray_linux.go`) means no UI attempt; missing GTK/libmpv means the UI either does not start (fallback) or starts without video (MJPEG fallback table in `h264-app-2026-12-13.md`, "player cannot be created: MJPEG", VERIFIED live on the Mac only).
- Signing: none (bundle integrity is the signed `MANIFEST.json`).
- Testing without the owner's desktop: `tools/guirun.sh` private Xvfb on the 16-core worker (VERIFIED: script read, refuses displays below :90 and scrubs the owner env). Flutter on Xvfb needs a GL context; whether guirun's Xvfb gives one (llvmpipe) is UNVERIFIED and is the first thing card L1 proves. Software GL burns CPU, so a CPU gate under Xvfb is labelled "software GL" and is INFO, not HARD. Unit and widget tests (`flutter test`, no display) and golden captures through `SHOT_OUT` need no display at all.

## 4. Windows x86_64

### Exists vs missing
- Missing: `ui/windows/`; `media_kit_libs_windows_video`; any build; a Windows machine for the lab (access recipe not read, UNVERIFIED).
- Plugin: `media_kit_libs_windows_video` downloads `mpv-dev-x86_64-20241021-git-0f78584.7z` (MD5 pinned) from `github.com/media-kit/libmpv-win32-video-cmake` and `ANGLE.7z` (MD5 pinned) from `github.com/alexmercerind/flutter-windows-ANGLE-OpenGL-ES` at build time (VERIFIED: fetched `libs/windows/media_kit_libs_windows_video/windows/CMakeLists.txt` from raw.githubusercontent.com, 2026-12-14). Consequences: the build needs network and 7-Zip or CMake tar; the pin is MD5 only, so we must record a SHA-256 ourselves (as the Mac `verify_pubcache.py` does) and decide whether to mirror the archives.
- Licensing: that libmpv's configure line (GPL or LGPL, which ffmpeg codecs) is UNVERIFIED; the repo README is one line. The Mac libs were checked by `strings` of the configure line (VERIFIED, `ui/DEPENDENCIES.md` 2c). Do the same on the DLL (`mpv` build info) before shipping; if it is GPL, the zip must carry GPL source offers or we need an LGPL build. Treat as a blocker for the Windows release, not for the build card.
- Runtime: Visual C++ redistributable DLLs next to the exe (`msvcp140.dll`, `vcruntime140.dll`, `vcruntime140_1.dll`) per Flutter's own page (VERIFIED in the 12-12 plan, page fetched then; redistributable terms UNVERIFIED). Video uses Direct3D 11 through ANGLE with a software pixel-buffer fallback that costs CPU (VERIFIED: media-kit README "Windows" implementation notes). Windows 10+ is Flutter's floor (UNVERIFIED, check the 3.50 page; media_kit claims Windows 7 and up).
- Build host: Windows with Visual Studio "Desktop development with C++" (VERIFIED in the 12-12 plan). GitHub `windows-latest` has it preinstalled (UNVERIFIED, check the runner image list).
- Layout and launcher: same folder problem as Linux; `uiAppPath` wants `bin/didle-ui.exe`, but the exe needs `flutter_windows.dll`, `data\` and the media_kit DLLs beside it. Use `bin\didle-ui\didle_ui.exe` (same Go change). `MaxPath` 200 in the extractor (VERIFIED, 12-12 plan citing `extract.go`) must be checked against the longest `data\flutter_assets\...` path in the build job. A running UI blocks the swap: add the child to the Windows Job Object (`jobobject.go` exists, VERIFIED by file list).
- Signing: unsigned, same as `didle.exe` (owner decision; SmartScreen warns). Nothing to build. The whole zip stays covered by the signed MANIFEST.
- Testing without the owner's desktop: build and `flutter test` need Windows but no visible window. Windowed runs need a Windows machine or VM that is not the owner's desktop. Which one exists is UNVERIFIED; the lab Mac mini and Linux box cannot run Windows binaries (Wine for Flutter is untested and would prove little). Until a Windows lab machine is named, Windows UI is "builds in CI, runs unverified". The bot's own Windows build is also "not yet run on a Windows machine" (VERIFIED: 0.1.6 notes via the 12-12 plan), so a drill there tests two unknowns.

## 5. Launcher: find, start, fall back

Behaviour wanted (proposal, not implemented):
1. `uiAppPath(root, goos)` returns the platform entry: `bin/didle-ui.app` (darwin), `bin/didle-ui/didle_ui` (linux), `bin/didle-ui/didle_ui.exe` (windows). Go change in `cmd/didlebundle/uiapp.go` and its test only.
2. `openUI` keeps today's order: `DIDLE_NO_UI`, token file, entry exists, publish token, start; any failure returns false and the browser dashboard opens (VERIFIED: code read).
3. Linux additions: no UI attempt without a graphical session; start with `Setpgid` so `stop` kills it; if the process exits within about 3 s (missing GTK, no GL), log one line naming the missing package and open the browser once. A start that "succeeds" but dies is not caught by the current code (`c.Start()` returns on fork): UNVERIFIED how the Mac path behaves, same gap.
4. Windows additions: start through the Job Object; hide no window; `didle.exe` autostart unchanged.
5. `didle stop`/update swap must stop the UI before replacing files (Windows locks loaded DLLs); the 12-12 plan section 4 lists this and it is UNVERIFIED for the UI child today.
6. A setting `ui=browser|app|auto` (default `auto`) for users who want the browser. `DIDLE_NO_UI` covers it today.

## 6. CI and release (`.github/workflows/didle-release.yml`)

VERIFIED (read): jobs are `mac` (macos-15), `mac-sign`, `build` (ubuntu-latest, cross-builds Go linux/windows bundles, takes `d2d` for each OS from a pinned fork run, runs the Linux ABI check), `sign`, `draft`. Everything is gated by `DIDLE_RELEASE_ENABLED`; the Mac pieces by `DIDLE_MAC_ENABLED`.

Needed:
- `ui-linux` job on `ubuntu-22.04`-or-container `debian:13` (the ABI baseline): install clang, cmake, ninja, pkg-config, libgtk-3-dev, libmpv-dev; Flutter 3.50.3 from `ui/.flutter-version`; `flutter pub get --enforce-lockfile`, `flutter build linux --release`; upload `bundle/` as an artifact.
- `ui-windows` job on `windows-latest`: Flutter 3.50.3, `flutter build windows --release`, copy the three VC++ DLLs, verify the media_kit DLL SHA-256, longest-path check; upload artifact.
- `ui-mac` step inside `mac` (or its own job): `flutter build macos --release`, hand the app to `tools/macapp.sh --ui-app`.
- `build` job downloads the two artifacts and passes them to `didlepack --ui-dir bin/didle-ui` (new flag value; today `--ui-dir` is darwin only, VERIFIED by `ui-build.md` text; the Go change in `cmd/didlepack` is a card) and extends `tools/didle-release-files.sh` only if new top-level assets appear (they do not: the UI sits inside existing archives).
- Gating: new variables `DIDLE_UI_LINUX` and `DIDLE_UI_WINDOWS` (OFF by default), jobs `continue-on-error: true` for the first two green weeks, as the 12-12 plan proposed. A failed UI job must never block the release of the existing bundle; the Mac UI is the exception only once the owner makes it required ("releases always include Mac" is about the Mac bundle).
- `.github/workflows` is protected for agents (VERIFIED: `ui-build.md` "text for the owner"), so the YAML is a coordinator or owner step; a card can prepare the exact text.
- Actions pins: existing steps pin actions by SHA (VERIFIED, workflow lines 54-60); new jobs must do the same, and `subosito/flutter-action` or a manual SDK clone must pin the SDK by git SHA like `mac.sh` does ("SDK git checkout has local changes" check). A clean pub-cache verify (`verify_pubcache.py`) should run on all three.

## 7. Testing per platform

| Platform | Static and unit | Window run | CPU/RSS gate | Needs owner desktop? |
|---|---|---|---|---|
| macOS | lab Mac mini | lab Mac mini (VERIFIED) | `measure.py` HARD (VERIFIED) | no |
| Linux | any Linux box, no display | `tools/guirun.sh` Xvfb on the 16-core worker (GL UNVERIFIED) | INFO under software GL; HARD only after one run on a real GPU machine | no |
| Windows | CI `windows-latest` | a non-owner Windows machine (none named, UNVERIFIED) | PowerShell `TotalProcessorTime` delta and `WorkingSet64` (UNVERIFIED, written, not run) | no, but needs a Windows lab box |

Video-specific: the 25 % gate with H.264 needs real frames. On Linux the bot itself encodes (x264 or VAAPI), so a worker-host run can feed the UI from the fixture server (VERIFIED approach on Mac, `docs/research/data/h264-app/`).

## 8. Cards, sizes and dependencies

Size: S = one short agent session, M = about two, L = needs a machine or a decision plus iteration.

| # | Card | What | Size | Depends on |
|---|---|---|---|---|
| 1 | uilauncher-layout | `uiAppPath` folder layout for linux and windows, graphical-session and early-exit fallback, tests (Go, cmd/didlebundle) | S | none |
| 2 | uilinux-runner | `flutter create --platforms=linux`, media_kit_libs_linux, build and `flutter test` on the worker, prove GL under guirun | M | none |
| 3 | uilinux-bundle | `didlepack --ui-dir` for linux (tar), ABI check of the UI libs, `libcheck` hints for GTK and libmpv, exec bit and no-link assertions | M | 1, 2 |
| 4 | uici-linux | `ui-linux` job text for the owner, ON behind variable | S | 2, 3 |
| 5 | uilinux-drill | two clean distros (X11 and Wayland, one without libmpv), fallback table check, CPU gate under software GL labelled | L | 3 |
| 6 | uiwin-licence | fetch and inspect the pinned libmpv DLL: configure line, licence, SHA-256, mirror decision | S | none |
| 7 | uiwin-runner | `flutter create --platforms=windows`, media_kit_libs_windows_video, build on a Windows host, record VS and Windows minimums | M | Windows machine |
| 8 | uiwin-bundle | zip layout with VC++ DLLs, MaxPath check, Job Object membership, stop-before-swap test | M | 1, 6, 7 |
| 9 | uici-windows | `ui-windows` job text, ON behind variable | S | 7, 8 |
| 10 | uiwin-drill | run on a real Windows machine with the Windows bot (also the first bot-on-Windows drill) | L | 8, Windows machine |
| 11 | uimac-ci | add `flutter build macos` and cocoapods to the `mac` job and pass the app to `macapp.sh --ui-app` | M | owner enables `DIDLE_MAC_SIGN` for notarization |
| 12 | uibundle-ffmpeg | pin an LGPL ffmpeg per OS for the bot's H.264 route (Linux and Windows manifests like `release/macos/ffmpeg.manifest`) or state "MJPEG only" for them | M | owner decision (open question 3) |
| 13 | uigates-per-os | per-OS `measure` (Linux /proc, Windows PowerShell), INFO rows, then HARD after a baseline | M | 5 or 10 |

## 9. Recommended order

1. Card 1 (launcher layout), card 6 (Windows licence inspection) and card 2 (Linux runner) in parallel; all are unblocked and cheap.
2. Cards 3, 4, then 11 (Mac CI) so the first release with a UI contains Mac first, as the owner requires.
3. Card 5 (Linux drill), card 12 once the owner decides, card 13 for Linux.
4. Windows cards 7 to 10 when a Windows machine is named; Windows UI ships last and unsigned.
Any step may stop; the browser dashboard stays the default window (`DIDLE_NO_UI` and the fallback path), and the revert path is removing the UI folder from `didlepack`.

## 10. Risks

| Risk | Tag |
|---|---|
| Linux libmpv missing or old on user distros; GL missing on a VM | high (documented fallback exists, VERIFIED on Mac only) |
| Windows libmpv licence is GPL, forcing source offers or a rebuild | UNVERIFIED, blocker for release |
| Windows UI never run on real hardware before release | high; bot-on-Windows is also unproven |
| Software GL falsely fails the CPU gate on Xvfb or VMs | likely (media-kit README: software path costs CPU); label scenario |
| Flutter 3.50 Windows/Linux specifics unread (renderer default, DPI, text input/IME) | UNVERIFIED |
| Extra update-size: Mac app grew 20.5 to 44.7 MB with video (VERIFIED, h264-app doc); Linux/Windows likely smaller on Linux (system libmpv), larger on Windows (UNVERIFIED) | S |
| media_kit packages are third-party plugins pinned exactly; a Windows download is from two GitHub release URLs we do not control | S; mitigate with SHA-256 and a mirror |
| New CI jobs add a Windows runner cost and a second toolchain to every release | S |

## 11. Open questions for the owner

1. Linux libmpv: depend on the user's distro package (cheap, varies) or build and bundle our own LGPL libmpv/ffmpeg (large card, source offer)? Recommendation: system package first.
2. Is a Windows lab machine (not your desktop) available for the UI and the bot-on-Windows drill? Without it Windows UI ships "built, not run".
3. H.264 on Linux and Windows hosts: ship a pinned LGPL ffmpeg for the bot (card 12), rely on a system ffmpeg, or leave those hosts on MJPEG?
4. Should the new UI jobs be required for a release, or `continue-on-error` for the first weeks (recommended)?
5. Folder layout `bin/didle-ui/` for Linux and Windows (recommended, keeps the update allow-list unchanged) versus a new top-level name.
6. Intel Mac and Linux arm64: confirm out of scope.

## 12. Proposed decisions (for the coordinator; not written to `docs/decisions.md`)

- The UI on Linux and Windows ships in the existing archive under `bin/didle-ui/`, OFF unless a drill passed, browser dashboard stays the fallback.
- Linux uses the system libmpv; Windows uses the media_kit-pinned libmpv only after card 6 clears its licence.
- UI CI jobs for Linux and Windows are non-blocking until two green weeks.
