#!/usr/bin/env bash
# Build d.idle.app (and a dmg) from a d.idle bundle folder. Runs on a Mac. Design: docs/research/mac-installer-2026-12-04.md.
#
#   MACSIGN_IDENTITY=<Developer ID Application identity> MACSIGN_NOTARY_PROFILE=<notarytool keychain profile> \
#     tools/macapp.sh [--dry-run] [--adhoc-test] [--notarize] [--dmg] [--launcher BIN] [--menubar BIN] [--icon PNG] [--out DIR] [--ui-app APP | --build-ui] [--ffmpeg FILE] BUNDLE_DIR
#
# BUNDLE_DIR is a bundle folder (didle, bin/, d2d/, licenses/, VERSION); it is COPIED into the app and signed inside the
# app, the folder itself is not changed. Without --launcher the Go launcher cmd/didleapp is built with `go` for arm64. Without
# --menubar the menu bar helper release/macos/menubar/main.swift is compiled with `swiftc` (it goes to Contents/MacOS/d.idle-menubar).
# --ui-app APP / --build-ui (OPTIONAL, off by default; docs/ui-build.md): also carry the Flutter window as bin/didle-ui.app in the bundle,
# stamped (macsign.sh --stamp-ui) and signed inside-out with the rest. --build-ui runs `flutter build macos --release` in ui/ first.
# --ffmpeg FILE (OPTIONAL): the ffmpeg binary for the H.264 encoder of the bot, placed as bin/ffmpeg in the bundle copy and signed
# like every other executable (hardened runtime). FILE must match release/macos/ffmpeg.manifest (sha256, LGPL-only build:
# docs/ui-build.md, section "H.264 video: frameworks and ffmpeg"); the check is skipped only with --adhoc-test and a placeholder pin.
# --notarize: notarize and staple the app, then (with --dmg) the dmg too. Never reads or prints a certificate, key or
# password. Bash 3.2 compatible (macOS /bin/bash).
set -eu

here=$(cd "$(dirname "$0")" && pwd)
repo=$(cd "$here/.." && pwd)
dry=0 adhoc=0 hardened=0 notarize=0 dmg=0 uiapp="" ffmpeg="" buildui=0 launcher="" menubar="" icon="$repo/assets/branding/final/icon-512.png" out="" bundle=""

usage() { sed -n 2,16p "$0" | sed 's/^# \{0,1\}//'; exit "${1:-2}"; }
die() { echo "macapp: $*" >&2; exit 1; }

while [ $# -gt 0 ]; do
  case $1 in
    --dry-run) dry=1 ;;
    --adhoc-test) adhoc=1 ;;
    --hardened) hardened=1 ;;   # with --adhoc-test: ad hoc plus --options runtime (see macsign.sh)
    --notarize) notarize=1 ;;
    --dmg) dmg=1 ;;
    --ui-app) shift; uiapp=${1:?--ui-app needs an app folder} ;;
    --build-ui) buildui=1 ;;
    --ffmpeg) shift; ffmpeg=${1:?--ffmpeg needs a file} ;;
    --launcher) shift; launcher=${1:?--launcher needs a file} ;;
    --menubar) shift; menubar=${1:?--menubar needs a file} ;;
    --icon) shift; icon=${1:?--icon needs a png} ;;
    --out) shift; out=${1:?--out needs a directory} ;;
    -h|--help) usage 0 ;;
    -*) usage ;;
    *) [ -z "$bundle" ] || usage; bundle=$1 ;;
  esac
  shift
done
[ -n "$bundle" ] || usage
[ "$buildui" = 0 ] || [ -z "$uiapp" ] || die "--ui-app and --build-ui exclude each other"
[ -d "$bundle" ] || die "$bundle is not a folder"
bundle=$(cd "$bundle" && pwd)
[ -f "$bundle/VERSION" ] || die "$bundle/VERSION is missing"
[ ! -e "$bundle/data" ] || die "$bundle/data exists: the app must not carry user data (use a clean bundle)"
version=$(head -n 1 "$bundle/VERSION" | sed 's/^bundle //' | tr -d '[:space:]')
case $version in [0-9]*.[0-9]*.[0-9]*) ;; *) die "VERSION line 1 is not x.y.z: $version" ;; esac
case $version in *[!0-9.]*) die "VERSION line 1 is not x.y.z: $version" ;; esac
[ -n "$out" ] || out="$(dirname "$bundle")/macapp-out"
app="$out/d.idle.app"

