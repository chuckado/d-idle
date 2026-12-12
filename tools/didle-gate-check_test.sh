#!/usr/bin/env bash
# Offline test of tools/didle-gate-check.sh with fake evidence trees, and that the workflow calls the gates.
set -u
root=$(cd "$(dirname "$0")/.." && pwd); s=$root/tools/didle-gate-check.sh
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
fail=0
cd "$tmp"; mkdir -p docs/probes docs/releases release
mkrel() { printf '{"version":"0.1.7","seq":8,"channel":"%s"}\n' "$1" > release/release.json; }
cat > release/gates.json <<'J'
{"schema":1,"soaked_version":"0.1.6","gates":[
 {"id":"G1","title":"a","files":["docs/probes/a-*.md"],"marker":"^GATE G1: MET"},
 {"id":"G2","title":"b","files":["docs/probes/b-{soaked}-rc-bound-*.md","docs/probes/b-{soaked}-standin-*.md"],"marker":"^GATE G2: MET"},
 {"id":"G8","title":"notes","files":["docs/releases/{version}.md"],"marker":null}]}
J
run() { bash "$s" didle-v0.1.7 >out 2>err; echo $? > rc; }
want() { [ "$(cat rc)" = "$1" ] || { echo "FAIL: exit $(cat rc), want $1 ($2)"; cat out err; fail=1; }; }
line() { grep -Eq "$1" out || { echo "FAIL: output lacks /$1/"; cat out; fail=1; }; }

mkrel stable; run; want 1 "all missing, stable"; line '^G1 +MISSING'; line '^G8 +MISSING'
mkrel rc; run; want 0 "all missing, rc only warns"; grep -q warning err || { echo "FAIL: no warning"; fail=1; }
echo "GATE G1: MET" > docs/probes/a-1.md; : > docs/releases/0.1.7.md; : > docs/probes/b-0.1.6-rc-bound-x.md
mkrel stable; run; want 0 "partial passes"; line '^G1 +MET'; line '^G2 +PARTIAL'; line '^G8 +MET'
echo "GATE G2: MET" > docs/probes/b-0.1.6-rc-bound-x.md; run; line '^G2 +PARTIAL'  # the stand-in write-up is still missing
echo "GATE G2: MET" > docs/probes/b-0.1.6-standin-y.md; run; want 0 "all met"; line '^G2 +MET'; line 'missing=0 partial=0'
echo "no marker" > docs/probes/b-0.1.6-standin-y.md; run; line '^G2 +PARTIAL'; echo "GATE G2: MET" > docs/probes/b-0.1.6-standin-y.md
echo "x" > docs/probes/b-0.1.6-other.md; run; line '^G2 +MET'; rm docs/probes/b-0.1.6-other.md
echo "no marker" > docs/probes/a-2.md; run; line '^G1 +PARTIAL'
rm docs/releases/0.1.7.md; run; want 1 "notes missing, stable"
bash "$s" didle-v0.1.8 >out 2>err; [ $? = 2 ] || { echo "FAIL: tag/version mismatch not refused"; fail=1; }
bash "$s" nonsense >out 2>err; [ $? = 2 ] || { echo "FAIL: bad tag accepted"; fail=1; }

# ship digest: report-only unless gates.json says blocking
export SHIP_DIGEST=aaaaaaaaaaaa
mkrel stable; echo "GATE G2: MET" > docs/probes/b-0.1.6-standin-y.md; echo "GATE G2: MET" > docs/probes/b-0.1.6-rc-bound-x.md; : > docs/releases/0.1.7.md
run; want 0 "no ship_digest recorded"; line 'ship digest: aaaaaaaaaaaa \(no ship_digest'
jq '.ship_digest="aaaaaaaaaaaa"' release/gates.json > g && mv g release/gates.json; run; want 0 "digest match"; line 'ship digest: aaaaaaaaaaaa matches'
jq '.ship_digest="bbbbbbbbbbbb"' release/gates.json > g && mv g release/gates.json; run; want 0 "mismatch is report-only"; line '^WARN ship digest aaaaaaaaaaaa differs'
jq '.ship_digest_blocking=true' release/gates.json > g && mv g release/gates.json; run; want 1 "blocking flag set"
mkrel rc; run; want 0 "blocking applies to stable only"
unset SHIP_DIGEST

# the real data parses and the workflow runs both checks
cd "$root"
jq -e '(.gates[]|select(.id=="G5").files)==["docs/probes/update-drill-real-*.md"] and (.gates[]|select(.id=="G2").files|all(test("rc-bound|standin")))' release/gates.json >/dev/null || { echo "FAIL: G2/G5 globs not narrowed"; fail=1; }
jq -e '.ship_digest_blocking == false' release/gates.json >/dev/null || { echo "FAIL: ship_digest_blocking must be false in 0.1.8"; fail=1; }
jq -e '.config_hash and (.gates | length == 8)' release/gates.json >/dev/null || { echo "FAIL: release/gates.json shape"; fail=1; }
jq -e '.gates[] | select(.id=="G4") | (.files[0] | test("windows-smoke")) and (.files | length == 1)' release/gates.json >/dev/null || { echo "FAIL: G4 must need the Windows smoke only"; fail=1; }
grep -q 'effcfg --app --check' .github/workflows/didle-release.yml || { echo "FAIL: workflow lacks effcfg check"; fail=1; }
grep -q 'didle-gate-check.sh' .github/workflows/didle-release.yml || { echo "FAIL: workflow lacks gate check"; fail=1; }
# sign and draft sit behind build, which runs although mac/mac-sign are skipped on a tag push: without a status function GitHub skips them too (run 48937721000)
for j in sign draft; do
  l=$(awk -v j="$j" '$0 == "  " j ":" {f=1; next} f && /^    if:/ {print; exit}' .github/workflows/didle-release.yml)
  case "$l" in *"!cancelled()"*"needs.build.result == 'success'"*) ;; *) echo "FAIL: $j if lacks !cancelled() and needs.build.result"; fail=1;; esac
done
[ $fail = 0 ] && echo "didle-gate-check_test: ok"; exit $fail
