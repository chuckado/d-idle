#!/usr/bin/env bash
# LaunchDaemon for the QUICK lab Mac runner, so it survives a reboot (design: docs/process/lab-mac-runner-launchd.md, card runnerlaunchd).
#   tools/lab-mac-runner-launchd.sh install   [--yes|--dry-run] [--no-load]   root, ON the lab Mac, run by the owner
#   tools/lab-mac-runner-launchd.sh uninstall [--yes|--dry-run]                root, ON the lab Mac, run by the owner
#   tools/lab-mac-runner-launchd.sh status                                     read-only, any user
# Parameters (environment): RUNNER_USER (default ghrunner), RUNNER_DIR (default the user's home plus actions-runner),
# LABEL (default local.labmac-runner). All are validated; nothing else is read from the environment.
# Destructive modes print their plan and change nothing without --yes (exit 3). --dry-run prints and exits 0.
# Exit: 0 ok, 1 error or refusal, 2 usage, 3 plan printed (no --yes).
# This is NOT the hardened path (tools/lab-mac-runner-setup.sh): the runner stays persistent. It never touches the
# runner's own files (config, _work, .runner, .credentials). Nobody has run this on the lab Mac: every macOS step is U.
set -euo pipefail

UB=/Users
DEFAULT_USER=ghrunner
DEFAULT_LABEL=local.labmac-runner
UID_FLOOR=501
THROTTLE=30
MARKER='managed by tools/lab-mac-runner-launchd.sh'

# --- test mode ----------------------------------------------------------------------------------------------------------
# LMRL_TEST_ROOT prefixes every filesystem path (the plist still names the logical paths). Refused for root.
R="${LMRL_TEST_ROOT:-}"
if [ -n "$R" ] && [ "$EUID" -eq 0 ]; then echo "lab-mac-runner-launchd: LMRL_TEST_ROOT is refused for root" >&2; exit 1; fi

# harden_path: root-side modes use only the system directories, so nothing writable by others is ever searched.
harden_path() { [ -n "$R" ] || PATH=/usr/bin:/bin:/usr/sbin:/sbin; export PATH; }

die() { echo "lab-mac-runner-launchd: $*" >&2; exit 1; }
say() { echo "lab-mac-runner-launchd: $*"; }
refuse() { echo "lab-mac-runner-launchd: REFUSED: $*" >&2; return 1; }

