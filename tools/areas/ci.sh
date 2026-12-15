#!/usr/bin/env bash
# CI entry of the area tests (job area-tests in .github/workflows/ci.yml; non-blocking while the pilot runs).
# For every closed area (tools/areas/rules.tsv) that the diff against the base touches, runs the area's own tests as CI
# runs them: go vet, then short tests with no game tables, one package at a time (tools/areas/area.py test).
# Base: $BASE (pull request base) or $BEFORE (push); without a usable base every closed area is tested.
# Usage: tools/areas/ci.sh            Exit 1 when an area's vet or tests fail.
set -u
cd "$(dirname "$0")/../.." || exit 2
base="${BASE:-${BEFORE:-}}"
if [ -z "$base" ] || echo "$base" | grep -q '^0*$' || ! git cat-file -e "$base^{commit}" 2>/dev/null; then base=; fi
fail=0
while IFS=$'\t' read -r area _; do
	case "$area" in ''|'#'*) continue ;; esac
	if [ -n "$base" ]; then
		python3 -I tools/areas/area.py test "$area" --base "$base" || fail=1
	else
		python3 -I tools/areas/area.py test "$area" || fail=1
	fi
done < tools/areas/rules.tsv
exit $fail
