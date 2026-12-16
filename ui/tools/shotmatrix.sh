#!/bin/bash
# Window-size screenshot matrix on the lab Mac mini, through mac.sh only (own window, fixture viewer, no live game).
#   ui/tools/shotmatrix.sh OUTDIR [WxH ...]      (default sizes below; SECTIONS="live hero vault builds" overrides the sections)
# Fails closed: a locked Mac console (mac.sh locked, exit 3) stops the run before anything starts. Images land in OUTDIR, which must be
# OUTSIDE the repo (the script refuses a path inside it); never commit them. One Mac job at a time: the fixture viewer is stopped on exit.
# The app must already be synced and built on the Mac (mac.sh sync; mac.sh build), UI_MAC_DIR / UI_FAKE_PORT pass through to mac.sh.
# SHOT_DELAY_MS (extra wait before each capture) and SHOT_FORCE_MS (shoot after that many ms whatever the data, no Loading wait) are
# exported by the caller and reach the app through mac.sh shot. Without them the app waits until no "Loading..." text is on screen
# (at most 15 s, then it prints a timeout line and shoots anyway).
# Output: OUTDIR/<section>-<W>x<H>.png and a line per shot with the PNG pixel size (the in-app capture; it can differ from the ask when
# the window was clamped by the minimum size or the screen).
set -eu
here=$(cd "$(dirname "$0")" && pwd)
mac="$here/mac.sh"
out=${1:?usage: shotmatrix.sh OUTDIR [WxH ...]}; shift
repo=$(cd "$here/../.." && pwd)
mkdir -p "$out"; out=$(cd "$out" && pwd)
case $out/ in "$repo"/*) echo "refusing: OUTDIR is inside the repo (no images are committed)" >&2; exit 2 ;; esac
sizes=${*:-"560x480 700x560 900x600 1000x640 1300x800 1600x900 1800x1000 1280x800 1000x800"}
sections=${SECTIONS:-"live hero vault builds"}
for s in $sizes; do case $s in [0-9]*x[0-9]*) ;; *) echo "bad size $s (want WxH)" >&2; exit 2 ;; esac; done
"$mac" locked || { rc=$?; echo "Mac console locked or unreachable (rc $rc): stop and report" >&2; exit "$rc"; }
trap '"$mac" fake-stop >/dev/null 2>&1 || true' EXIT
"$mac" fake-stop >/dev/null 2>&1 || true
"$mac" fake-start >/dev/null
for sec in $sections; do
	for sz in $sizes; do
		f="$sec-$sz.png"
		SHOT_SECTION=$sec D2_SIZE=$sz "$mac" shot "$f" >/dev/null 2>&1 || { echo "FAIL $sec $sz (shot)"; continue; }
		"$mac" pull-shot "$f" "$out/$f" || { echo "FAIL $sec $sz (pull)"; continue; }
		dim=$(python3 -I -c 'import struct,sys;d=open(sys.argv[1],"rb").read(24);print("%dx%d"%struct.unpack(">II",d[16:24]))' "$out/$f")
		echo "ok $sec ask $sz png $dim"
	done
done
