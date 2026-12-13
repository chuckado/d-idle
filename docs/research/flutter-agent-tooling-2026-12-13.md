# Official Dart and Flutter agent tooling for d.idle (plugin, Dart MCP server, rules) and how it combines with Marionette

> status: research, 2026-12-13 (card flutterplugin). Nothing installed, no config changed. Tags: V = read from the page, README, changelog or file this turn (URL named), S = snippet or secondary, U = unverified or inferred. Target: Flutter 3.50.3 / Dart 3.14.3 on the lab Mac mini (V: `ui/.flutter-version`; the ssh alias of the lab Mac (`dart --version`, `flutter --version`) run read-only this turn). The app is macOS-only for now (ADR 0038).

## 1. Summary

- The correct plugin install string is `claude plugin install dart-and-flutter@anthropic-plugin-directory` (V: docs.flutter.dev/ai/get-started, updated 2026-12-09). The string from the earlier audit, `claude plugin marketplace add flutter/agent-plugins` then `claude plugin install dart-flutter@dart-flutter`, is the OLD route; the Flutter docs now tell people who used it to uninstall it first.
- The plugin is skills plus a Dart MCP server entry plus rules files that Claude Code does NOT load. Its MCP entry runs `dart mcp-server` on the machine where Claude Code runs, so on the agent box (no Dart) that entry cannot work. For us the useful part is the Dart MCP server run on the Mac mini and reached over ssh stdio.
- The best single gain is `flutter_driver_command` (tap, enter_text, scroll, screenshot by finder, in the app's own process over the VM service): it drives the app without macOS Accessibility. The second is a warm analyzer (`analyze_files`) and `run_tests` behind one persistent connection. The third is `hot_reload` / `get_runtime_errors` instead of rebuild-and-look.
- Recommendation: GO on the Dart MCP server (spike, Mac-side, restricted), GO-LATER on the plugin (skills only, after the spike), NO-GO on copying the hot-reload rule as is. Details in section 8.

## 2. What each piece is

| Piece | Source and version | Licence | Maintainer | Tag |
|---|---|---|---|---|
| Plugin `dart-and-flutter` (Claude Marketplace, "Anthropic verified" badge) | https://claude.com/marketplace/plugins/dart-and-flutter; source `flutter/agent-plugins`; manifest `plugin.json` name `dart-flutter`, version 1.0.7, repo pushed 2026-12-11 | BSD-3-Clause | Flutter team ("we aren't accepting pull requests") | V (README, plugin.json, GitHub API) |
| Dart MCP server (`dart mcp-server`) | https://github.com/dart-lang/ai/tree/main/pkgs/dart_mcp_server; pubspec `1.2.3-wip`, `sdk: ^3.12.0`; shipped in the Dart SDK (V: `dart mcp-server --help` works on the Mac, Dart 3.14.3) | BSD-3 (Dart project authors LICENSE, V) | Dart team | V |
| Rules | `flutter/agent-plugins/rules/`: ONE rule, `flutter-hot-reload.md` (+ `.mdc` for Cursor) | BSD-3-Clause | Flutter team | V (GitHub API listing, file read) |
| Skills | `flutter/agent-plugins/skills/`: 25 `SKILL.md` folders (16 Dart/Flutter test, analysis, layout, routing, localization, serialization, http, architecture, widget previews; also FFI, CLI app, coverage, mocks, docs). Generated from `dart-lang/skills` with a Gemini model (header `model: models/gemini-3.1-pro-preview`) | BSD-3-Clause | Flutter/Dart teams | V (listing; two files read: 5 to 6 KB each) |
| Marionette | https://github.com/leancodepl/marionette_mcp, tag v1.0.0 (2026-12-10) | Apache-2.0 | LeanCode (third party) | V; being tested by another agent, not covered here |

Docs pages: https://docs.flutter.dev/ai/get-started (V), https://docs.flutter.dev/ai/mcp-server (V, but it is a thin page that links to the repo README for the tool list; `dart.dev/tools/mcp-server` 301-redirects there).

## 3. The Dart MCP server in detail

Status: "WIP. This package is still experimental and is likely to evolve quickly." (V README). Minimum SDK: README says Dart 3.9.0 or later for any client setup; changelog ties features to SDKs: 0.1.0 = 3.9 (hot reload, pub, widget tree, runtime errors), 0.1.1 = 3.10 (flutter_driver command with screenshot, launch_app, list_devices, get_app_logs, hot_restart), 0.1.2 = 3.11 (read_package_uris, `--tools=dart|all`), 0.1.3 = 3.12 (rip_grep_packages, `set_frame_sync`, CLI-replicable tools and `launch_app` off by default), 1.1.0 vm_service tool, 1.2.x dtd refinements (V changelog). Ours (Dart 3.14.3 on the Mac, Flutter 3.50.3) is newer than all of these (V).

Default-ON tools (V README table): `analyze_files`, `dtd`, `flutter_driver_command`, `get_runtime_errors`, `hot_reload`, `hot_restart`, `lsp` (hover, signature help, workspace symbols), `pub`, `pub_dev_search`, `read_package_uris`, `rip_grep_packages`, `roots`, `vm_service`, `widget_inspector` (get_widget_tree, `summaryOnly: true` for small payloads), plus the prompt `flutter_driver_user_journey_test`. Default-OFF (enable with `--enable name`): `run_tests`, `launch_app`, `stop_app`, `list_running_apps`, `get_app_logs`, `list_devices`, `dart_fix`, `dart_format`, `create_project`, `get_active_location`.

Flags (V `dart mcp-server --help` on the Mac): `--dart-sdk`, `--flutter-sdk`, `--log-file`, `-x/--disable`, `--enable` (names or categories: analysis, cli, dart, flutter, flutter_app_lifecycle, flutter_driver, dart_tooling_daemon, package_deps, all), `--tools` (deprecated). Not seen in the help output (U, do not rely on): `--force-roots-fallback`.

How it reaches a running app: debug or profile `flutter run` registers with the Dart Tooling Daemon (DTD); the agent calls `dtd listDtdUris`, `dtd connect`, then app tools; with several apps every call needs `appUri` (V README). `flutter_driver_command` needs `enableFlutterDriverExtension()` before `runApp()`, gated by `--dart-define=ENABLE_FLUTTER_DRIVER=true` so release builds never contain it (V README). Limits stated by the README: finders only (text, type, ValueKey, semantics label), "no pixel-coordinate click"; hint text is not a `Text`; `BySemanticsLabel` needs `set_semantics true`; continuous animation needs `set_frame_sync false` (V). No `press_key` in the list (U on whether `send_text_input_action` exists; flutter_driver has it, MCP exposure not read).

Cost to the app: `flutter_driver` is an SDK package (`sdk: flutter`), so a direct dependency would add no hosted package (U: it needs a `pubspec.yaml` line and lock check; the dependency allow-list in `ui/DEPENDENCIES.md` and ADR 0038 item 3, "a lock change needs a card", apply). A debug-only second entry point or a define-gated call in `main()` is a code change in `ui/lib/main.dart` (V: `runApp` at lines 51, 63, 127).

## 4. Where each part must run (our topology)

| Part | Where | Why |
|---|---|---|
| Claude Code, agent, repo worktree | agent box / worker host | AGENTS.md; no Dart there (V per brief) |
| `dart mcp-server`, analyzer, `flutter run`, the app, flutter_driver | lab Mac mini | needs the SDK; app and VM service are local to it, so NO port forward is needed for DTD/VM service (the server runs next to the app) |
| Plugin skills and rules | any machine running Claude Code | they are text; the plugin's bundled MCP entry (`dart mcp-server`, V plugin.json) only works where Dart exists |

Reaching the server from the agent box: ssh stdio. Claude Code spawns the MCP command; the command is `ssh`, which runs the server on the Mac and pipes stdio (MCP stdio transport works over any pipe, V README "any MCP client that supports stdio"; the ssh wrapping itself is U, not run this turn). Proposed registration (NOT run; project scope would write `.mcp.json`, so prefer user or local scope to keep host names out of the public repo):

```
claude mcp add dart --scope local -- ssh -o BatchMode=yes -T <lab-mac-alias> 'PATH=$HOME/maclab/flutterspike/flutter/bin:$PATH exec dart mcp-server --disable cli'
claude mcp list            # check "dart: connected"
claude mcp remove dart --scope local
```

Notes on that command (all U until a spike): `-T` and no banner on stdout, or the first bytes corrupt the JSON-RPC stream; ssh keepalive options for a long session; the `$HOME` must expand on the Mac, hence single quotes. If `ssh <lab-mac-alias>` prints anything in a login script, use a one-line wrapper script on the Mac (outside the repo). Two alternatives: (a) `ssh -L` is not needed (see table); (b) run Claude Code ON the Mac for Flutter sessions: no ssh layer, roots work, but `claude` is not on the Mac's non-interactive PATH (V: `which claude` empty over ssh) and AGENTS.md puts agents on the agent box or worker host, so this is a new topology, not a config change.

The roots problem (the real catch, U): the MCP client sends the roots of the project as seen by the agent (an agent-box path such as `<worktree>/ui`). That path does not exist on the Mac, where the code is an rsync copy under `~/maclab/flutterslice1/ui` (V: `ui/tools/mac.sh`, `R=${UI_MAC_DIR:-maclab/flutterslice1}`). The `roots` tool lets the agent set roots explicitly (V in the tool table), so the agent must (1) run `ui/tools/mac.sh sync`, (2) call `roots` with the Mac path. Edits are invisible to the analyzer until the next sync. That is the same sync step `mac.sh check` already pays, but it makes "analyze now" two calls, not one.

Plugin install on the agent box (skills only, recommended after the spike):

```
claude plugin install dart-and-flutter@anthropic-plugin-directory   # V string
claude plugin list
claude plugin uninstall dart-and-flutter@anthropic-plugin-directory # U exact remove string: check `claude plugin list` output
```

Expect its bundled `dart-mcp-server` entry to fail to start on the agent box (no `dart`; U, not tried) and to coexist with our own `dart` server under a plugin-prefixed name (U); the fix is to disable the plugin's MCP entry or accept one "failed" server in `/mcp`. If the earlier flutter/agent-plugins marketplace was ever added on a machine, remove it first (V commands: `claude plugin uninstall dart-flutter@dart-flutter`, `claude plugin marketplace remove dart-flutter`).

## 5. Rules and skills: what to copy, what not

- Rules are not auto-loaded by Claude Code; the docs say copy wanted ones into `CLAUDE.md` (V). There is exactly one: `flutter-hot-reload.md` (V, read in full): after any edit under `lib/**/*.dart`, find the running app via `dtd` and call `hot_reload` (UI/simple methods) or `hot_restart` (initState, main, global state), skip comments and non-`lib` files. For us it is wrong as written: the agent edits on the agent box, the app runs on the Mac from a synced copy, and most sessions have no running app. Adapt to: "if an app launched through the dart server is running on the Mac, run `mac.sh sync` then `hot_reload`". Put it in `ui/AGENTS.md` or the Flutter section of `AGENTS.md`, not CLAUDE.md (our CLAUDE.md is just `@AGENTS.md`); it is a doc/rule change owned by whoever owns those files, not this card.
- Skills: 25 folders, Claude loads only name/description until used (U on exact token cost; roughly 2 to 3k tokens of descriptions for the set is my estimate, U). A third are irrelevant to us (FFI, ffigen, CLI app, coverage collect, mocks, `dart-use-primary-constructors`). Useful: `flutter-add-widget-test`, `flutter-add-integration-test`, `flutter-fix-layout-issues`, `dart-run-static-analysis`, `dart-fix-runtime-errors`, `flutter-build-responsive-layout`. Risk: generated by a Gemini model (V header), advice may push Material, Provider-style architecture or `go_router` (U), which conflicts with our `WidgetsApp` plus own primitives and the no-new-package rule (ADR 0038; `ui/DEPENDENCIES.md` allow-list). Treat skills as hints; our `AGENTS.md` wins.
- Dart skills also live in https://github.com/dart-lang/skills (install via `npx skills add dart-lang/skills --skill '*' --agent universal --yes`, V from get-started, written for Copilot; an `npx` install writes into the repo or home, so out of scope for a docs-only pass).
- A11y agent: the docs mention a "Flutter Accessibility (a11y) agent" (V doc text) but the repo has no `agents/` directory (V: GitHub contents 404), so I could not read it (U where it lives).

## 6. How it differs from, and combines with, Marionette

(From the Marionette README read this turn, V; another agent is testing it, no overlap in verdicts.)

| | Dart MCP server + flutter_driver | Marionette |
|---|---|---|
| Maintainer | Dart/Flutter teams | LeanCode, Apache-2.0 |
| Scope | analyzer, tests, pub, LSP, hot reload, widget inspector, VM service, driver | app driving only: `get_interactive_elements`, `take_screenshots`, tap, enter_text, scroll_to, swipe, long_press, double_tap, pinch_zoom, `press_key`, hot reload/restart, `get_logs`, `set_device_config` (text scale, dark mode) |
| Needs in app | `enableFlutterDriverExtension()` + SDK package `flutter_driver` | `marionette_flutter` binding in debug builds (hosted package: new dependency) |
| Gesture reach | finders only, no coordinates, no swipe/pinch/press_key in the list | wider gesture set including `press_key` |
| Reports | none | optional session `steps.md`/`report.md` |
| Native OS UI | none | android/ios only |
| Maturity | experimental WIP | v1.0.0 two days old |

They overlap on tap/type/screenshot/hot reload and both talk to the VM service. Combination: Dart MCP for analyze/test/lsp/pub/inspector/runtime errors (nothing in Marionette does that); pick ONE driver for UI actions. Registering both gives two tool sets saying "hot_reload" and doubles schema tokens (U measure). Because Marionette adds a hosted package and the Dart driver does not, and Marionette has `press_key` and swipe, decide after the Marionette agent's finding on `PanelButton` visibility: if finders (text, ValueKey, semantic labels) are enough for our primitives, the driver is free; if not, Marionette's `get_interactive_elements` may be the only workable route.

## 7. Gains against our pain points, and costs

| Pain point | What the tooling gives | Confidence |
|---|---|---|
| Window run could not drive keys/clicks (macOS Accessibility) | `flutter_driver_command` tap/enter_text/scroll/screenshot run inside the Flutter app via the VM service, so no OS event synthesis, no Accessibility or Screen Recording grant (mechanism V README; works on macOS desktop U, README says "every platform"; finder-reachability of our custom primitives U: give `PanelButton` etc. a `ValueKey` or semantics label; no raw key events) | High mechanism, medium reach |
| Goldens differ across machines | No help. It does help indirectly: `run_tests` and the driver run only on the one Mac (already the rule). A cross-machine golden fix is a test-tooling question (Alchemist, handoff step 4), not this | None |
| Whole-tree rebuild and idle CPU | `hot_reload`/`hot_restart` remove cold rebuilds in a dev loop (V tools). No CPU/timeline tool is in the table (`vm_service` meta tool may expose service extensions, U); our `mac.sh measure` stays the measurement | Rebuild: medium; CPU: none |
| Agents cannot see the app | driver `screenshot`, `widget_inspector` summary tree, `get_runtime_errors`; today `mac.sh shot` + `pull-shot` does the screenshot via ssh/file copy | Medium: saves the copy step, adds the sync step |
| Analyzer/test loops cost an ssh round trip | one persistent stdio session: warm analysis server (V README: runs the analysis server, also custom_lint plugins), no SDK cold start per call; `run_tests` after `--enable run_tests` | Medium. Offset: the sync-before-analyze step (section 4) |

Costs: (1) Tool schema tokens: about 14 default tools plus prompt, `dtd` and `analyze_files` have long descriptions; no measurement (U). Reduce with `--disable cli` or listing only needed names, and Claude Code's deferred tool loading where available (U). (2) Setup: ssh wrapper, roots, sync, `main()` change plus pubspec line. (3) Maturity: "WIP/experimental", version `1.2.3-wip` on main, behaviour can change between SDKs; we pin the SDK to 3.50.3 which limits that. (4) Console lock: the app opens a window on the Mac console, so the lab rule "stop when the console is locked" (`mac.sh locked`) still applies; the MCP has no such check, so the agent must run `mac.sh locked` first (V rule in mac.sh and ADR 0038 item 4). (5) Two agents sharing one Mac and the shared SDK path: `UI_MAC_DIR` and port isolation exists in `mac.sh`; the MCP server has no such isolation (`launch_app` ports are random). Keep `launch_app` OFF at first and start the app with a `mac.sh` verb that sets `UI_MAC_DIR`, then `dtd connect`. (6) Concurrency note in README: `flutter clean`, `pub get` or build_runner while the app runs kills `flutter run` (V troubleshooting), which collides with `mac.sh check` running `pub get` in the same dir.

## 8. Security and permission boundary

What the server can do as the ssh user on the Mac (V tool table, read; effects U): `pub` runs `dart pub get`/`flutter pub add` (downloads packages, which run build hooks in modern Dart: arbitrary code, U); `run_tests` and `launch_app` execute project Dart code; `dart_fix`/`dart_format` rewrite files; `rip_grep_packages` downloads a ripgrep binary with a checksum (V changelog 1.2.3-wip); `vm_service` can call any service extension on a connected app. So the MCP effectively equals "run code in the Mac user's session". Boundaries to set:

1. A dedicated limited macOS account or the existing lab user, never the owner's desktop session (AGENTS.private.md GUI rule; V per brief). Use the key already used by `mac.sh`, but prefer a separate key with `command="..."`-restricted entry that can only run the wrapper (U, standard OpenSSH feature).
2. Server flags: leave `launch_app`, `run_tests` (enable only in the second step), `dart_fix`, `create_project` off; `--disable cli` hides pub-like CLI tools but `pub` is in `package_deps`, disable it too if the lockfile must not change (`pub get --enforce-lockfile` is the rule, V ADR 0038 item 3: `pub` could violate it, so disable `pub` or require `--enforce-lockfile` in the agent's rules).
3. Claude Code permissions: allow `mcp__dart__analyze_files`, `mcp__dart__lsp`, `mcp__dart__get_runtime_errors`, `mcp__dart__widget_inspector`, `mcp__dart__hot_reload`; keep `mcp__dart__flutter_driver_command`, `pub`, `run_tests` on "ask" (U exact permission-rule syntax: check current docs).
4. The driver extension is compiled out of release builds by the define (V); verify the DMG gates grep for `driver_extension` (U, a small card).
5. The server writes nothing outside the synced dir if roots point only there (U).
6. Prompt injection: the tool results include app logs and package text; treat as data.

## 9. Recommendation and ranked adoption order

The handoff order (plugin, Marionette, DESIGN.md, Widgetbook/Alchemist, palette) puts the plugin first. Revised, given the topology:

| Rank | Item | Verdict | Condition |
|---|---|---|---|
| 1 | Dart MCP server on the Mac over ssh stdio, read-only default (analyze_files, lsp, get_runtime_errors, widget_inspector, hot_reload), then driver | GO as a half-day spike, owner approval for the ssh key and wrapper | pass criteria: connect works over ssh; `roots` with the Mac path analyzes the synced copy; analysis loop faster than `mac.sh check`; a `ValueKey`ed `PanelButton` can be tapped and `screenshot` returns; schema token count measured |
| 2 | Marionette | decide on the other agent's result, as driver alternative, not both | see section 6 |
| 3 | Plugin skills (the agent box and worker host) | GO-LATER after 1, lightly: install, then keep only 5 to 6 useful skills in mind; do not let it override AGENTS.md | measure description tokens; accept one failing bundled MCP entry |
| 4 | Hot-reload rule | NO-GO as written; adapt per section 5 once there is a Mac-side dev loop | needs a `mac.sh` verb for "sync then hot reload" |
| 5 | `dart-lang/skills` via npx | NO-GO for now | duplicates plugin skills; writes files |

Open questions: exact removal string for the Anthropic-directory plugin; whether the plugin's bundled MCP entry harms a Dart-less machine; whether the driver extension finds our custom `PanelButton`s (semantic labels exist? U); `--force-roots-fallback` existence; MCP schema token totals; ssh stdio cleanliness; where the a11y agent lives.
