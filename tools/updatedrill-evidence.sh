#!/usr/bin/env bash
# Turns the owner's pasted output of the real update drill (block in docs/process/update-drill-neo.md) into the G5 evidence doc
# docs/probes/update-drill-real-<date>-<host>.md. `GATE G5: MET` only when every required check below holds, else PARTIAL plus the
# list of misses. Data rule (owner decision 2026-12-11): see the RULE text below. Redacts lines with 'token=' and home paths (to $HOME, %USERPROFILE%, since leakcheck flags a masked user dir); reads one file, writes one file, no network, no game.
# Usage: tools/updatedrill-evidence.sh PASTE.txt [--host macos] [--date YYYY-MM-DD] [--out-dir DIR] [--note TEXT]
set -eu
paste=${1:-}; [ -n "$paste" ] && [ -f "$paste" ] || { sed -n '2,6p' "$0" >&2; exit 2; }
shift
host=macos; date=$(date +%F); note=""; out=$(cd "$(dirname "$0")/.." && pwd)/docs/probes
while [ $# -gt 0 ]; do
  case $1 in --host) host=$2 ;; --date) date=$2 ;; --out-dir) out=$2 ;; --note) note=$2 ;; *) echo "updatedrill-evidence: unknown option $1" >&2; exit 2 ;; esac
  shift 2
done
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
# redact first; everything after works on the clean copy
sed -E -e '/token=/c\[line with a login token removed]' -e 's#[A-Za-z]:[\\/]Users[\\/][^\\/ "]+#%USERPROFILE%#g' -e 's#/(Users|home)/[^/ "]+#$HOME#g' -e 's/\r$//' "$paste" > "$tmp/clean"
# split into sections at '@@ name' lines
awk -v d="$tmp" '/^@@ /{f=d "/s." $2; printf "" > f; next} f{print >> f}' "$tmp/clean"
sec() { [ -f "$tmp/s.$1" ] && cat "$tmp/s.$1" || true; }
semver() { grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -n 1 || true; }
hashes() { sec "$1" | grep -E '^[0-9a-f]{40,64} ' | sed -E 's#  +[^ ]*/data/#  data/#; s#  +[^ ]*/bundle/#  bundle/#' | sort || true; }
miss=(); ok=()
need() { if [ "$2" = 1 ]; then ok+=("$1"); else miss+=("$1${3:+ ($3)}"); fi; }
yes() { if "$@" >/dev/null 2>&1; then echo 1; else echo 0; fi; }

old=$(sec version-before | semver); new=$(sec version-after-update | semver); rb=$(sec version-after-rollback | semver)
chk=$(sec check)
need "platform line present" "$([ -n "$(sec platform)" ] && echo 1 || echo 0)" "section '@@ platform' empty or missing"
need "old version printed ($old)" "$([ -n "$old" ] && echo 1 || echo 0)" "section '@@ version-before' has no x.y.z"
need "update_channel is rc" "$(sec channel | yes grep -q '"rc"')" "section '@@ channel' has no \"rc\""
need "--update --check names a version other than $old" "$([ -n "$chk" ] && [ -n "$(printf '%s' "$chk" | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | grep -vx "${old:-none}" | head -n 1)" ] && echo 1 || echo 0)" "section '@@ check'"
need "download verified line in --update output" "$(sec update | yes grep -qi verified)" "no line with 'verified' in '@@ update'"
need "version after update is newer than old ($new)" "$([ -n "$new" ] && [ "$new" != "$old" ] && echo 1 || echo 0)" "section '@@ version-after-update'"
need "version after rollback equals old ($rb)" "$([ -n "$rb" ] && [ "$rb" = "$old" ] && echo 1 || echo 0)" "section '@@ version-after-rollback'"
need "rollback output present" "$([ -n "$(sec rollback)" ] && echo 1 || echo 0)" "section '@@ rollback' empty or missing"
hb=$(hashes shasum-before); ha=$(hashes shasum-after-update); hr=$(hashes shasum-after-rollback)
for k in save active-char didle.json; do
  need "shasum before lists $k" "$(printf '%s\n' "$hb" | yes grep -q "$k")" "section '@@ shasum-before'"
