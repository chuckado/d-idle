#!/usr/bin/env bash
# Lab Mac self-hosted runner for the ui-mac job (design: docs/process/lab-mac-runner.md, card runnerscripts).
#   tools/lab-mac-runner-setup.sh install --lab-user USER [--tighten-lab-home USER] [--dns IP] [--pf-optional] [--yes|--dry-run]
#       root, ON the lab Mac, run by the owner: wrapper, pinned runner tarball, pinned CocoaPods, pf anchor, LaunchDaemon.
#   tools/lab-mac-runner-setup.sh arm RUNNER_HOST [--dry-run]
#       head box, coordinator: mint a one-job JIT config with gh and send it over ssh stdin into the spool.
#   tools/lab-mac-runner-setup.sh clear-taint [--yes]
#       root, ON the lab Mac, owner: after a kill or wipe failure the wrapper and arm refuse until this succeeds.
#   tools/lab-mac-runner-setup.sh wrapper     (root, started by launchd only; not interactive)
#   tools/lab-mac-runner-setup.sh runjob      (as the runner user, started by the wrapper only)
# Destructive modes print their plan and change nothing without --yes (exit 3). --dry-run prints and exits 0.
# Exit: 0 ok, 1 error or refusal, 2 usage, 3 plan printed (no --yes).
# Nobody has run this on the lab Mac yet: every macOS-specific step is U until the first install (doc section 5).
# tools/lab-mac-runner-remove.sh sources this file for the shared guard; keep the two side by side.
set -euo pipefail

# --- pins -------------------------------------------------------------------------------------------------------------
# Runner: read 2026-12-15 from https://github.com/actions/runner/releases/latest (redirects to tag v2.339.0,
# published 2026-12-10); the release notes list "actions-runner-osx-arm64-2.339.0.tar.gz <sha256>". Bump with a card.
RUNNER_VERSION=2.339.0
RUNNER_SHA256=663c02b9a236af59c56083952e19e0e8a92db6118f6dd6bb57f65bb40085d1a0
RUNNER_URL="https://github.com/actions/runner/releases/download/v${RUNNER_VERSION}/actions-runner-osx-arm64-${RUNNER_VERSION}.tar.gz"
# CocoaPods: 1.11.3 with these dependency pins is what the lab Mac's system Ruby 2.6 needed (V, repo file
# experiments/h264proto/tools/mac.sh line 4). U: whether the system Ruby is still 2.6, and whether a newer CocoaPods
# would be better. The gems are pinned by version only, NOT by hash (gem has no hash check; same residual as doc 2).
COCOAPODS_VERSION=1.11.3
POD_DEP_PINS="ffi:1.15.5 nap:1.1.1 zeitwerk:2.6.18 i18n:1.14.8"
ARM_TTL=10800        # 3 h: the wrapper kills the runner if the job has not finished
POLL=5               # seconds between wrapper checks (TTL, stop file, child exit)
MIN_FREE_GB=20       # arm refuses below this (proposed in doc 3.7; U whether enough)
LD_LABEL=labmac.ghrunner
PF_ANCHOR="com.apple/labmac.ghrunner" # U: relies on 'anchor "com.apple/*"' in the stock /etc/pf.conf
JIT_ENV=ACTIONS_RUNNER_INPUT_JITCONFIG # U: exact casing read by the runner (doc 3.4)
# shellcheck disable=SC2034 # documentation constant: the labels the YAML asks for; the mint code writes them out
RUNNER_LABELS="self-hosted labmac" # the ONLY labels minted; default labels (macOS, ARM64) are never requested (doc 3.1)
UID_FLOOR=501        # macOS standard users start at 501; the runner user must be at or above it
KILL_SLEEP=1         # seconds between kill rounds
DISK_FLOOR_GB=3      # the wrapper kills the job when free space on the Users volume falls below this (U whether enough)
NPROC_LIMIT=1500     # ulimit -u for the runner process (U: tune after the first Flutter build)
FSIZE_BLOCKS=41943040 # ulimit -f in 512-byte blocks = 20 GiB per file
BOOT_ID_TEST=""
GEM_BIN=/usr/bin/gem

# --- test mode ----------------------------------------------------------------------------------------------------------
# LMR_TEST_ROOT prefixes every absolute path and enables the overrides below. It is refused for root, so a real
# install can never be steered by environment variables.
R="${LMR_TEST_ROOT:-}"
GHRUNNER_DEFAULT=ghrunner
if [ -n "$R" ]; then
  if [ "$EUID" -eq 0 ]; then echo "lab-mac-runner: LMR_TEST_ROOT is refused for root" >&2; exit 1; fi
  GHRUNNER_USER="${GHRUNNER_USER:-$GHRUNNER_DEFAULT}"
  RUNNER_SHA256="${LMR_RUNNER_SHA256:-$RUNNER_SHA256}"
  RUNNER_URL="${LMR_RUNNER_URL:-$RUNNER_URL}"
  ARM_TTL="${LMR_TTL:-$ARM_TTL}"
  POLL="${LMR_POLL:-$POLL}"
  MIN_FREE_GB="${LMR_MIN_FREE_GB:-$MIN_FREE_GB}"
  UID_FLOOR="${LMR_UID_FLOOR:-$UID_FLOOR}"
  KILL_SLEEP="${LMR_KILL_SLEEP:-$KILL_SLEEP}"
  DISK_FLOOR_GB="${LMR_DISK_FLOOR_GB:-$DISK_FLOOR_GB}"
  NPROC_LIMIT="${LMR_NPROC:-$NPROC_LIMIT}"
  FSIZE_BLOCKS="${LMR_FSIZE_BLOCKS:-$FSIZE_BLOCKS}"
  BOOT_ID_TEST="${LMR_BOOT_ID:-}"
  GEM_BIN=gem # the tests put a fake gem on PATH
