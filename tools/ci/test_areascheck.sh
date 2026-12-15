#!/usr/bin/env bash
# The areas/lanes consistency check in tools/ci/check.sh must fail on a lanes.tsv row that disagrees with areas.tsv.
# Temporarily edits tools/lanes/lanes.tsv in place (restored by trap), so do not run it beside another check of this tree.
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)" || exit 1
cmd="go test -count=1 ./tools/areas -run 'TestManifestIsWellFormed|TestEveryBotPackageHasAnArea'"
grep -qF "$cmd" tools/ci/check.sh || { echo "FAIL: tools/ci/check.sh no longer runs: $cmd"; exit 1; }
lanes=tools/lanes/lanes.tsv
bak=$(mktemp) || exit 1
cp "$lanes" "$bak"
trap 'cp "$bak" "$lanes"; rm -f "$bak"' EXIT
eval "$cmd" >/dev/null 2>&1 || { echo "FAIL: areas check is red on the unmodified tree"; exit 1; }
# internal/env/tuning_vault.go is in area bot/vault; moving it to lane core is the 2026-12 mismatch.
sed -i 's#^internal/env/tuning_vault.go\tbot$#internal/env/tuning_vault.go\tcore#' "$lanes"
cmp -s "$lanes" "$bak" && { echo "FAIL: test row not found in $lanes"; exit 1; }
if eval "$cmd" >/dev/null 2>&1; then echo "FAIL: a mismatching lanes.tsv row did not fail the areas check"; exit 1; fi
echo "ok: areascheck"
