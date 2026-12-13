# d.idle window: Go side (launcher)

> status: current, 2026-12-13 (card uigo). Closes RC blockers B1 and B2 of docs/ui-rc.md. Tags: V = test run, S = secondary, U = unverified.

## What the launcher does (cmd/didlebundle/uiapp.go)

Every route that opens the dashboard (`didle --open`, `didle open`, the tray and menu-bar "Open", first-run finish) goes through `openAppWhenUp`. After the dashboard answers, when the bundle holds the app it starts it instead of a browser tab; otherwise (no app, `DIDLE_NO_UI` set, start error) it opens the browser as before. ON by default; no knob.

- App location: `bin/didle-ui.app` (macOS, shipped by didlepack), `bin/didle-ui.exe` (Windows) or `bin/didle-ui` (Linux); the last two are reserved names, nothing builds them yet (U).
- The app gets `DIDLE_UI_ADDR` (the dashboard base URL, the real per-run port: the launcher picks free ports, so 8891 only holds for a hand-run `d2bot --watch`) and `DIDLE_UI_TOKEN_FILE` (path of `<data>/watch.token`, written by d2bot with mode 0600). The token itself is never in argv or the environment. On macOS the start is `open -a <app> --env ...` so a running window is activated, not duplicated (S: `--env` needs macOS 10.15+; V only by the unit test of the argv).
- Token file at the app's per-user path (B1), copied (0600, folder 0700, atomic rename, rewritten on every open): macOS `~/Library/Application Support/d.idle/ui-token` (the app's built-in default, V: ui/lib/data/token.dart per docs/ui-rc.md), Windows `%APPDATA%\d.idle\ui-token`, Linux `$XDG_CONFIG_HOME` or `~/.config/d.idle/ui-token`. The app only knows the Mac path by default (U); on the other two it relies on the `DIDLE_UI_TOKEN_FILE` the launcher passes.
- A Finder launch without the launcher has the token but not the address (ports are random per run). Card uigo2: at start the launcher writes `ui-addr` (one line `http://127.0.0.1:<port>`, 0600, temp file then rename) next to ui-token and removes it on clean exit (`uiaddr.go`). A crash leaves a stale file; the app sees a refused connection.

## Tests

`go test -p 1 ./cmd/didlebundle` (V): `TestOpenUIDarwin`, `TestOpenUIOptOutAndOthers` (argv, env, no token in argv, modes, per-OS path, opt-out). Not run on a real Mac or with the real app (U).

## Requests from the other UI agents

1. Live view fps (done): `watch.DefaultVideoFPS` 25 (the game's native rate, V: docs/d2d-tick-rate.md; `MaxVideoFPS` stays 30). Without ffmpeg the x11 capture now returns an error naming ffmpeg; the 2 fps ImageMagick poll needs `D2BOT_WATCH_VIDEO_ALLOW_POLL=1`. The bundle's own path is the d2dview tap (`D2BOT_WATCH_VIDEO_SOURCE=tap`), which needs no ffmpeg, so a packaged app does not bundle it. If a later x11 package wants ffmpeg: it is LGPL or GPL by build, so it would be a separate download with its own licence row in THIRD_PARTY (U, owner decision). Tests: `TestExecCaptureChoosesToolAndNamesWhatIsMissing`, `TestDefaultVideoFPSIsNative`. docs/knobs.md is generated; the flag text changed (default 25).
1b. Tap divisor (done, from the transport spike): d2dview rounded a 25 fps request UP to every 3rd of 60 Hz draws (20 fps). The fps part of the divisor now rounds down (every 2nd draw: 30 sampled, evenly spaced, never below native 25); the encode back-off still rounds up. The packaged plan also passes `-frame-backoff 2` (`TapBackoff`): 4x an 11 ms Go JPEG is 44 ms, above the 40 ms period. U: CPU at 30 sampled fps on the sandbox's single core is not measured; if too high, `-fps 20` is the fallback. Packaged default needs no D2BOT_WATCH_VIDEO_FPS (the tap path takes `-fps 25` from the plan).
2. Sparkline bucket width (done): the series are in `/api/glance` `progress` (not `/api/hero`); new `bucketSeconds` (60) beside `xpSeries` and `goldSeries`. Goldens updated.
3. Settings (done): `GET /api/update/settings` gains `channel` (stable or rc) and `data_dir` when the updater implements `watch.UpdateInfo` (the portable `didleupdate.Adapter` does; the container engine omits both).
4. Class portrait art key (declined): `internal/art` decodes from the player's own game archives on demand; I found no static class portrait DC6 in the panel set and the character-select art is animated DCC (U, nothing was inspected: no install here). Nothing is added; needs a probe of the real MPQs first.