if [ "$adhoc" = 1 ]; then
  [ -z "${CI:-}${GITHUB_ACTIONS:-}" ] || die "--adhoc-test is for local mechanics tests and refuses in CI"
  [ "$notarize" = 0 ] || die "--adhoc-test cannot notarize"
  ident=-
else
  ident=${MACSIGN_IDENTITY:-}
  [ -n "$ident" ] || die "MACSIGN_IDENTITY is not set (name or hash of the Developer ID Application identity)"
  [ "$ident" != "-" ] || die "the ad hoc identity '-' is refused: it cannot be notarized"
  case $ident in "Apple Development"*) die "an Apple Development identity cannot sign a release: use Developer ID Application" ;; esac
  [ "$notarize" = 0 ] || [ -n "${MACSIGN_NOTARY_PROFILE:-}" ] || die "MACSIGN_NOTARY_PROFILE is not set"
fi

run() { echo "+ $*"; [ "$dry" = 1 ] || "$@"; }

# The ffmpeg pin: release/macos/ffmpeg.manifest holds sha256= (64 hex, or the placeholder) and license=lgpl. A pinned file must
# hash to it; any file must be arm64 and its configuration line must not say --enable-gpl or --enable-nonfree (a GPL build
# would make the whole d.idle app a GPL work: docs/ui-build.md).
check_ffmpeg() {
  f=$1; man="$repo/release/macos/ffmpeg.manifest"
  [ -f "$man" ] || die "$man is missing"
  pin=$(sed -n 's/^sha256=//p' "$man" | head -n 1)
  case $pin in
    [0-9a-f]*) [ ${#pin} = 64 ] || die "ffmpeg.manifest sha256 is not 64 hex digits" ;;
    *) [ "$adhoc" = 1 ] || die "ffmpeg.manifest still has the placeholder sha256: pin the release ffmpeg first"; pin="" ;;
  esac
  if [ -n "$pin" ]; then
    got=$(shasum -a 256 "$f" | awk '{print $1}')
    [ "$got" = "$pin" ] || die "$f sha256 $got does not match ffmpeg.manifest"
  fi
  file -b "$f" | grep -q 'Mach-O' || die "$f is not a Mach-O file"
  lipo -archs "$f" 2>/dev/null | grep -q arm64 || die "$f has no arm64 slice"
  if "$f" -version 2>&1 | grep -q -e '--enable-gpl' -e '--enable-nonfree'; then die "$f is a GPL or nonfree build (configuration line): use the LGPL build"; fi
}

# --- the launcher
if [ -z "$launcher" ]; then
  launcher="$out/d.idle-launcher"
  run mkdir -p "$out"
  echo "+ GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -o $launcher ./cmd/didleapp"
  [ "$dry" = 1 ] || (cd "$repo" && GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -o "$launcher" ./cmd/didleapp)
fi
[ "$dry" = 1 ] || [ -f "$launcher" ] || die "$launcher not found"

# --- the menu bar helper (Swift, AppKit only, no packages): a renderer of `didle tray model --json`
if [ -z "$menubar" ]; then
  menubar="$out/d.idle-menubar"
  run mkdir -p "$out"
  run swiftc -O -swift-version 5 -o "$menubar" "$repo/release/macos/menubar/main.swift"
fi
[ "$dry" = 1 ] || [ -f "$menubar" ] || die "$menubar not found"

