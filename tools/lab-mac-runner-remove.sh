#!/usr/bin/env bash
# Stop or remove the lab Mac runner (design: docs/process/lab-mac-runner.md 3.8, card runnerscripts).
#   tools/lab-mac-runner-remove.sh --disarm RUNNER_HOST [--yes|--dry-run]
#       head box, coordinator, no root: delete a pending arm file, drop the stop file (the wrapper kills and wipes),
#       delete every runner labelled labmac through the API. Nothing armed: exit 0, nothing changed.
#   tools/lab-mac-runner-remove.sh --purge [--keep-log] [--yes|--dry-run]
#       root, ON the lab Mac, owner: boot out and delete the daemon, wrapper, pf anchor, pinned tools, spool and log,
#       wipe the runner home, then delete the runner user.
# Without --yes a destructive run prints its plan and exits 3 without changing anything. --dry-run prints, exits 0.
# Needs tools/lab-mac-runner-setup.sh next to it (shared paths and the one guarded delete).
set -euo pipefail
# shellcheck source=tools/lab-mac-runner-setup.sh
. "$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/lab-mac-runner-setup.sh"

usage() { sed -n 2,9p "$0" >&2; exit 2; }

remote_state_cmd() {
  # shellcheck disable=SC2016 # remote script text, expands on the Mac
  printf 'set +x; S=%q; L=%q; [ -e "$S/jit" ] && echo jit; [ -e "$L" ] && echo active; exit 0' "$SPOOL" "$LOCK"
}
remote_disarm_cmd() {
  # shellcheck disable=SC2016 # remote script text, expands on the Mac
  printf 'set +x; umask 077; S=%q; rm -f "$S/jit"; : >"$S/stop"; echo disarmed' "$SPOOL"
}

do_disarm() {
  local host="${RUNNER_HOST:-}" yes=0 dry=0 state ids id armed=0
  while [ $# -gt 0 ]; do
    case "$1" in
      --yes) yes=1; shift ;;
      --dry-run) dry=1; shift ;;
      -*) echo "disarm: unknown option '$1'" >&2; exit 2 ;;
      *) host="$1"; shift ;;
    esac
  done
  [ -n "$host" ] || { echo "disarm: RUNNER_HOST is required (argument or env)" >&2; exit 2; }
  valid_host "$host" || die "disarm: bad RUNNER_HOST '$host' (an ssh alias)"
  if [ "$dry" = 1 ]; then
    printf '+ ssh -o BatchMode=yes -- %q %q\n' "$host" "$(remote_state_cmd)"
    printf "+ gh api --paginate 'repos/{owner}/{repo}/actions/runners' (runners labelled labmac)\n"
    printf '+ ssh -o BatchMode=yes -- %q %q   (only if armed)\n' "$host" "$(remote_disarm_cmd)"
    printf "+ gh api -X DELETE 'repos/{owner}/{repo}/actions/runners/ID'   (each labmac runner)\n"
    say "dry run: nothing changed"
    return 0
  fi
  state="$(ssh -o BatchMode=yes -- "$host" "$(remote_state_cmd)")" || die "disarm: ssh check failed"
  case "$state" in *jit*|*active*) armed=1 ;; esac
  ids="$(gh api --paginate 'repos/{owner}/{repo}/actions/runners' \
    --jq '.runners[] | select([.labels[].name] | index("labmac")) | .id')" || die "disarm: listing runners failed"
  for id in $ids; do [[ "$id" =~ ^[0-9]+$ ]] || die "disarm: unexpected runner id in the API answer"; done
  if [ "$armed" = 0 ] && [ -z "$ids" ]; then say "nothing armed: no spool file, no active runner, no labmac runner; nothing changed"; return 0; fi
  [ "$armed" = 1 ] && say "plan: delete the pending arm file and drop the stop file on RUNNER_HOST ($(echo "$state" | tr '\n' ' '))"
  for id in $ids; do say "plan: DELETE labmac runner id $id"; done
  if [ "$yes" != 1 ]; then say "nothing changed. Re-run with --yes to do the plan above."; return 3; fi
  if [ "$armed" = 1 ]; then ssh -o BatchMode=yes -- "$host" "$(remote_disarm_cmd)" >/dev/null || die "disarm: ssh disarm failed"; fi
  for id in $ids; do gh api -X DELETE "repos/{owner}/{repo}/actions/runners/$id" >/dev/null || die "disarm: delete of runner $id failed"; done
  say "disarmed"
}

