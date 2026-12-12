#!/usr/bin/env bash
# Tests of tools/updatedrill-evidence.sh with sample pasted outputs: good, real shape, corrupt, lost, other hero, active-char, key, rollback differs, missing rollback, token line, empty.
set -eu
here=$(cd "$(dirname "$0")" && pwd)
fail() { echo "FAIL: $*" >&2; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
U=/Us""ers; H1=1111111111111111111111111111111111111111; H2=2222222222222222222222222222222222222222; H3=3333333333333333333333333333333333333333

# sample VARIANT: writes $tmp/VARIANT.txt
sample() {
  v=$1; f=$tmp/$v.txt
  P="$U/someone/Library/AppSupport/d.idle/bundle/data"
  H4=4444444444444444444444444444444444444444; H5=5555555555555555555555555555555555555555; H6=6666666666666666666666666666666666666666
  # two heroes; Hero is active. Sums use paths relative to data/ like the real block
  mk() { printf '%s  %s\n' "$H1" save/Hero.d2s "$H1" save/Hero.d2s.bak "$H2" save/Hero.key "$H3" save/Hero.ma0 "$H4" save/Hero.map "$H5" save/Other.d2s "$H6" instances/main/active-char "$H1" didle.json; }
  hb=$(mk | sort); ha=$hb
  case $v in
    realshape) ha=$(mk | sed "s#^$H1  save/Hero.d2s\$#$H2  save/Hero.d2s#; s#^$H3  save/Hero.ma0#$H4  save/Hero.ma0#" | sort) ;;
    corrupt) ha=$(mk | sed "s#^$H1  save/Hero.d2s\$#$H2  save/Hero.d2s#; s#^$H1  save/Hero.d2s.bak#$H3  save/Hero.d2s.bak#" | sort) ;;
    lost) ha=$(mk | grep -v Hero.map | sort) ;;
    otherhero) ha=$(mk | sed "s#^$H5  save/Other.d2s#$H4  save/Other.d2s#" | sort) ;;
    activechar) ha=$(mk | sed "s#^$H6  instances#$H5  instances#" | sort) ;;
    keychanged) ha=$(mk | sed "s#^$H2  save/Hero.key#$H5  save/Hero.key#" | sort) ;;
    mismatch) ha=$(printf '%s\n' "$hb" | sed "1s/^$H1/$H5/") ;;
  esac
  hr=$ha
  [ "$v" != rbdiffers ] || hr=$(printf '%s\n' "$hb")
  [ "$v" != rbdiffers ] || ha=$(mk | sed "s#^$H3  save/Hero.ma0#$H4  save/Hero.ma0#" | sort)
  [ "$v" != rbdiffers ] || hr=$(mk | sed "s#^$H3  save/Hero.ma0#$H5  save/Hero.ma0#" | sort)
  hb=$(printf '%s\n' "$hb" | sed "s#  \(save\|instances\|didle\)#  $P/\1#")
  ha=$(printf '%s\n' "$ha" | sed "s#  \(save\|instances\|didle\)#  $P/\1#")
  hr=$(printf '%s\n' "$hr" | sed "s#  \(save\|instances\|didle\)#  $P/\1#")
  {
    echo "@@ platform"; echo "Darwin 25.1.0 arm64"
    echo "@@ version-before"; echo "didle 0.1.5"
    echo "@@ channel"; echo '  "update_channel": "rc",'
    case $v in withactive|otherhero) ;; *) false ;; esac && { echo "@@ active-char"; echo Hero; }
    echo "@@ shasum-before"; echo "$hb"
    echo "@@ check"; echo "Update 0.1.6 is available: run didle --update"
    echo "@@ update"; echo "downloading didle-0.1.6-darwin-arm64.tar.gz"; echo "signature verified, sha256 verified"; echo "installed 0.1.6"
    [ "$v" != token ] || echo "dashboard: http://127.0.0.1:8080/?token=abcdef0123456789"
    [ "$v" != paths ] || { echo "log $U/someone/x/y"; echo "log /ho""me/someone/z"; echo "log C:\\Us""ers\\someone\\w"; echo "log C:/Us""ers/someone/v"; }
    echo "@@ version-after-update"; echo "didle 0.1.6"
    echo "@@ shasum-after-update"; echo "$ha"
    if [ "$v" != norollback ]; then echo "@@ rollback"; echo "rolled back to 0.1.5"; fi
    echo "@@ version-after-rollback"; if [ "$v" = norollback ]; then echo "didle 0.1.6"; else echo "didle 0.1.5"; fi
    echo "@@ shasum-after-rollback"; echo "$hr"
  } > "$f"
}
run() { sample "$1"; mkdir -p "$tmp/o$1"; "$here/updatedrill-evidence.sh" "$tmp/$1.txt" --host macos --date 2026-12-11 --out-dir "$tmp/o$1" > "$tmp/$1.out" 2>&1 && echo 0 || echo $?; }
doc() { echo "$tmp/o$1/update-drill-real-2026-12-11-macos.md"; }

