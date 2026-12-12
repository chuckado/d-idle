#!/usr/bin/env bash
# Linux stand-in soak launcher: prepares a run folder, waits for START_AT, then starts tools/macsoak.sh under agentrun.
# Nothing is tied to one release: every identity comes from the environment and a missing one is an error, not a default.
#   SOAK_RUN     run id; the folder is $SOAK_BASE/run-$SOAK_RUN (required)
#   SOAK_BUNDLE  release tarball (required); SOAK_SHA its sha256; SOAK_TAG the bot commit its `--version` must name; SOAK_CFG config hash
#   WT           worktree whose tools/macsoak.sh runs the soak (required, no default)
#   START_AT     HH:MM EST, "YYYY-MM-DD HH:MM", or now (default 00:00). An HH:MM that passed more than 30 min ago means tomorrow;
#                a time that passed less than 30 min ago starts now. The resolved start and end are printed first.
#   SOAK_HOURS (8), SOAK_CLASS (Sorceress), SOAK_NAME (Soakg), SOAK_AGENT (linuxsoak5e), SOAK_WIN_END (08:30 EST: the soak must end
#   before the first such time after its start), SOAK_GAME_SRC (game folder to copy), SOAK_BASE (~/.cache/linuxsoak5),
#   SOAK_EFFCFG / SOAK_EFFREPO (effcfg binary and its checkout, default under SOAK_BASE).
# A run folder whose out/ is not empty is REFUSED (never reused): move it first, the refusal prints the command.
# SOAK_DRY=1 validates and prints the plan, changes nothing; PREP_ONLY=1 stops after the prep checks.
set -eu
export PATH=$HOME/.local/bin:$PATH
die() { echo "linuxsoak-launch: REFUSED: $*" >&2; exit 1; }
need() { eval "[ -n \"\${$1:-}\" ]" || die "$1 is required (no default: this launcher is not tied to one release)"; }
for v in SOAK_RUN SOAK_BUNDLE SOAK_SHA SOAK_TAG SOAK_CFG WT; do need $v; done
BASE=${SOAK_BASE:-$HOME/.cache/linuxsoak5}; RUN=$BASE/run-$SOAK_RUN
HOURS=${SOAK_HOURS:-8}; AGENT=${SOAK_AGENT:-linuxsoak5e}; WINEND=${SOAK_WIN_END:-08:30}
GAME_SRC=${SOAK_GAME_SRC:-$HOME/.cache/linuxsoak4/run-D/game}
EFFCFG=${SOAK_EFFCFG:-$BASE/effcfg} EFFREPO=${SOAK_EFFREPO:-$BASE/effrepo}
. "$(cd "$(dirname "$0")" && pwd)/lib/portable.sh"
est() { TZ=America/New_York pt_date "$@"; }

[ -f "$SOAK_BUNDLE" ] || die "bundle $SOAK_BUNDLE does not exist"
[ -f "$WT/tools/macsoak.sh" ] || die "$WT has no tools/macsoak.sh"
if [ -d "$RUN/out" ] && [ -n "$(ls -A "$RUN/out" 2>/dev/null)" ]; then
	die "$RUN/out is not empty (a finished or stale run). Move it, then retry: mv $RUN $RUN-$(est +%m%d)-old"
fi
[ "$(pt_sha256 "$SOAK_BUNDLE" | cut -d' ' -f1)" = "$SOAK_SHA" ] || die "bundle sha mismatch"

# resolve the start
START=${START_AT:-00:00}
if [ "$START" = now ]; then want=$(date +%s)
elif [[ $START =~ ^[0-9]{1,2}:[0-9]{2}$ ]]; then
	want=$(est -d "$START" +%s); now=$(date +%s)
	if [ "$want" -lt "$now" ]; then
		if [ $((now - want)) -le 1800 ]; then want=$now; else want=$(est -d "tomorrow $START" +%s); fi
	fi
else want=$(est -d "$START" +%s) || die "START_AT '$START' does not parse"; fi
end=$((want + HOURS * 3600))
winend=$(est -d "@$want" +%F); lim=$(est -d "$winend $WINEND" +%s); [ "$lim" -gt "$want" ] || lim=$(est -d "$winend tomorrow $WINEND" +%s)
echo "linuxsoak-launch: run $SOAK_RUN in $RUN; start $(est -d "@$want" '+%F %H:%M') EST, end $(est -d "@$end" '+%F %H:%M') EST, window end $(est -d "@$lim" '+%F %H:%M') EST"
[ "$end" -le "$lim" ] || die "a ${HOURS} h soak from that start ends after the window end ($WINEND EST); set START_AT earlier or SOAK_HOURS lower"
if [ "${SOAK_DRY:-0}" = 1 ]; then echo "linuxsoak-launch: dry, nothing created"; exit 0; fi

BUNDLE_DIR=$(tar -tzf "$SOAK_BUNDLE" | head -1 | cut -d/ -f1)
mkdir -p "$RUN"/{bundle,home,out}
[ -x "$RUN/bundle/$BUNDLE_DIR/didle" ] || tar -xzf "$SOAK_BUNDLE" -C "$RUN/bundle"
"$RUN/bundle/$BUNDLE_DIR/didle" --version | grep -q "bot commit $SOAK_TAG" || die "bundle is not commit $SOAK_TAG"
[ -f "$RUN/game/Game.exe" ] || { mkdir -p "$RUN/game"; cp -a "$GAME_SRC/." "$RUN/game/"; }
rm -f "$RUN/game/default.key"; [ -z "$(ls "$RUN/game" | grep -i -E '\.(key|d2s)$|^save$')" ] || die "game dir has key or saves"
[ -d "$EFFREPO/.git" ] || git clone -q --shared "$HOME/code/d2lod-bot" "$EFFREPO"
git -C "$EFFREPO" checkout -q "$SOAK_TAG"
[ -x "$EFFCFG" ] || (cd "$EFFREPO" && go build -o "$EFFCFG" ./cmd/effcfg)
"$EFFCFG" --app --repo "$EFFREPO" --check | grep -q "\"hash\": *\"$SOAK_CFG\"" || die "config hash is not $SOAK_CFG"
[ "${PREP_ONLY:-0}" != 1 ] || { echo "prep ok"; exit 0; }

while [ "$(date +%s)" -lt "$want" ]; do sleep 30; done
cd "$WT"
export HOME_REAL=$HOME HOME=$RUN/home DIDLE_DEV=1 SOAK_TAP_S=1200 TRIP_SHIPPED=0
exec tools/agentrun.sh "$AGENT" --ttl $((HOURS * 3600 + 600)) -- tools/macsoak.sh --bundle "$RUN/bundle/$BUNDLE_DIR" --game "$RUN/game" \
	--name "${SOAK_NAME:-Soakg}" --class "${SOAK_CLASS:-Sorceress}" --hours "$HOURS" --out "$RUN/out" --effcfg-bin "$EFFCFG" --effcfg-repo "$EFFREPO" --bundle-sha256 "$SOAK_SHA"
