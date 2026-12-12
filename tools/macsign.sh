#!/usr/bin/env bash
# Sign (and optionally notarize) a d.idle macOS bundle folder. Runs on a Mac. Design: docs/research/macos-signing-2026-12-04.md.
#
#   MACSIGN_IDENTITY=<name or hash of a "Developer ID Application" identity> \
#   MACSIGN_NOTARY_PROFILE=<keychain profile made once with `xcrun notarytool store-credentials`> \
#     tools/macsign.sh [--dry-run] [--sign-only] [--notarize] [--dmg] [--tar OUT.tar.gz] [--out DIR] [--entitlements FILE] BUNDLE_DIR
#   tools/macsign.sh --stamp-ui [--version V] [--commit C] [--date D] APP        (any OS: writes APP/Contents/Resources/BUILD)
#   tools/macsign.sh --adhoc-test --app APP                                       (sign one .app inside-out, then verify)
#   tools/macsign.sh --adhoc-test --verify-app APP                                (codesign --verify --deep --strict only)
# The optional Flutter window didle-ui.app (docs/ui-build.md): --stamp-ui, then --app, then cmd/didlepack --ui-dir. A BUNDLE_DIR that
# holds a *.app has it signed by the same inside-out routine (its files are not signed one by one).
#
# Signs in place: pass a COPY. Never reads, prints or exports a certificate, key or password; the identity is only a name
# in the keychain and the notary credentials live in the keychain profile. Bash 3.2 compatible (macOS /bin/bash).
set -eu

here=$(cd "$(dirname "$0")" && pwd)
dry=0 notarize=0 dmg=0 adhoc=0 signonly=0 tarout="" out="" ent="$here/../release/macos/entitlements.plist" bundle=""
mode=folder uiver="" uicommit="" uidate=""

usage() { sed -n 2,14p "$0" | sed 's/^# \{0,1\}//'; exit "${1:-2}"; }
die() { echo "macsign: $*" >&2; exit 1; }

while [ $# -gt 0 ]; do
  case $1 in
    --dry-run) dry=1 ;;
    --notarize) notarize=1 ;;
    --dmg) dmg=1 ;;
    --sign-only) signonly=1 ;;   # sign and verify the Mach-O files, nothing else (tools/macapp.sh signs the app around them)
    --adhoc-test) adhoc=1 ;;   # testing the mechanics only: signs with "-", no timestamp, no runtime, refuses in CI
    --stamp-ui) mode=stamp ;;
    --app) mode=app ;;
    --verify-app) mode=verify ;;
    --version) shift; uiver=${1:?--version needs a value} ;;
    --commit) shift; uicommit=${1:?--commit needs a value} ;;
    --date) shift; uidate=${1:?--date needs a value} ;;
    --tar) shift; tarout=${1:?--tar needs a file} ;;
    --out) shift; out=${1:?--out needs a directory} ;;
    --entitlements) shift; ent=${1:?--entitlements needs a file} ;;
    -h|--help) usage 0 ;;
    -*) usage ;;
    *) [ -z "$bundle" ] || usage; bundle=$1 ;;
  esac
  shift
done
[ -n "$bundle" ] || usage
[ -d "$bundle" ] || die "$bundle is not a folder"
bundle=$(cd "$bundle" && pwd)
name=$(basename "$bundle")
[ -n "$out" ] || out="$(dirname "$bundle")/$name-signed-out"

