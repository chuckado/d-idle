# Flutter in a real Mac window (spike, 2026-12-10)

> status: spike result, Flutter half (card fluttermac). The Slint half is a separate branch with the same acceptance; the owner decides. Tags: V = measured or run on this spike (command named), S = secondary, U = not verified. Code: `experiments/flutter-mac/` (not in the Go module). Pictures: `docs/research/data/ui-mac-flutter/`.

## What was built (V)

A native Flutter macOS app, arm64, Flutter 3.50.3 (Dart 3.14), on the lab M4 mini (macOS 27.0.1, Xcode 27.1): window content 1280x800 (`NSWindow` frame 1280x832 incl. title bar, logged by the app), the bake-off slice (Live, Vault, Quests). Changes against the bake-off entry: `lib/data/api.dart` fetches the hero (`GET /api/hero`, `watch.hero/1`) and the vault grid (`GET /api/vault?limit=200`, `watch.vault/1`) from the bot's real local API, and follows SSE `GET /api/events` (`change` event, then re-fetch; the event has no payload, see the API inventory section 1.1). The quest board, the orders strip, the activity log and the tooltip text stay the bake-off fixture text (the fixture API serves none of them in that shape); the "Training ... you are clvl 4" line is fixture text and disagrees with the live clvl 6.
- API source (V): `tools/uishots serve` (the frozen fixture viewer, which mounts the real `internal/watch` handlers; hero Simmy, clvl 6, life 36/120) built for darwin/arm64 and run on the Mac, read-only (only GETs). It has no `/api/events`, so `experiments/flutter-mac/tools/ssproxy.py` forwards GETs to it and serves `/api/events` in the real wire format (`retry`, `hello`, `change` every 2 s). So the SSE path is exercised, but the stream is synthetic (U for the real server's cadence). No running d.idle was touched.
- Not sandboxed (`com.apple.security.app-sandbox` false, as the shipping Go app is not): the sandbox needs `network.client` and blocks the capture files.
- Close and quit (V): `D2_AUTOCLOSE=4` runs `performClose` (the red button's path); the process exited 0 after 4.2 s, nothing left. `applicationShouldTerminateAfterLastWindowClosed` is true. A real click and Cmd-Q were not driven (U): no Accessibility permission over ssh.
- Display facts (V, `scr`/`disp` helpers): the mini's only screen is 1920x1080, backing scale 1.0, 100 Hz. No Retina panel on this Mac (see Retina below). Load average during the runs was 6 to 10 on 10 cores (lab soaks), so latencies are pessimistic.

## Measurements (Mac, release build, command `python3 measure.py <binary>`)

| Item | Result |
|---|---|
| First frame, Dart `main` to first frame callback | 20 to 26 ms (V, 5 + 3 runs) |
| Cold start, exec to first frame (live API + SSE) | min 171, median 181, max 188 ms over 5 runs (V). Excludes time until the compositor shows the window (U) |
| Steady RSS | 135 MB (offline fixture) and 139 MB (live API, SSE re-fetch every 2 s), after 50 s (V, `ps`). 148 to 151 MB after the vault scroll |
| CPU idle | 0.03% of one core, no network; 0.87% with SSE change every 2 s (each event re-fetches and rebuilds) (V, `ps time` over 30 s; 1 s resolution) |
| .app bundle | 20 MB on disk (`du -sk` 20,924 KB), Flutter reports 21.4 MB; 8.6 MB as tar.gz (V). arm64 only (`lipo -archs` arm64 for the app, `App` and `FlutterMacOS`); the default build is x86_64+arm64 at 41.3 MB until `flutter config --enable-macos-arm64-only` |
| Files in the .app | 26 regular files, 28 directories, 6 symlinks (V, counted from the archive; no `find` on the Mac) |
| Scroll, scripted 5 s linear scroll over the 2000-cell vault grid, 3 runs | 502 frames, 91 fps (the display is 100 Hz). Total frame time (build start to raster end) p50 4.0 to 4.6 ms, p95 7.0 to 7.8 ms, p99 8.1 to 9.4 ms, max 11.3 ms; build p50 0.9 to 1.1 ms, raster p50 2.4 to 3.0 ms; 0 frames over 16.7 ms (V). Impeller on Metal (V, engine log) |
| Build time | `flutter build macos --release` 28 to 32 s warm, after a 4 GB SDK download (V) |
| Retina 2x | NOT measurable on this Mac: its screen is 1x. What was done (V): the same tree rendered at pixel ratio 2 (2560x1600), downscaled to 1280x800, differs from the 1x render in 2.9% of pixels by more than 10 levels (text hinting at 1x versus 2x), layout identical. Flutter takes the density from `NSWindow` backing scale (S); `dpr` printed 1.0 here. Needs a Retina display or a virtual one (U) |

## Pixel difference, Mac against Linux, same fixture and code (V, `tools/pixdiff.py`)

Both renders are taken inside the app with `RepaintBoundary.toImage` at ratio 1, 1280x800, so there is no window chrome to mask: Mac = Impeller Metal, Linux = Impeller OpenGL ES on software GL (Xvfb, llvmpipe) through `tools/guirun.sh`, same API data from the same `uishots` fixture.

| View | pixels differing at all | by more than 2 levels | by more than 10 levels | mean abs diff |
|---|---|---|---|---|
| Live | 74.3% | 23.1% | 5.7% | 2.88 |
| Vault | 64.4% | 26.8% | 16.0% | 5.11 |
| Quests | 80.3% | 47.7% | 10.3% | 4.38 |

This is far more than the survey's 5.8% (Linux versus Mac goldens), and it is not text: the diff images (`diff-*.png`, x8 gain) show soft large-area differences (gradient banding: the Linux software GL path shows a trapezoid under the top bar and stepped glows that the Mac render does not have) plus glyph edge differences. Text, layout and colours match to the eye. A real Linux GPU would be nearer; not tried (U). Do not read 74% as "looks different".

A true window screenshot was NOT taken: `screencapture -l` from an ssh session fails ("could not create image from window", no Screen Recording permission for the ssh chain), and I did not grant one or capture the screen. The pictures are the app's own render (`mac-live.png`, `mac-vault.png`, `mac-quests.png`, palette-reduced without dither to stay under the 256 KB repo guard where needed, so the committed files band slightly; the pixel numbers above were computed on the lossless originals; Mac Live shows the live-API hero). The Vault tooltip state is not in the Mac picture (no pointer; the bake-off hover test ran in `flutter test`, which was not repeated here) (U).

## Bundle facts (V)

- Symlinks in the built .app: 6 (`App.framework/{App,Resources,Versions/Current}` and the same three in `FlutterMacOS.framework`). Both frameworks are versioned (`Versions/A`).
- `codesign --verify --strict --deep --verbose=2 didle_ui.app`: "valid on disk", "satisfies its Designated Requirement", exit 0. The build is ad-hoc signed (`Signature=adhoc`, `flags=0x2(adhoc)`, no team id) by Xcode with no flags from us; the frameworks are signed too. Hardened runtime and notarization are not part of this (U).
- Update extractor test (V, `go run` of `experiments/flutter-mac/extractcheck/main.go.txt` copied to a temp `main.go` inside the module; the extractor is NOT changed): the .app wrapped as `didle-spike/bin/didle_ui.app` and tarred on the Mac (`COPYFILE_DISABLE=1 tar -czf`) is refused by `didleupdate.ExtractTarGz`: `archive refused: "bin/didle_ui.app/Contents/Frameworks/App.framework/App": entry type '2' (links, devices, fifos and extensions are not allowed)`. `ErrArchive` set, as designed (`extract.go` tar `default` case).
- What the 1-day extractor change in flutmac #2813 (`flutter-mac-bundle-options-2026-12-10.md`, option a) must handle, from this real archive: 6 relative symlinks, 3 shapes (`Versions/Current -> A`, `App -> Versions/Current/App`, `Resources -> Versions/Current/Resources`); all 6 pass the proposed rule (relative, resolved against the link's directory stays inside the wrapper, first segment `bin`): 0 violations (V, same tool). Link targets point through another link (`App -> Versions/Current/App`, `Current -> A`), so the "no existing ancestor is a link" write guard must still allow creating `Versions/Current` before the files that are reached through it by name only; extract order in the archive is dirs, files under `Versions/A`, then links (U: archive order from bsdtar, check with the Go tar writer in `didlepack`). `didlepack` must keep the link entries when it packs `bin/` (not tested here). One more cost: the BUILD stamp needs the payload manifest fix of that doc, or a UI-only update is invisible.

## Linux half (V)

`flutter build linux --release` (Flutter 3.50.3) on the Linux lab box: 23 MB bundle (`didle_ui`, `lib/libapp.so`, `lib/libflutter_linux_gtk.so`, `data/`), built in 30 s. Ran under a private Xvfb through `tools/guirun.sh --display :97 --size 1280x800` (no window on the owner's desktop), all three views rendered (Impeller OpenGLES). Direct libraries (`readelf -d` NEEDED): GTK3 (`libgtk-3`, `libgdk-3`, `libgdk_pixbuf-2.0`), `libglib-2.0`/`gobject`/`gio`, `libcairo` (+ `cairo-gobject`), `libpango`/`pangocairo`, `libharfbuzz`, `libatk-1.0`, `libepoxy` (GL), `libfontconfig`, `libwayland-client`/`wayland-egl`, plus libc, libstdc++, libgcc, libz. `ldd` of the whole bundle resolves 76 libraries, none missing (build host Arch, glibc, GCC 16 libstdc++). A user needs GTK 3, epoxy and a GL/EGL driver; X11 and Wayland both. `Atk-CRITICAL atk_socket_embed` is printed in Xvfb without an accessibility bus; harmless here (S).

## Verdict facts for the owner

For: 20 MB arm64 bundle, 140 MB RSS, 0 frames over budget in the scroll, 180 ms to first frame, 28 s builds, one codebase for Mac and Linux, goldens of the bake-off carry over. Against (measured): the update extractor refuses the .app today (symlinks), so Flutter on the Mac costs the extractor change plus a security review; a Mac build needs a Mac and a 4 GB SDK; the Mac and Linux renders differ by an order of magnitude more than the survey said on this software-GL Linux path.

## Not done / open

Retina on a real panel; a compositor screenshot (needs Screen Recording granted to the lab ssh chain, an owner decision); Windows; real click, Cmd-Q and hover tooltip on the Mac; real `/api/events` from a running d.idle; hardened-runtime signing. Left on the Mac: the Flutter SDK and app under `~/maclab/flutterspike` (4.4 GB, the disk is at 97%); remove with `rm -rf ~/maclab/flutterspike` when finished. On the Linux box: `~/lab-scratch/flutterlinux` (SDK and build).
