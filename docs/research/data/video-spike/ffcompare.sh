#!/bin/bash
# Encode the synthetic 400-frame sequence at 25 fps with several encoders, report bytes, CPU and SSIM/PSNR vs the source.
# usage: nice -n 19 ./ffcompare.sh /tmp/vs/frames /tmp/vs/enc   (needs ffmpeg; VAAPI/NVENC rows run only if the device works)
FR=${1:-/tmp/vs/frames}; OUT=${2:-/tmp/vs/enc}; mkdir -p "$OUT"
IN=(-framerate 25 -pattern_type glob -i "$FR/*.ppm")
echo "name,ext,bytes,sec_of_video,kbit_s,KB_per_frame,cpu_user_s,cpu_sys_s,wall_s,ssim_all,psnr_avg"
run() { # name ext encoder-args...
  local n=$1 e=$2; shift 2
  local f="$OUT/$n.$e" t="$OUT/$n.time"
  TIMEFORMAT="%U %S %R"; { time ffmpeg -v error -y "${IN[@]}" "$@" "$f" 2>"$OUT/$n.err"; } 2>"$t" || { echo "$n,$e,FAILED($(head -c 80 $OUT/$n.err | tr ',\n' ';;'))"; return; }
  local sz=$(stat -c %s "$f")
  read u s w < "$t"
  local q=$(ffmpeg -v info -i "$f" -framerate 25 -pattern_type glob -i "$FR/*.ppm" \
     -lavfi "[0:v]format=yuv444p[a];[1:v]format=yuv444p[b];[a]split[a1][a2];[b]split[b1][b2];[a1][b1]ssim;[a2][b2]psnr" -f null - 2>&1)
  local ss=$(echo "$q" | grep -o "SSIM Y:.*All:[0-9.]*" | grep -o "All:[0-9.]*" | cut -d: -f2)
  local ps=$(echo "$q" | grep -o "PSNR.*average:[0-9.]*" | grep -o "average:[0-9.]*" | cut -d: -f2)
  echo "$n,$e,$sz,16,$(awk "BEGIN{printf \"%d\", $sz*8/16/1000}"),$(awk "BEGIN{printf \"%.1f\", $sz/400/1000}"),$u,$s,$w,$ss,$ps"
}
TIMEFORMAT="%U %S %R"; { time ffmpeg -v error -y "${IN[@]}" -f null - ; } 2>"$OUT/base.time"; echo "baseline (read 400 ppm, no encode): $(cat $OUT/base.time) (user sys wall s)" >&2
for q in 2 5 8 12; do run mjpeg_q$q avi -c:v mjpeg -q:v $q -pix_fmt yuvj420p; done
for crf in 18 22 26 30 34 38; do run x264_vf_crf$crf mp4 -c:v libx264 -preset veryfast -tune zerolatency -crf $crf -pix_fmt yuv420p -g 50; done
for crf in 20 24; do run x264_uf_crf$crf mp4 -c:v libx264 -preset ultrafast -tune zerolatency -crf $crf -pix_fmt yuv420p -g 50; done
run x264_vf_crf22_1thr mp4 -c:v libx264 -preset veryfast -tune zerolatency -crf 22 -pix_fmt yuv420p -g 50 -threads 1
run x264_ll_crf22_444 mp4 -c:v libx264 -preset veryfast -tune zerolatency -crf 22 -pix_fmt yuv444p -g 50
for cq in 24 30; do run nvenc_cq$cq mp4 -c:v h264_nvenc -preset p1 -tune ull -rc vbr -cq $cq -pix_fmt yuv420p -g 50; done
run vaapi_qp24 mp4 -vaapi_device /dev/dri/renderD128 -vf format=nv12,hwupload -c:v h264_vaapi -qp 24 -g 50
