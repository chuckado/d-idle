# Dart MCP server spike (2026-12-13, card dartmcp)

> status: spike result. Tags: V = run this session, S = secondary (docs or man pages), U = unverified. Spec: `docs/research/flutter-agent-tooling-2026-12-13.md`.

## 1. Result in one paragraph

`dart mcp-server` (Dart 3.14.3, server package `dart_mcp_server` 1.2.2) runs on the lab Mac mini and is reached from the agent box over ssh stdio with a dedicated, restricted key. The wrapper runs it inside a macOS `sandbox-exec` profile, so the server and any test code it starts can write only under `~/maclab/dartmcp`, cannot read the ssh keys or personal folders, and reach only localhost, DNS and tcp 443. `run_tests` is on; app launch, package installs, `dart fix`, `dart format`, project creation, `vm_service` and `flutter_driver_command` are off. Stdio is clean. The speed gain over `mac.sh check` is small on this project (section 4). Recommendation: KEEP, optional (section 7).

## 2. What was set up where (V)

| Where | What |
|---|---|
| Agent box | key pair `~/.ssh/id_ed25519_dartmcp` (ed25519, no passphrase, used only for this); user-scope MCP server `dart` in `~/.claude.json` |
| Lab Mac | `~/maclab/dartmcp/wrapper.sh` (copy of `ui/tools/dartmcp-wrapper.sh`), `~/maclab/dartmcp/ui` (synced copy of `ui/`) |
| Lab Mac `~/.ssh/authorized_keys` | ONE line appended (backup `authorized_keys.bak-dartmcp-20261213` next to it) |