# --- the skeleton
run rm -rf "$app"
run mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
run cp "$launcher" "$app/Contents/MacOS/d.idle"
run chmod 755 "$app/Contents/MacOS/d.idle"
run cp "$menubar" "$app/Contents/MacOS/d.idle-menubar"
run chmod 755 "$app/Contents/MacOS/d.idle-menubar"
echo "+ sed s/@VERSION@/$version/ release/macos/Info.plist.in > $app/Contents/Info.plist"
[ "$dry" = 1 ] || sed "s/@VERSION@/$version/g" "$repo/release/macos/Info.plist.in" > "$app/Contents/Info.plist"
echo "+ printf APPL???? > $app/Contents/PkgInfo"
[ "$dry" = 1 ] || printf 'APPL????' > "$app/Contents/PkgInfo"
run ditto "$bundle" "$app/Contents/Resources/bundle"
# --- the optional Flutter window: staged copy, stamped, then placed in the bundle copy before BUILD and signing
uistage=""
if [ "$buildui" = 1 ] || [ -n "$uiapp" ]; then
  if [ "$buildui" = 1 ]; then
    uiapp="$repo/ui/build/macos/Build/Products/Release/didle_ui.app"
    echo "+ (cd ui && flutter build macos --release)"
    [ "$dry" = 1 ] || (cd "$repo/ui" && flutter build macos --release)
  fi
  uistage="$out/ui-stage/didle-ui.app"
  [ "$dry" = 1 ] || [ -d "$uiapp/Contents" ] || die "$uiapp is not an app bundle"
  run rm -rf "$out/ui-stage"
  run mkdir -p "$out/ui-stage"
  run ditto "$uiapp" "$uistage"
  run "$here/macsign.sh" --stamp-ui "$uistage"
  run mkdir -p "$app/Contents/Resources/bundle/bin"
  run ditto "$uistage" "$app/Contents/Resources/bundle/bin/didle-ui.app"
  run rm -rf "$out/ui-stage"
fi
# --- the optional ffmpeg (signed with the rest by macsign.sh, folder mode: an executable under bin/)
if [ -n "$ffmpeg" ]; then
  [ "$dry" = 1 ] || { [ -f "$ffmpeg" ] || die "$ffmpeg not found"; check_ffmpeg "$ffmpeg"; }
  run mkdir -p "$app/Contents/Resources/bundle/bin"
  run cp "$ffmpeg" "$app/Contents/Resources/bundle/bin/ffmpeg"
  run chmod 755 "$app/Contents/Resources/bundle/bin/ffmpeg"
fi
# BUILD stamp: the launcher refreshes the working copy when VERSION is equal but BUILD differs (cmd/didleapp/install.go).
# Computed from the UNSIGNED input bundle (signing changes the bytes) and written before the app is sealed.
if [ "$dry" = 1 ]; then
  echo "+ BUILD = tools/buildstamp.sh (sha256 over every file and symlink of the bundle) > $app/Contents/Resources/bundle/BUILD"
else
  # with the UI app in the copy, the stamp covers the copy (which holds the app); otherwise the input folder, as always
  if [ -n "$uistage" ] || [ -n "$ffmpeg" ]; then src="$app/Contents/Resources/bundle"; else src="$bundle"; fi
  "$here/buildstamp.sh" "$src" > "$app/Contents/Resources/bundle/BUILD"
fi

# --- the icon: the project's own icon-512.png, resized into an iconset (no @2x 512 entry: the source is 512 px)
if [ "$dry" = 1 ]; then
  echo "+ iconutil -c icns <iconset from $icon> -o $app/Contents/Resources/AppIcon.icns"
else
  [ -f "$icon" ] || die "$icon not found"
  set_=$(mktemp -d)/AppIcon.iconset; mkdir -p "$set_"
  mk() { sips -z "$2" "$2" "$icon" --out "$set_/icon_$1.png" >/dev/null; }
  mk 16x16 16; mk 16x16@2x 32; mk 32x32 32; mk 32x32@2x 64; mk 128x128 128; mk 128x128@2x 256
  mk 256x256 256; mk 256x256@2x 512; mk 512x512 512
  iconutil -c icns "$set_" -o "$app/Contents/Resources/AppIcon.icns"
  rm -rf "$(dirname "$set_")"
fi

