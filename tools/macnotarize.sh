#!/usr/bin/env bash
# The owner's notarization steps for a signed d.idle.app (and its dmg): PRINTS the command lines with placeholders where a
# value is the owner's (profile, identity, paths) and runs NOTHING, so it is safe anywhere and uploads nothing. The owner runs
# the real thing with tools/macapp.sh --notarize --dmg (same steps in the same order); this is the checklist and the
# reference for reading a failed submission.
#
#   tools/macnotarize.sh [--out DIR] [--version X.Y.Z] APP.app [DMG]
#   (the lines use $MACSIGN_NOTARY_PROFILE = the profile from `xcrun notarytool store-credentials`, and $MACSIGN_IDENTITY)
#
# Order matters: audit (hardened runtime and secure timestamp on every nested binary) -> zip -> submit --wait -> staple the APP
# -> build and sign the dmg from the STAPLED app -> submit the dmg -> staple -> validate -> Gatekeeper assessment.
# Bash 3.2 compatible. Never reads or prints a certificate, key or password.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
out="" ver="X.Y.Z" app="" dmg=""
die() { echo "macnotarize: $*" >&2; exit 1; }
while [ $# -gt 0 ]; do
  case $1 in
    --out) shift; out=${1:?--out needs a directory} ;;
    --version) shift; ver=${1:?--version needs a value} ;;
    -h|--help) sed -n 2,9p "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    -*) die "unknown option $1" ;;
    *) if [ -z "$app" ]; then app=$1; elif [ -z "$dmg" ]; then dmg=$1; else die "too many arguments"; fi ;;
  esac
  shift
done
[ -n "$app" ] || die "APP.app is required (use a placeholder path to see the lines)"
[ -n "$out" ] || out="<OUT_DIR>"
[ -n "$dmg" ] || dmg="$out/d.idle-$ver.dmg"
zip="$out/d.idle-$ver-app.zip"
P='"$MACSIGN_NOTARY_PROFILE"'

step() { echo "+ $*"; }
note() { echo "# $*"; }

note "1. every nested binary: hardened runtime, secure timestamp, signed (exit 1 on any miss)"
step "$here/macsign.sh --audit '$app'"
step "codesign --verify --deep --strict --verbose=2 '$app'"
note "2. submit the app (a zip; notarytool takes zip, dmg or pkg)"
step "ditto -c -k --keepParent '$app' '$zip'"
step "xcrun notarytool submit '$zip' --keychain-profile $P --wait"
note "   when the status is not Accepted: the reason per file is in the log (usually a nested binary without runtime or timestamp)"
note "   xcrun notarytool log <SUBMISSION_ID> --keychain-profile $P"
step "xcrun stapler staple '$app'"
step "xcrun stapler validate '$app'"
step "spctl -a -vvv -t exec '$app'"
note "3. the dmg holds the STAPLED app; it is signed, notarized and stapled on its own"
step "hdiutil create -volname 'd.idle $ver' -srcfolder <STAGE_DIR_WITH_STAPLED_APP_AND_APPLICATIONS_LINK> -ov -format UDZO '$dmg'"
step "codesign --force --timestamp --sign \"\$MACSIGN_IDENTITY\" '$dmg'"
step "xcrun notarytool submit '$dmg' --keychain-profile $P --wait"
step "xcrun stapler staple '$dmg'"
step "xcrun stapler validate '$dmg'"
step "spctl -a -vvv -t open --context context:primary-signature '$dmg'"
note "4. what a clean Mac sees: download the dmg through a browser (quarantine) or set the quarantine attribute by hand (xattr -w com.apple.quarantine), open it and start the app: no Gatekeeper dialog"
