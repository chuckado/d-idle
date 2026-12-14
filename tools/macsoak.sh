#!/usr/bin/env bash
# Soak skeleton for the macOS bundle (card macdeploy). Run it ON the Mac, inside the unpacked bundle's parent:
#   tools/macsoak.sh [--dry-run] --bundle ~/didle-X.Y.Z --game "<game folder>" --name Hero --class Sorceress [--hours 8] [--out DIR]
# Starts `didle --background`, samples `didle status --json` and `ps` every 10 minutes into DIR/samples.log,
# then runs `didle stop` and records the exit. Same shape as docs/probes/bundle-linux-soak-0.1.4-2026-12-03.md.
# The status JSON can name the dashboard link: the access token (?t=, &t=) is redacted before it is written, and
# samples.log is still mode 0600 and not to be shared unread.
# Each sample also gets (appended, the old lines are unchanged): `progress` (clvl area kills deaths xp from the last
# `minute` line of d2bot.log in status log_dir; the bot's own log, no API call and no token), `disk` (free MB of the
# data volume and of $HOME), `d2d pids=N` and `relaunch total=N`. At the end d2bot.log* is copied into the folder and
# verdict.txt gets one line per gate criterion (PASS/FAIL/UNKNOWN); the same line goes to samples.log.
# The bot log is found by search: newest <bundle>/data/instances/*/logs/bot.log* (JSON lines; `minute` line with
# clvl, area, kills, deaths, xp), else the old status log_dir/d2bot.log (key=value lines). Each sample also records
# `status level=.. attention=..` from the status JSON (no token). Copies land in the folder as d2bot.log*.
# Plan check (card soakplan): each sample also gets `plan name=.. source=chosen|default|none stat=N skill=N ts=..` from GET
# /api/hero/build on the bundle's watch port (the token comes from the status JSON's dashboard link, else <data dir>/watch.token (Linux link has no ?t=), goes to curl through
# stdin and is never written; `plan unavailable` when the call fails). Verdict 7-points-spent: FAIL when the plan source is
# `none` after 10 minutes or more than 5 points stay unspent for over an hour; UNKNOWN without data.
# --plan ID: after the start, choose that plan with POST /api/hero/build on the answer port (U: not run live; the hero is
# still created by the bundle's --name/--class); without it the app's own default applies. The plan is named in the header.
# Tripwires (card soaktrip, docs/process/soak-gates.md): the sampler evaluates progression checkpoints at minute 10, hour 1,
# hour 2 (merc), hour 4 and hour 8 and ABORTS the soak on the first miss (didle stop, logs copied, verdict written, exit 3). A
# missing input is a FAIL, never UNKNOWN. `--verdict-only` re-judges the same checkpoints as verdict criterion 8-tripwires.
# Binding (card soakbind): with --effcfg-bin PATH (an `effcfg` binary built from the draft's tag commit, e.g. `go build -o effcfg
# ./cmd/effcfg`) and --effcfg-repo DIR (that checkout, for release/features.json; default: this script's repo) the soak records, at the start
# and again at the end, one `binding` line: bundle sha256 (--bundle-sha256 HEX, the tarball's; the didle binary's is always hashed), bot
# commit (didle --version), the checkout's commit, the EFFECTIVE config hash of the bundle's own state dir (effcfg --app --state
# <bundle>/data/instances/*/state, so dashboard edits in tuning.json count) and the EXPECTED hash (effcfg --app --check, the preset the
# draft's release/features.json asserts). Verdict criterion 9-config: FAIL on a hash mismatch, a failed features check or a checkout commit
# that is not the bot commit; UNKNOWN when no binding could be taken. The same lines go to <out>/BINDING.md with the planned duration.
# The planned duration (hours, samples, end time) is in the header, in BINDING.md and in the verdict ("ran K of N samples").
# Offline: --verdict-only DIR re-judges an existing folder; --samples N and --settle S shorten a rehearsal.
set -eu

