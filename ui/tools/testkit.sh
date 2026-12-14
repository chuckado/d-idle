#!/bin/bash
# Runs the d.idle window against fixture data, no bot needed: the uishots fixture viewer (real-looking hero, quests, vault with
# item art in tabs-art mode) behind testkit_proxy.py (adds /api/events). Loopback only, ports without a probe-then-bind race (B8), dummy token in a 0600 file (never argv).
# Usage (repo root or anywhere): ui/tools/testkit.sh [--bin PATH-to-uishots] [--print-only]
#   --bin  a prebuilt uishots (default: `go build` of ./tools/uishots into a temp dir; needs Go). Run from a repo checkout: the
#          viewer reads internal/watch/testdata by relative path, so the script cds to the repo root (or UISHOTS_ROOT).
# Prints the `open` line, then runs until Ctrl-C (the trap stops both servers). On macOS and Linux only.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
root=${UISHOTS_ROOT:-$(cd "$here/../.." && pwd)}
bin=""
while [ $# -gt 0 ]; do case $1 in --bin) bin=$2; shift 2 ;; *) echo "usage: $0 [--bin uishots]" >&2; exit 2 ;; esac; done
umask 077; tmp=$(mktemp -d); chmod 700 "$tmp"
pids=""
trap 'for p in $pids; do kill "$p" 2>/dev/null || true; done; rm -rf "$tmp"' EXIT INT TERM
if [ -z "$bin" ]; then
	command -v go >/dev/null || { echo "no Go and no --bin: pass --bin /path/to/uishots" >&2; exit 2; }
	(cd "$root" && go build -o "$tmp/uishots" ./tools/uishots)
	bin=$tmp/uishots
fi
cd "$root"
# No free-port TOCTOU: the proxy binds port 0 itself and prints the port it got. The viewer (a Go server that binds its own address) is
# started on a probed port and kept only if our own child is still alive once it answers; a foreign listener makes the bind fail and the
# child exit, so we retry on another port. Both servers bind 127.0.0.1 only.
viewer=""
for _ in 1 2 3 4 5; do
	port=$(python3 -I -c 'import socket;s=socket.socket();s.bind(("127.0.0.1",0));print(s.getsockname()[1]);s.close()')
	"$bin" serve --addr 127.0.0.1:$port >"$tmp/viewer.log" 2>&1 & vp=$!
	for _ in 1 2 3 4 5 6 7 8 9 10; do
		kill -0 $vp 2>/dev/null || break
		curl -sf "http://127.0.0.1:$port/api/config" >/dev/null && break
		sleep 1
	done
	sleep 1  # a foreign listener can answer before our child's failed bind is noticed
	if kill -0 $vp 2>/dev/null && curl -sf "http://127.0.0.1:$port/api/config" >/dev/null; then viewer=$vp; pids="$pids $vp"; break; fi
	kill $vp 2>/dev/null || true; wait $vp 2>/dev/null || true
done
[ -n "$viewer" ] || { echo "viewer did not start on a free port; see $tmp/viewer.log" >&2; cat "$tmp/viewer.log" >&2; exit 1; }
python3 -I "$here/testkit_proxy.py" http://127.0.0.1:$port 0 5 >"$tmp/proxy.out" 2>"$tmp/proxy.log" & pids="$pids $!"
pport=""
for _ in 1 2 3 4 5 6 7 8 9 10; do
	pport=$(sed -n 's/^PORT //p' "$tmp/proxy.out" 2>/dev/null | head -n 1)
	[ -n "$pport" ] && break; sleep 1
done
[ -n "$pport" ] || { echo "proxy did not start; see $tmp/proxy.log" >&2; cat "$tmp/proxy.log" >&2; exit 1; }
for _ in 1 2 3 4 5 6 7 8 9 10; do curl -sf "http://127.0.0.1:$pport/api/config" >/dev/null && break; sleep 1; done
# the viewer's vault state is the last ?vault= seen: select the grid-with-art mode before the app opens
curl -sf "http://127.0.0.1:$pport/api/vault?vault=tabs-art&limit=1" >/dev/null || { echo "viewer did not answer; see $tmp/viewer.log" >&2; cat "$tmp/viewer.log" >&2; exit 1; }
echo testkit >"$tmp/token"; chmod 600 "$tmp/token"
echo "Fixture server up (loopback $pport). Run this in another terminal on the same machine:"
echo "open -n --env DIDLE_UI_ADDR=http://127.0.0.1:$pport --env DIDLE_UI_TOKEN_FILE=$tmp/token -a ${TESTKIT_APP:-/Applications/d.idle-ui.app}"
echo "(Ctrl-C here stops the servers.)"
wait