r=$(run good); [ "$r" = 0 ] || fail "good: want exit 0, got $r: $(cat "$tmp/good.out")"
grep -q '^GATE G5: MET' "$(doc good)" || fail "good: no MET line"
grep -q '@@ shasum-before' "$(doc good)" || fail "good: raw paste not embedded"
grep -q "$U/someone" "$(doc good)" && fail "good: home path leaked"

r=$(run norollback); [ "$r" != 0 ] || fail "norollback: want nonzero"
grep -q '^GATE G5: PARTIAL' "$(doc norollback)" || fail "norollback: no PARTIAL"
grep -q 'rollback output present' "$(doc norollback)" || fail "norollback: miss not listed"
grep -q 'GATE G5: MET' "$(doc norollback)" && fail "norollback: MET written"

# the real 0.1.6 shape: active hero d2s+ma0 rewritten, old d2s kept as .bak, rest identical -> MET
for v in realshape withactive; do
  r=$(run $v); [ "$r" = 0 ] || fail "$v: want exit 0, got $r: $(cat "$tmp/$v.out")"
  grep -q '^GATE G5: MET' "$(doc $v)" || fail "$v: no MET line"
  grep -q '^## Data rule' "$(doc $v)" || fail "$v: rule text not written"
done
r=$(run realshape); [ "$r" = 0 ] || fail; grep -q 'inferred' "$(doc realshape)" || fail "realshape: inference not stated"
# must stay PARTIAL: name of the miss reason checked
partial() { v=$1; want=$2; r=$(run "$v"); [ "$r" != 0 ] || fail "$v: want nonzero"
  grep -q '^GATE G5: PARTIAL' "$(doc "$v")" || fail "$v: no PARTIAL"
  grep -q "$want" "$(doc "$v")" || fail "$v: reason '$want' missing"
  grep -q 'GATE G5: MET' "$(doc "$v")" && fail "$v: MET written"; return 0; }
partial mismatch 'changed didle.json'
partial corrupt 'old .d2s not kept as .d2s.bak'
partial lost 'lost file'
partial otherhero 'active hero is Hero'
partial activechar 'changed instances/main/active-char'
partial keychanged 'only .d2s, .ma0, .d2s.bak'
partial rbdiffers 'after-rollback list differs'

r=$(run token); [ "$r" = 0 ] || fail "token: line is redacted, drill still MET (got $r)"
grep -q 'token=' "$(doc token)" && fail "token: login token leaked"
grep -q 'login token removed' "$(doc token)" || fail "token: no redaction marker"

r=$(run paths); [ "$r" = 0 ] || fail "paths: want exit 0, got $r"
d=$(doc paths)
grep -q 'someone' "$d" && fail "paths: user name leaked"
grep -qE '/Us''ers/|/ho''me/|Us''ers[\\/]' "$d" && fail "paths: home prefix left"
grep -qF '$HOME/x/y' "$d" && grep -qF '%USERPROFILE%\w' "$d" || fail "paths: no \$HOME / %USERPROFILE% replacement"

printf 'nothing useful\n' > "$tmp/empty.txt"; mkdir "$tmp/oempty"
"$here/updatedrill-evidence.sh" "$tmp/empty.txt" --date 2026-12-11 --out-dir "$tmp/oempty" >/dev/null 2>&1 && fail "empty: want nonzero"
grep -q '^GATE G5: PARTIAL' "$tmp/oempty/update-drill-real-2026-12-11-macos.md" || fail "empty: no PARTIAL"
"$here/updatedrill-evidence.sh" "$tmp/nonexistent" >/dev/null 2>&1 && fail "missing file: want nonzero"
echo "updatedrill-evidence_test: all pass"
