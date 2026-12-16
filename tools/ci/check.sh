#!/usr/bin/env bash
# Repo gate: hygiene, Proving Ground smoke (when its paths changed), gofmt, vet. Run from anywhere; exits non-zero on any failure.
# Usage: tools/ci/check.sh [--hygiene-only]
set -u
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
fail=0
bad() { echo "FAIL: $*"; fail=1; }

# Files to inspect: tracked plus untracked-not-ignored (so it works before commit).
files() { git ls-files -co --exclude-standard -z; }

# --- hygiene: never ship Blizzard bytes or secrets (gotcha 67) ---
while IFS= read -r -d '' f; do
  [ -e "$f" ] || continue
  case "$f" in
    *.mpq|*.MPQ|*.d2s|*.D2S|*.key|*.KEY) bad "forbidden file type: $f" ;;
    *.dc6|*.DC6|*.dcc|*.DCC|*.dt1|*.DT1) bad "game art file: $f (the watch art is read from the user's install at runtime, docs/paperdoll-art-build.md)" ;;
    internal/watch/web/*.png|internal/watch/web/*/*.png|*/web/art/*|*/cache/art/*) bad "art image in the tree: $f (art is never committed or embedded, docs/paperdoll-art-build.md)" ;;
    data/global/excel/*.txt|*/data/global/excel/*.txt) bad "extracted game table: $f" ;;
  esac
  case "$f" in
    */testdata/*|testdata/*) continue ;;
  esac
  sz=$(stat -c %s "$f")
  [ "$sz" -gt 1048576 ] && bad "file over 1 MB outside testdata: $f ($sz bytes)"
  case "$f" in
    docs/probes/*) [ "$sz" -gt 524288 ] && bad "probe result over 512 KB (cap it: d2drill -cap $f): $f ($sz bytes)" ;;
  esac
done < <(files)

# --- merge-lines.txt of the cards this branch touches must parse (tools/merge_lines_check.py) ---
python3 tools/merge_lines_check.py --changed || fail=1

# --- docs/cards.md is generated and not committed (TASK-116); only check the generator runs ---
python3 -I tools/backlog/cards_md.py --check || fail=1

# --- drift report as a warning only (tools/backlog/drift.py exits 0): tasks whose status disagrees with git ---
python3 -I tools/backlog/drift.py --summary || true

# --- card state of this branch's cards (result filled, boxes ticked or partial; tools/backlog/cardstate.py): WARN, CARDSTATE_STRICT=1 fails ---
python3 -I tools/backlog/cardstate.py || fail=1
for t in test_cardstate test_new_task test_check test_drift test_board; do
  python3 -I tools/backlog/$t.py >/dev/null 2>&1 || bad "tools/backlog/$t.py"
done

# --- d2d shim register (docs/d2d-deviations.md): every d2d branch outside the adapters needs a row ---
python3 -I tools/shims/check.py || fail=1
python3 -I tools/shims/test_check.py >/dev/null 2>&1 || bad "tools/shims/test_check.py"

# --- dark-launch ledger: every [dark-launch] knob has a row, no open row past its review-by date (docs/process/dark-launch.md) ---
python3 -I tools/darklaunch/check.py || fail=1
python3 -I tools/darklaunch/test_check.py >/dev/null 2>&1 || bad "tools/darklaunch/test_check.py"

# --- workflow lint (tools/ci/actionlint.sh): WARN only until clean on all workflows and CI has the binary; ACTIONLINT_STRICT=1 fails ---
bash tools/ci/actionlint.sh || fail=1

# --- runner labels: only job ui-mac of didle-release.yml may name labmac / self-hosted (public repo, fork PRs) ---
python3 -I tools/ci/runner_labels.py || fail=1
python3 -I tools/ci/test_runner_labels.py >/dev/null 2>&1 || bad "tools/ci/test_runner_labels.py"

# --- docs hygiene (docs/process/docs-hygiene.md): dead links and anchors, banner targets, stale generated blocks FAIL; overdue dark-launch rows and orphan docs WARN ---
python3 -I tools/ci/docs_hygiene.py || fail=1
python3 -I tools/ci/test_docs_hygiene.py >/dev/null 2>&1 || bad "tools/ci/test_docs_hygiene.py"

# --- lane manifest (tools/lanes/lanes.tsv): every tracked or changed file has one lane (FAIL); two code lanes in a branch and a card label that differs from its owns: lane (WARN) ---
python3 -I tools/lanes/check.py || fail=1
python3 -I tools/lanes/test_check.py >/dev/null 2>&1 || bad "tools/lanes/test_check.py"

# --- areas manifest vs lane manifest (tools/areas/areas.tsv against tools/lanes/lanes.tsv; red main 2026-12 areavault-knobs): an area line may not put a path in another lane than lanes.tsv does; every bot package has an area. tools/ci/test_areascheck.sh proves a mismatch fails. ---
if command -v go >/dev/null 2>&1; then
  if ! out=$(go test -count=1 ./tools/areas -run 'TestManifestIsWellFormed|TestEveryBotPackageHasAnArea' 2>&1); then bad "areas manifest vs lanes.tsv (tools/areas):"$'\n'"$out"; fi
fi

# --- contracts: headers, requirements, knob citations (docs/process/contracts-after-openspec.md 3.8) ---
python3 -I tools/contracts/check.py || fail=1
python3 -I tools/contracts/test_check.py >/dev/null 2>&1 || bad "tools/contracts/test_check.py"

# --- held-out seed register (data/seeds/heldout.json + heldout.d/*.json): a malformed register fails ---
python3 -I data/seeds/check.py || fail=1
python3 -I data/seeds/test_check.py >/dev/null 2>&1 || bad "data/seeds/test_check.py"

# --- branch ownership: changed files inside the card's owns:, ADR/decisions/GLOSSARY only with allow-adr (tools/ci/ownscheck.py) ---
# Owns findings and the ADR guard both fail (the 2026-12-01 rollout window has ended; the flag below is a no-op). main and non-agent branches are skipped.
python3 -I tools/ci/ownscheck.py --warn-owns-until 2026-12-01 || fail=1
python3 -I tools/ci/test_ownscheck.py >/dev/null 2>&1 || bad "tools/ci/test_ownscheck.py"

# --- threshold governance (P10, docs/process/threshold-governance.md): knob net count and evidence rows; the evidence-row half fails; the knob count is reported only (--report) ---
python3 -I tools/ci/knobbudget.py --report || fail=1
python3 -I tools/ci/test_knobbudget.py >/dev/null 2>&1 || bad "tools/ci/test_knobbudget.py"

# --- input layer I6: pointer call sites outside the adapters may fall, never rise (docs/design/input-i5-i7.md) ---
python3 -I tools/ci/pointercount.py || fail=1
python3 -I tools/ci/test_pointercount.py >/dev/null 2>&1 || bad "tools/ci/test_pointercount.py"

# --- combat engine: class and skill literals in internal/combat and internal/power may fall, never rise (card dlv-cleanup, DLVc) ---
python3 -I tools/ci/literalcount.py || fail=1
python3 -I tools/ci/test_literalcount.py >/dev/null 2>&1 || bad "tools/ci/test_literalcount.py"

# --- no decompiled game code or game data tables (docs/process/gamecode-guard.md) ---
tools/ci/gamecode_guard.sh || fail=1

# --- test heroes: templates valid; a card or ledger line naming a mechanics-only hero says so (docs/process/test-heroes.md) ---
python3 -I tools/hero-kit/herokit.py validate >/dev/null || { python3 -I tools/hero-kit/herokit.py validate; bad "tools/hero-kit validate"; }
python3 -I tools/hero-kit/herokit.py evidence-check >/dev/null || { python3 -I tools/hero-kit/herokit.py evidence-check; bad "tools/hero-kit evidence-check"; }
python3 -I -m unittest discover -s tools/hero-kit >/dev/null 2>&1 || bad "tools/hero-kit unit tests"
python3 -I tools/buildcatalog/check.py --check-index >/dev/null || { python3 -I tools/buildcatalog/check.py --check-index; bad "tools/buildcatalog check"; }
python3 -I -m unittest discover -s tools/buildcatalog >/dev/null 2>&1 || bad "tools/buildcatalog unit tests"

# --- watch UI panel contract: layered CSS, panel scope, no inline styles (tools/uilint, docs/ui-regression-plan.md) ---
go run ./tools/uilint >/dev/null 2>&1 || { go run ./tools/uilint; bad "tools/uilint (watch UI panel contract)"; }

# --- Proving Ground smoke (no game; review 2026-11-28 section 1.2): when the branch touches the runner, the scenario
# package, the Proving Ground tools or a scenario file, the prep half must still prepare and record four heroes on a
# fake d2d. PG_SMOKE=1 forces it; the marker line is required, not only the exit code. It sits above the --hygiene-only
# exit because the merge gate, the preflight and the light CI job stop there (review 12 D1: it ran in no automatic path).
# PG_BASE names the commit to diff against where the merge base is HEAD itself (a push to main: the head before the push). ---
pg_base=${PG_BASE:-$(git merge-base HEAD origin/main 2>/dev/null || git merge-base HEAD main 2>/dev/null || echo HEAD)}
git cat-file -e "$pg_base^{commit}" 2>/dev/null || pg_base=HEAD
pg_changed=$( { git diff --name-only "$pg_base" HEAD; git status --porcelain | cut -c4-; } 2>/dev/null |
  grep -E '^(cmd/d2scenario/|internal/scenario/|tools/provingground/|tools/ci/check\.sh$)' | head -1)
if [ -n "$pg_changed" ] || [ "${PG_SMOKE:-}" = 1 ]; then
  out=$(go run ./cmd/d2scenario smoke 2>&1)
  if echo "$out" | grep -Eq '^smoke: static [0-9]+ scenarios, prep 4, ledger 4, blocked 0$'; then
    echo "pg smoke ok: $(echo "$out" | grep -E '^smoke: static' | tail -1)"
  else
    bad "d2scenario smoke:"$'\n'"$out"
  fi
  bash tools/provingground/nightcheck_test.sh >/dev/null 2>&1 || bad "tools/provingground/nightcheck_test.sh"
  bash tools/provingground/pgenv_test.sh >/dev/null 2>&1 || bad "tools/provingground/pgenv_test.sh"
  bash tools/provingground/rowmetrics_test.sh >/dev/null 2>&1 || bad "tools/provingground/rowmetrics_test.sh"
fi

# --- build tables, combat profiles and the capability table agree (fable review 8; ratchet data/build-cap-ratchet.json) ---
# The first failure's output is kept and printed: a rerun that passes (one flaky run seen 2026-12-07) must not hide which table failed.
if ! out=$(go test -count=1 ./internal/plandata -run TestBuildTablesConsistent 2>&1); then bad "build data consistency (internal/plandata TestBuildTablesConsistent):"$'\n'"$out"; fi

# --- effective config (docs/process/effective-config.md): the app preset and the engine argv deliver every feature of
# release/features.json, and the lab default is the golden one. Offline, a few seconds; the failure names the feature and the knob. ---
if ! out=$(go run ./cmd/effcfg --app --check 2>&1 >/dev/null); then bad "effective config (release/features.json):"$'\n'"$out"; fi
if ! out=$(go test -count=1 ./internal/effcfg 2>&1); then bad "effective config tests (internal/effcfg):"$'\n'"$out"; fi

# --- Windows build gate (tools/ci/windows-check.sh; docs/process/red-main-prevention-2026-12-11.md): GOOS=windows vet and test compile of the Windows job's packages and the changed ones ---
if command -v go >/dev/null 2>&1; then
  if ! out=$(tools/ci/windows-check.sh 2>&1); then bad "windows-check (GOOS=windows vet / test compile):"$'\n'"$out"; fi
  python3 -I tools/ci/test_windows_check.py >/dev/null 2>&1 || bad "tools/ci/test_windows_check.py"
fi
# --- dated gates that trip in the next 72 h (WARN only, never a FAIL; tools/darklaunch/expiring.py) ---
python3 -I tools/darklaunch/expiring.py || true
python3 -I tools/darklaunch/test_expiring.py >/dev/null 2>&1 || bad "tools/darklaunch/test_expiring.py"

# --- wire check (card uiwirecheck): every path of the client's recorded replies is promised by the server's shape goldens ---
python3 -I ui/tools/test_wirecheck.py >/dev/null 2>&1 || bad "ui/tools/test_wirecheck.py"
if ! out=$(python3 -I ui/tools/wirecheck.py 2>&1); then bad "ui/tools/wirecheck.py:"$'\n'"$out"; fi

[ "${1:-}" = "--hygiene-only" ] && { [ $fail = 0 ] && echo "hygiene ok"; exit $fail; }

# --- gofmt ---
out=$(gofmt -l $(git ls-files -co --exclude-standard '*.go') 2>&1)
[ -n "$out" ] && bad "gofmt differs:"$'\n'"$out"

# --- vet ---
go vet ./... || bad "go vet"

# Opt-in (CROSSBUILD=1): windows+darwin vet/build of the shipped binaries; the full matrix is the ci.yml crossbuild job.
if [ "${CROSSBUILD:-}" = 1 ]; then tools/ci/crossbuild.sh --quick || fail=1; fi

[ $fail = 0 ] && echo "check ok"
exit $fail
