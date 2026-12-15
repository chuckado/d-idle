#!/usr/bin/env bash
# Offline test of tools/lab-mac-runner-remove.sh: bash tools/lab-mac-runner-remove_test.sh
# Uses the fake tools and temp root of tools/lab-mac-runner-setup_test.sh (lmr_setup_env); no real host or API.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=tools/lab-mac-runner-setup_test.sh
. "$here/lab-mac-runner-setup_test.sh"
lmr_setup_env
trap 'rm -rf "$T"' EXIT
SP="$RT/usr/local/var/ghrunner/spool"

# --- usage and host ------------------------------------------------------------------------------------------------
set +e
bash "$REMOVE" >/dev/null 2>&1; [ $? = 2 ] || fail "no mode should be usage (2)"
bash "$REMOVE" --disarm >/dev/null 2>&1; [ $? = 2 ] || fail "disarm without RUNNER_HOST should be usage (2)"
bash "$REMOVE" --disarm 'x y' >/dev/null 2>&1; [ $? = 1 ] || fail "bad host must be refused"
set -e
[ ! -s "$CALLS" ] || fail "refused runs called: $(cat "$CALLS")"

# --- install a fake runner so there is something to remove ------------------------------------------------------------
bash "$SETUP" install --lab-user labby --yes >/dev/null 2>&1 || fail "setup install failed"
echo "earlier line" >>"$RT/var/log/ghrunner-wrapper.log"

# --- disarm --dry-run: nothing called ---------------------------------------------------------------------------------
: >"$CALLS"; before="$(snapshot)"
bash "$REMOVE" --disarm --dry-run aliasone >/dev/null || fail "disarm --dry-run should exit 0"
[ ! -s "$CALLS" ] || fail "disarm --dry-run called: $(cat "$CALLS")"
[ "$before" = "$(snapshot)" ] || fail "disarm --dry-run changed files"

# --- disarm with nothing armed: exit 0, no change, no delete ----------------------------------------------------------
: >"$CALLS"; : >"$T/hosts.log"
out="$(RUNNER_HOST=aliasenv bash "$REMOVE" --disarm --yes 2>&1)" || fail "disarm with nothing armed should exit 0: $out"
echo "$out" | grep -q "nothing armed" || fail "message: $out"
[ "$before" = "$(snapshot)" ] || fail "disarm with nothing armed changed files"
grep -q -- "-X DELETE" "$CALLS" && fail "disarm with nothing armed deleted a runner"
[ "$(grep -c '^ssh' "$CALLS")" = 1 ] || fail "disarm with nothing armed should only look"
[ "$(sort -u "$T/hosts.log")" = aliasenv ] || fail "ssh went to: $(sort -u "$T/hosts.log")"

# --- armed: no --yes prints the plan and changes nothing -----------------------------------------------------------
bash "$SETUP" arm aliasenv >/dev/null 2>&1 || fail "arm failed"
printf '77\n' >"$T/runners"
: >"$CALLS"; before="$(snapshot)"
set +e; out="$(bash "$REMOVE" --disarm aliasenv 2>&1)"; rc=$?; set -e
[ $rc = 3 ] || fail "disarm without --yes should exit 3 (got $rc): $out"
echo "$out" | grep -q "DELETE labmac runner id 77" || fail "plan should name the runner: $out"
echo "$out" | grep -q -- "--yes" || fail "plan should ask for --yes"
[ "$before" = "$(snapshot)" ] || fail "disarm without --yes changed files"
grep -q -- "-X DELETE" "$CALLS" && fail "disarm without --yes deleted a runner"
no_secret "$CALLS"
echo "$out" | grep -qF -- "$SECRET" && fail "disarm printed the config"

# --- armed, --yes: spool file gone, stop dropped, runner deleted --------------------------------------------------------
bash "$REMOVE" --disarm aliasenv --yes >/dev/null || fail "disarm --yes failed"
[ ! -e "$SP/jit" ] || fail "pending arm file not deleted"
[ -e "$SP/stop" ] || fail "stop file not dropped"
grep -q -- "-X DELETE repos/{owner}/{repo}/actions/runners/77" "$CALLS" || fail "runner 77 not deleted"
no_secret "$CALLS" "$RT"
rm -f "$SP/stop" "$T/runners"

