# Building the Flutter UI on Linux x86_64

> status: prepared, nothing built (card uilinux, TASK-74457). Plan: [ui-all-platforms-scope-2026-12-14](research/ui-all-platforms-scope-2026-12-14.md) card 2. Tags: V = checked this session, U = unverified. Owner decisions 2026-12-14: system libmpv + GTK3 first, bundle folder `bin/didle-ui/`, non-blocking CI at first, Linux x86_64 only.

## Where the Flutter SDK is (V, 2026-12-14)
`ui/.flutter-version` pins 3.50.3. No Flutter or Dart SDK exists on the small dev box or on the worker host (`ls -d ~/flutter* ~/.local/flutter* ~/sdk* ~/.puro ~/development` and `which flutter dart`, both machines: nothing; `~/.flutter` on the small dev box is a 98-byte tool-settings file). The only SDK is the lab Mac's (`docs/ui-build.md`). So `ui/linux/` was NOT generated and `pubspec.yaml`/`pubspec.lock` were NOT changed (a pubspec dependency without a matching lock breaks `flutter pub get --enforce-lockfile` in the Mac `check`).

## Step 1: install the SDK (owner or night window, about 1.5 GB)
On the worker host, in its own directory: `git clone --depth 1 -b 3.50.3 https://github.com/flutter/flutter ~/flutter-3.50.3` (U: tag name format; confirm against `ui/.flutter-version`), then `~/flutter-3.50.3/bin/flutter --version` and `flutter config --no-analytics`.

## Step 2: system packages (Debian 13 / Ubuntu; U: exact names per distro)
- Build: `clang cmake ninja-build pkg-config libgtk-3-dev libmpv-dev` (plus `curl git unzip xz-utils`).
- Run (what the user's machine needs): `libgtk-3-0 libmpv2` (`libmpv.so.2`), and a GL driver. media_kit_libs_linux does not ship libmpv (S: media-kit README). Arch names: `gtk3 mpv`.

## Step 3: create the runner and the dependency (once, then commit)
From `ui/`, with the SDK on PATH:
1. `flutter create --platforms=linux --project-name didle_ui --org com.didle .` (adds `ui/linux/`; review that it does not touch `macos/`, `lib/` or `pubspec.yaml` beyond nothing: `git status` must list only `linux/`). `.gitignore` already has `linux/flutter/ephemeral/`.
2. In `pubspec.yaml` under the media_kit libs add `media_kit_libs_linux: 1.2.1` (exact pin like the others; U: take the newest version that `flutter pub get` accepts with media_kit 1.2.6, then pin it).
3. `flutter pub get` (rewrites `pubspec.lock`: only the new package and its dependencies may be added; `git diff pubspec.lock` and re-run the Mac `check` before merging). `DEPENDENCIES.md` section 2c gets one row (MIT, no libmpv shipped).
4. Set the window title and application id in `linux/runner/my_application.cc` and `linux/CMakeLists.txt` (`APPLICATION_ID "com.didle.ui"`, binary name stays `didle_ui`).

## Step 4: build the bundle
```
cd ui && flutter pub get --enforce-lockfile && flutter analyze && flutter test
flutter build linux --release        # output: build/linux/x64/release/bundle/
```
Pack it into the folder layout: the contents of `bundle/` (`didle_ui`, `lib/`, `data/`) go to `bin/didle-ui/` of the d.idle bundle, so the executable is `bin/didle-ui/didle_ui`. The launcher (`cmd/didlebundle/uiapp.go`) does not know this path yet (scope card 1, uilauncher-layout), nor does `didlepack --ui-dir` for tar output (card 3). Until then the UI is started by hand with `DIDLE_UI_ADDR` and `DIDLE_UI_TOKEN_FILE` set.
CI: a `ui-linux` job in `debian:13` (the ABI baseline of the bot bundle) with the packages above, `continue-on-error: true`, behind `DIDLE_UI_LINUX` (OFF); the job text is scope card 4.

## Step 5: test under tools/guirun.sh (never on the owner's desktop)
```
tools/guirun.sh --ttl 600 -- ui/build/linux/x64/release/bundle/didle_ui     # private Xvfb, scrubbed env
tools/guirun.sh shot :N out.png                                             # window only, N = the display it printed
```
Feed it the fixture viewer (`go run ./tools/uishots serve` behind `ui/tools/ssproxy.py`, as on the Mac), never a live game; `D2_API`, `D2_TOKEN` and `SHOT_OUT` work as in `docs/ui-build.md`. `flutter test` needs no display.

## CPU gate under Xvfb
The Mac gates (idle CPU at most 10 percent, RSS at most 250 MB) are not enforced on Linux under Xvfb: it has software GL (llvmpipe) and no vsync, so frame cost is not the cost on a real GPU. Numbers measured there are INFO only. They become HARD only after one run on a real GPU machine (scope card 13). A Linux `measure` (read `/proc/<pid>/stat` and `status`) does not exist yet.

## UNVERIFIED
- Everything above has not been run: no SDK, no `flutter create`, no build, no test, no window.
- Flutter 3.50.3 on Linux: GTK/Xvfb start, GL under llvmpipe, text input (IME), HiDPI.
- `media_kit_libs_linux` version and its resolution against media_kit 1.2.6; libmpv version spread across distros; H.264 playback (needs the bot to serve H.264, scope card 12).
- Engine libs against the glibc 2.41 baseline of the bot bundle; exec bit and no-link handling of the update extractor for `bin/didle-ui/`.
- X11 and Wayland, a machine without libmpv (expected: MJPEG fallback, as on the Mac), a machine without GTK (expected: browser fallback).