# Tripwire thresholds (environment overrides them). Derivation, from the two Linux 1x Sorceress runs on the default plan:
# the 12-08 soak (docs/probes/linux-soak-0.1.6-2026-12-09.md, V minute lines): clvl 5 at minute 46, 6 at 77, 10 at 235,
# 13 at 414 and never 14; kills 78 at minute 10. The 12-09 soak (samples.log, V): clvl 4 at 25, 5 at 50, 6 at 80,
# kills 77-85 at minute 10. So clvl 4 at 60 min is a floor with one level of margin below both runs, clvl 10 at 240 min
# is the earlier run's pace, and the stall level 13 must be exceeded by hour 8. Kills at minute 10 are well under half of
# both runs. The Paladin floors reuse the Sorceress numbers (U: no 1x Paladin soak exists; the lab rows reach Andariel
# at about clvl 20-25 in 19-41 wall minutes). Gear: the starter defence is 6 (V zone entry line "def":6 at clvl 1, and
# "def 6 all night" in the 12-08 run), so def > 6 means something was equipped. Merc: the zone entry field "merc" is
# "none" until hired (V); the free Act 1 rogue is claimed from Kashya only after Blood Raven is dead (V: the 12-09 run was
# clvl 7 on Den of Evil at 2 h 14 with merc none and no Blood Raven attempt yet), so the merc check is conditional: it counts
# from the first sample that saw the Blood Raven kill (`br=` in the trip line, see brdone below), not from a clock.
TRIP_M10_S=${TRIP_M10_S:-600} TRIP_M10_KILLS=${TRIP_M10_KILLS:-30}
TRIP_H1_S=${TRIP_H1_S:-3600} TRIP_H1_CLVL=${TRIP_H1_CLVL:-4} TRIP_H1_DEF=${TRIP_H1_DEF:-7}
TRIP_MERC_GRACE_S=${TRIP_MERC_GRACE_S:-1800} TRIP_BR_S=${TRIP_BR_S:-21600}
# h4 clvl is record-only (soakh4): a warning line and a verdict note, never an abort; the area check and h8 stay hard
TRIP_H4_S=${TRIP_H4_S:-14400} TRIP_H4_CLVL=${TRIP_H4_CLVL:-10} TRIP_H4_AREA=${TRIP_H4_AREA:-3}
TRIP_H8_S=${TRIP_H8_S:-28800} TRIP_H8_CLVL=${TRIP_H8_CLVL:-14}
# Body armor (card strfloor): the soak Sorceress sat at Str 10 and never wore armor (docs/probes/soak-no-body-armor-2026-12-09.md).
# From the first sample at clvl >= TRIP_TORSO_CLVL the `worn at zone entry` line must carry slot 3 (torso, V: slot numbers of that line).
TRIP_TORSO_CLVL=${TRIP_TORSO_CLVL:-8}
# The engine flags the app passes (cmd/didlebundle/plan.go D2DArgs), each one enabling a capability the app preset needs:
# --vault-pay = vault.paygold, --read-combat = read.combat-events, --item-verbs = the item verbs (item.equip, item.move ...).
# One table here until effcfg's list lands (S: a flag implies its cap in the fork build; the engine's own `caps` is not logged).
TRIP_FLAGS=${TRIP_FLAGS:---vault-pay,--read-combat,--item-verbs}
# TRIP_SHIPPED=1 (the app's SHIPPED config, no player: gear manual, quests tap, locked unlocks, ADR 0036; the 60 minute play-time
# cap parks the hero in town when nobody taps the dashboard): skips what only a player or an unlocked automation can do, that is
# the gear (h1 def, torso), merc, Blood Raven (h6) and the post-cap progress floors (h4, h8). Kept: m10 (plan, auto-alloc, kills,
# level, flags, measured env) and the h1 level floor. The verdict criteria (crash, stall, memory, deaths, clean stop, disk) are
# unchanged except that in such a run a hero PARKED by the cap (the `playcap ... parked=true` sample lines) passes: samples while parked do not
# count for criterion 2 (no stall), and the h1..h8 checkpoints after the park are skipped. A stall before the park, or a
# hero neither progressing nor parked, still FAILs. Stand-in runs (TRIP_SHIPPED=0) are unchanged.
TRIP_SHIPPED=${TRIP_SHIPPED:-0}
# SOAK_MERC_TRIPWIRE=0 waives the merc check (default 1): for runs whose merc policy is player-managed (the free Rogue is a
# player claim, a stand-in run has no player to hire). The check also counts a merc that was hired and then died as hired: a
# dead merc prints merc=none in the zone entry, so once any sample showed a merc (not none/missing) the check is satisfied.
SOAK_MERC_TRIPWIRE=${SOAK_MERC_TRIPWIRE:-1}
here=$(cd "$(dirname "$0")" && pwd)

effbin="" effrepo="" bsha="" dry=0 bundle="" game="" name="" class="" hours=8 out="" interval=600 samples_n="" settle=20 vonly="" logdir="" plan=""
while [ $# -gt 0 ]; do
  case $1 in
    --dry-run) dry=1 ;;
    --bundle) shift; bundle=${1:-} ;;
    --game) shift; game=${1:-} ;;
    --name) shift; name=${1:-} ;;
    --class) shift; class=${1:-} ;;
    --hours) shift; hours=${1:-} ;;
    --out) shift; out=${1:-} ;;
    --interval) shift; interval=${1:-} ;;
    --samples) shift; samples_n=${1:-} ;;
    --settle) shift; settle=${1:-} ;;
    --plan) shift; plan=${1:-} ;;
    --logdir) shift; logdir=${1:-} ;;
    --effcfg-bin) shift; effbin=${1:-} ;;
    --effcfg-repo) shift; effrepo=${1:-} ;;
    --bundle-sha256) shift; bsha=${1:-} ;;
    --verdict-only) shift; vonly=${1:-} ;;
    -h|--help) sed -n '2,36p' "$0"; exit 0 ;;
    *) echo "macsoak: unknown argument $1" >&2; exit 2 ;;
  esac
  shift
done