# BUILD of the UI app: version, commit, commit date and a content stamp (tools/buildstamp.sh over the app WITHOUT its
# _CodeSignature folders and BUILD, so signing does not move it and any UI file change does). Written before signing.
if [ "$mode" = stamp ]; then
  [ -d "$bundle/Contents" ] || die "$bundle is not an app bundle"
  repo=$(cd "$here/.." && pwd)
  [ -n "$uiver" ] || uiver=$(sed -n 's/^version: *\([^+ ]*\).*/\1/p' "$repo/ui/pubspec.yaml" | head -n 1)
  [ -n "$uicommit" ] || { uicommit=$(git -C "$repo" rev-parse HEAD 2>/dev/null) || uicommit=unknown
    [ -z "$(git -C "$repo" status --porcelain 2>/dev/null)" ] || uicommit="$uicommit-dirty"; }
  [ -n "$uidate" ] || uidate=$(git -C "$repo" log -1 --format=%cI 2>/dev/null) || uidate=unknown
  [ -n "$uiver" ] || die "no --version and none in ui/pubspec.yaml"
  tmp=$(mktemp -d)
  cp -a "$bundle" "$tmp/app"
  find "$tmp/app" -name _CodeSignature -type d -prune -exec rm -rf {} +
  rm -f "$tmp/app/Contents/Resources/BUILD"
  stamp=$("$here/buildstamp.sh" "$tmp/app")
  rm -rf "$tmp"
  mkdir -p "$bundle/Contents/Resources"
  printf 'didle-ui BUILD\nversion=%s\ncommit=%s\ndate=%s\nstamp=%s\n' "$uiver" "$uicommit" "$uidate" "$stamp" > "$bundle/Contents/Resources/BUILD"
  echo "macsign: stamped $bundle (version=$uiver stamp=$stamp)"
  exit 0
fi

if [ "$adhoc" = 1 ]; then
  [ -z "${CI:-}${GITHUB_ACTIONS:-}" ] || die "--adhoc-test is for local mechanics tests and refuses in CI"
  [ "$notarize" = 0 ] && [ "$dmg" = 0 ] || die "--adhoc-test cannot notarize or build a dmg"
  ident=-
else
  ident=${MACSIGN_IDENTITY:-}
  [ -n "$ident" ] || die "MACSIGN_IDENTITY is not set (name or hash of the Developer ID Application identity)"
  [ "$ident" != "-" ] || die "the ad hoc identity '-' is refused: it cannot be notarized"
  case $ident in "Apple Development"*) die "an Apple Development identity cannot sign a release: use Developer ID Application" ;; esac
  if [ "$notarize" = 1 ] || [ "$dmg" = 1 ]; then
    [ -n "${MACSIGN_NOTARY_PROFILE:-}" ] || die "MACSIGN_NOTARY_PROFILE is not set (keychain profile from notarytool store-credentials)"
  fi
fi

run() { echo "+ $*"; [ "$dry" = 1 ] || "$@"; }

