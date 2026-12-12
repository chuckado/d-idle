#!/usr/bin/env bash
# Offline test of tools/didle-release-meta.sh (stable vs rc draft flags, tag guard) and that the workflow uses it.
set -u
cd "$(dirname "$0")/.."
s=tools/didle-release-meta.sh
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
fail=0
mk() { printf '{"version":"%s","seq":7,"channel":"%s"%s,"min_updatable_from":"0.1.0","data_schema":1}\n' "$1" "$2" "${3:-}" > "$tmp/r.json"; }
ok()  { "$@" >"$tmp/out" 2>"$tmp/err" || { echo "FAIL (want ok): $*"; cat "$tmp/err"; fail=1; }; }
bad() { "$@" >"$tmp/out" 2>"$tmp/err" && { echo "FAIL (want error): $*"; fail=1; }; }
has() { grep -qx "$1" "$tmp/out" || { echo "FAIL: output lacks $1"; fail=1; }; }
hasnt() { ! grep -q -e "$1" "$tmp/out" || { echo "FAIL: output has $1"; fail=1; }; }

mk 0.1.6 stable
ok bash $s didle-v0.1.6 "$tmp/r.json" --dry-run
has channel=stable; has prerelease=false; ! grep -q -e '--prerelease' "$tmp/out" || { echo FAIL; fail=1; }; grep -q -- '--draft' "$tmp/out" || { echo "FAIL: not a draft"; fail=1; }
mk 0.1.7 rc
ok bash $s didle-v0.1.7 "$tmp/r.json" --dry-run
has channel=rc; has prerelease=true; grep -q -- '--prerelease' "$tmp/out" || { echo "FAIL: rc without --prerelease"; fail=1; }
mk 0.1.6 stable ',"prerelease":true'
ok bash $s didle-v0.1.6 "$tmp/r.json"; has prerelease=true
mk 0.1.6 rc ',"prerelease":false'
bad bash $s didle-v0.1.6 "$tmp/r.json"
mk 0.1.6 stable ',"prerelease":"no"'
bad bash $s didle-v0.1.6 "$tmp/r.json"
mk 0.1.6 beta
bad bash $s didle-v0.1.6 "$tmp/r.json"
mk 0.1.6 stable
bad bash $s didle-v0.1.7 "$tmp/r.json"
bad bash $s didle-v0.1.6-rc1 "$tmp/r.json"
bad bash $s v0.1.6 "$tmp/r.json"

ver=$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' release/release.json); [ -n "$ver" ] || { echo "FAIL: no version in release.json"; fail=1; }
bad bash $s didle-v0.0.0 release/release.json
ok bash $s "didle-v$ver" release/release.json; ch=$(sed -n 's/.*"channel": *"\([a-z]*\)".*/\1/p' release/release.json); has channel=$ch; if [ "$ch" = rc ]; then has prerelease=true; else has prerelease=false; fi
# the workflow must take channel and prerelease from the script, not from its own jq or a channel comparison
w=.github/workflows/didle-release.yml
grep -q 'tools/didle-release-meta.sh' $w || { echo "FAIL: workflow does not call didle-release-meta.sh"; fail=1; }
grep -q 'needs.build.outputs.prerelease' $w || { echo "FAIL: draft job ignores the prerelease output"; fail=1; }
grep -q '"\$CHANNEL" = rc' $w && { echo "FAIL: workflow still hard-codes the rc check"; fail=1; }
if command -v actionlint >/dev/null; then actionlint $w || fail=1; fi
[ $fail = 0 ] && echo "didle-release-meta_test: ok"
exit $fail