# findlog BUNDLE LOGDIR: print the bot log directory (holding bot.log or d2bot.log), or nothing.
findlog() {
  f=$(ls -t "$1"/data/instances/*/logs/bot.log 2>/dev/null | head -n 1) || true
  if [ -n "$f" ]; then dirname "$f"; return 0; fi
  if [ -n "$2" ] && [ -f "$2/d2bot.log" ]; then printf '%s\n' "$2"; fi
}
# jv KEY: value of a JSON key ("k":123 or "k":"s") in the line on stdin
jv() { sed -n 's/.*"'"$1"'": *"\{0,1\}\([^",}]*\).*/\1/p' | head -n 1; }

# apicall METHOD PORT PATH DASHBOARD [BODY]: one local API call; the bearer token (the t= of the dashboard link) goes in through
# curl's config on stdin, so it is in no argument list and no log. Prints the body, fails on a non-2xx answer.
apicall() {
  tok=$(printf '%s' "$4" | sed -n 's/.*[?&]t=\([^&" ]*\).*/\1/p')
  # no ?t= in the link (Linux): the token is the first line of <data dir>/watch.token
  if [ -z "$tok" ]; then
    for f in "$bundle/data/watch.token" "${ld:+$ld/../../../watch.token}" "${lg:+$lg/../watch.token}" "$HOME/Library/Application Support/d.idle/watch.token"; do
      [ -n "$f" ] && [ -f "$f" ] || continue
      tok=$(head -n 1 "$f" | tr -d '\r\n '); [ -z "$tok" ] || break
    done
  fi
  body=${5:-}
  { printf 'header = "Authorization: Bearer %s"\n' "$tok"; printf 'header = "Origin: http://127.0.0.1:%s"\n' "${orgport:-$2}"
    [ -z "$body" ] || printf 'header = "Content-Type: application/json"\n'; } |
    curl -sf -m 10 -K - -X "$1" ${body:+--data-raw "$body"} "http://127.0.0.1:$2$3"
}
# planline STATUSJSON: the `plan` line text for one sample (no token in it)
planline() {
  dash=$(printf '%s' "$1" | sed -n 's/.*"dashboard": *"\([^"]*\)".*/\1/p'); wp=$(printf '%s' "$1" | sed -n 's/.*"Watch": *\([0-9]*\).*/\1/p' | head -n 1)
  [ -n "$wp" ] && [ -n "$dash" ] || { echo unavailable; return; }
  b=$(apicall GET "$wp" /api/hero/build "$dash") || { echo unavailable; return; }
  stt=$(printf '%s' "$b" | sed -n 's/.*"state": *{\([^}]*\)}.*/\1/p')
  un=$(printf '%s' "$b" | sed -n 's/.*"unspent": *{\([^}]*\)}.*/\1/p')
  lk=$(printf '%s' "$stt" | jv locked); src=$(printf '%s' "$stt" | jv source)
  case $lk in true) [ "$src" = default ] || src=chosen ;; *) src=none ;; esac
  echo "name=$(printf '%s' "$stt" | jv build) source=$src stat=$(printf '%s' "$un" | jv stat) skill=$(printf '%s' "$un" | jv skill)"
}

