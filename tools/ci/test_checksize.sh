#!/usr/bin/env bash
# The 1 MB file rule in tools/ci/check.sh exempts only the generated docs/BACKLOG.md.
# Runs the real size_exempt function (extracted from check.sh) and the same size test on 1.1 MB files in a scratch dir.
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)" || exit 1
grep -qF 'size_exempt "$f" && bad "file over 1 MB' tools/ci/check.sh || { echo "FAIL: check.sh size rule does not call size_exempt"; exit 1; }
eval "$(sed -n '/^# size-exempt-begin/,/^# size-exempt-end/p' tools/ci/check.sh)"
d=$(mktemp -d) || exit 1
trap 'rm -rf "$d"' EXIT
head -c 1153434 /dev/zero > "$d/big"
over() { # path: would the rule flag a 1.1 MB file at this path
  local sz; sz=$(stat -c %s "$d/big")
  [ "$sz" -gt 1048576 ] && ! size_exempt "$1"
}
over docs/BACKLOG.md && { echo "FAIL: 1.1 MB docs/BACKLOG.md is flagged"; exit 1; }
over docs/other.md || { echo "FAIL: 1.1 MB docs/other.md is not flagged"; exit 1; }
over sub/docs/BACKLOG.md || { echo "FAIL: nested BACKLOG.md exempted"; exit 1; }
echo "ok: checksize"
