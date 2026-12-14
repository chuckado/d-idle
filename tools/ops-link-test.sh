#!/bin/sh
# Offline test for tools/ops.sh link --lane / status. Fake ops checkout and fake bot tree in a temp dir.
src=$(cd "$(dirname "$0")" && pwd)
t=$(mktemp -d) || exit 1
trap 'rm -rf "$t"' EXIT
ops=$t/ops bot=$t/bot
mkdir -p "$ops/claude/agents" "$ops/docs" "$bot/tools" "$bot/lanes/ui" "$bot/docs"
: >"$ops/AGENTS.private.md"; : >"$ops/local.env"; : >"$ops/claude/settings.json"; : >"$ops/docs/needs-you.md"
cp "$src/ops.sh" "$bot/tools/ops.sh"
echo "lane file" >"$bot/lanes/ui/CLAUDE.md"
export D2_OPS_DIR=$ops
fail=0
bad() { echo "FAIL: $*"; fail=1; }
run() { sh "$bot/tools/ops.sh" "$@"; }
f=$bot/CLAUDE.local.md
want1=$(printf '@%s/AGENTS.private.md\n' "$ops")

run link >/dev/null 2>&1
[ "$(cat "$f")" = "$want1" ] || bad "no --lane: not the single import line"
[ "$(wc -l <"$f")" -eq 1 ] || bad "no --lane: not exactly one line"

run link --lane ui >/dev/null 2>&1 || bad "--lane ui failed"
[ "$(cat "$f")" = "$want1
@lanes/ui/CLAUDE.md" ] || bad "--lane ui: wrong content"
run status 2>&1 | grep -qx 'lane ui' || bad "status does not print 'lane ui'"
cp "$f" "$t/before"
run link --lane ui >/dev/null 2>&1
cmp -s "$f" "$t/before" || bad "second link --lane ui changed the file"

run link --lane nosuch >/dev/null 2>"$t/err"; rc=$?
[ $rc -eq 2 ] || bad "--lane nosuch exit $rc, want 2"
cmp -s "$f" "$t/before" || bad "--lane nosuch changed CLAUDE.local.md"
[ "$(wc -l <"$t/err")" -eq 1 ] || bad "--lane nosuch: want one stderr line"

run link --lane ../x >/dev/null 2>&1; [ $? -eq 2 ] || bad "path-like lane accepted"

run link >/dev/null 2>&1
[ "$(cat "$f")" = "$want1" ] || bad "link without --lane after a lane did not return to one line"
run status 2>&1 | grep -q '^lane ' && bad "status prints a lane when none is set"

[ $fail -eq 0 ] && echo "ok ops-link-test"
exit $fail
