#!/usr/bin/env bash
# One virtual-clock sample for the soak sampler (card soakfreeze). Reuses provingground/stallwatch.sh `eval`.
#   soakvclock.sh SAMPLES_LOG BOT_LOG STATE LIMIT_S [NOW]
# Writes `vclock virtual=<s>` to SAMPLES_LOG when BOT_LOG has a pace line, and `STALLED: virtual clock frozen at <t> ...` when that
# value has not moved for LIMIT_S wall seconds across samples (macsoak.sh: 600 = 10 min). No pace line = nothing written (no verdict).
set -u
[ $# -ge 4 ] || { echo "usage: soakvclock.sh SAMPLES_LOG BOT_LOG STATE LIMIT_S [NOW]" >&2; exit 2; }
sl=$1; log=$2; st=$3; lim=$4; now=${5:-$(date +%s)}
sw=$(cd "$(dirname "$0")" && pwd)/provingground/stallwatch.sh
stamp() { date -d "@$now" '+%Y-%m-%d %H:%M:%S' 2>/dev/null || date '+%Y-%m-%d %H:%M:%S'; }
v=$(tail -c 400000 "$log" 2>/dev/null | grep '"msg":"pace"' | tail -n 1 | sed -n 's/.*"virtual":\([0-9]*\).*/\1/p')
[ -n "$v" ] || exit 0
echo "$(stamp) vclock virtual=$((v / 1000000000))" >> "$sl"
msg=$("$sw" eval "$log" "$st" "$lim" "$now"); rc=$?
[ "$rc" -ne 75 ] || echo "$(stamp) $msg" >> "$sl"
exit 0
