#!/usr/bin/env bash
# Turns the stand-in 8 h Linux soak (run E) of the 0.1.6 draft into the body of the gate G2 stand-in evidence
# (release/gates.json: G2 matches docs/probes/linux-soak-{soaked}-*.md, marker `^GATE G2: MET`). Reads files only;
# judges with tools/macsoak.sh --verdict-only (TRIP_SHIPPED=0, the stand-in player run).
#   tools/linuxsoak-gate-evidence.sh RUN_DIR      RUN_DIR is the run folder (or its out/ folder); prints the draft body on stdout
# Counts only as a full 8 h run: planned samples x interval >= 8 h, every planned sample taken, clean stop, no TRIPWIRE line,
# verdict criteria 1-6, 8 and 9 PASS and 7 not FAIL, final clvl >= TRIP_H8_CLVL (14, the h8 floor; h4 is record-only),
# and the binding lines match. `GATE G2: MET` is printed ONLY when all hold, else `GATE G2: PARTIAL (reason)`.
# Env: BIND_SHA, BIND_BOT, BIND_CFG override the expected binding (defaults: the 0.1.6 draft); RUN_DATE names the file hint.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
BIND_SHA=${BIND_SHA:-997cf512b7e9a4ae4fcd499d61f3a1ef2eb2fef29afcf0923c00ab84c2b61416}
BIND_BOT=${BIND_BOT:-1767faa24}
BIND_CFG=${BIND_CFG:-bfaf8094fdc6}
RUN_DATE=${RUN_DATE:-2026-12-11}
H8_CLVL=${TRIP_H8_CLVL:-14}

[ $# -eq 1 ] || { echo "usage: linuxsoak-gate-evidence.sh RUN_DIR" >&2; exit 2; }
dir=$1; [ -f "$dir/samples.log" ] || dir=$1/out
[ -f "$dir/samples.log" ] || { echo "no samples.log in $1 or $1/out" >&2; exit 2; }
L=$dir/samples.log

reasons=""
why() { reasons="${reasons:+$reasons; }$1"; }
crit() { printf '%s' "$1" | sed -n "s/.* $2=\([^ ]*\).*/\1/p" | head -n 1; }
crit8() { printf '%s' "$1" | sed -n 's/.* 8-tripwires=\(.*\) 9-config=.*/\1/p'; }
taken=$(grep -o ' sample [0-9]* of [0-9]*$' "$L" | tail -n 1 | sed 's/^ sample //; s/ of / /' || true)
finished() { grep -q 'stop exit' "$L"; }

v=$(TRIP_SHIPPED=0 "$here/macsoak.sh" --verdict-only "$dir")

b=$(grep ' binding at=' "$L" || true); bad=""
if [ -z "$b" ]; then bad="no binding line"; else
  [ "$(printf '%s\n' "$b" | grep -vc "bundle_sha256=$BIND_SHA")" = 0 ] || bad="$bad bundle sha differs;"
  [ "$(printf '%s\n' "$b" | grep -vc " bot=$BIND_BOT")" = 0 ] || bad="$bad bot commit is not $BIND_BOT;"
  [ "$(printf '%s\n' "$b" | grep -vc " cfg=$BIND_CFG expected=$BIND_CFG features=ok")" = 0 ] || bad="$bad cfg is not $BIND_CFG or features check not ok;"
fi
bnd=${bad:-OK}; bnd=${bnd# }
[ "$bnd" = OK ] || why "binding: $bnd"

read -r pn pi <<EOF2 || true
$(sed -n 's/.*planned \([0-9]*\) samples x \([0-9]*\)s.*/\1 \2/p' "$L" | head -n 1)
EOF2
if [ -z "${pn:-}" ]; then why "planned duration unknown"
elif [ $((pn * pi)) -lt 28800 ]; then why "planned only $((pn * pi / 60)) min, not 8 h"
elif [ "$pn" -lt 48 ]; then why "planned $pn samples, 48 needed"; fi
if ! finished; then why "run not finished (no stop line; ${taken:-0 0} samples)"
else
  read -r tk tn <<EOF3 || true
$taken
EOF3
  [ "${tk:-0}" = "${tn:-1}" ] || why "ended at sample ${tk:-0} of ${tn:-?}"
  [ "${tk:-0}" -ge 48 ] || why "only ${tk:-0} samples, 48 needed"
fi
grep -q ' TRIPWIRE: ' "$L" && why "hard tripwire fired"
for k in 1-no-crash 2-no-stall 3-memory 4-deaths 5-clean-stop 6-disk 9-config; do
  [ "$(crit "$v" "$k")" = PASS ] || why "$k=$(crit "$v" "$k")"
done
[ "$(crit "$v" 7-points-spent)" != FAIL ] || why "7-points-spent=FAIL"
c8=$(crit8 "$v"); [ "$c8" = PASS ] || why "8-tripwires=${c8:-missing}"
last_clvl=$(grep ' progress ts=' "$L" | tail -n 1 | sed -n 's/.* clvl=\([0-9]*\).*/\1/p')
case ${last_clvl:-} in ''|*[!0-9]*) why "final clvl unknown" ;; *) [ "$last_clvl" -ge "$H8_CLVL" ] || why "final clvl $last_clvl < $H8_CLVL" ;; esac
# criterion 10 (soakfreeze) is last on the line; FAIL(...) holds the STALLED reason. UNKNOWN (no pace log) does not fail older runs.
vc=$(printf '%s' "$v" | sed -n 's/.* 10-vclock=\(FAIL.*\)$/\1/p'); [ -z "$vc" ] || why "10-vclock=$vc"
h4note=$(printf '%s' "$v" | sed -n 's/.*NOTE record-only: //p' | sed 's/ 10-vclock=.*$//')

echo "# Linux 8 h stand-in soak of the bound 0.1.6 release candidate bundle ($RUN_DATE)"
echo
echo "> status: DRAFT body from tools/linuxsoak-gate-evidence.sh; check the numbers, add the Things to know, then commit as docs/probes/linux-soak-0.1.6-standin-$RUN_DATE.md. Tags: V = verified (how), U = unverified."
echo
echo "## Binding"
echo
echo "- expected: bundle sha256 \`$BIND_SHA\`, bot commit \`$BIND_BOT\`, effective config hash \`$BIND_CFG\` (features check ok)."
echo "- result: $bnd. (V: the \`binding\` lines of samples.log, at start and end.)"
echo
echo "## Run"
echo
echo "- E, stand-in player (DIDLE_DEV=1): ${taken:+${taken% *} of ${taken#* }} samples, planned ${pn:-?} x ${pi:-?} s, $(finished && echo stopped || echo "not finished"), final clvl ${last_clvl:-?} (h8 floor $H8_CLVL)."
echo "- h4 (record-only): ${h4note:-clvl floor met or not reached}"
echo
echo "## Verdict line (macsoak.sh --verdict-only, TRIP_SHIPPED=0, V)"
echo
echo '```'
echo "$v"
echo '```'
echo
echo "## Gate"
echo
if [ -z "$reasons" ]; then
  echo "GATE G2: MET (stand-in soak ran the full 8 h without a hard tripwire, final clvl $last_clvl >= $H8_CLVL, bound to $BIND_BOT / $BIND_CFG)"
else
  echo "GATE G2: PARTIAL ($reasons)"
fi