# One .app, inside-out (the Flutter spike, docs/research/flutter-codesign-recipe-2026-12-10.md): loose dylibs, helper
# bundles, each framework as a bundle, and the app last, because its seal records every nested cdhash. Never --deep when
# signing. copts and entargs are set below; sign_app is only called after them.
sign_app() {
  a=$1
  for d in Frameworks PlugIns Helpers XPCServices; do
    [ -d "$a/Contents/$d" ] || continue
    find "$a/Contents/$d" -type f \( -name '*.dylib' -o -name '*.so' \) | LC_ALL=C sort | while IFS= read -r x; do run codesign "${copts[@]}" "$x"; done
    for x in "$a/Contents/$d"/*.xpc "$a/Contents/$d"/*.appex "$a/Contents/$d"/*.app; do [ -e "$x" ] && run codesign "${copts[@]}" "$x"; done
    for x in "$a/Contents/$d"/*.framework; do [ -e "$x" ] && run codesign "${copts[@]}" "$x"; done
  done
  run codesign "${copts[@]}" ${entargs[@]+"${entargs[@]}"} "$a"
  run codesign --verify --strict --deep --verbose=2 "$a"
}

if [ "$adhoc" = 1 ]; then
  copts=(--force --timestamp=none --sign -)
else
  copts=(--force --options runtime --timestamp --sign "$ident")
fi

# Entitlements are passed only when the plist has an active key (the shipped one has none: see its comment).
entargs=()
if [ -f "$ent" ] && sed -e '/<!--/,/-->/d' "$ent" | grep -q '<key>'; then entargs=(--entitlements "$ent"); fi

if [ "$mode" = app ]; then
  [ -d "$bundle/Contents" ] || die "$bundle is not an app bundle"
  sign_app "$bundle"
  echo "macsign: signed app $bundle"; exit 0
fi
if [ "$mode" = verify ]; then
  run codesign --verify --strict --deep --verbose=2 "$bundle"; exit 0
fi

# Mach-O files: dylibs first, then everything else (a signature seals the libraries it links by cdhash only at run time,
# but signing leaves first keeps `codesign --verify` on the executables meaningful and matches Apple's inside-out rule).
dylibs=() execs=()
while IFS= read -r f; do
  if file -b "$f" | grep -q 'Mach-O'; then
    case $f in *.dylib|*.so) dylibs+=("$f") ;; *) execs+=("$f") ;; esac
  fi
done < <(find "$bundle" -type d -name '*.app' -prune -o -type f -print | LC_ALL=C sort)
# A *.app inside the folder is sealed as a unit by sign_app, so its files are skipped above.
apps=()
while IFS= read -r f; do apps+=("$f"); done < <(find "$bundle" -type d -name '*.app' -prune | LC_ALL=C sort)
[ $((${#dylibs[@]} + ${#execs[@]} + ${#apps[@]})) -gt 0 ] || die "no Mach-O file or .app under $bundle"
echo "macsign: ${#dylibs[@]} dylib(s), ${#execs[@]} executable(s) under $bundle"

# bash 3.2 + set -u: an empty array expands as unbound, so guard with ${a[@]+...}
for f in ${dylibs[@]+"${dylibs[@]}"}; do run codesign "${copts[@]}" "$f"; done
for f in ${execs[@]+"${execs[@]}"}; do run codesign "${copts[@]}" ${entargs[@]+"${entargs[@]}"} "$f"; done
for f in ${apps[@]+"${apps[@]}"}; do sign_app "$f"; done

# A plain folder is not a code bundle, so `codesign --verify --deep` on the folder itself does not apply (U on the Mac:
# the test run says); every Mach-O is verified on its own, strictly.
for f in ${dylibs[@]+"${dylibs[@]}"} ${execs[@]+"${execs[@]}"}; do run codesign --verify --strict --verbose=2 "$f"; done
if [ "$adhoc" = 0 ]; then
  for f in ${execs[@]+"${execs[@]}"}; do
    run codesign --display --verbose=2 "$f" 2>&1 | grep -E 'flags=|Timestamp|TeamIdentifier|Authority=Developer' || true
  done
fi

if [ "$signonly" = 1 ]; then echo "macsign: signed (sign-only)"; exit 0; fi

# spctl on a bare, not yet notarized Mach-O says "rejected": informational until the ticket exists.
spctl_check() { for f in ${execs[@]+"${execs[@]}"}; do run spctl -a -vvv -t exec "$f" || echo "macsign: spctl rejected $f ($1)"; done; }
spctl_check "expected before notarization"

run mkdir -p "$out"
zip="$out/$name.zip"
# notarytool takes .zip, .dmg or .pkg, never .tar.gz. ditto keeps modes, symlinks and signatures; --keepParent keeps the folder.
run ditto -c -k --keepParent "$bundle" "$zip"

notarize_file() {
  # $1 file; prints the log and fails when the status is not Accepted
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
  notarize_file "$zip"
  # A bare Mach-O cannot carry a stapled ticket; Gatekeeper finds the ticket online by the code directory hash.
  spctl_check "after notarization: should now be accepted (source=Notarized Developer ID)"
fi

if [ "$dmg" = 1 ]; then
  d="$out/$name.dmg"
  run hdiutil create -volname "$name" -srcfolder "$bundle" -ov -format UDZO "$d"
  run codesign --force --timestamp --sign "$ident" "$d"
  notarize_file "$d"
  run xcrun stapler staple "$d"
  run xcrun stapler validate "$d"
  run spctl -a -vvv -t open --context context:primary-signature "$d"
fi

if [ -n "$tarout" ]; then
  # The self-updater asset (internal/didleupdate takes .tar.gz for darwin): the SIGNED folder, so the notarized hashes match.
  # COPYFILE_DISABLE keeps ._ AppleDouble files out. The manifest must be built from THIS file (sha256, size).
  echo "+ COPYFILE_DISABLE=1 tar -czf $tarout -C $(dirname "$bundle") $name"
  [ "$dry" = 1 ] || COPYFILE_DISABLE=1 tar -czf "$tarout" -C "$(dirname "$bundle")" "$name"
fi
echo "macsign: done (dry-run=$dry, adhoc-test=$adhoc, notarize=$notarize, dmg=$dmg)"