do_purge() {
  local yes=0 dry=0 keeplog=0 have_user=0 home="$USERS_BASE/$GHRUNNER_USER"
  while [ $# -gt 0 ]; do
    case "$1" in
      --yes) yes=1; shift ;;
      --dry-run) dry=1; shift ;;
      --keep-log) keeplog=1; shift ;;
      *) echo "purge: unknown argument '$1'" >&2; exit 2 ;;
    esac
  done
  if [ "$dry" = 1 ]; then MODE="dry"; elif [ "$yes" = 1 ]; then MODE="exec"; else MODE="plan"; fi
  harden_path
  if [ "$MODE" != dry ]; then [ -n "$R" ] || [ "$EUID" -eq 0 ] || die "purge runs as root on the lab Mac (sudo bash $0 --purge ...)"; fi
  if id -u -- "$GHRUNNER_USER" >/dev/null 2>&1; then have_user=1; fi
  # check the home guard before changing anything, so a refusal leaves the install whole
  if [ "$have_user" = 1 ] && [ -e "$home" ]; then
    # MODE=dry for this one call only: a check that must not change anything
    MODE="dry" guarded_rm_rf home "$home" "$GHRUNNER_USER" >/dev/null || die "purge: the runner home failed the guard; nothing changed"
  fi
  say "plan: $([ "$MODE" = exec ] && echo doing || echo "would do") the purge below"
  x launchctl bootout "system/$LD_LABEL" || true
  x rm -f -- "$PLIST"
  if [ "$have_user" = 1 ]; then
    # processes, launchd domain, cron entry, per-user temp dirs and the user's files in the shared temp places
    if [ "$MODE" = exec ]; then purge_persistence; else printf '+ kill every process of %s and drop its launchd jobs, cron entry and temp files\n' "$GHRUNNER_USER"; fi
  fi
  x pfctl -a "$PF_ANCHOR" -F all || true
  x rm -f -- "$ANCHOR_FILE"
  local d
  for d in "$LIBEXEC" "$PODS" "$STATE"; do
    if [ -e "$d" ] || [ -L "$d" ]; then guarded_rm_rf managed "$d"
    elif [ "$MODE" = dry ]; then printf '+ rm -rf -- %q   (guarded, if present)\n' "$d"; fi
  done
  if [ "$keeplog" = 0 ]; then x rm -f -- "$LOG" "$OUTLOG"; else say "keeping $LOG"; fi
  if [ "$have_user" = 1 ]; then
    if [ -e "$home" ]; then guarded_rm_rf home "$home" "$GHRUNNER_USER"; fi
    x sysadminctl -deleteUser "$GHRUNNER_USER"
  elif [ "$MODE" = dry ]; then
    x sysadminctl -deleteUser "$GHRUNNER_USER"
  else
    say "user $GHRUNNER_USER does not exist; nothing to delete"
  fi
  case "$MODE" in
    dry) say "dry run: nothing changed"; return 0 ;;
    plan) say "nothing changed. Read the plan above, then re-run with --yes to apply it."; return 3 ;;
  esac
  say "purged. The YAML goes back to macos-15 through a PR (doc 3.8)."
}

case "${1:-}" in
  --disarm) shift; do_disarm "$@" ;;
  --purge) shift; do_purge "$@" ;;
  *) usage ;;
esac