done
rule='every before file still exists; didle.json and every instances/*/active-char identical; every save/ file outside the active hero identical; the active hero (name in active-char, or the one stem that changed when the paste has no "@@ active-char" section) may change <Name>.d2s and <Name>.ma0 only if the old <Name>.d2s content is kept as <Name>.d2s.bak, and its .key, .map and other files stay identical; after rollback equals after update (rollback touches no data)'
# data_check BEFORE AFTER ACTIVE: prints OK or a reason. Lists are sorted "hash  path" lines.
data_check() {
  awk -v active="$3" '
    { sub(/^data\//, "", $2) }
    FNR == NR { b[$2] = $1; next }
    { a[$2] = $1 }
    END {
      for (p in b) if (!(p in a)) { print "lost file " p; exit }
      n = 0
      for (p in a) if (!(p in b) || a[p] != b[p]) {
        if (p == "didle.json" || p ~ /(^|\/)active-char$/) { print "changed " p; exit }
        if (p !~ /^save\//) { print "unexpected change " p; exit }
        f = p; sub(/^save\//, "", f); st = f; sub(/\..*/, "", st); ext = substr(f, length(st) + 2)
        if (ext != "d2s" && ext != "ma0" && ext != "d2s.bak") { print "changed " p " (only .d2s, .ma0, .d2s.bak of the active hero may)"; exit }
        if (n++ && st != hero) { print "more than one hero changed (" hero ", " st ")"; exit }
        hero = st
      }
      if (n == 0) { print "OK"; exit }
      if (active != "" && hero != active) { print "changed save files of " hero ", active hero is " active; exit }
      d = "save/" hero ".d2s"
      if (d in a && a[d] != b[d]) {
        if (!((d ".bak") in a) || a[d ".bak"] != b[d]) { print "active hero " hero ": old .d2s not kept as .d2s.bak"; exit }
      }
      print "OK"
    }' <(printf '%s\n' "$1") <(printf '%s\n' "$2")
}
act=$(sec active-char | head -n 1 | tr -d '[:space:]')
if [ -z "$hb" ] || [ -z "$ha" ] || [ -z "$hr" ]; then r="a shasum section is missing or empty"; else
  r=$(data_check "$hb" "$ha" "$act"); [ "$r" != OK ] || { [ "$ha" = "$hr" ] && r=OK || r="after-rollback list differs from after-update"; }
  [ "$r" != OK ] || { r=$(data_check "$hb" "$hr" "$act"); }
fi
need "data rule holds across update and rollback" "$([ "$r" = OK ] && echo 1 || echo 0)" "$r"

if [ ${#miss[@]} = 0 ]; then
  gate="GATE G5: MET (real $old client updated to $new, data rule holds, rollback ok, platform $host)"
else
  gate="GATE G5: PARTIAL (${#miss[@]} check(s) missing or failing, see the list below)"
fi
f=$out/update-drill-real-$date-$host.md; mkdir -p "$out"
{
  echo "# Update drill on a real client, $host, $date"; echo
  echo "$gate"; echo
  echo "> status: RECORD, generated by tools/updatedrill-evidence.sh from the owner's pasted output (docs/process/update-drill-neo.md). Login-token lines and home paths are redacted."
  echo "> Tags: V = present in the pasted output, U = not in it."; echo
  echo "## Data rule"; echo; echo "$rule"; echo
  echo "Active hero: ${act:-not in the paste (inferred as the one stem whose files changed; U)}."; echo
  echo "## Notes"; echo
  echo "- ${note:-No operator note.}"; echo
  echo "## Checks"; echo
  for m in "${ok[@]}"; do echo "- PASS (V) $m"; done
  for m in ${miss[@]+"${miss[@]}"}; do echo "- MISSING $m"; done | sed 's/^- MISSING /- FAIL (U) /'
  echo; echo "## Pasted output (verbatim, redacted)"; echo
  echo '```'; cat "$tmp/clean"; echo '```'
} > "$f"
echo "$gate"; echo "wrote $f"
[ ${#miss[@]} = 0 ]
