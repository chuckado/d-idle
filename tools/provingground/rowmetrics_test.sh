#!/usr/bin/env bash
# Checks tools/provingground/rowmetrics.py against the trimmed seed-6112 fixture (last-night recert row) and the numbers
# in docs/probes/road-guard-catacombs-2026-12-11.md and recert-time-budget (clvl 17, 329,416 XP, Blood Moor 575 min / 3,349 XP at clvl 13+).
set -u
here=$(cd "$(dirname "$0")" && pwd)
F=$here/testdata/rowmetrics/level.fresh-andariel-sorc-b-recert-6112
fails=0
j=$(python3 -I "$here/rowmetrics.py" --json "$F") || { echo "FAIL rowmetrics.py exit"; exit 1; }
chk() { # name jq-expr lo hi
	v=$(printf '%s' "$j" | python3 -I -c "import sys,json; r=json.load(sys.stdin)[0]; print($2)")
	if python3 -I -c "import sys; sys.exit(0 if $3 <= float('$v') <= $4 else 1)" 2>/dev/null; then echo "ok   $1 = $v"; else echo "FAIL $1 = $v (want $3..$4)"; fails=$((fails+1)); fi
}
chk clvl "r['clvl']" 17 17
chk xp "r['xp']" 329416 329416
chk virtual_min "r['virtual_min']" 2500 2600
chk blood_moor_min_clvl13 "r['areas_clvl13plus']['Blood Moor']['min']" 570 580
chk blood_moor_xp_clvl13 "r['areas_clvl13plus']['Blood Moor']['xp']" 3300 3400
chk closed_potions_min "r['leveling_minutes_by_picker_state']['closed_potions']['min']" 780 860
chk closed_potions_median_potions "r['picks_median_holding']['closed_potions']['potions']" 1 2
chk closed_potions_median_gold "r['picks_median_holding']['closed_potions']['gold']" 20 30
chk wp32_active "r['waypoints_first_active']['32']['vmin']" 400 600
chk wp29_absent "0 if r['waypoints_first_active']['29'] is None else 1" 0 0
chk catacombs_min "r['catacombs_min']" 3 6
chk andariel_taps "r['andariel']['tap_starts']" 13 13
chk deaths "r['deaths']" 1 1
chk poverty_on "r['poverty_on']" 38 59
chk stall_marker "1 if r['stall']['marker'] else 0" 0 0
t=$(python3 -I "$here/rowmetrics.py" "$F") && printf '%s' "$t" | grep -q 'closed on potions' && echo "ok   human table" || { echo "FAIL human table"; fails=$((fails+1)); }
[ "$fails" = 0 ] && echo "rowmetrics_test: all ok" || { echo "rowmetrics_test: $fails failed"; exit 1; }