valid_user() { [[ "$1" =~ ^[a-z_][a-z0-9_.-]{0,31}$ ]]; }
valid_label() { [[ "$1" =~ ^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$ ]]; }
# valid_dir: absolute, plain characters only (it goes into XML and into a shell script), no '.', '..' or '//' parts.
valid_dir() {
  [[ "$1" =~ ^/[A-Za-z0-9._/-]+$ ]] || return 1
  case "$1/" in */../*|*/./*|*//*) return 1 ;; esac
}
file_uid() { stat -c %u -- "$1" 2>/dev/null || stat -f %u -- "$1"; }
file_mode() { stat -c %a -- "$1" 2>/dev/null || stat -f %Lp -- "$1"; }
realdir() { (cd -P -- "$1" 2>/dev/null && pwd -P); }

tmp=""; MODE_NAME="" ; YES=0 ; DRY=0 ; NOLOAD=0
usage() { echo "usage: $0 install|uninstall [--yes|--dry-run] [--no-load] | status" >&2; exit 2; }
[ $# -ge 1 ] || usage
MODE_NAME="$1"; shift
case "$MODE_NAME" in install|uninstall|status) ;; *) usage ;; esac
while [ $# -gt 0 ]; do
  case "$1" in
    --yes) YES=1 ;;
    --dry-run) DRY=1 ;;
    --no-load) [ "$MODE_NAME" = install ] || usage; NOLOAD=1 ;;
    *) usage ;;
  esac
  shift
done
[ "$YES" -eq 0 ] || [ "$DRY" -eq 0 ] || die "--yes and --dry-run exclude each other"
harden_path

RUNNER_USER="${RUNNER_USER:-$DEFAULT_USER}"
LABEL="${LABEL:-$DEFAULT_LABEL}"
RUNNER_DIR="${RUNNER_DIR:-$UB/$RUNNER_USER/actions-runner}"
valid_user "$RUNNER_USER" && [ "$RUNNER_USER" != root ] || die "bad RUNNER_USER '$RUNNER_USER'"
valid_label "$LABEL" || die "bad LABEL '$LABEL'"
valid_dir "$RUNNER_DIR" || die "bad RUNNER_DIR '$RUNNER_DIR'"
case "$RUNNER_DIR" in "$UB/$RUNNER_USER"/*) ;; *) die "RUNNER_DIR must be below $UB/$RUNNER_USER" ;; esac

PLIST_DIR="$R/Library/LaunchDaemons"
PLIST="$PLIST_DIR/$LABEL.plist"
WRAP_PARENT="$R/usr/local/libexec"
WRAP_DIR="$WRAP_PARENT/$LABEL"
WRAP="$WRAP_DIR/run-runner.sh"
LOG="$R/var/log/$LABEL.log"
# logical (in-plist) paths
L_WRAP="/usr/local/libexec/$LABEL/run-runner.sh"
L_LOG="/var/log/$LABEL.log"

if [ "$MODE_NAME" = status ]; then MODE="exec"
elif [ "$DRY" -eq 1 ]; then MODE="dry"
elif [ "$YES" -eq 1 ]; then MODE="exec"
else MODE="plan"; fi

x() { if [ "$MODE" = exec ]; then "$@"; else printf '+'; printf ' %q' "$@"; printf '\n'; fi; }

wrapper_content() {
  cat <<EOF
#!/bin/bash
# $MARKER
# Started by launchd as $RUNNER_USER. Root-owned on purpose: a wrapper in a user-writable place run at boot is persistence.
cd '$RUNNER_DIR' || exit 1
exec ./run.sh
EOF
}

plist_content() {
  cat <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<!-- $MARKER -->
<plist version="1.0">
<dict>
  <key>Label</key><string>$LABEL</string>
  <key>UserName</key><string>$RUNNER_USER</string>
  <key>ProgramArguments</key>
  <array><string>$L_WRAP</string></array>
  <key>WorkingDirectory</key><string>$RUNNER_DIR</string>
  <key>EnvironmentVariables</key>
  <dict>
    <key>HOME</key><string>$UB/$RUNNER_USER</string>
    <key>PATH</key><string>$UB/$RUNNER_USER/.gem/bin:/usr/bin:/bin:/usr/sbin:/sbin</string>
    <key>GEM_HOME</key><string>$UB/$RUNNER_USER/.gem</string>
    <key>LANG</key><string>en_US.UTF-8</string>
  </dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>
  <key>ThrottleInterval</key><integer>$THROTTLE</integer>
  <key>StandardOutPath</key><string>$L_LOG</string>
  <key>StandardErrorPath</key><string>$L_LOG</string>
</dict>
</plist>
EOF
}

# --- the guarded delete -------------------------------------------------------------------------------------------------
# guarded_rm PATH: PATH must be exactly the plist, the wrapper file or the wrapper dir of THIS label (under the test
# root), not a symlink, parent resolving to itself. A plist or wrapper file without our marker is refused. Files use
# rm -f, the dir uses rmdir (it must be empty): there is no recursive delete in this script.
guarded_rm() {
  local p="${1:-}" parent
  case "$p" in "$PLIST"|"$WRAP"|"$WRAP_DIR") ;; *) refuse "'$p' is not one of this script's files"; return 1 ;; esac
  [ -e "$p" ] || [ -L "$p" ] || return 0
  if [ -L "$p" ]; then refuse "path is a symlink: '$p'"; return 1; fi
  parent="$(dirname -- "$p")"
  [ "$(realdir "$parent")" = "$parent" ] || { refuse "parent of '$p' resolves elsewhere (symlink)"; return 1; }
  if [ "$p" = "$WRAP_DIR" ]; then
    [ -d "$p" ] || { refuse "'$p' is not a directory"; return 1; }
    if [ "$MODE" = exec ]; then rmdir -- "$p" || { refuse "'$p' is not empty"; return 1; }; else printf '+ rmdir -- %q\n' "$p"; fi
    return 0
  fi
  [ -f "$p" ] || { refuse "'$p' is not a regular file"; return 1; }
  grep -q "$MARKER" -- "$p" || { refuse "'$p' lacks the marker; not created by this script"; return 1; }
  if [ "$MODE" = exec ]; then rm -f -- "$p"; else printf '+ rm -f -- %q\n' "$p"; fi
}

require_root() { [ -n "$R" ] || [ "$EUID" -eq 0 ] || die "root required (run with sudo on the lab Mac)"; }

check_user() {
  local uid
  uid="$(id -u -- "$RUNNER_USER" 2>/dev/null)" || { refuse "no such user '$RUNNER_USER'"; return 1; }
  case "$uid" in ''|*[!0-9]*) refuse "bad uid '$uid'"; return 1 ;; esac
  [ "$uid" -ge "$UID_FLOOR" ] || { refuse "uid $uid of '$RUNNER_USER' is below $UID_FLOOR"; return 1; }
  if id -Gn -- "$RUNNER_USER" 2>/dev/null | tr ' ' '\n' | grep -qx admin; then refuse "'$RUNNER_USER' is an admin"; return 1; fi
}

check_targets() {
  local p
  for p in "$PLIST" "$WRAP_DIR" "$WRAP"; do
    if [ -L "$p" ]; then refuse "target is a symlink: '$p'"; return 1; fi
  done
  [ "$(realdir "$PLIST_DIR")" = "$PLIST_DIR" ] || { refuse "'$PLIST_DIR' missing or a symlink"; return 1; }
  [ "$(realdir "$WRAP_PARENT")" = "$WRAP_PARENT" ] || { [ ! -e "$WRAP_PARENT" ] || { refuse "'$WRAP_PARENT' resolves elsewhere"; return 1; }; }
  if [ -e "$PLIST" ] && ! grep -q "$MARKER" -- "$PLIST"; then refuse "'$PLIST' exists and was not created by this script"; return 1; fi
  if [ -e "$WRAP" ] && ! grep -q "$MARKER" -- "$WRAP"; then refuse "'$WRAP' exists and was not created by this script"; return 1; fi
}

verify_file() { # PATH MODE : mode, and owner root unless in test mode
  [ "$(file_mode "$1")" = "$2" ] || die "verify: '$1' has mode $(file_mode "$1"), want $2"
  [ -n "$R" ] || [ "$(file_uid "$1")" = 0 ] || die "verify: '$1' is not owned by root"
}

do_install() {
  local ownargs=()
  [ -n "$R" ] || ownargs=(-o root -g wheel)
  if [ "$MODE" != dry ]; then
    check_user
    [ -d "$R$RUNNER_DIR" ] || die "runner directory '$RUNNER_DIR' not found (configure the runner first)"
    [ -f "$R$RUNNER_DIR/run.sh" ] && [ -f "$R$RUNNER_DIR/.runner" ] || die "'$RUNNER_DIR' has no run.sh or .runner (not a configured runner)"
    check_targets
    [ "$MODE" != exec ] || require_root
  fi
  say "plan: install LaunchDaemon $LABEL (user $RUNNER_USER, runner dir $RUNNER_DIR)"
  say "WARNING: a runner started by hand must be stopped first (two listeners on one registration conflict):"
  say "  cd / && sudo pkill -u $RUNNER_USER -f 'Runner.Listener|run.sh'   (owner command, see the doc)"
  say "wrapper $L_WRAP (root:wheel 0755):"; wrapper_content | sed 's/^/    | /'
  say "plist /Library/LaunchDaemons/$LABEL.plist (root:wheel 0644):"; plist_content | sed 's/^/    | /'
  if [ "$MODE" = exec ]; then tmp="$(mktemp -d)"; trap '[ -z "$tmp" ] || { rm -f -- "$tmp/wrap" "$tmp/plist"; rmdir -- "$tmp" 2>/dev/null || true; }' EXIT; fi
  if [ "$MODE" = exec ]; then
    wrapper_content >"$tmp/wrap"; plist_content >"$tmp/plist"
    command -v plutil >/dev/null 2>&1 && { plutil -lint "$tmp/plist" >/dev/null || die "plutil -lint failed on the generated plist"; }
  fi
  x install -d -m 0755 ${ownargs[@]+"${ownargs[@]}"} "$WRAP_PARENT"
  x install -d -m 0755 ${ownargs[@]+"${ownargs[@]}"} "$WRAP_DIR"
  x install -m 0755 ${ownargs[@]+"${ownargs[@]}"} "${tmp:-WRAPPER_TMP}${tmp:+/wrap}" "$WRAP"
  x install -m 0644 ${ownargs[@]+"${ownargs[@]}"} "${tmp:-PLIST_TMP}${tmp:+/plist}" "$PLIST"
  x touch "$LOG"
  x chmod 0640 "$LOG"
  [ -n "$R" ] || x chown "$RUNNER_USER" "$LOG"
  if [ "$MODE" = exec ]; then
    verify_file "$WRAP_DIR" 755; verify_file "$WRAP" 755; verify_file "$PLIST" 644
    [ -n "$R" ] || [ "$(file_uid "$LOG")" = "$(id -u -- "$RUNNER_USER")" ] || die "verify: log owner"
  fi
  if [ "$NOLOAD" -eq 1 ]; then say "--no-load: files written, nothing loaded"; return 0; fi
  x launchctl bootout "system/$LABEL" 2>/dev/null || true
  x launchctl bootstrap system "/Library/LaunchDaemons/$LABEL.plist"
  x launchctl kickstart -k "system/$LABEL"
  [ "$MODE" != exec ] || say "installed; check with: $0 status"
}

do_uninstall() {
  if [ "$MODE" != dry ]; then check_targets; [ "$MODE" != exec ] || require_root; fi
  say "plan: stop and remove LaunchDaemon $LABEL (the runner's own files, the registration and the log are NOT touched)"
  x launchctl bootout "system/$LABEL" 2>/dev/null || true
  guarded_rm "$PLIST"
  guarded_rm "$WRAP"
  guarded_rm "$WRAP_DIR"
  say "note: bootout ends the runner process; a job in progress is killed (U)"
}

do_status() {
  say "label $LABEL, user $RUNNER_USER, runner dir $RUNNER_DIR"
  if [ -f "$PLIST" ]; then say "plist present: $PLIST (mode $(file_mode "$PLIST"), uid $(file_uid "$PLIST"))"; else say "plist absent: $PLIST"; fi
  if [ -f "$WRAP" ]; then say "wrapper present: $WRAP (mode $(file_mode "$WRAP"), uid $(file_uid "$WRAP"))"; else say "wrapper absent: $WRAP"; fi
  launchctl print "system/$LABEL" 2>&1 | sed -n '1,25p' || true
  # shellcheck disable=SC2009 # pgrep -u/-f flags differ on macOS (U); ps output is what the owner reads
  ps -u "$RUNNER_USER" -o pid,etime,command 2>/dev/null | grep -E 'Runner\.Listener' | grep -v grep || say "no Runner.Listener process for $RUNNER_USER"
}

case "$MODE_NAME" in
  install) do_install ;;
  uninstall) do_uninstall ;;
  status) do_status ;;
esac
if [ "$MODE" = plan ]; then say "nothing changed: add --yes to apply"; exit 3; fi
exit 0