# --- a non-numeric id from the API is refused ---------------------------------------------------------------------------
printf '1 2;x\n' >"$T/runners"
set +e; bash "$REMOVE" --disarm aliasenv --yes >/dev/null 2>&1; rc=$?; set -e
[ $rc = 1 ] || fail "bad runner id should be refused"
rm -f "$T/runners"

# --- purge: no --yes and --dry-run change nothing ---------------------------------------------------------------------
echo junk >"$UB/ghrunner/junk"
: >"$CALLS"; before="$(snapshot)"
set +e; out="$(bash "$REMOVE" --purge 2>&1)"; rc=$?; set -e
[ $rc = 3 ] || fail "purge without --yes should exit 3 (got $rc): $out"
echo "$out" | grep -q "sysadminctl -deleteUser ghrunner" || fail "plan should show the user deletion"
echo "$out" | grep -q "rm -rf -- $RT/usr/local/libexec/ghrunner" || fail "plan should show the wrapper removal"
[ "$before" = "$(snapshot)" ] || fail "purge without --yes changed files"
grep -Eq '^(launchctl|pfctl|sysadminctl|sudo)' "$CALLS" && fail "purge without --yes ran: $(cat "$CALLS")"
bash "$REMOVE" --purge --dry-run >/dev/null || fail "purge --dry-run should exit 0"
[ "$before" = "$(snapshot)" ] || fail "purge --dry-run changed files"
grep -Eq '^(launchctl|pfctl|sysadminctl|sudo)' "$CALLS" && fail "purge --dry-run ran: $(cat "$CALLS")"

# --- purge refuses to wipe a home that is not the runner's -------------------------------------------------------------
export FAKE_GHRUNNER_UID=54321
set +e; bash "$REMOVE" --purge --yes >/dev/null 2>&1; rc=$?; set -e
unset FAKE_GHRUNNER_UID
[ $rc = 1 ] || fail "purge should stop when the home owner is wrong"
[ -f "$UB/ghrunner/junk" ] || fail "foreign-owned home was deleted"
[ -f "$RT/Library/LaunchDaemons/labmac.ghrunner.plist" ] || fail "purge changed things before the guard refused"
grep -q "sysadminctl" "$CALLS" && fail "user deleted after a guard refusal"

# --- purge --yes --keep-log -------------------------------------------------------------------------------------------
: >"$CALLS"
bash "$REMOVE" --purge --keep-log --yes >/dev/null || fail "purge --yes failed"
for p in "$RT/usr/local/libexec/ghrunner" "$RT/usr/local/libexec/ghrunner-pods" "$RT/usr/local/var/ghrunner" \
  "$RT/Library/LaunchDaemons/labmac.ghrunner.plist" "$RT/etc/pf.anchors/labmac.ghrunner" "$UB/ghrunner"; do
  [ ! -e "$p" ] || fail "purge left $p"
done
grep -q "earlier line" "$RT/var/log/ghrunner-wrapper.log" || fail "--keep-log did not keep the log"
[ -d "$UB/labby" ] && [ -d "$UB/Shared" ] || fail "purge touched another home"
grep -q "launchctl bootout system/labmac.ghrunner" "$CALLS" || fail "daemon not booted out"
grep -q "pfctl -a com.apple/labmac.ghrunner -F all" "$CALLS" || fail "pf anchor not flushed"
grep -q "sysadminctl -deleteUser ghrunner" "$CALLS" || fail "user not deleted"

if command -v shellcheck >/dev/null 2>&1; then
  shellcheck -x "$here/lab-mac-runner-remove_test.sh" "$here/lab-mac-runner-setup_test.sh" || fail "shellcheck of the tests"
else
  echo "skip: shellcheck not installed"
fi
echo "ok lab-mac-runner-remove_test"
