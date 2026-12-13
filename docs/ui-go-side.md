# d.idle window: Go side (launcher)

> status: current, 2026-12-13 (card uigo). Closes RC blockers B1 and B2 of docs/ui-rc.md. Tags: V = test run, S = secondary, U = unverified.

## What the launcher does (cmd/didlebundle/uiapp.go)

Every route that opens the dashboard (`didle --open`, `didle open`, the tray and menu-bar "Open", first-run finish) goes through `openAppWhenUp`. After the dashboard answers, when the bundle holds the app it starts it instead of a browser tab; otherwise (no app, `DIDLE_NO_UI` set, start error) it opens the browser as before. ON by default; no knob.

- App location: `bin/didle-ui.app` (macOS, shipped by didlepack), `bin/didle-ui.exe` (Windows) or `bin/didle-ui` (Linux); the last two are reserved names, nothing builds them yet (U).
- The app gets `DIDLE_UI_ADDR` (the dashboard base URL, the real per-run port: the launcher picks free ports, so 8891 only holds for a hand-run `d2bot --watch`) and `DIDLE_UI_TOKEN_FILE` (path of `<data>/watch.token`, written by d2bot with mode 0600). The token itself is never in argv or the environment. On macOS the start is `open -a <app> --env ...` so a running window is activated, not duplicated (S: `--env` needs macOS 10.15+; V only by the unit test of the argv).
- Token file at the app's per-user path (B1), copied (0600, folder 0700, atomic rename, rewritten on every open): macOS `~/Library/Application Support/d.idle/ui-token` (the app's built-in default, V: ui/lib/data/token.dart per docs/ui-rc.md), Windows `%APPDATA%\d.idle\ui-token`, Linux `$XDG_CONFIG_HOME` or `~/.config/d.idle/ui-token`. The app only knows the Mac path by default (U); on the other two it relies on the `DIDLE_UI_TOKEN_FILE` the launcher passes.
- A Finder launch without the launcher has the token but not the address (ports are random per run), so it needs `DIDLE_UI_ADDR` or a launcher start. Fix options for the UI agents: read the address from a second file next to ui-token (the launcher can write it on request).

## Tests

`go test -p 1 ./cmd/didlebundle` (V): `TestOpenUIDarwin`, `TestOpenUIOptOutAndOthers` (argv, env, no token in argv, modes, per-OS path, opt-out). Not run on a real Mac or with the real app (U).

## Open Go requests (to be collected from the other UI agents)

Live video transport and missing action endpoints: none received yet.
