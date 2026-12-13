# Marionette trial for the d.idle Flutter app (2026-12-13, card uimarionette)

> status: trial result. Tags: V = run this session, S = secondary (docs read), U = unverified.

## 1. What it is (V: pub.dev API and README read, packages installed)

| Piece | Package | Version | Licence | Where |
|---|---|---|---|---|
| App side | `marionette_flutter` (dep: `web` ^1.1.0, `meta`) | 1.0.0 | Apache-2.0 | `ui/pubspec.yaml` dev_dependencies |
| MCP server | `marionette_mcp` (Dart, stdio; `--sse-port` optional) | 1.0.0 | Apache-2.0 | on the lab Mac: `dart pub global activate marionette_mcp` |
| Shell CLI | `marionette_cli` (command `marionette`) | 1.0.0 | Apache-2.0 | on the lab Mac, same way |

Publisher leancode.co; repo leancodepl/marionette_mcp. pub.dev lists Android, iOS, Linux, macOS, web, Windows for the app package (S). How it connects: the app (debug) registers `ext.flutter.marionette.*` service extensions; the server attaches to the Dart VM service WebSocket (`ws://127.0.0.1:PORT/TOKEN=/ws`, the URL `flutter run` prints; the MCP tool is `connect`). No Accessibility permission is involved (V, see 4).

## 2. What was added (V)

- `ui/pubspec.yaml`: `marionette_flutter: ^1.0.0` under dev_dependencies; `ui/pubspec.lock` regenerated on the Mac (adds marionette_flutter and web).
- `ui/lib/main_marionette.dart`: debug entrypoint; calls `MarionetteBinding.ensureInitialized()` (debug only) and then the normal `main()`. Nothing imports it, so release builds never compile it.
- Release absence check (V): `ui/tools/mac.sh build` with `UI_MAC_DIR=maclab/uimarionette`, then on the Mac `grep -aoi 'marionette_flutter\|MarionetteBinding' .../didle_ui.app/Contents/MacOS/didle_ui .../Frameworks/App.framework/Versions/A/App` prints nothing. A plain `grep -ril marionette` does hit the runner binary, but only through the build path `maclab/uimarionette/...`; grep for the package or class names, not the word. The debug bundle does contain it (kernel_blob.bin).

## 3. Commands

- Run the app on the Mac (own dir): `UI_MAC_DIR=maclab/uimarionette UI_FAKE_PORT=18961 ui/tools/mac.sh sync` (then copy a darwin `bin/uishots` into `$UI_MAC_DIR/bin`), `ui/tools/mac.sh fake-start`, then on the Mac in `$UI_MAC_DIR/ui`: `DIDLE_UI_ADDR=http://127.0.0.1:18962 flutter run -d macos --debug -t lib/main_marionette.dart` (the SSE proxy port is the fixture port + 1). Take the VM service URL from its output.
- MCP registration (user scope, runs the server on the Mac over ssh stdio, because the box where Claude Code runs has no Dart or Flutter; the VM service then stays on the Mac's 127.0.0.1 and needs no `ssh -L`): `claude mcp add --scope user --transport stdio marionette -- ssh -o BatchMode=yes <lab-mac-alias> 'PATH=$HOME/maclab/flutterspike/flutter/bin:$HOME/.pub-cache/bin:$PATH exec marionette_mcp --no-native'`. `claude mcp get marionette` shows Connected (V). No secrets in it. Tools appear in sessions started after the add.
- Remove: `claude mcp remove marionette -s user`; on the Mac `dart pub global deactivate marionette_mcp` and `marionette_cli`; delete `~/maclab/uimarionette`.
- In a session: call `connect` with the VM service URL (ws form), then the tools below. Shell alternative on the Mac: `marionette --uri http://127.0.0.1:PORT/TOKEN=/ <command>`.

## 4. Results on our UI (fixture server, debug app on the lab Mac, 1280x800 window)

| Capability | Result | Tag |
|---|---|---|
| MCP server over ssh stdio: initialize, tools/list (32; 24 with `--no-native`), connect, get_interactive_elements | works | V (JSON-RPC from a script, plus `claude mcp get` Connected) |
| Works without Accessibility permission | yes: taps and keys are dispatched inside Flutter through the VM service, not as OS events | V (taps and keys changed the UI while the Mac had no such permission, as the window run found) |
| List widgets | 114 elements on Live, 424 on Vault, with type, key, text, semantics label, bounds | V |
| Read Live hero card text | yes: `Simmy`, `Level 6 Sorceress  -  Rogue Encampment`, `36/120`, `105/140`, light labels ("Life: caution, 36/120.") | V |
| Find and tap by text | `tap --text Vault` switched the section | V |
| Find and tap by key | `video-retry`, `cos-toggle` listed and `tap --key video-retry` worked (PanelButton) | V |
| Tap by type | `tap --type PanelButton` worked | V |
| Tap by coordinates | dispatched, no error; on the Vault grid it showed no selection | V (ran), U (what the grid does on a tap) |
| Custom-painted Vault grid | cells show as `CustomPaint` keyed `no-art` plus their `Text` (item names such as "Rune Spiral (Amulet)") with bounds; the cell wrapper keys `vault-place-N` were NOT findable (`tap --key vault-place-3`: not found) | V |
| press_key | arrowRight x3 moved the Vault cursor: tooltip and highlight appeared in the next screenshot | V |
| take_screenshots | saved a PNG of the app (RepaintBoundary render, 1280x800, correct paint including shaders, glow, tooltip) | V |
| enter_text | not tried: the main app has no TextField (only `lib/probe/probe_app.dart`) | U |
| get_logs | needs a `logCollector` in MarionetteConfiguration; not wired, prints how | V (message), U (works once wired) |
| Hot reload / restart | listed by the server | U |
| Native lane (`native_*`) | Android UIAutomator2 / iOS Simulator only; no macOS | S |

## 5. Limits

- Custom-painted content has no semantics: the painted cell art is `CustomPaint` only; what an agent reads is the sibling `Text` and the keys the code sets. Give painted widgets a `Semantics` label or a key on something the walker visits, as `PanelButton` does.
- The `vault-place-N` keys sit on `Positioned` wrappers and are not matched; key the visible child instead.
- Hover tooltips have no hover tool; the Vault tooltip appeared via keyboard cursor (arrow keys).
- Only debug runs (`flutter run`); a release or dmg build cannot be driven. The app needs `flutter run` (or an attached VM service) on the Mac; the server and app must run on the same Mac in this setup.
- Screenshots come from Flutter's own render, not the OS compositor: they miss the window frame and any native overlay (fine for UI review, not for pixel parity with a real window capture).
- The Linux and Windows worker hosts: no Linux or Windows runner exists in `ui/` (ADR 0038), so they cannot run the app, and Marionette would only be useful there once a runner exists (package lists Linux and Windows, S). Nothing was installed there; no Flutter on the head box either.

## 6. Recommendation

- UI agents: use it for layout and behaviour checks of the debug app on the lab Mac (tap by text/key, arrow keys, read text, screenshot), after the console-lock check. It replaces the blocked synthetic-input route for in-app actions.
- Do not use it for OS-level things (window frame, native menus, drag across windows); keep `mac.sh shot` for the real window.
- Tests: good for agent-driven smoke runs on the fixture server; for CI keep `flutter test` widget tests (deterministic, no Mac window). If we want Marionette scripted checks, add keys or `Semantics` to painted widgets first.
- A small follow-up card could add `Semantics` labels to Vault cells and wire a log collector.