# --- sign inside-out: every Mach-O of the embedded bundle, then the launcher, then the app that seals them
if [ "$adhoc" = 1 ]; then
  rt=""; ht=""; [ "$hardened" = 0 ] || { rt="--options runtime"; ht="--hardened"; }
  run "$here/macsign.sh" --adhoc-test $ht --sign-only "$app/Contents/Resources/bundle"
  run codesign --force --timestamp=none $rt --sign - "$app/Contents/MacOS/d.idle-menubar"
  run codesign --force --timestamp=none $rt --sign - "$app/Contents/MacOS/d.idle"
  run codesign --force --timestamp=none $rt --sign - "$app"
else
  run env MACSIGN_IDENTITY="$ident" "$here/macsign.sh" --sign-only "$app/Contents/Resources/bundle"
  run codesign --force --options runtime --timestamp --identifier app.didle.app.menubar --sign "$ident" "$app/Contents/MacOS/d.idle-menubar"
  run codesign --force --options runtime --timestamp --sign "$ident" "$app/Contents/MacOS/d.idle"
  run codesign --force --options runtime --timestamp --sign "$ident" "$app"
fi
run codesign --verify --deep --strict --verbose=2 "$app"

notarize_file() {
  if [ "$dry" = 1 ]; then
    echo "+ xcrun notarytool submit $1 --keychain-profile \$MACSIGN_NOTARY_PROFILE --wait"
    echo "+ (on failure) xcrun notarytool log <submission id> --keychain-profile \$MACSIGN_NOTARY_PROFILE"
    return 0
  fi
  log=$(mktemp)
  xcrun notarytool submit "$1" --keychain-profile "$MACSIGN_NOTARY_PROFILE" --wait 2>&1 | tee "$log" || true
  id=$(sed -n 's/^ *id: *//p' "$log" | head -n 1)
  if grep -q 'status: Accepted' "$log"; then rm -f "$log"; return 0; fi
  [ -z "$id" ] || xcrun notarytool log "$id" --keychain-profile "$MACSIGN_NOTARY_PROFILE" || true
  rm -f "$log"
  die "notarization of $1 was not accepted (log above)"
}

if [ "$notarize" = 1 ]; then
  run ditto -c -k --keepParent "$app" "$out/d.idle-$version-app.zip"
  notarize_file "$out/d.idle-$version-app.zip"
  run xcrun stapler staple "$app"
  run xcrun stapler validate "$app"
  run spctl -a -vvv -t exec "$app"
fi

if [ "$dmg" = 1 ]; then
  stage="$out/dmg-stage"
  d="$out/d.idle-$version.dmg"
  run rm -rf "$stage" "$d"
  run mkdir -p "$stage"
  run ditto "$app" "$stage/d.idle.app"
  run ln -s /Applications "$stage/Applications"
  echo "+ write $stage/README.txt"
  if [ "$dry" = 0 ]; then
    cat > "$stage/README.txt" <<README
d.idle $version

1. Drag d.idle into Applications.
2. Open d.idle from Applications. It opens a page in your browser that asks for your Diablo II 1.14d folder
   and a hero name. The game files are not part of d.idle and are only read, never changed.
3. Later starts of d.idle open the dashboard of the running bot.
4. A small d appears in the menu bar: Start, Stop, the dashboard and Start at login are there. Quitting the icon does not stop d.idle.

Command line (Terminal):  /Applications/d.idle.app/Contents/MacOS/d.idle status | stop | autostart on
Your data lives in ~/Library/Application Support/d.idle. Delete that folder and d.idle.app to remove everything.
README
  fi
  run hdiutil create -volname "d.idle $version" -srcfolder "$stage" -ov -format UDZO "$d"
  run rm -rf "$stage"
  if [ "$adhoc" = 1 ]; then
    run codesign --force --timestamp=none --sign - "$d"
  else
    run codesign --force --timestamp --sign "$ident" "$d"
  fi
  if [ "$notarize" = 1 ]; then
    notarize_file "$d"
    run xcrun stapler staple "$d"
    run xcrun stapler validate "$d"
    run spctl -a -vvv -t open --context context:primary-signature "$d"
  fi
fi
echo "macapp: done (app=$app, dmg=$dmg, notarize=$notarize, adhoc-test=$adhoc, dry-run=$dry)"
