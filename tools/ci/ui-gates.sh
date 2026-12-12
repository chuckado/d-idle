#!/bin/bash
# Static UI gates: pub get --enforce-lockfile, dart format --set-exit-if-changed, flutter analyze, flutter test (ui/).
# Not run by tools/ci/check.sh and not a required job: it needs a Flutter SDK. UI_GATES_MAC=1 runs the same four steps
# on the lab Mac through ui/tools/mac.sh (sync + check). Proposal for CI wiring: ui/tools/README.md.
set -u
cd "$(dirname "$0")/../.."
if [ "${UI_GATES_MAC:-}" = 1 ]; then
	ui/tools/mac.sh sync && ui/tools/mac.sh check
	exit $?
fi
cd ui
for step in "flutter pub get --enforce-lockfile" "dart format --set-exit-if-changed ." "flutter analyze" "flutter test"; do
	echo "== $step"
	$step || { echo "FAIL: $step"; exit 1; }
done
echo "ui gates: PASS"
