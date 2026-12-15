# Building the Flutter UI on Linux x86_64

> status: built and run once under Xvfb on the worker host (card uilinux2, TASK-74460); prepared by card uilinux, TASK-74457. Plan: [ui-all-platforms-scope-2026-12-14](research/ui-all-platforms-scope-2026-12-14.md) card 2. Tags: V = checked this session, U = unverified. Owner decisions 2026-12-14: system libmpv + GTK3 first, bundle folder `bin/didle-ui/`, non-blocking CI at first, Linux x86_64 only.

## Where the Flutter SDK is (V, 2026-12-14)
`ui/.flutter-version` pins 3.50.3. No Flutter or Dart SDK exists on the small dev box or on the worker host (`ls -d ~/flutter* ~/.local/flutter* ~/sdk* ~/.puro ~/development` and `which flutter dart`, both machines: nothing; `~/.flutter` on the small dev box is a 98-byte tool-settings file). The only SDK is the lab Mac's (`docs/ui-build.md`). So `ui/linux/` was NOT generated and `pubspec.yaml`/`pubspec.lock` were NOT changed (a pubspec dependency without a matching lock breaks `flutter pub get --enforce-lockfile` in the Mac `check`).

## Step 1: install the SDK (owner or night window, about 1.5 GB)
On the worker host, in its own directory: `git clone --depth 1 -b 3.50.3 https://github.com/flutter/flutter ~/flutter-3.50.3` (U: tag name format; confirm against `ui/.flutter-version`), then `~/flutter-3.50.3/bin/flutter --version` and `flutter config --no-analytics`.