else
  if [ -n "${GHRUNNER_USER:-}" ] && [ "$GHRUNNER_USER" != "$GHRUNNER_DEFAULT" ]; then
    echo "lab-mac-runner: GHRUNNER_USER is honoured only in test mode (LMR_TEST_ROOT)" >&2; exit 1
  fi
  GHRUNNER_USER=$GHRUNNER_DEFAULT
fi

USERS_BASE="$R/Users"
LIBEXEC="$R/usr/local/libexec/ghrunner"
PODS="$R/usr/local/libexec/ghrunner-pods"
PODS_STAGE="$R/usr/local/libexec/ghrunner-pods.stage"
STATE="$R/usr/local/var/ghrunner"
SPOOL="$STATE/spool"
LOCK="$STATE/active"
TAINT="$STATE/taint"
CRON_DENY="$R/usr/lib/cron/cron.deny"
# shellcheck disable=SC2034 # path kept for the doc and the tests
CRON_TAB="$R/usr/lib/cron/tabs/$GHRUNNER_USER"
CONF="$LIBEXEC/lab.conf"
TARBALL="$LIBEXEC/actions-runner-osx-arm64.tar.gz"
SELF_INSTALLED="$LIBEXEC/lab-mac-runner-setup.sh"
PLIST="$R/Library/LaunchDaemons/$LD_LABEL.plist"
ANCHOR_FILE="$R/etc/pf.anchors/$LD_LABEL"
LOG="$R/var/log/ghrunner-wrapper.log"
OUTLOG="$R/var/log/ghrunner-wrapper.out"

MODE="exec" # exec | plan (no --yes) | dry (--dry-run)
PROCS_STATE=ok # set to survived by kill_user_procs when a SIGKILL round list stays non-empty

# harden_path: root-side modes use only the system directories, so nothing writable by others is ever searched.
# arm and --disarm run on the head box, where gh and ssh may live elsewhere, so they keep the caller's PATH.
harden_path() { [ -n "$R" ] || PATH=/usr/bin:/bin:/usr/sbin:/sbin; export PATH; }

die() { echo "lab-mac-runner: $*" >&2; exit 1; }
say() { echo "lab-mac-runner: $*"; }
refuse() { echo "lab-mac-runner: REFUSED: $*" >&2; return 1; }

# x CMD...: run it, or print it in plan and dry modes.
x() {
  if [ "$MODE" = exec ]; then "$@"; else printf '+'; printf ' %q' "$@"; printf '\n'; fi
}

valid_user() { [[ "$1" =~ ^[a-z_][a-z0-9_.-]{0,31}$ ]]; }
valid_host() { [[ "$1" =~ ^[A-Za-z0-9][A-Za-z0-9._-]{0,252}$ ]]; }
file_uid() { stat -c %u -- "$1" 2>/dev/null || stat -f %u -- "$1"; }
file_mode() { stat -c %a -- "$1" 2>/dev/null || stat -f %Lp -- "$1"; }
sha256_of() {
  if command -v shasum >/dev/null 2>&1; then shasum -a 256 -- "$1"; else sha256sum -- "$1"; fi | awk '{print $1}'
}
# realdir DIR: physical path of an existing directory, or nothing.
realdir() { (cd -P -- "$1" 2>/dev/null && pwd -P); }

# runner_uid: prints the runner user's uid; refuses root, a bad name or a uid below the floor.
runner_uid() {
  local u="$GHRUNNER_USER" uid
  { valid_user "$u" && [ "$u" != root ]; } || { refuse "bad runner user '$u'"; return 1; }
  uid="$(id -u -- "$u" 2>/dev/null)" || { refuse "no such user '$u'"; return 1; }
  case "$uid" in ''|*[!0-9]*) refuse "bad uid '$uid'"; return 1 ;; esac
  [ "$uid" -ge "$UID_FLOOR" ] || { refuse "uid $uid of '$u' is below $UID_FLOOR"; return 1; }
  echo "$uid"
}

