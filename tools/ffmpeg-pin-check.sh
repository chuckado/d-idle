#!/usr/bin/env bash
# Offline check of release/macos/ffmpeg.manifest (the Mac ffmpeg SOURCE pin). Nothing is downloaded or built.
#   tools/ffmpeg-pin-check.sh [MANIFEST]            fields and formats; the binary sha256 may still be the placeholder
#   tools/ffmpeg-pin-check.sh --require-binary-pin  also demands a real 64-hex sha256= (release time)
# Exit 0 clean, 1 with one line per problem.
set -u
req=0
[ "${1:-}" = "--require-binary-pin" ] && { req=1; shift; }
man=${1:-"$(cd "$(dirname "$0")/.." && pwd)/release/macos/ffmpeg.manifest"}
[ -f "$man" ] || { echo "ffmpeg-pin-check: $man is missing" >&2; exit 1; }
bad=0
err() { echo "ffmpeg-pin-check: $*" >&2; bad=1; }
get() { sed -n "s/^$1=//p" "$man" | head -n 1; }
need() { v=$(get "$1"); [ -n "$v" ] || err "$1 is missing or empty"; printf '%s' "$v"; }

version=$(need version); url=$(need source_url); sum=$(need source_sha256); cfg=$(need configure)
need source_bytes >/dev/null; need source_offer >/dev/null; need expect_encoders >/dev/null
[ "$(need license)" = lgpl ] || err "license must be lgpl"
[ "$(need license_spdx)" = LGPL-2.1-or-later ] || err "license_spdx must be LGPL-2.1-or-later"
[ "$(need arch)" = arm64 ] || err "arch must be arm64"
[ "$(need patches)" = none ] || err "patches must be none (the source offer says unmodified)"
case $version in [0-9]*.[0-9]*) ;; *) err "version '$version' is not N.M" ;; esac
case $url in "https://ffmpeg.org/releases/ffmpeg-$version.tar."*) ;; *) err "source_url must be https://ffmpeg.org/releases/ffmpeg-$version.tar.*" ;; esac
printf '%s' "$sum" | grep -Eq '^[0-9a-f]{64}$' || err "source_sha256 is not 64 lowercase hex digits"
case $(get source_bytes) in ''|*[!0-9]*) err "source_bytes is not a number" ;; esac
get source_offer | grep -q "$sum" || err "source_offer does not name the source_sha256"
get source_offer | grep -q "$url" || err "source_offer does not name the source_url"
for bad_flag in --enable-gpl --enable-nonfree --enable-version3 --enable-libx264 --enable-libx265 --enable-autodetect; do
  case " $cfg " in *" $bad_flag "*) err "configure contains $bad_flag" ;; esac
done
for need_flag in --disable-gpl --disable-nonfree --disable-autodetect --disable-everything --enable-encoder=h264_videotoolbox; do
  case " $cfg " in *" $need_flag "*) ;; *) err "configure lacks $need_flag" ;; esac
done
for e in $(get expect_encoders); do
  case " $cfg " in *" --enable-encoder=$e "*) ;; *) err "expect_encoders names $e but configure does not enable it" ;; esac
done
for f in $(get expect_buildconf_absent); do
  case $f in --*) ;; *) err "expect_buildconf_absent entry '$f' is not a flag" ;; esac
done
get expect_buildconf_absent | grep -q -e '--enable-gpl' -e 'nonfree' >/dev/null || err "expect_buildconf_absent must list --enable-gpl and --enable-nonfree"
bin=$(get sha256)
if printf '%s' "$bin" | grep -Eq '^[0-9a-f]{64}$'; then :
elif [ "$req" = 1 ]; then err "sha256= is still the placeholder: run the CI dry run and pin the built binary"
else case $bin in REPLACE*) ;; *) err "sha256= is neither 64 hex nor the REPLACE placeholder" ;; esac; fi
[ "$bad" = 0 ] && echo "ffmpeg-pin-check: ok ($man)"
exit $bad