authorized_keys diff (append only, key shortened; the Mac user's absolute home path is required, `command=` does not expand `~`):

```
5a6
> restrict,command="<mac home>/maclab/dartmcp/wrapper.sh" ssh-ed25519 AAAA... dartmcp-restricted
```

`restrict` turns off pty, port, agent and X11 forwarding and `~/.ssh/rc`. Checks (V): a different remote command (`cat /etc/hosts`) still started the MCP server, not the command; `ssh -tt` gave "PTY allocation request failed"; `-L` forwarding: not probed with a live connection (S: `restrict`).

Sync of the code: `UI_MAC_DIR=maclab/dartmcp ui/tools/mac.sh sync`, then once `UI_MAC_DIR=maclab/dartmcp ui/tools/mac.sh pub` (pub get runs OUTSIDE the sandbox, because the wrapper's server never gets pub/pub-get as a tool). Own dir, so no clash with other UI agents.

Registration (V, `claude mcp get dart` says Connected):

```
claude mcp add --scope user --transport stdio dart -- ssh -T -i ~/.ssh/id_ed25519_dartmcp -o IdentitiesOnly=yes -o BatchMode=yes <mac-alias>
```

`-T` matters: without it ssh prints "Pseudo-terminal will not be allocated" on stderr (harmless to MCP framing, but noise).

## 3. Flags and the sandbox (V: `dart mcp-server --help` on the Mac)

Real flags: `--dart-sdk`, `--flutter-sdk`, `--log-file`, `-x/--disable`, `--enable`, `--tools` (deprecated), `--version`. `--force-roots-fallback` does NOT exist. `--disable` by name wins over `--enable`.

Wrapper command: `dart mcp-server --enable run_tests --disable launch_app stop_app dart_fix dart_format pub create_project pub_dev_search flutter_driver_command vm_service list_devices get_active_location` (each as its own `--disable`), under `nice -n 10` and a 2 h `alarm` (perl; macOS has no `timeout`).

Tools left on (11, V tools/list): `analyze_files`, `lsp`, `run_tests`, `roots`, `rip_grep_packages`, `read_package_uris`, `dtd`, `widget_inspector`, `get_runtime_errors`, `hot_reload`, `hot_restart`. The last five act only on an app someone else started and connected through DTD; the server cannot start one.

Sandbox profile (V, probe test run through `run_tests`): file writes denied except `~/maclab/dartmcp`, `/private/tmp`, `/private/var/folders`, the Flutter SDK `bin/cache`, `~/.pub-cache`, `~/.config/flutter`, `~/.dart-tool`; reads denied for `~/.ssh`, `~/.config` (except `flutter`), Documents, Desktop, Downloads, Keychains and the owner's other service dir; outbound network denied except localhost, unix sockets, tcp 443 and udp 53. A test file run through the MCP reported: ssh key read denied, config read denied, home write denied, Flutter SDK write denied, `~/maclab/dartmcp` write allowed. A direct connection to port 80 was not observed (U).

Two surprises (V): (1) `dart mcp-server` is not bundled with the SDK: the launcher resolves `dart_mcp_server` from pub.dev (cached in `~/.pub-cache`, 1.2.2) and fails with "Got socket error trying to find package" when it cannot reach pub.dev, so tcp 443 had to stay open. (2) `run_tests` runs `flutter pub get` itself, so a synced `pubspec.yaml` decides which packages get downloaded; that is why 443 and the pub cache are writable. Treat the synced pubspec as trusted as long as it comes from our repo.

## 4. Results (V, one run, lab Mac, ~/maclab/dartmcp/ui)

| Item | Result |
|---|---|
| Server start (ssh + `initialize`) | 0.5 s |
| `tools/list` | 11 tools, 14,797 chars (about 3.7k tokens at 4 chars/token; `run_tests` alone is 5,561; the default set incl. `pub_dev_search` was 12 tools, 16,704) |
| `analyze_files`, first call | 1.1 s, "No errors" |
| `analyze_files`, warm | under 10 ms |
| Warm, after a file with an error was created on the Mac | error reported, then "No errors" after deleting it (the server watches files, no re-sync call needed for edits made on the Mac) |
| For comparison `flutter analyze` on the Mac (analysis cache already warm) | 0.5 to 1.0 s ("ran in"), 1.3 to 1.8 s with ssh |
| `run_tests` of `test/contrast_test.dart` | all passed; 3.5 s the first time, 1.2 s after |
| For comparison `flutter test test/contrast_test.dart` over ssh | 1.3 s |
| `launch_app`, `pub`, `dart_fix` | "No tool registered with the name ..." (isError) |
| Root outside the roots (`.../Documents`) | refused: "Invalid root ... must be under one of the registered project roots" |
| stdio cleanliness | every stdout line was JSON-RPC; only stderr noise was the pty warning (gone with `-T`) |
| `get_runtime_errors` without an app | "Not connected to the Dart Tooling Daemon"; app tools not run (no app started) |

Roots (V): Claude Code sends the agent-box path as root, which does not exist on the Mac. The agent must call `roots` with `{"command":"add","uris":["file://<mac home>/maclab/dartmcp/ui"]}` once per session, and pass `roots:[{"root":"file://<same>"}]` in tool calls. The roots check is client-controlled: `roots add` of the whole home was accepted and an analysis of the Flutter SDK dir then took 70 s. The sandbox, not the roots check, is the boundary; files outside the deny list are readable by the analyzer.

## 5. Security notes

- The key can only start the wrapper (V). Anything that gets the private key can run `dart mcp-server` under the sandbox, nothing else; it cannot read the owner's other keys or write outside the dedicated dir (V).
- Residual risk: `run_tests` executes whatever test code is in the synced tree, with network on 443. A hostile test could send readable files (anything outside the deny list, such as the source tree and the Flutter SDK) to an https host. Only sync trees from our repo.
- `sandbox-exec` is deprecated by Apple but works on this macOS (V).
- The wrapper lives in the repo, the installed copy must be refreshed by hand (`scp ui/tools/dartmcp-wrapper.sh <mac>:maclab/dartmcp/wrapper.sh`).
- Shell script for the Mac only; no Go or path code changed.

## 6. Removal

```
claude mcp remove dart -s user
rm ~/.ssh/id_ed25519_dartmcp ~/.ssh/id_ed25519_dartmcp.pub          # agent box
# Mac: delete the single authorized_keys line ending in "dartmcp-restricted", or restore authorized_keys.bak-dartmcp-20261213
# Mac: rm -rf ~/maclab/dartmcp
```

## 7. Recommendation

KEEP, optional. Gains: a persistent analyzer with structured diagnostics and `lsp` (hover, symbols), structured test output, no per-call SDK startup, and a fixed small tool surface. Not gains: on this small project `flutter analyze` is already about one second and a test file about 1.3 s over ssh, so wall time barely moves; `mac.sh check` stays the gate (it also runs `dart format` and the full test suite, which the MCP leaves off). Cost: about 3.7k tokens of tool schema per session that loads it (`run_tests` is 5.5 KB of it; a registration scoped to UI agents only is better than user scope for everyone), one sync-and-roots step per session. UI agents that iterate on analyzer errors in a loop should use it; others need not. Marionette stays the app-driving route; `flutter_driver_command` is disabled.