# mounts_under DIR: prints every mount point at or under DIR (mount output: "dev on /path (type, opts)").
mounts_under() {
  local m
  mount 2>/dev/null | sed -n 's/^.* on \(.*\) (.*$/\1/p' | while IFS= read -r m; do
    case "$m" in "$1"|"$1"/*) echo "$m" ;; esac
  done
}

# rm_rfx PATH: recursive delete that does not cross mount points (BSD/macOS rm -x, U on the Mac; GNU in the tests).
rm_rfx() {
  local opt=-rf
  if [ "$(uname -s)" = Darwin ]; then rm "${opt}x" -- "$@"; else rm "$opt" --one-file-system -- "$@"; fi
}

taint_set() { # REASON: the wrapper and arm refuse to go on until the owner runs clear-taint --yes
  [ "$MODE" = exec ] && [ -d "$STATE" ] || return 0
  printf '%s %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$1" >"$TAINT" 2>/dev/null || true
}

# --- the one guarded delete -----------------------------------------------------------------------------------------
# guarded_rm_rf home PATH USER  : PATH must be exactly <Users folder>/USER, USER must be the runner user (not root,
#                                 not admin), no symlink anywhere in PATH, owned by USER if it exists.
# guarded_rm_rf managed PATH    : PATH must be exactly one of the root-owned dirs this script creates.
# Every rm -rf in both scripts goes through here. Refusal returns 1 and deletes nothing.
guarded_rm_rf() {
  local kind="${1:-}" p="${2:-}" user="${3:-}" parent base rparent rp ub uid
  [ -n "$p" ] || { refuse "empty path"; return 1; }
  case "$p" in /*) ;; *) refuse "relative path '$p'"; return 1 ;; esac
  case "$p/" in */../*|*/./*|*//*) refuse "path with '.', '..' or '//': '$p'"; return 1 ;; esac
  p="${p%/}"
  [ -n "$p" ] || { refuse "path is /"; return 1; }
  if [ -L "$p" ]; then refuse "path is a symlink: '$p'"; return 1; fi
  parent="$(dirname -- "$p")"; base="$(basename -- "$p")"
  rparent="$(realdir "$parent")"
  [ -n "$rparent" ] || { refuse "parent does not exist: '$parent'"; return 1; }
  [ "$rparent" = "$parent" ] || { refuse "parent resolves elsewhere (symlink): '$parent' -> '$rparent'"; return 1; }
  rp="$rparent/$base"
  case "$rp" in /|/Users|/var/root|/usr|/usr/local|/Library|/System) refuse "system path '$rp'"; return 1 ;; esac
  case "$kind" in
    home)
      [ -n "$user" ] || { refuse "empty user"; return 1; }
      [ "$user" = "$GHRUNNER_USER" ] || { refuse "user '$user' is not the runner user '$GHRUNNER_USER'"; return 1; }
      valid_user "$user" || { refuse "bad user name '$user'"; return 1; }
      [ "$user" != root ] || { refuse "user root"; return 1; }
      ub="$(realdir "$USERS_BASE")"
      [ -n "$ub" ] && [ "$ub" = "$USERS_BASE" ] || { refuse "Users folder missing or a symlink: '$USERS_BASE'"; return 1; }
      [ "$rp" = "$ub/$user" ] || { refuse "'$rp' is not the runner home '$ub/$user'"; return 1; }
      [ "$rp" != "$ub" ] && [ "$rp" != "$ub/Shared" ] || { refuse "shared or base folder '$rp'"; return 1; }
      uid="$(id -u -- "$user" 2>/dev/null)" || { refuse "no such user '$user'"; return 1; }
      [ "$uid" != 0 ] || { refuse "user '$user' has uid 0"; return 1; }
      [ "$uid" -ge "$UID_FLOOR" ] || { refuse "uid $uid of '$user' is below $UID_FLOOR"; return 1; }
      if id -Gn -- "$user" 2>/dev/null | tr ' ' '\n' | grep -qx admin; then refuse "user '$user' is an admin"; return 1; fi
      if [ -e "$rp" ]; then
        [ -d "$rp" ] || { refuse "'$rp' is not a directory"; return 1; }
        [ "$(file_uid "$rp")" = "$uid" ] || { refuse "'$rp' is not owned by '$user'"; return 1; }
        if [ -n "$(mounts_under "$rp")" ]; then refuse "a mount point sits at or under '$rp': $(mounts_under "$rp" | head -n 1)"; return 1; fi
      fi
      ;;
    managed)
      case "$rp" in "$LIBEXEC"|"$PODS"|"$PODS_STAGE"|"$STATE") ;; *) refuse "'$rp' is not a managed directory"; return 1 ;; esac
      ;;
    *) refuse "unknown kind '$kind'"; return 1 ;;
  esac
  [ -e "$rp" ] || return 0
  if [ "$MODE" = exec ]; then rm_rfx "$rp"; else printf '+ rm -rf -- %q   (not crossing mount points)\n' "$rp"; fi
}

# guarded_clean_darwin: empty the parent of the runner user's DARWIN_USER_DIR (the per-user /var/folders/xx/yyyy with
# its T temp and C cache dirs, where clang's module cache lives). The three standard children 0, C and T stay.
# Refuses anything that is not exactly <var/folders>/xx/yyyy, a symlink, or not owned by the runner user.
guarded_clean_darwin() {
  local uid d dir rp rest
  uid="$(runner_uid)" || return 1
  if [ "$MODE" != exec ]; then printf '+ sudo -u #%s getconf DARWIN_USER_DIR ; empty its parent (find -delete, keep 0 C T)\n' "$uid"; return 0; fi
  d="$(sudo -u "#$uid" -- getconf DARWIN_USER_DIR 2>/dev/null)" || { say "no DARWIN_USER_DIR for uid $uid (U); skipped"; return 0; }
  [ -n "$d" ] || return 0
  dir="$(dirname -- "${d%/}")"
  [ -d "$dir" ] && [ ! -L "$dir" ] || { say "DARWIN_USER_DIR parent '$dir' missing; nothing to clean"; return 0; }
  rp="$(realdir "$dir")"
  rest=""
  case "$rp" in
    "$R/private/var/folders/"*) rest="${rp#"$R/private/var/folders/"}" ;;
    "$R/var/folders/"*) rest="${rp#"$R/var/folders/"}" ;;
  esac
  [[ "$rest" =~ ^[^/]+/[^/]+$ ]] || { refuse "DARWIN_USER_DIR parent '$rp' is not var/folders/xx/yyyy"; return 1; }
  [ "$(file_uid "$rp")" = "$uid" ] || { refuse "'$rp' is not owned by uid $uid"; return 1; }
  find "$rp" -xdev -mindepth 2 -delete 2>/dev/null || true
  find "$rp" -xdev -mindepth 1 -maxdepth 1 ! -type d ! -name 0 ! -name C ! -name T -delete 2>/dev/null || true
  find "$rp" -xdev -mindepth 1 -maxdepth 1 -type d -empty ! -name 0 ! -name C ! -name T -delete 2>/dev/null || true
}

# guarded_clean_owned DIR...: delete what the runner user owns in shared places (find -user UID -delete, one filesystem).
# The user must be exactly the runner user with uid >= the floor, never root.
guarded_clean_owned() {
  local uid d
  uid="$(runner_uid)" || return 1
  for d in "$@"; do
    case "$d" in /*) ;; *) refuse "relative path '$d'"; return 1 ;; esac
    if [ "$MODE" = exec ]; then
      [ -d "$d" ] || continue
      find "$d" -xdev -mindepth 1 -user "$uid" -delete 2>/dev/null || true
    else
      printf '+ find %q -xdev -mindepth 1 -user %s -delete\n' "$d" "$uid"
    fi
  done
}

# purge_persistence: everything the runner user could leave outside its home. Order: launchd domain first (stops
# KeepAlive jobs), then processes, then cron, then the scratch places.
purge_persistence() {
  local uid u="$GHRUNNER_USER" rc=0
  uid="$(runner_uid)" || return 1
  # U: 'launchctl bootout user/UID' on macOS tears down the user's launchd domain and everything submitted to it.
  x launchctl bootout "user/$uid" 2>/dev/null || true
  kill_user_procs || rc=1
  x crontab -u "$u" -r 2>/dev/null || true
  guarded_clean_darwin || rc=1
  guarded_clean_owned "$R/private/tmp" "$R/private/var/tmp" "$USERS_BASE/Shared" || rc=1
  return "$rc"
}

# wipe_home: empty skeleton for the runner user, mode 0700. Called by the wrapper before and after every job.
wipe_home() {
  local home="$USERS_BASE/$GHRUNNER_USER"
  local rc=0
  purge_persistence || rc=1 # the home is wiped even when a scratch place refused; the caller sees rc
  guarded_rm_rf home "$home" "$GHRUNNER_USER" || return 1
  x mkdir -m 0700 -- "$home"
  x chown "$GHRUNNER_USER:staff" "$home"
  return "$rc"
}

# kill_user_procs: SIGKILL every process of the runner user (kill -1 as that user reaches only its own processes).
kill_user_procs() {
  local u="$GHRUNNER_USER" uid
  uid="$(runner_uid)" || { refuse "kill for user '$u'"; return 1; }
  for _ in 1 2 3 4 5 6 7 8 9 10; do
    [ -n "$(ps -U "$u" -o pid= 2>/dev/null | tr -d ' \n')" ] || return 0
    sudo -u "#$uid" -- /bin/kill -9 -1 2>/dev/null || true
    sleep "$KILL_SLEEP"
  done
  echo "lab-mac-runner: processes of '$u' survived 10 kill rounds" >&2
  PROCS_STATE=survived
  taint_set "processes of $u survived 10 kill rounds"
  return 1
}

# --- install ------------------------------------------------------------------------------------------------------------
pf_rules() { # DNS_IP (may be empty)
  local u="$GHRUNNER_USER"
  echo "# $LD_LABEL: keep the runner user off private LAN ranges (tools/lab-mac-runner-setup.sh). TCP and UDP only."
  if [ -n "$1" ]; then echo "pass out quick proto { tcp udp } from any to $1 port 53 user $u"; fi
  # RFC 1918 (10/8, 172.16/12, 192.168/16), link-local and 100.64.0.0/10 (carrier-grade NAT, also used by some VPN
  # overlays), built with printf so the source holds no private address.
  echo "block drop out quick inet proto { tcp udp } from any to { $(printf '%d.0.0.0/8, %d.%d.0.0/12, %d.%d.0.0/16' 10 172 16 192 168), 169.254.0.0/16, 100.64.0.0/10 } user $u"
  # No ICMP rule: pf matches 'user' on TCP and UDP sockets only (U), so an ICMP rule with 'user' would not load.
  echo "block drop out quick inet6 proto { tcp udp } from any to { fc00::/7, fe80::/10 } user $u"
}

plist_text() {
  cat <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>$LD_LABEL</string>
  <key>ProgramArguments</key>
  <array><string>/bin/bash</string><string>$SELF_INSTALLED</string><string>wrapper</string></array>
  <key>WatchPaths</key><array><string>$SPOOL</string></array>
  <key>RunAtLoad</key><true/>
  <key>UserName</key><string>root</string>
  <key>EnvironmentVariables</key>
  <dict><key>PATH</key><string>/usr/bin:/bin:/usr/sbin:/sbin</string></dict>
  <key>StandardOutPath</key><string>$OUTLOG</string>
  <key>StandardErrorPath</key><string>$OUTLOG</string>
</dict>
</plist>
EOF
}

# put_file PATH MODE OWNER TEXT: write atomically, or print the file in plan and dry modes.
put_file() {
  local path="$1" mode="$2" owner="$3" text="$4"
  if [ "$MODE" = exec ]; then
    printf '%s\n' "$text" >"$path.new"
    chmod "$mode" "$path.new"; chown "$owner" "$path.new"; mv -f "$path.new" "$path"
  else
    printf '+ write %s (mode %s, owner %s):\n' "$path" "$mode" "$owner"
    printf '%s\n' "$text" | sed 's/^/  | /'
  fi
}

check_runner_user() {
  local u="$GHRUNNER_USER" uid home
  uid="$(id -u -- "$u" 2>/dev/null)" || die "user '$u' does not exist; the owner creates it first (doc section 5 step 2)"
  [ "$uid" != 0 ] || die "user '$u' has uid 0"
  if id -Gn -- "$u" | tr ' ' '\n' | grep -qx admin; then die "user '$u' is an admin; it must be a standard user"; fi
  local dsnode=/Users # directory-service node name, not a path on disk
  home="$(dscl . -read "$dsnode/$u" NFSHomeDirectory 2>/dev/null | awk '{print $2}')" || true
  [ "$R$home" = "$USERS_BASE/$u" ] || die "home of '$u' is '$home', expected the Users folder entry for '$u'"
  say "ok: user $u exists, uid $uid, not admin"
}

home_report() {
  local d m
  for d in "$USERS_BASE"/*; do
    [ -d "$d" ] && [ ! -L "$d" ] || continue
    m="$(file_mode "$d")"
    case "$m" in *00) say "home $(basename -- "$d") mode $m" ;; *) say "home $(basename -- "$d") mode $m (readable or searchable by others)" ;; esac
  done
}

do_install() {
  local lab="" tighten="" dns="" yes=0 dry=0 pfreq=1 tmp got gem pin stage
  while [ $# -gt 0 ]; do
    case "$1" in
      --lab-user) lab="${2:-}"; shift 2 ;;
      --tighten-lab-home) tighten="${2:-}"; shift 2 ;;
      --dns) dns="${2:-}"; shift 2 ;;
      --pf-optional) pfreq=0; shift ;;
      --yes) yes=1; shift ;;
      --dry-run) dry=1; shift ;;
      *) echo "install: unknown argument '$1'" >&2; exit 2 ;;
    esac
  done
  # shellcheck disable=SC2015 # the || branch always exits
  [ -n "$lab" ] && valid_user "$lab" || { echo "install: --lab-user USER is required (the existing lab account)" >&2; exit 2; }
  [ "$lab" != "$GHRUNNER_USER" ] || die "--lab-user must not be the runner user"
  if [ -n "$tighten" ]; then
    valid_user "$tighten" && [ "$tighten" != "$GHRUNNER_USER" ] || die "bad --tighten-lab-home user '$tighten'"
  fi
  if [ -n "$dns" ] && ! [[ "$dns" =~ ^[0-9A-Fa-f:.]{2,45}$ ]]; then die "bad --dns '$dns'"; fi
  if [ "$dry" = 1 ]; then MODE="dry"; elif [ "$yes" = 1 ]; then MODE="exec"; else MODE="plan"; fi

  harden_path
  if [ "$MODE" != dry ]; then
    [ -n "$R" ] || [ "$EUID" -eq 0 ] || die "install runs as root on the lab Mac (sudo bash $0 install ...)"
    check_runner_user
    id -u -- "$lab" >/dev/null 2>&1 || die "lab user '$lab' does not exist"
    if [ -z "$dns" ]; then
      dns="$(scutil --dns 2>/dev/null | awk '/nameserver\[[0-9]+\]/{print $3; exit}')" || true
      if [ -n "$dns" ] && ! [[ "$dns" =~ ^[0-9A-Fa-f:.]{2,45}$ ]]; then dns=""; fi
    fi
    # shellcheck disable=SC2015 # say never fails
    [ -n "$dns" ] && say "ok: DNS resolver $dns gets the port 53 exception" || say "WARN: no DNS resolver found; the pf anchor has no DNS exception"
  fi

  say "plan: $([ "$MODE" = exec ] && echo doing || echo "would do") the install below"
  # 1. runner tarball, verified before anything on the system changes
  if [ "$MODE" = exec ]; then
    tmp="$(mktemp "${TMPDIR:-/tmp}/lmr-runner.XXXXXX")"
    curl -fsSL --proto '=https' -o "$tmp" -- "$RUNNER_URL" || { rm -f -- "$tmp"; die "download failed: $RUNNER_URL"; }
    got="$(sha256_of "$tmp")"
    if [ "$got" != "$RUNNER_SHA256" ]; then rm -f -- "$tmp"; die "runner sha256 mismatch: got $got, pinned $RUNNER_SHA256; nothing installed"; fi
    say "ok: runner $RUNNER_VERSION sha256 verified"
  else
    printf '+ curl -fsSL --proto =https -o TMP %s\n+ check sha256 TMP == %s (fail closed)\n' "$RUNNER_URL" "$RUNNER_SHA256"
  fi
  # 2. root-owned dirs, wrapper, tarball, config
  x mkdir -p -- "$LIBEXEC" "$STATE" "$(dirname -- "$PLIST")" "$(dirname -- "$ANCHOR_FILE")" "$(dirname -- "$LOG")"
  x chown root:wheel "$LIBEXEC" "$STATE"
  x chmod 0755 "$LIBEXEC" "$STATE"
  x cp -- "$0" "$SELF_INSTALLED"
  x chown root:wheel "$SELF_INSTALLED"
  x chmod 0755 "$SELF_INSTALLED"
  if [ "$MODE" = exec ]; then mv -f -- "$tmp" "$TARBALL"; else printf '+ mv TMP %q\n' "$TARBALL"; fi
  x chown root:wheel "$TARBALL"
  x chmod 0644 "$TARBALL"
  put_file "$CONF" 0644 root:wheel "$(printf 'lab_user=%s\npf_required=%s' "$lab" "$pfreq")"
  # cron: the runner user may not own a crontab (U: cron.deny honoured by the stock macOS cron; also removed per job)
  x mkdir -p -- "$(dirname -- "$CRON_DENY")"
  if [ "$MODE" = exec ]; then
    grep -qx -- "$GHRUNNER_USER" "$CRON_DENY" 2>/dev/null || printf '%s\n' "$GHRUNNER_USER" >>"$CRON_DENY"
  else
    printf '+ append %s to %s (if absent)\n' "$GHRUNNER_USER" "$CRON_DENY"
  fi
  # 3. spool: owned by the lab account (arm writes it over ssh), 0700 so the runner user cannot read it
  x mkdir -p -- "$SPOOL"
  x chown "$lab:staff" "$SPOOL"
  x chmod 0700 "$SPOOL"
  if [ ! -e "$LOG" ] || [ "$MODE" != exec ]; then x touch "$LOG"; fi
  x chown root:wheel "$LOG"
  x chmod 0640 "$LOG"
  # 4. pinned CocoaPods: the network code runs as the UNPRIVILEGED runner user into a staging dir, is checked, and only
  #    then becomes root-owned and read-only. Transitive gems are pinned by version only (no hash check in gem).
  stage="$PODS_STAGE"
  if [ -e "$stage" ] || [ -L "$stage" ]; then guarded_rm_rf managed "$stage"; fi
  if [ -e "$PODS" ] || [ -L "$PODS" ]; then guarded_rm_rf managed "$PODS"; fi
  x mkdir -p -- "$stage/gems" "$stage/bin"
  x chown -R "$GHRUNNER_USER:staff" "$stage"
  for pin in $POD_DEP_PINS "cocoapods:$COCOAPODS_VERSION"; do
    gem="${pin%%:*}"
    x sudo -H -u "$GHRUNNER_USER" -- "$GEM_BIN" install --no-document --conservative --install-dir "$stage/gems" --bindir "$stage/bin" -v "${pin#*:}" "$gem"
  done
  if [ "$MODE" = exec ]; then
    for pin in $POD_DEP_PINS "cocoapods:$COCOAPODS_VERSION"; do
      [ -d "$stage/gems/gems/${pin%%:*}-${pin#*:}" ] || { guarded_rm_rf managed "$stage" || true; die "pinned gem ${pin%%:*}-${pin#*:} missing after install; nothing activated"; }
    done
  else
    printf '+ verify %s/gems/gems/<gem>-<version> for every pin\n' "$stage"
  fi
  x chown -R root:wheel "$stage"
  x chmod -R go-w,a+rX "$stage"
  x mv -- "$stage" "$PODS"
  # 5. pf anchor (report, not fail, if user matching is unsupported)
  put_file "$ANCHOR_FILE" 0644 root:wheel "$(pf_rules "$dns")"
  if [ "$MODE" = exec ]; then
    if pf_load; then say "ok: pf anchor $PF_ANCHOR loaded with user rules"
    elif [ "$pfreq" = 1 ]; then say "REPORT: pf anchor not loaded or user matching unsupported (U); pf_required=1, so the wrapper REFUSES every job until pf loads. Decision 3 fallback (risk accepted): re-run install with --pf-optional."
    else say "REPORT: pf anchor not loaded (U); pf_required=0 (--pf-optional): jobs run unfiltered, risk accepted, record it"; fi
  else
    printf '+ pfctl -a %q -f %q ; pfctl -E if disabled ; pfctl -a %q -s rules (expect user rules)\n' "$PF_ANCHOR" "$ANCHOR_FILE" "$PF_ANCHOR"
  fi
  # 6. LaunchDaemon
  put_file "$PLIST" 0644 root:wheel "$(plist_text)"
  if [ "$MODE" = exec ]; then launchctl bootout "system/$LD_LABEL" 2>/dev/null || true; else x launchctl bootout "system/$LD_LABEL"; fi
  x launchctl bootstrap system "$PLIST"
  # 7. homes
  if [ -n "$tighten" ]; then
    local th="$USERS_BASE/$tighten"
    if [ "$MODE" != dry ]; then
      [ -d "$th" ] && [ ! -L "$th" ] && [ "$(realdir "$th")" = "$th" ] || die "--tighten-lab-home: '$th' is not a plain directory"
    fi
    x chmod 0700 "$th"
  fi
  if [ "$MODE" != dry ]; then home_report; fi
  case "$MODE" in
    dry) say "dry run: nothing changed"; return 0 ;;
    plan) say "nothing changed. Read the plan above, then re-run with --yes to apply it."; return 3 ;;
  esac
  say "ok: wrapper $SELF_INSTALLED root-owned 0755; daemon $LD_LABEL loaded; CocoaPods $COCOAPODS_VERSION in $PODS"
}

pf_load() {
  pfctl -a "$PF_ANCHOR" -f "$ANCHOR_FILE" >/dev/null 2>&1 || return 1
  pfctl -s info 2>/dev/null | grep -q 'Status: Enabled' || pfctl -E >/dev/null 2>&1 || return 1
  pfctl -a "$PF_ANCHOR" -s rules 2>/dev/null | grep -q " user " || return 1
}

# --- arm (head box) ------------------------------------------------------------------------------------------------------
remote_check_cmd() {
  # shellcheck disable=SC2016 # the single-quoted text is a script for the remote shell: it must not expand here
  printf 'set +x; S=%q; L=%q; K=%q; [ -d "$S" ] || { echo nospool; exit 0; }; if [ -e "$K" ]; then echo tainted; exit 0; fi; if [ -e "$S/jit" ] || [ -e "$L" ]; then echo armed; exit 0; fi; f=$(df -k %q | awk '"'"'NR==2{print int($4/1048576)}'"'"'); [ "${f:-0}" -ge %d ] || { echo "lowdisk ${f:-0}"; exit 0; }; echo ok' \
    "$SPOOL" "$LOCK" "$TAINT" "$USERS_BASE" "$MIN_FREE_GB"
}
# The write step: sweep temp files an earlier arm left behind (ssh died between ln and rm), clear a stale stop file
# (nothing is active, so it only cancels work that is already gone) and say so, write through a temp file removed by a trap.
remote_write_cmd() {
  # shellcheck disable=SC2016 # remote script text, expands on the Mac
  printf 'set +x; umask 077; S=%q; L=%q; K=%q; [ -d "$S" ] && [ ! -L "$S" ] || { echo "no spool dir" >&2; exit 3; }; [ ! -e "$K" ] || { echo "tainted" >&2; exit 6; }; [ ! -e "$L" ] || { echo "a runner is active" >&2; exit 4; }; find "$S" -maxdepth 1 -name ".arm.*" -mmin +2 -exec rm -f {} + 2>/dev/null; if [ -e "$S/stop" ]; then rm -f "$S/stop"; echo "cleared a stale stop file" >&2; fi; t="$S/.arm.$$"; trap '"'"'rm -f "$t"'"'"' EXIT HUP INT TERM; cat >"$t" || exit 5; ln "$t" "$S/jit" 2>/dev/null || { echo "already armed" >&2; exit 4; }; rm -f "$t"; echo armed' \
    "$SPOOL" "$LOCK" "$TAINT"
}

mint() { # NAME WITH_SELF_HOSTED -> prints "<runner id>\n<encoded_jit_config>"
  # Only labmac and self-hosted are requested, never macOS or ARM64, so a stray runs-on: macOS cannot pick this runner
  # by a custom label (default labels GitHub adds itself are U; the YAML asks for [self-hosted, labmac]).
  local -a labels=()
  [ "$2" = 1 ] && labels+=(-f 'labels[]=self-hosted')
  labels+=(-f 'labels[]=labmac')
  gh api -X POST 'repos/{owner}/{repo}/actions/runners/generate-jitconfig' \
    -f "name=$1" -F runner_group_id=1 "${labels[@]}" --jq '.runner.id, .encoded_jit_config'
}

do_arm() {
  set +x
  unset GH_DEBUG # gh would log the HTTP bodies, JIT config included
  local host="${RUNNER_HOST:-}" dry=0 name state resp id cfg
  while [ $# -gt 0 ]; do
    case "$1" in
      --dry-run) dry=1; shift ;;
      -*) echo "arm: unknown option '$1'" >&2; exit 2 ;;
      *) host="$1"; shift ;;
    esac
  done
  [ -n "$host" ] || { echo "arm: RUNNER_HOST is required (argument or env)" >&2; exit 2; }
  valid_host "$host" || die "arm: bad RUNNER_HOST '$host' (an ssh alias)"
  umask 077
  name="labmac-$(date -u +%Y%m%dT%H%M%SZ)"
  if [ "$dry" = 1 ]; then
    printf '+ ssh -o BatchMode=yes -- %q %q\n' "$host" "$(remote_check_cmd)"
    printf "+ gh api -X POST 'repos/{owner}/{repo}/actions/runners/generate-jitconfig' -f name=%s -F runner_group_id=1 -f 'labels[]=self-hosted' -f 'labels[]=labmac' (retry without self-hosted if refused)\n" "$name"
    printf '+ printf <name, JIT_CONFIG> | ssh -o BatchMode=yes -- %q %q\n' "$host" "$(remote_write_cmd)"
    say "dry run: nothing minted, nothing sent"
    return 0
  fi
  state="$(ssh -o BatchMode=yes -- "$host" "$(remote_check_cmd)")" || die "arm: ssh check failed"
  case "$state" in
    ok) ;;
    tainted) die "arm: REFUSED: the lab Mac is tainted (a kill or wipe failed). The owner clears it on the lab Mac: sudo bash $SELF_INSTALLED clear-taint --yes" ;;
    armed) die "arm: REFUSED: already armed (pending spool file or active runner); disarm first" ;;
    nospool) die "arm: REFUSED: no spool dir on the lab Mac; run install first" ;;
    lowdisk*) die "arm: REFUSED: free disk ${state#lowdisk } GB < $MIN_FREE_GB GB" ;;
    *) die "arm: unexpected answer from the lab Mac" ;;
  esac
  if ! resp="$(mint "$name" 1)"; then
    say "generate-jitconfig refused label self-hosted; retrying with labmac only"
    resp="$(mint "$name" 0)" || die "arm: generate-jitconfig failed (needs repo admin; doc decision 2)"
  fi
  id="${resp%%$'\n'*}"; cfg="${resp#*$'\n'}"; resp=""
  [[ "$id" =~ ^[0-9]+$ ]] && [[ "$cfg" =~ ^[A-Za-z0-9+/=]+$ ]] || { cfg=""; die "arm: unexpected generate-jitconfig response"; }
  if ! printf '%s\n%s\n' "$name" "$cfg" | ssh -o BatchMode=yes -- "$host" "$(remote_write_cmd)" >/dev/null; then
    cfg=""
    gh api -X DELETE "repos/{owner}/{repo}/actions/runners/$id" >/dev/null 2>&1 || say "WARN: could not delete runner $id; run remove --disarm"
    die "arm: REFUSED by the lab Mac (already armed, tainted or no spool); minted runner $id deleted"
  fi
  cfg=""
  say "armed: runner $name (id $id) on RUNNER_HOST; TTL $((ARM_TTL / 3600)) h"
}

# --- wrapper (root, from launchd) ------------------------------------------------------------------------------------------
read_lab_user() {
  local k v
  while IFS='=' read -r k v; do [ "$k" = lab_user ] && valid_user "$v" && { echo "$v"; return 0; }; done <"$CONF"
  return 1
}
# conf_value KEY DEFAULT: a value of the root-owned lab.conf; a missing key gives DEFAULT.
conf_value() {
  local k v
  while IFS='=' read -r k v; do [ "$k" = "$1" ] && { echo "$v"; return 0; }; done <"$CONF"
  echo "$2"
}

# boot_id: identifies this boot, so a lock written before a reboot is never mistaken for a live one (a pid can be reused).
boot_id() {
  if [ -n "$BOOT_ID_TEST" ]; then echo "$BOOT_ID_TEST"; return 0; fi
  sysctl -n kern.boottime 2>/dev/null || cat /proc/sys/kernel/random/boot_id 2>/dev/null || echo unknown
}
free_gb() { df -k "$1" | awk 'NR==2{print int($4/1048576)}'; }

log_line() { printf '%s name=%s rc=%s pf=%s procs=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$1" "$2" "$3" "$PROCS_STATE" >>"$LOG"; }

release_lock() { rm -f -- "$LOCK/pid"; rmdir -- "$LOCK" 2>/dev/null || true; }

do_wrapper() {
  set +x
  local lab lab_uid name="" cfg="" pid lockboot rc=0 start pf=skipped jit="$SPOOL/jit" stop="$SPOOL/stop" why="done" home rdir pfreq
  [ -n "$R" ] || [ "$EUID" -eq 0 ] || die "wrapper runs as root (launchd)"
  harden_path
  MODE="exec"
  home="$USERS_BASE/$GHRUNNER_USER"; rdir="$home/runner"
  if [ -d "$LOCK" ]; then
    pid=""; lockboot=""
    { IFS=' ' read -r pid lockboot <"$LOCK/pid" || true; } 2>/dev/null
    # alive only when the pid exists AND the lock was written in this boot (a reused pid after a reboot is stale)
    if [ -n "$pid" ] && [ "$lockboot" = "$(boot_id)" ] && kill -0 "$pid" 2>/dev/null; then exit 0; fi
    release_lock; clean_after_job; log_line "-" stale-lock-cleared "-"
  fi
  if [ -e "$stop" ]; then
    rm -f -- "$stop" "$jit"; clean_after_job; log_line "-" stopped "-"; exit 0
  fi
  [ -e "$jit" ] || exit 0
  if [ -e "$TAINT" ]; then
    rm -f -- "$jit"; log_line "-" tainted-refused "-"; echo "lab-mac-runner: tainted ($(cat -- "$TAINT" 2>/dev/null)); clear-taint --yes first" >&2; exit 1
  fi
  mkdir -- "$LOCK" 2>/dev/null || exit 0
  echo "$$ $(boot_id)" >"$LOCK/pid"
  trap 'clean_after_job; release_lock' EXIT
  lab="$(read_lab_user)" || { rm -f -- "$jit"; log_line "-" bad-config "-"; exit 1; }
  lab_uid="$(id -u -- "$lab")"
  if [ -L "$jit" ] || [ ! -f "$jit" ] || [ "$(file_uid "$jit")" != "$lab_uid" ] || [ "$(( $(wc -c <"$jit") ))" -gt 65536 ]; then
    rm -f -- "$jit"; log_line "-" bad-spool-file "-"; exit 1
  fi
  { IFS= read -r name || true; IFS= read -r cfg || true; } <"$jit"
  rm -f -- "$jit"
  if ! [[ "$name" =~ ^labmac-[0-9]{8}T[0-9]{6}Z$ ]] || ! [[ "$cfg" =~ ^[A-Za-z0-9+/=]+$ ]]; then
    cfg=""; log_line "-" bad-spool-content "-"; exit 1
  fi
  if [ "$(sha256_of "$TARBALL")" != "$RUNNER_SHA256" ]; then cfg=""; log_line "$name" tarball-sha-mismatch "-"; exit 1; fi
  if pf_load; then pf=ok; else pf=failed; fi
  pfreq="$(conf_value pf_required 1)"
  if [ "$pf" != ok ] && [ "$pfreq" != 0 ]; then
    cfg=""; log_line "$name" pf-refused "$pf"; echo "lab-mac-runner: pf anchor not loaded and pf_required=1: job refused (runner $name stays registered; remove --disarm deletes it)" >&2; exit 1
  fi
  if ! kill_user_procs; then cfg=""; log_line "$name" procs-survived "$pf"; echo "lab-mac-runner: processes survived; tainted" >&2; exit 1; fi
  if ! wipe_home; then taint_set "wipe before the job failed"; cfg=""; log_line "$name" wipe-failed "$pf"; echo "lab-mac-runner: wipe failed; tainted" >&2; exit 1; fi
  mkdir -m 0700 -- "$rdir"; chown "$GHRUNNER_USER:staff" "$rdir"
  sudo -H -u "$GHRUNNER_USER" -- /usr/bin/tar -xzf "$TARBALL" -C "$rdir"
  # The config goes to the runjob step on stdin: never argv, never a file after this point.
  printf '%s\n' "$cfg" | sudo -H -u "$GHRUNNER_USER" -- /bin/bash "$SELF_INSTALLED" runjob &
  pid=$!
  cfg=""
  start="$SECONDS"
  while kill -0 "$pid" 2>/dev/null; do
    if [ -e "$stop" ]; then why=stopped; break; fi
    if [ $((SECONDS - start)) -ge "$ARM_TTL" ]; then why=ttl; break; fi
    if [ "$(free_gb "$USERS_BASE")" -lt "$DISK_FLOOR_GB" ]; then why=disk; break; fi
    sleep "$POLL"
  done
  if [ "$why" = "done" ]; then wait "$pid" || rc=$?; else kill_user_procs || true; kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; rc="$why"; rm -f -- "$stop"; fi
  clean_after_job
  log_line "$name" "$rc" "$pf"
}

# clean_after_job: kill, drop persistence outside the home, wipe the home. Any failure taints the machine.
clean_after_job() {
  kill_user_procs || true
  wipe_home || taint_set "wipe after the job failed"
}

# clear_taint [--yes]: owner, root, on the lab Mac. Clears the taint only when the kill and the wipe now succeed.
do_clear_taint() {
  local yes=0
  while [ $# -gt 0 ]; do
    case "$1" in --yes) yes=1; shift ;; *) echo "clear-taint: unknown argument '$1'" >&2; exit 2 ;; esac
  done
  harden_path
  [ -n "$R" ] || [ "$EUID" -eq 0 ] || die "clear-taint runs as root on the lab Mac"
  [ -e "$TAINT" ] || { say "not tainted; nothing to do"; return 0; }
  say "tainted: $(cat -- "$TAINT" 2>/dev/null)"
  say "plan: kill every process of $GHRUNNER_USER, drop its persistence, wipe its home; if all succeed, delete $TAINT"
  [ "$yes" = 1 ] || { say "nothing changed. Re-run with --yes after you looked at the machine (ps -U $GHRUNNER_USER, mount)."; return 3; }
  MODE="exec"
  PROCS_STATE=ok
  # shellcheck disable=SC2015 # die exits
  kill_user_procs && wipe_home || die "the cleanup still fails; taint stays"
  rm -f -- "$TAINT"
  say "ok: taint cleared"
}

# --- runjob (as the runner user) ------------------------------------------------------------------------------------------
do_runjob() {
  set +x
  local cfg=""
  [ "$EUID" -ne 0 ] || die "runjob must not run as root"
  harden_path
  IFS= read -r cfg || true
  [[ "$cfg" =~ ^[A-Za-z0-9+/=]+$ ]] || die "runjob: no config on stdin"
  # A fork bomb or a disk fill must not starve the lab's own soak jobs (U values; tune after the first run).
  ulimit -u "$NPROC_LIMIT" || die "runjob: cannot set ulimit -u $NPROC_LIMIT"
  ulimit -f "$FSIZE_BLOCKS" || die "runjob: cannot set ulimit -f $FSIZE_BLOCKS"
  export "$JIT_ENV=$cfg"
  cfg=""
  export PATH="$PODS/bin:/usr/bin:/bin:/usr/sbin:/sbin" GEM_PATH="$PODS/gems" GEM_HOME="$HOME/.gem"
  cd -- "$HOME/runner"
  exec ./run.sh </dev/null
}

main() {
  local mode="${1:-}"
  [ $# -gt 0 ] && shift
  case "$mode" in
    install) do_install "$@" ;;
    arm) do_arm "$@" ;;
    clear-taint) do_clear_taint "$@" ;;
    wrapper) do_wrapper ;;
    runjob) do_runjob ;;
    *) sed -n 2,13p "$0" >&2; exit 2 ;;
  esac
}

if [ "${BASH_SOURCE[0]}" = "$0" ]; then main "$@"; fi