# tripeval DIR: judge the progression checkpoints from DIR/samples.log. Prints OK, NA (no checkpoint reached yet) or the
# reasons, one per line, prefixed by the checkpoint (m10 h1 h4 h6 h8, plus merc). Fail closed: a missing field fails its checkpoint.
tripeval() {
  L=$1/samples.log
  [ -f "$L" ] || { echo "all: samples.log missing"; return; }
  h1=$TRIP_H1_CLVL; h4=$TRIP_H4_CLVL; h8=$TRIP_H8_CLVL
  tout=$(awk -v m10s="$TRIP_M10_S" -v m10k="$TRIP_M10_KILLS" -v h1s="$TRIP_H1_S" -v h1c="$h1" -v h1d="$TRIP_H1_DEF" -v mgs="$TRIP_MERC_GRACE_S" -v brs="$TRIP_BR_S" \
      -v h4s="$TRIP_H4_S" -v h4c="$h4" -v h4a="$TRIP_H4_AREA" -v h8s="$TRIP_H8_S" -v h8c="$h8" -v flags="$TRIP_FLAGS" -v tqc="$TRIP_TORSO_CLVL" -v shp="$TRIP_SHIPPED" -v mtw="$SOAK_MERC_TRIPWIRE" '
    function kv(line, key,   i, n, a, f) { n = split(line, f, " "); for (i = 1; i <= n; i++) { split(f[i], a, "="); if (a[1] == key && index(f[i], "=")) return substr(f[i], length(key) + 2) } return "" }
    function commit() { if (!open) return; n++; br[n]=cbr; ts[n]=cts; cl[n]=ccl; ar[n]=car; ki[n]=cki; ps[n]=cps; aa[n]=caa; mc[n]=cmc; df[n]=cdf; ms[n]=cms; fl[n]=cfl; to[n]=cto; pkd[n]=pkany; open=0 }
    function reset() { open=1; cts=""; ccl=""; car=""; cki=""; cps=""; caa=""; cmc=""; cdf=""; cms=""; cfl=""; cbr=""; cto="" }
    function num(x) { return x ~ /^[0-9]+$/ }
    / start ts=/ { t0 = kv($0, "ts") + 0 }
    / sample [0-9]+ of / { commit(); reset() }
    / progress ts=/ && open { cts = kv($0, "ts"); ccl = kv($0, "clvl"); car = kv($0, "area"); cki = kv($0, "kills") }
    / plan name=/ && open { cps = kv($0, "source") }
    / playcap enabled=/ { if ($0 ~ / parked=true/) pkany = 1 }
    / trip ts=/ && open { caa = kv($0, "autoalloc"); cmc = kv($0, "merc"); cdf = kv($0, "def"); cms = kv($0, "measured"); cfl = kv($0, "flags"); cbr = kv($0, "br"); cto = kv($0, "torso") }
    END {
      commit()
      if (n == 0) { print "all: no sample"; exit }
      if (!t0) t0 = ts[1] + 0
      last = 0; for (i = 1; i <= n; i++) if (num(ts[i]) && ts[i] + 0 > last) last = ts[i] + 0
      el = last - t0
      nreq = split(flags, req, ",")
      reached = 0
      # merc: only owed once Blood Raven is dead (the free rogue comes from Kashya as her reward); the first sample that saw
      # the kill sets br, and a merc still none/missing mgs seconds later is the miss. Checked on every sample.
      hired = 0
      if (shp != "1" && mtw != "0") for (i = 1; i <= n; i++) { if (mc[i] != "" && mc[i] != "none" && mc[i] != "?") hired = 1
        if (!hired && num(br[i]) && num(ts[i]) && ts[i] - br[i] >= mgs && (mc[i] == "" || mc[i] == "none" || mc[i] == "?")) {
        printf "merc: no merc hired %ds after Blood Raven died (merc %s)\n", ts[i] - br[i], (mc[i] == "" ? "missing" : mc[i]); reached = 1; break } }
      # body armor: the first sample at clvl >= tqc must show slot 3 worn (missing worn line fails closed)
      if (shp != "1") for (i = 1; i <= n; i++) if (num(cl[i]) && cl[i] + 0 >= tqc + 0) {
        if (to[i] != "1") { printf "gear: no body armor worn at clvl %s (torso %s; the hero needs Str for armor)\n", cl[i], (to[i] == "" ? "missing" : to[i]); reached = 1 }
        break }
      # first record at or after each checkpoint
      cps_[1] = m10s; cps_[2] = h1s; cps_[3] = brs; cps_[4] = h4s; cps_[5] = h8s
      name[1] = "m10"; name[2] = "h1"; name[3] = "h6"; name[4] = "h4"; name[5] = "h8"
      for (c = 1; c <= 5; c++) {
        if (shp == "1" && c >= 3) continue
        if (el < cps_[c]) continue
        reached = 1; r = 0
        for (i = 1; i <= n; i++) if (num(ts[i]) && ts[i] - t0 >= cps_[c]) { r = i; break }
        # shipped run that parked cleanly (ADR 0036): the post-m10 floors need a hero that plays on
        if (shp == "1" && c >= 2 && r && pkd[r]) continue
        if (!r) { printf "%s: no sample after %ds\n", name[c], cps_[c]; continue }
        bad = ""
        if (c == 1) {
          if (ps[r] != "default" && ps[r] != "chosen") bad = bad "plan source " (ps[r] == "" ? "missing" : ps[r]) "; "
          if (!num(aa[r])) bad = bad "auto-alloc count missing; "; else if (aa[r] + 0 < 1) bad = bad "no point spent (auto-alloc 0); "
          if (ms[r] != "0") bad = bad "measured env " (ms[r] == "" ? "unknown" : "set (D2BOT_RUN)") "; "
          if (!num(cl[r]) || cl[r] + 0 <= 1) bad = bad "hero level " (cl[r] == "" ? "missing" : cl[r]) " (need > 1); "
          if (!num(ki[r]) || ki[r] + 0 < m10k + 0) bad = bad "kills " (ki[r] == "" ? "missing" : ki[r]) " < " m10k "; "
          for (k = 1; k <= nreq; k++) if (req[k] != "" && index("," fl[r] ",", "," req[k] ",") == 0) bad = bad "engine flag " req[k] " missing; "
        } else if (c == 2) {
          if (!num(cl[r]) || cl[r] + 0 < h1c + 0) bad = bad "clvl " (cl[r] == "" ? "missing" : cl[r]) " < " h1c "; "
          if (shp != "1" && (!num(df[r]) || df[r] + 0 < h1d + 0)) bad = bad "no gear equipped (def " (df[r] == "" ? "missing" : df[r]) " < " h1d "); "
        } else if (c == 3) {
          if (!num(br[r])) bad = bad "Blood Raven not dead after " brs "s (clvl " (cl[r] == "" ? "missing" : cl[r]) "); "
        } else if (c == 4) {
          # record-only (soakh4): two rc builds both reached clvl 9 at 4 h; the hard level floor is h8
          if (!num(cl[r]) || cl[r] + 0 < h4c + 0) printf "h4note: clvl %s < %s (record-only)\n", (cl[r] == "" ? "missing" : cl[r]), h4c
          mx = -1; for (i = 1; i <= r; i++) if (num(ar[i]) && ar[i] + 0 > mx) mx = ar[i] + 0
          if (mx < h4a + 0) bad = bad "never left the Rogue Encampment/Blood Moor (max area " mx " < " h4a "); "
        } else {
          if (!num(cl[r]) || cl[r] + 0 < h8c + 0) bad = bad "clvl " (cl[r] == "" ? "missing" : cl[r]) " < " h8c " (the stall level was 13); "
        }
        if (bad != "") printf "%s: %s\n", name[c], bad
        else ok++
      }
      if (!reached) print "NA"
    }' "$L")
  if [ -n "$tout" ]; then printf '%s\n' "$tout"; else echo OK; fi
}
# tripfatal TEXT: tripeval output without the record-only h4note lines (a note-only result counts as OK).
tripfatal() { f=$(printf '%s\n' "$1" | grep -v '^h4note:' || true); if [ -n "$f" ]; then printf '%s\n' "$f"; elif printf '%s' "$1" | grep -q '^h4note:'; then echo OK; else printf '%s\n' "$1"; fi; }
tripnotes() { printf '%s\n' "$1" | sed -n 's/^h4note: /h4: /p' | tr '\n' ' ' | sed 's/ *$//'; }

# bindline WHEN: one `binding` line (stdout) for the bundle's effective config, see the header. Fails closed per field
# (`unavailable`), never prints a token.
bindline() {
  bc=$("$bundle/didle" --version 2>/dev/null | sed -n 's/.*bot commit \([0-9a-f]*\).*/\1/p' | head -n 1)
  ds=$( (sha256sum "$bundle/didle" 2>/dev/null || shasum -a 256 "$bundle/didle" 2>/dev/null) | cut -d' ' -f1)
  er=${effrepo:-$(cd "$(dirname "$0")/.." && pwd)}
  rc=$(git -C "$er" rev-parse HEAD 2>/dev/null || true)
  sd=$(ls -d "$bundle"/data/instances/*/state 2>/dev/null | head -n 1) || true
  cfg=unavailable exp=unavailable chk=unavailable
  if [ -n "$effbin" ] && [ -x "$effbin" ] && [ -n "$sd" ]; then
    hj() { sed -n 's/^  "hash": *"\([^"]*\)".*/\1/p' | head -n 1; }
    cfg=$("$effbin" --app --repo "$er" --state "$sd" 2>/dev/null | hj) || true
    if e=$("$effbin" --app --repo "$er" --check 2>/dev/null); then chk=ok; else chk=fail; fi
    exp=$(printf '%s\n' "$e" | hj) || true
    [ -n "$cfg" ] || cfg=unavailable; [ -n "$exp" ] || exp=unavailable
  fi
  echo "binding at=$1 bot=${bc:-unavailable} repo=${rc:-unavailable} didle_sha256=${ds:-unavailable} bundle_sha256=${bsha:-unavailable} cfg=$cfg expected=$exp features=$chk"
}

# verdict DIR: judge the gate criteria from DIR/samples.log (and DIR/d2bot.log*). One line, PASS/FAIL/UNKNOWN each.
verdict() {
  d=$1; L=$d/samples.log
  [ -f "$L" ] || { echo "macsoak: $L not found" >&2; return 2; }
  tot=$(grep -c '^[0-9-]* [0-9:]* sample ' "$L" || true)
  run=$(grep -c '"running": *true' "$L" || true)
  badlog=$(cat "$d"/d2bot.log* 2>/dev/null | grep -ciE 'panic:|fatal error' || true)
  if [ "$tot" -eq 0 ]; then c1=UNKNOWN
  elif [ "$run" -lt "$tot" ] || [ "$badlog" -gt 0 ]; then c1=FAIL
  elif ls "$d"/d2bot.log* >/dev/null 2>&1; then c1=PASS; else c1=UNKNOWN; fi
  # 2 stall (kills+xp unchanged for over 1 h) and 4 deaths (max seen, U: counter resets with the bot process)
  eval "$(grep -E ' (progress|playcap) ' "$L" | awk -v shp="$TRIP_SHIPPED" '
    / playcap / { if (shp == "1") pk = ($0 ~ / parked=true/) ? 1 : 0; next }
    { ts=0;k="";x="";dd=""; for(i=1;i<=NF;i++){ split($i,a,"="); if(a[1]=="ts")ts=a[2]; if(a[1]=="kills")k=a[2]; if(a[1]=="xp")x=a[2]; if(a[1]=="deaths")dd=a[2] }
      if(dd!=""){ if(dd+0>dm)dm=dd+0; hd=1 }
      if(pk) next
      if(k==""||x==""||ts==0) next
      n++; key=k "/" x
      if(n==1||key!=last){last=key;since=ts}
      if(ts-since>3600)stall=1 }
    END { printf "np=%d stall=%d hd=%d dm=%d\n", n, stall, hd, dm }')"
  if [ "${np:-0}" -lt 2 ]; then c2=UNKNOWN; elif [ "$stall" = 1 ]; then c2=FAIL; else c2=PASS; fi
  if [ "${hd:-0}" = 0 ]; then c4=UNKNOWN; elif [ "$dm" -ge 10 ]; then c4=FAIL; else c4=PASS; fi
  mx=$(awk '/\/d2d$/ && $2+0>m {m=$2+0} END{print m+0}' "$L")
  if [ "$mx" -eq 0 ]; then c3=UNKNOWN; elif [ "$mx" -ge 3145728 ]; then c3=FAIL; else c3=PASS; fi
  # Leftover lines follow `stop exit`: `PID ARGS` (full args since g2rejudge) or `PID PATH` (older logs). The tray helper stays by
  # design on Linux (cmd/didlebundle/main.go), so a `tray run` line is ignored; an old line that is only the bundle's didle binary
  # counts as that helper when the stop printed `didle: stopped` (the bot is then known gone). Anything else (d2d, a bot) fails.
  lo=$(awk '/stop exit/ {s=1; next} s && /^[0-9]+ \// {print}' "$L" | awk -v stopped="$(grep -c '^didle: stopped' "$L")" '
    / tray run/ {next}
    stopped > 0 && $0 ~ /^[0-9]+ [^ ]*\/didle$/ {next}
    {print}')
  if ! grep -q 'stop exit 0$' "$L"; then
    if grep -q 'stop exit' "$L"; then c5=FAIL; else c5=UNKNOWN; fi
  elif grep -q 'after stop: no bundle process left' "$L" || [ -z "$lo" ]; then c5=PASS
  else c5=FAIL; fi
  lk=$(grep -o ' logkb=[0-9]*' "$L" | tail -n 1 | cut -d= -f2)
  if [ -z "$lk" ]; then c6=UNKNOWN; elif [ "$lk" -gt 102400 ]; then c6=FAIL; else c6=PASS; fi
  # 7 points spent: from the `plan` lines (ts, source, stat, skill); t0 is the first sample
  c7=$(grep ' plan ' "$L" | awk '
    { ts=0;src="";st="";sk=""; for(i=1;i<=NF;i++){ split($i,a,"="); if(a[1]=="ts")ts=a[2]+0; if(a[1]=="source")src=a[2]; if(a[1]=="stat")st=a[2]; if(a[1]=="skill")sk=a[2] }
      if(ts==0||src=="") next
      if(!t0)t0=ts; n++
      if(src=="none"&&ts-t0>=600)bad=1
      if(st!=""&&sk!=""){ np++; if(st+sk>5){ if(!b0)b0=ts; if(ts-b0>3600)bad=1 } else b0=0 } }
    END { if(n==0)print "UNKNOWN"; else if(bad)print "FAIL"; else if(np==0)print "UNKNOWN"; else print "PASS" }')
  # 9 config binding: every `binding` line must carry equal cfg and expected hashes, a passing features check and a checkout at
  # the bot commit; none or an unavailable one is UNKNOWN (no effcfg given), a wrong one FAIL
  c9=$(grep ' binding at=' "$L" | awk '
    function kv(key,   i, a) { for (i = 1; i <= NF; i++) { split($i, a, "="); if (a[1] == key && index($i, "=")) return substr($i, length(key) + 2) } return "" }
    { n++; c = kv("cfg"); e = kv("expected"); b = kv("bot"); r = kv("repo")
      if (c == "unavailable" || e == "unavailable" || c == "" || e == "") { unk = 1; next }
      if (c != e) { bad = bad "cfg " c " != expected " e " (" kv("at") "); " }
      if (kv("features") != "ok") bad = bad "features check " kv("features") " (" kv("at") "); "
      if (b == "unavailable" || r == "unavailable" || b == "" || r == "" || index(r, b) != 1) bad = bad "checkout " r " is not bot commit " b "; " }
    END { if (bad != "") { gsub(/ *$/, "", bad); print "FAIL(" bad ")" } else if (n == 0 || unk) print "UNKNOWN"; else print "PASS" }')
  # 10 virtual clock: a STALLED line from tools/soakvclock.sh fails it; no vclock line (older runs, no pace log) is UNKNOWN
  c10=$(awk '/ STALLED: virtual clock frozen/ { if (!m) { sub(/^[^ ]* [^ ]* /, ""); m = $0 } } / vclock virtual=/ { n++ }
    END { if (m != "") print "FAIL(" m ")"; else if (n) print "PASS"; else print "UNKNOWN" }' "$L")
  ran=$(grep -o ' sample [0-9]* of [0-9]*$' "$L" | tail -n 1 | sed 's/^ sample //; s/ of / of /')
  tr0=$(tripeval "$d"); tr=$(tripfatal "$tr0"); trn=$(tripnotes "$tr0")
  case $tr in OK) c8=PASS ;; NA) c8=NA ;; *) c8="FAIL($(printf '%s' "$tr" | tr '\n' ' ' | sed 's/ *$//'))" ;; esac
  echo "verdict 1-no-crash=$c1 2-no-stall=$c2 3-memory=$c3 4-deaths=$c4 5-clean-stop=$c5 6-disk=$c6 7-points-spent=$c7 8-tripwires=$c8 9-config=$c9 (deaths max ${dm:-?}, d2d max rss ${mx}kB, log ${lk:-?}kB, ran ${ran:-?} samples)${trn:+ NOTE record-only: $trn} 10-vclock=$c10"
}

[ -z "$vonly" ] || { verdict "$vonly"; exit $?; }
for v in bundle game name class; do
  eval "val=\${$v}"
  [ -n "$val" ] || { echo "macsoak: --$v is required" >&2; exit 2; }
done
case $hours$interval$settle$samples_n in *[!0-9]*|"") echo "macsoak: --hours and --interval are whole numbers" >&2; exit 2 ;; esac
[ -n "$out" ] || out="$HOME/macsoak-$(date +%Y%m%d-%H%M)"
samples=$(( hours * 3600 / interval ))
[ -z "$samples_n" ] || samples=$samples_n
planned="planned ${samples} samples x ${interval}s = $(( samples * interval / 60 )) min (--hours $hours${samples_n:+, --samples $samples_n}); a tripwire or a failed start ends it earlier"

if [ "$dry" = 1 ]; then
  echo "would create $out (mode 0700) with samples.log; $planned"
  echo "macsoak: plan=${plan:-none chosen by the soak (the app default applies)}"
  echo "would run: $bundle/didle --background --game $game --name $name --class $class"
  [ -z "$plan" ] || echo "would choose the plan after the start: POST /api/hero/build {\"build\": \"$plan\"} on the answer port"
  echo "would find the bot log under $bundle/data/instances/*/logs/bot.log*; would sample $samples times, every ${interval}s: $bundle/didle status --json, ps of the bundle's processes"
  echo "would run: $bundle/didle stop, then ps again, and write the result to $out/samples.log"
  exit 0
fi

[ -x "$bundle/didle" ] || { echo "macsoak: $bundle/didle not found" >&2; exit 2; }
mkdir -p "$out"; chmod 700 "$out"
log=$out/samples.log
: > "$log"; chmod 600 "$log"
note() { printf '%s %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >> "$log"; }

"$bundle/didle" --version | head -n 1 >> "$log"
note "start: $name $class game=$game plan=${plan:-default}"
note "start ts=$(date +%s)"
note "$planned; planned end $(date -d "@$(( $(date +%s) + samples * interval ))" '+%F %T' 2>/dev/null || date -r "$(( $(date +%s) + samples * interval ))" '+%F %T' 2>/dev/null || echo unknown)"
echo "macsoak: $planned"
echo "macsoak: plan=${plan:-none chosen by the soak (the app default applies)}"
"$bundle/didle" --background --game "$game" --name "$name" --class "$class" >> "$log" 2>&1 || { note "start failed"; exit 1; }
if [ -n "$plan" ]; then
  k=0; ok=""
  while [ "$k" -lt 12 ] && [ -z "$ok" ]; do
    sleep 5; k=$((k + 1))
    st0=$("$bundle/didle" status --json 2>/dev/null) || true
    ap=$(printf '%s' "$st0" | sed -n 's/.*"Answer": *\([0-9]*\).*/\1/p' | head -n 1)
    da=$(printf '%s' "$st0" | sed -n 's/.*"dashboard": *"\([^"]*\)".*/\1/p')
    [ -n "$ap" ] && [ -n "$da" ] || continue
    apicall POST "$ap" /api/hero/build "$da" "{\"build\":\"$plan\",\"confirm\":true}" >/dev/null && ok=1
  done
  if [ -n "$ok" ]; then note "plan chosen: $plan"; else note "plan choose failed: $plan"; fi
fi
sleep "$settle"
note "$(bindline start)"
aborted=""; lastnote=""
lasttap=$(date +%s); i=0
while [ "$i" -lt "$samples" ]; do
  sleep "$interval"
  i=$((i + 1))
  note "sample $i of $samples"
  st=$("$bundle/didle" status --json 2>&1) || note "status exit $?"
  printf '%s\n' "$st" | sed 's/\([?&]t=\)[^"& ]*/\1REDACTED/g' >> "$log"
  # args=, not comm=: on Linux comm is the bare name, so a path filter on it matched nothing (the 12-09 soaks had "no bundle
  # process" and d2d pids=0 all night). Keep only processes whose executable is under the bundle; print pid rss etime exe.
  psout=$(ps -axo pid=,rss=,etime=,args= | awk -v b="$bundle/" 'index($4, b) == 1 { print $1, $2, $3, $4 }') || true
  if [ -n "$psout" ]; then printf '%s\n' "$psout" >> "$log"; else note "no bundle process"; fi
  lg=$logdir
  [ -n "$lg" ] || lg=$(printf '%s' "$st" | sed -n 's/.*"log_dir": *"\([^"]*\)".*/\1/p' | head -n 1)
  ld=$(findlog "$bundle" "$lg")
  note "status level=$(printf '%s' "$st" | jv level) attention=$(printf '%s' "$st" | jv attention)"
  prog=""; rel=0; lkb=""
  if [ -n "$ld" ]; then
    if [ -f "$ld/bot.log" ]; then
      m=$(grep '"msg":"minute"' "$ld/bot.log" | tail -n 1)
      pv() { printf '%s' "$m" | jv "$1"; }
      rel=$(cat "$ld"/bot.log* 2>/dev/null | grep -c 'relaunch reason=' || true)
    else
      m=$(grep -E ' minute |msg=minute' "$ld/d2bot.log" | tail -n 1)
      pv() { printf '%s' "$m" | tr ' ' '\n' | sed -n "s/^$1=//p" | head -n 1; }
      rel=$(cat "$ld"/d2bot.log* 2>/dev/null | grep -c 'relaunch reason=' || true)
    fi
    [ -z "$m" ] || prog="clvl=$(pv clvl) area=$(pv area) kills=$(pv kills) deaths=$(pv deaths) xp=$(pv xp)"
    lkb=$(du -sk "$ld" | cut -f1)
  fi
  note "progress ts=$(date +%s) ${prog:-unavailable}"
  # frozen virtual clock (soakfreeze): a live process whose pace clock stands still is a stall, not a quiet hero
  [ ! -f "$ld/bot.log" ] || "$here/soakvclock.sh" "$log" "$ld/bot.log" "$out/.vclock.state" "${SOAK_VCLOCK_STALL_S:-600}"
  dfk() { df -Pk "$1" 2>/dev/null | awk 'NR==2{printf "%d", $4/1024}'; }
  dd_=${ld:+$(dirname "$ld")}
  note "disk datafreeMB=$(dfk "${dd_:-$HOME}") homefreeMB=$(dfk "$HOME") logkb=${lkb:-unknown}"
  note "plan $(planline "$st") ts=$(date +%s)"
  # play-time cap (ADR 0036 item 6): one `playcap` line per sample from GET /api/playcap (no token in it); with SOAK_TAP_S=N the
  # sampler is the stand-in player and POSTs /api/playcap/resume (a player action, restarts the cap clock) every N seconds
  dsh=$(printf '%s' "$st" | sed -n 's/.*"dashboard": *"\([^"]*\)".*/\1/p'); wpt=$(printf '%s' "$st" | sed -n 's/.*"Watch": *\([0-9]*\).*/\1/p' | head -n 1)
  apt=$(printf '%s' "$st" | sed -n 's/.*"Answer": *\([0-9]*\).*/\1/p' | head -n 1)
  if [ "${SOAK_TAP_S:-0}" -gt 0 ] && [ $(( $(date +%s) - ${lasttap:-0} )) -ge "$SOAK_TAP_S" ] && [ -n "$apt" ] && [ -n "$dsh" ]; then
    # the answer port refuses an Origin of its own port (V: 403 origin not allowed); the viewer's port (or none) is accepted
    if orgport=$wpt apicall POST "$apt" /api/playcap/resume "$dsh" '{}' >/dev/null; then note "tap ok"; else note "tap failed"; fi
    lasttap=$(date +%s)
    # the free Rogue after Blood Raven is the player's "Take her" verb (needs row merc:claim, merc.auto 0): the stand-in takes it
    if [ -n "$wpt" ] && apicall GET "$wpt" /api/glance "$dsh" 2>/dev/null | grep -q '"id": *"merc:claim"'; then
      if orgport=$wpt apicall POST "$apt" /api/merc/claim "$dsh" '{}' >/dev/null; then note "tap merc claim ok"; else note "tap merc claim failed"; fi
    fi
  fi
  pc=""; [ -z "$wpt" ] || [ -z "$dsh" ] || pc=$(apicall GET "$wpt" /api/playcap "$dsh" 2>/dev/null) || true
  note "playcap enabled=$(printf '%s' "$pc" | jv enabled) remainingSec=$(printf '%s' "$pc" | jv remainingSec) parked=$(printf '%s' "$pc" | jv parked)"
  note "d2d pids=$(printf '%s\n' "$psout" | grep -c '/d2d$' || true) relaunch total=$rel"
  # tripwire inputs; an empty value stays empty so the checkpoint fails closed
  aa=""; mcv=""; dfv=""; brv=""; tov=""
  if [ -n "$ld" ]; then
    # brdone: Blood Raven is dead once the bot logs the kill (`blood raven: attempt N/M end(killed)`) or starts the claim
    # (`merc: claiming the free rogue`, which needs the quest objective met); the first sighting is stored, sampling-granular.
    if [ ! -s "$out/br.first" ] && cat "$ld"/bot.log* "$ld"/d2bot.log* 2>/dev/null | grep -qE 'blood raven: attempt [0-9]+/[0-9]+ end\(killed\)|merc: claiming the free rogue'; then
      date +%s > "$out/br.first"
    fi
    aa=$(cat "$ld"/bot.log* "$ld"/d2bot.log* 2>/dev/null | grep -c 'auto-alloc: clvl' || true)
    ze=$(ls -t "$ld"/bot.log* 2>/dev/null | while read -r f; do grep '"msg":"zone entry"' "$f" | tail -n 1; done | head -n 1)
    mcv=$(printf '%s' "$ze" | jv merc); dfv=$(printf '%s' "$ze" | jv def)
    wz=$(ls -t "$ld"/bot.log* 2>/dev/null | while read -r f; do grep '"msg":"worn at zone entry"' "$f" | tail -n 1; done | head -n 1)
    [ -z "$wz" ] || { if printf '%s' "$wz" | jv worn | grep -qE '(^| )3:'; then tov=1; else tov=0; fi; }
  fi
  fl=""; args=$(ps -axo args= 2>/dev/null | grep -F d2d | grep -v grep) || true
  for f in $(printf '%s' "$TRIP_FLAGS" | tr ',' ' '); do
    printf '%s' "$args" | grep -qF -- "$f" && fl="${fl:+$fl,}$f"
  done
  note "trip ts=$(date +%s) autoalloc=${aa:-} merc=${mcv:-} def=${dfv:-} br=$(cat "$out/br.first" 2>/dev/null) measured=$([ -n "${D2BOT_RUN:-}" ] && echo 1 || echo 0) flags=${fl:-} torso=${tov:-}"
  tw0=$(tripeval "$out"); tw=$(tripfatal "$tw0"); twn=$(tripnotes "$tw0")
  if [ -n "$twn" ] && [ "$twn" != "$lastnote" ]; then note "WARNING record-only tripwire (the soak goes on): $twn"; lastnote=$twn; fi
  case $tw in OK|NA) ;; *)
    note "TRIPWIRE: $(printf '%s' "$tw" | tr '\n' ' ')"; echo "macsoak: TRIPWIRE, aborting the soak: $tw" >&2
    aborted="$tw"; note "aborted after $i/$samples samples ($planned)"; break ;;
  esac
done
note "$(bindline end)"
note "stopping"
"$bundle/didle" stop >> "$log" 2>&1; note "stop exit $?"
sleep "$settle"
left=$(ps -axo pid=,args= | awk -v b="$bundle/" 'index($2, b) == 1 && !/ tray run/ { print $1, $2 }') || true
if [ -n "$left" ]; then printf '%s\n' "$left" >> "$log"; else note "after stop: no bundle process left"; fi
lg=$logdir
[ -n "$lg" ] || lg=$(printf '%s' "${st:-}" | sed -n 's/.*"log_dir": *"\([^"]*\)".*/\1/p' | head -n 1)
ld=$(findlog "$bundle" "$lg")
if [ -n "$ld" ]; then
  for f in "$ld"/bot.log* "$ld"/d2bot.log*; do
    [ -f "$f" ] || continue
    b=$(basename "$f"); cp "$f" "$out/d2bot.${b#*.}" 2>/dev/null || note "log copy failed: $b"
  done
  chmod 600 "$out"/d2bot.log* 2>/dev/null || true
  grep -h 'relaunch reason=' "$out"/d2bot.log* 2>/dev/null | sed -n 's/.*relaunch reason=\([^ ",]*\).*/\1/p' | sort | uniq -c | sed 's/^ */relaunch by reason: /' >> "$log" || true
fi
v=$(verdict "$out"); note "$v"; printf '%s\n' "$v" > "$out/verdict.txt"
{ echo "# macsoak binding ($(date '+%F %T'))"; echo "$planned"; grep ' binding at=' "$log" | sed 's/^[0-9-]* [0-9:]* //'; echo "$v"; } > "$out/BINDING.md"
echo "macsoak: done, see $log"; echo "$v"
if [ -n "$aborted" ]; then
  printf 'ABORTED by tripwire at sample %s of %s (%s): %s\n' "$i" "$samples" "$planned" "$aborted" >> "$out/verdict.txt"; echo "macsoak: ABORTED by tripwire (the early FAIL is the result of this run)"; exit 3
fi
