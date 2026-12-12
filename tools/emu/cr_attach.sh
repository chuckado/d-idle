#!/bin/sh
# councilre: which units of a level's real population get a quest record from game.exe's own attach (needs the emulator image).
#   tools/emu/cr_attach.sh LEVEL DIFF FIRST LAST OUTDIR      (one L<level>_d<diff>_s<seed>.txt each, about 60 s per seed)
here=$(cd "$(dirname "$0")" && pwd)
. "${D2_EMU_DIR:-$HOME/d2d-lab/emu}/env.sh"
export D2_MPQ_DIR D2_PATCH_INSTALLER
lv=$1; df=$2; a=$3; b=$4; out=$5; mkdir -p "$out"
cd "$EMU" || exit 1
cp "$here/cr_attach.py" .
s=$a
while [ "$s" -le "$b" ]; do
  nice -n 19 "$PY" cr_attach.py "$s" "$lv" "$df" > "$out/L${lv}_d${df}_s$s.txt" 2>"$out/err_L${lv}_d${df}_s$s.txt"
  s=$((s+1))
done
