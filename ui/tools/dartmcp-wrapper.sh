#!/bin/bash
# Forced command for the dedicated ssh key id_ed25519_dartmcp on the lab Mac (docs/research/dart-mcp-spike-2026-12-13.md).
# Installed as ~/maclab/dartmcp/wrapper.sh; authorized_keys line: restrict,command="$HOME/maclab/dartmcp/wrapper.sh" <pubkey>.
# Runs `dart mcp-server` over stdio inside a macOS sandbox: writes only under ~/maclab/dartmcp and temp dirs, no read of
# ssh keys or personal folders, network only localhost + tcp 443 + DNS (the launcher checks pub.dev at start), run_tests ON, mutating or app-launching tools OFF.
# stdout belongs to the MCP stream: nothing else may print there (diagnostics go to stderr or the log).
set -eu
H=$HOME
W=$H/maclab/dartmcp
FL=$H/maclab/flutterspike/flutter
export PATH=$FL/bin:$PATH CI=1 DART_SUPPRESS_ANALYTICS=true FLUTTER_SUPPRESS_ANALYTICS=true
cd "$W/ui" 2>/dev/null || cd "$W"
PROFILE='(version 1)
(allow default)
(deny file-write*)
(allow file-write* (subpath (param "W")) (subpath "/private/tmp") (subpath "/private/var/folders") (subpath (param "FLC")) (subpath (param "PC")) (subpath (param "DT")) (subpath (param "FCFG")) (literal "/dev/null") (literal "/dev/tty"))
(deny file-read* (subpath (param "SSH")) (subpath (param "CFG")) (subpath (param "DOC")) (subpath (param "DESK")) (subpath (param "DL")) (subpath (param "KC")) (subpath (param "OC")))
(allow file-read* (subpath (param "FCFG")))
(deny network-outbound)
(allow network-outbound (remote ip "localhost:*") (remote unix-socket) (remote tcp "*:443") (remote udp "*:53"))'
# Tools: run_tests on; everything that installs packages, rewrites files, launches/stops apps, or injects code is off.
# `--disable` wins over `--enable`; names verified with `dart mcp-server --help` (Dart 3.14.3).
exec nice -n 10 perl -e 'alarm 7200; exec @ARGV' sandbox-exec -D W="$W" -D FLC="$FL/bin/cache" -D PC="$H/.pub-cache" -D DT="$H/.dart-tool" \
  -D SSH="$H/.ssh" -D CFG="$H/.config" -D FCFG="$H/.config/flutter" -D DOC="$H/Documents" -D DESK="$H/Desktop" -D DL="$H/Downloads" -D KC="$H/Library/Keychains" -D OC="$H/openclaw-host" \
  -p "$PROFILE" \
  "$FL/bin/dart" mcp-server --enable run_tests \
  --disable launch_app --disable stop_app --disable dart_fix --disable dart_format --disable pub --disable create_project --disable pub_dev_search \
  --disable flutter_driver_command --disable vm_service --disable list_devices --disable get_active_location
