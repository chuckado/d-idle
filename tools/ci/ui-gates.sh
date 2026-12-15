#!/bin/bash
# Static UI gates: pub get --enforce-lockfile, dart format --set-exit-if-changed, flutter analyze, flutter test (ui/).
# Not run by tools/ci/check.sh; the ui job in .github/workflows/ci.yml runs it (non-blocking, docs/ci.md). Needs a Flutter SDK.
# UI_GATES_MAC=1 runs the same four steps on the lab Mac through ui/tools/mac.sh (sync + check).
# UI_GATES_NO_GOLDEN=1 (the GitHub job) runs flutter test without the files that use matchesGoldenFile: goldens are not verified on Linux fonts (U).
#   --touches-ui BASE     exit 0 when the diff BASE..HEAD touches a path whose lane is ui in tools/lanes/lanes.tsv
#   --touches-ui-path P   same for one path (used by the check below)
#   --check-workflow      exit 1 unless ci.yml has a non-blocking ui job scoped by that manifest (run by the checks job)
set -u
cd "$(dirname "$0")/../.."

# Reads paths on stdin; exit 0 when one of them has lane ui. Longest matching prefix wins, as in tools/lanes/check.py.
any_ui() {
	awk -F'\t' '
		FNR == NR { if ($0 !~ /^#/ && NF >= 2) { pre[++n] = $1; lane[n] = $2 } next }
		{ best = ""; bl = ""
		  for (i = 1; i <= n; i++)
			if (($0 == pre[i] || (substr(pre[i], length(pre[i])) == "/" && index($0, pre[i]) == 1)) && length(pre[i]) > length(best)) { best = pre[i]; bl = lane[i] }
		  if (bl == "ui") found = 1 }
		END { exit !found }' tools/lanes/lanes.tsv -
}

case ${1:-} in
--touches-ui)
	git diff --name-only "${2:?base}" HEAD | any_ui
	exit $? ;;
--touches-ui-path)
	echo "${2:?path}" | any_ui
	exit $? ;;
--check-workflow)
	exec python3 -I - <<'PY'
import re, subprocess, sys
wf = open(".github/workflows/ci.yml").read()
bad = []

def job(name):
    m = re.search(r"^  %s:\n((?:    .*\n|[ \t]*\n|  #.*\n)*)" % name, wf, re.M)
    return m.group(1) if m else None

ui = job("ui")
if ui is None:
    bad.append("no ui job in ci.yml")
else:
    if not re.search(r"^    continue-on-error: true$", ui, re.M):
        bad.append("ui job is not continue-on-error: true")
    if not re.search(r"^    if: needs\.changes\.outputs\.ui == 'true'$", ui, re.M):
        bad.append("ui job has no job-level if on the changes output")
    if "tools/ci/ui-gates.sh" not in ui:
        bad.append("ui job does not run tools/ci/ui-gates.sh")
    if re.search(r"^\s*- uses: (?!actions/checkout@)", ui, re.M):
        bad.append("ui job uses an action other than actions/checkout")
ch = job("changes")
if ch is None or "ui-gates.sh --touches-ui" not in ch:
    bad.append("changes job missing or does not call ui-gates.sh --touches-ui")
if re.search(r"^\s+paths(-ignore)?:", wf.split("\njobs:")[0], re.M):
    bad.append("an on.paths filter is set (a skipped workflow leaves a required check pending)")
if "^(docs/|backlog/|ui/|experiments/|" not in wf:
    bad.append("test job scope does not skip ui/ and experiments/")
for need in ("release", "notify-failure"):
    j = job(need)
    if j and re.search(r"needs:.*\bui\b", j):
        bad.append(need + " needs ui")

# the path source is the manifest: every ui row must be seen as ui, other lanes must not
rows = [l.rstrip("\n").split("\t") for l in open("tools/lanes/lanes.tsv") if l.strip() and not l.startswith("#")]
uirows = [r[0] for r in rows if r[1] == "ui"]
if not uirows:
    bad.append("lanes.tsv has no ui rows")

def touches(path):
    return subprocess.run(["bash", "tools/ci/ui-gates.sh", "--touches-ui-path", path]).returncode == 0

for r in uirows:
    p = r + "x" if r.endswith("/") else r
    if not touches(p):
        bad.append("manifest ui path not seen as ui: " + p)
for p in ("internal/x.go", "docs/INDEX.md", "backlog/tasks/x.md", ".github/workflows/ci.yml"):
    if touches(p):
        bad.append("non-ui path seen as ui: " + p)
if bad:
    print("ui job check FAILED:\n  " + "\n  ".join(bad))
    sys.exit(1)
print("ui job check: ok")
PY
	;;
esac

if [ "${UI_GATES_MAC:-}" = 1 ]; then
	ui/tools/mac.sh sync && ui/tools/mac.sh check
	exit $?
fi
cd ui
test_cmd="flutter test"
if [ "${UI_GATES_NO_GOLDEN:-}" = 1 ]; then
	files=$(grep -rL matchesGoldenFile --include='*_test.dart' test)
	[ -n "$files" ] || { echo "FAIL: no non-golden tests found"; exit 1; }
	test_cmd="flutter test $(echo $files)"
fi
for step in "flutter pub get --enforce-lockfile" "dart format --set-exit-if-changed ." "flutter analyze" "$test_cmd"; do
	echo "== $step"
	$step || { echo "FAIL: $step"; exit 1; }
done
echo "ui gates: PASS"