## Step 2: system packages (Debian 13 / Ubuntu; U: exact names per distro)
- Build: `build-essential clang cmake ninja-build pkg-config libgtk-3-dev libmpv-dev` (plus `curl git unzip xz-utils`). `build-essential` (make, gcc, g++) is needed even with clang: a minimal Debian 13 (`apt-get install --no-install-recommends`, as the CI image does) gets clang without make or g++, and `flutter build linux --release` fails until it is added (V: CI dry run 2026-12-15, fixed in the workflow apt line, 2706642c8).
- Run (what the user's machine needs): `libgtk-3-0 libmpv2` (`libmpv.so.2`), and a GL driver. media_kit_libs_linux does not ship libmpv (S: media-kit README). Arch names: `gtk3 mpv`.

## Step 3: create the runner and the dependency (once, then commit)
From `ui/`, with the SDK on PATH:
1. `flutter create --platforms=linux --project-name didle_ui --org com.didle .` (adds `ui/linux/`; review that it does not touch `macos/`, `lib/` or `pubspec.yaml` beyond nothing: `git status` must list only `linux/`). `.gitignore` already has `linux/flutter/ephemeral/`.
2. In `pubspec.yaml` under the media_kit libs add `media_kit_libs_linux: 1.2.1` (exact pin like the others; U: take the newest version that `flutter pub get` accepts with media_kit 1.2.6, then pin it).
3. `flutter pub get` (rewrites `pubspec.lock`: only the new package and its dependencies may be added; `git diff pubspec.lock` and re-run the Mac `check` before merging). `DEPENDENCIES.md` section 2c gets one row (MIT, no libmpv shipped).
4. Set the window title and application id in `linux/runner/my_application.cc` and `linux/CMakeLists.txt` (done by card ui110a: `BINARY_NAME "didle-ui"`, `APPLICATION_ID "com.didle.ui"`, window title `d.idle` as on the Mac; the Dart package stays `didle_ui`).

## Step 4: build the bundle
```
cd ui && flutter pub get --enforce-lockfile && flutter analyze && flutter test
flutter build linux --release        # output: build/linux/x64/release/bundle/
```
Pack it into the folder layout: the contents of `bundle/` (`didle-ui`, `lib/`, `data/`) go to `bin/didle-ui/` of the d.idle bundle, so the executable is `bin/didle-ui/didle-ui`. The launcher (`cmd/didlebundle/uiapp.go`) does not know this path yet (scope card 1, uilauncher-layout), nor does `didlepack --ui-dir` for tar output (card 3). Until then the UI is started by hand with `DIDLE_UI_ADDR` and `DIDLE_UI_TOKEN_FILE` set.
CI: a `ui-linux` job in `debian:13` (the ABI baseline of the bot bundle) with the packages above, `continue-on-error: true`, behind `DIDLE_UI_LINUX` (OFF); the job text is scope card 4.

## Step 5: test under tools/guirun.sh (never on the owner's desktop)
```
tools/guirun.sh --ttl 600 -- ui/build/linux/x64/release/bundle/didle-ui     # private Xvfb, scrubbed env
tools/guirun.sh shot :N out.png                                             # window only, N = the display it printed
```
Feed it the fixture viewer (`go run ./tools/uishots serve` behind `ui/tools/ssproxy.py`, as on the Mac), never a live game; `D2_API`, `D2_TOKEN` and `SHOT_OUT` work as in `docs/ui-build.md`. `flutter test` needs no display.

## CPU gate under Xvfb
The Mac gates (idle CPU at most 10 percent, RSS at most 250 MB) are not enforced on Linux under Xvfb: it has software GL (llvmpipe) and no vsync, so frame cost is not the cost on a real GPU. Numbers measured there are INFO only. They become HARD only after one run on a real GPU machine (scope card 13). A Linux `measure` (read `/proc/<pid>/stat` and `status`) does not exist yet.

## Result of the first build (card uilinux2, 2026-12-14, V = done on the worker host)
- SDK: `~/flutter-3.50.3` (V). `flutter create --platforms=linux --project-name didle_ui --org com.didle .` added only `ui/linux/` (V); it also wrote `.idea`, `.metadata`, `README.md`, `didle_ui.iml`, `test/widget_test.dart` (deleted) and downgraded `vector_math` in the lock (reverted; the later `pub get` leaves it alone). `media_kit_libs_linux: 1.2.1` was accepted with media_kit 1.2.6; `pubspec.lock` gains only that package; `flutter pub get --enforce-lockfile` passes (V). The Mac `check` was not re-run (U).
- `nice -n 19 flutter build linux --release`: 42 s wall at load about 21 on 16 cores, bundle 24 MB (`build/linux/x64/release/bundle/`: `didle_ui`, `lib/`, `data/`) (V).
- Run under `tools/guirun.sh` against `uishots serve` behind `ssproxy.py` (V): all nine sections render (Live, Vault, Quests, Alerts, Journal, Hero, Characters, Orders, Settings; clicks on the sidebar work). libmpv.so.2 is mapped into the process, so the player initialises; the fixture has no H.264 stream, so real playback is U (the Live panel shows the stream-ended state).
- Impeller (OpenGLES) runs under llvmpipe. Under Xvfb the app used about 400 to 550 MB RSS and several cores of software GL: INFO only, not a gate.
- Finding 1, crash (fixed by card uialsa, below): the stock `volume_controller` plugin aborted the whole app at start when ALSA had no usable `default` mixer.
- Finding 2: with no window manager the keyboard letter shortcuts (L V Q ...) do nothing because the window never gets focus; mouse clicks work. Window default is 1280x720.
- Not done: Mac `check` re-run, Linux `flutter test`/`analyze`, CI job, install layout (title and id: card ui110a).

## UNVERIFIED
- Steps 1 to 5 ran once (see the result above); the rest of this list is still open.
- Flutter 3.50.3 on Linux: GTK/Xvfb start, GL under llvmpipe, text input (IME), HiDPI.
- `media_kit_libs_linux` version and its resolution against media_kit 1.2.6; libmpv version spread across distros; H.264 playback (needs the bot to serve H.264, scope card 12).
- Engine libs against the glibc 2.41 baseline of the bot bundle; exec bit and no-link handling of the update extractor for `bin/didle-ui/`.
- X11 and Wayland, a machine without libmpv (expected: MJPEG fallback, as on the Mac), a machine without GTK (expected: browser fallback).

## No-audio crash fix (card uialsa, 2026-12-14, V = built and run on the worker host)
- Cause (V, gdb `catch throw`): `AudioController::open_mixer()` threw `std::runtime_error`; the plugin's own `try/catch` did not catch it because the Flutter Linux engine (`libflutter_linux_gtk.so`) exports its own `_Unwind_RaiseException`, which does not find handlers in plugin libraries, so the throw ended in `std::terminate`. Any C++ throw in a Linux plugin has this problem.
- Fix (option a, a vendored copy): `ui/third_party/volume_controller` is volume_controller 3.7.1 with only the three Linux files changed (`ui/third_party/volume_controller/PATCHED.md`): opening the mixer no longer throws, and a missing mixer leaves the controller null (the plugin then answers `PluginError`, and logs one line "no ALSA mixer, volume control disabled"). `ui/pubspec.yaml` has `dependency_overrides: volume_controller: path: third_party/volume_controller`; the lock entry changes to `source: path`, version still 3.7.1. Dart, macOS, iOS, Android and Windows code are the pub.dev original, so the Mac build is unchanged in behaviour (U: Mac `check` not run; `flutter pub get --enforce-lockfile` passes on Linux).
- Proof (V): `flutter build linux --release`, run under `tools/guirun.sh` with the scrubbed environment and NO `ALSA_CONFIG_PATH`, against the fixture viewer: starts, stays up, all panels render (screenshot `~/.cache/ui-shots/2026-12-14/linux-noaudio.png`). The `ALSA_CONFIG_PATH` workaround is no longer needed. `flutter analyze`: no issues. `flutter test`: 386 pass, 21 fail, all of them golden comparisons with no `goldens/linux/` files (pre-existing, macOS goldens only; not caused by this change).
- Drop the copy when upstream stops throwing at open (U: no upstream report filed; none without the owner's go).

## Why 23 tests failed on Linux, not 21 (card uitest23, 2026-12-14, V = `flutter test` on the worker host, Linux, SDK 3.50.3)
- 21 of the 23 are the golden comparisons with no `goldens/linux/` file (hero_panel 1, live 6, live_unlocks 2, progress 1, shell 5, vault 5, vault_tabs_grid 1). They were the whole 21 of the uialsa run. Only `goldens/macos/` is committed.
- The 2 extra came from card vaultdetail (commit 9145606f3, a click or the keyboard cursor opens a detail pane with its own tooltip card): `rarity_cue_test` (`rarity-name` now found twice: pane and tooltip), and the "tooltip after 400 ms" step in `vault_golden_test` ("Item level" is on screen at once through the pane). Both tests were stale, not the app (fixed: they count two copies). A third test the same change broke, `a11y_test` "no panel draws its own tap target", was counted inside the 23: the pane's close button in `lib/panels/vault.dart` is a bare `GestureDetector`. That is an app bug (a hot file, not fixed here); Escape still closes the pane.
- So 21 goldens + rarity_cue + a11y = 23, and the vault_golden tooltip step failed inside a golden test that was already counted.
- Guard: `ui/test/golden_guard.dart` (`osGolden`) replaces `matchesGoldenFile` in the seven golden tests: with no `goldens/<os>/` file the comparison is skipped; `--update-goldens` still writes it; `GOLDEN_STRICT=1` fails on a missing file. No golden was regenerated.
- After the change: 418 pass, 1 skipped, 1 fail (the a11y test above). Linux goldens are U: nothing compares pixels on Linux until someone commits `goldens/linux/` (the Ahem font pins layout, but a font or Skia difference between machines is possible, U).
