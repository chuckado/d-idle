#!/usr/bin/env bash
# shellcheck disable=SC2016 # intended: single-quoted fake scripts
# Offline test of tools/lab-mac-runner-launchd.sh: bash tools/lab-mac-runner-launchd_test.sh
# Fake id, launchctl, plutil, chown, ps on a temp PATH; every path lives under a temp LMRL_TEST_ROOT. No Mac is touched.
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
S="$here/lab-mac-runner-launchd.sh"
fail() { echo "FAIL: $*"; exit 1; }

UD=/Users; UG="$UD/ghrunner"
T="$(cd -P "$(mktemp -d)" && pwd -P)"
trap 'rm -rf "$T"' EXIT
RT="$T/root"; CALLS="$T/calls.log"
mkdir -p "$T/bin" "$RT/Library/LaunchDaemons" "$RT/usr/local/libexec" "$RT/var/log" "$RT$UG/actions-runner"
: >"$RT$UG/actions-runner/run.sh"; : >"$RT$UG/actions-runner/.runner"
: >"$CALLS"
cat >"$T/bin/id" <<'EOF'
#!/bin/bash
case "$*" in *-Gn*) echo "staff everyone" ;; *) echo 505 ;; esac
EOF
for f in launchctl plutil chown; do printf '#!/bin/bash\necho "%s $*" >>"$FAKE_CALLS"\n' "$f" >"$T/bin/$f"; done
printf '#!/bin/bash\nexit 0\n' >"$T/bin/ps"
chmod +x "$T/bin"/*
export FAKE_CALLS="$CALLS" LMRL_TEST_ROOT="$RT" PATH="$T/bin:$PATH"

PLIST="$RT/Library/LaunchDaemons/local.labmac-runner.plist"
WRAPD="$RT/usr/local/libexec/local.labmac-runner"
snapshot() { (cd "$RT" && find . | LC_ALL=C sort); }

run() { set +e; OUT="$("$S" "$@" 2>&1)"; RC=$?; set -e; }

# usage
run; [ "$RC" = 2 ] || fail "no args: rc $RC"
run bogus; [ "$RC" = 2 ] || fail "bad mode: rc $RC"
run install --nope; [ "$RC" = 2 ] || fail "bad flag: rc $RC"
run uninstall --no-load; [ "$RC" = 2 ] || fail "--no-load on uninstall: rc $RC"
run install --yes --dry-run; [ "$RC" = 1 ] || fail "yes+dry-run: rc $RC"

# bad parameters refused
for v in 'RUNNER_USER=root' 'RUNNER_USER=Bad;user' 'LABEL=a/b' 'LABEL=-x' 'LABEL=a b' 'RUNNER_DIR=relative' \
  "RUNNER_DIR=$UG/../x" "RUNNER_DIR=$UG/a b" 'RUNNER_DIR=/tmp/runner' "RUNNER_DIR=$UG/"'x$(id)'; do
  set +e; OUT="$(env "$v" "$S" install --dry-run 2>&1)"; RC=$?; set -e
  [ "$RC" = 1 ] || fail "param $v accepted (rc $RC)"
done

# dry-run: prints the plan, exit 0, changes nothing, calls nothing
before="$(snapshot)"
run install --dry-run
[ "$RC" = 0 ] || fail "dry-run rc $RC: $OUT"
[ "$(snapshot)" = "$before" ] || fail "dry-run changed files"
[ ! -s "$CALLS" ] || fail "dry-run called tools: $(cat "$CALLS")"
echo "$OUT" | grep -q 'launchctl bootstrap system' || fail "dry-run plan lacks bootstrap"
echo "$OUT" | grep -q "<key>UserName</key><string>ghrunner</string>" || fail "dry-run lacks plist"

# no --yes: plan, exit 3, nothing changed
run install; [ "$RC" = 3 ] || fail "install without --yes: rc $RC"
[ "$(snapshot)" = "$before" ] || fail "install without --yes changed files"
[ ! -s "$CALLS" ] || fail "install without --yes called tools"
run uninstall; [ "$RC" = 3 ] || fail "uninstall without --yes: rc $RC"

# real install (test root)
run install --yes
[ "$RC" = 0 ] || fail "install --yes rc $RC: $OUT"
[ -f "$PLIST" ] || fail "no plist"
[ "$(stat -c %a "$PLIST")" = 644 ] || fail "plist mode"
[ "$(stat -c %a "$WRAPD/run-runner.sh")" = 755 ] || fail "wrapper mode"
[ "$(stat -c %a "$RT/var/log/local.labmac-runner.log")" = 640 ] || fail "log mode"
grep -q "<key>UserName</key><string>ghrunner</string>" "$PLIST" || fail "UserName"
grep -q '<key>RunAtLoad</key><true/>' "$PLIST" || fail "RunAtLoad"
grep -q '<key>KeepAlive</key><true/>' "$PLIST" || fail "KeepAlive"
grep -q '<key>ThrottleInterval</key><integer>30</integer>' "$PLIST" || fail "ThrottleInterval"
grep -q "<key>WorkingDirectory</key><string>$UG/actions-runner</string>" "$PLIST" || fail "WorkingDirectory"
grep -q "$UG/.gem/bin:/usr/bin:/bin:/usr/sbin:/sbin" "$PLIST" || fail "PATH"
grep -q '<key>GEM_HOME</key>' "$PLIST" || fail "GEM_HOME"
grep -q 'en_US.UTF-8' "$PLIST" || fail "LANG"
grep -q '<string>/usr/local/libexec/local.labmac-runner/run-runner.sh</string>' "$PLIST" || fail "wrapper path in plist"
if grep -Eq 'nohup|setsid' "$PLIST" "$WRAPD/run-runner.sh"; then fail "nohup or setsid present"; fi
if grep -q "$UD/" <(grep -A1 ProgramArguments "$PLIST"); then fail "wrapper path is under users folder"; fi
grep -q "exec ./run.sh" "$WRAPD/run-runner.sh" || fail "wrapper body"
grep -q 'plutil -lint' "$CALLS" || fail "plutil -lint not run"
grep -q 'launchctl bootstrap system /Library/LaunchDaemons/local.labmac-runner.plist' "$CALLS" || fail "bootstrap call"
grep -q 'launchctl kickstart -k system/local.labmac-runner' "$CALLS" || fail "kickstart call"
[ -f "$RT$UG/actions-runner/run.sh" ] || fail "runner file touched"

# reinstall over our own files works
run install --yes --no-load; [ "$RC" = 0 ] || fail "reinstall rc $RC: $OUT"

# status runs and is read-only
before="$(snapshot)"; run status; [ "$RC" = 0 ] || fail "status rc $RC"
[ "$(snapshot)" = "$before" ] || fail "status changed files"
echo "$OUT" | grep -q 'plist present' || fail "status output"

# symlink refusal
rm -f "$PLIST"; ln -s "$T/elsewhere" "$PLIST"
run install --yes; [ "$RC" = 1 ] || fail "symlink plist accepted"
echo "$OUT" | grep -q 'symlink' || fail "symlink message"
[ ! -e "$T/elsewhere" ] || fail "wrote through symlink"
run uninstall --yes; [ "$RC" = 1 ] || fail "uninstall followed a symlink"
rm -f "$PLIST"

# a foreign plist (no marker) is refused for install and uninstall, and kept
printf 'foreign\n' >"$PLIST"
run install --yes; [ "$RC" = 1 ] || fail "foreign plist overwritten"
run uninstall --yes; [ "$RC" = 1 ] || fail "foreign plist deleted"
[ "$(cat "$PLIST")" = foreign ] || fail "foreign plist changed"
rm -f "$PLIST"

# symlinked wrapper dir refused
rm -rf "$WRAPD"; mkdir "$T/other"; ln -s "$T/other" "$WRAPD"
run install --yes; [ "$RC" = 1 ] || fail "symlink wrapper dir accepted"
[ -z "$(ls "$T/other")" ] || fail "wrote into symlink target"
rm -f "$WRAPD"

# uninstall: removes only ours, leaves runner files and log
run install --yes; [ "$RC" = 0 ] || fail "install for uninstall: $OUT"
: >"$CALLS"
run uninstall --yes; [ "$RC" = 0 ] || fail "uninstall rc $RC: $OUT"
[ ! -e "$PLIST" ] && [ ! -e "$WRAPD" ] || fail "uninstall left files"
[ -f "$RT$UG/actions-runner/.runner" ] || fail "uninstall touched the runner"
[ -f "$RT/var/log/local.labmac-runner.log" ] || fail "uninstall removed the log"
grep -q 'launchctl bootout system/local.labmac-runner' "$CALLS" || fail "bootout call"
run uninstall --yes; [ "$RC" = 0 ] || fail "second uninstall rc $RC"

# the wrapper dir with a foreign file is not emptied
run install --yes >/dev/null; : >"$WRAPD/extra"
run uninstall --yes; [ "$RC" = 1 ] || fail "non-empty wrapper dir removed"
[ -f "$WRAPD/extra" ] || fail "foreign file lost"

# admin user and uid floor refused
cat >"$T/bin/id" <<'EOF'
#!/bin/bash
case "$*" in *-Gn*) echo "staff admin" ;; *) echo 505 ;; esac
EOF
run install --yes; [ "$RC" = 1 ] || fail "admin user accepted"
printf '#!/bin/bash\ncase "$*" in *-Gn*) echo staff ;; *) echo 100 ;; esac\n' >"$T/bin/id"
run install --yes; [ "$RC" = 1 ] || fail "low uid accepted"

# test mode refused for root is checked by the script itself; real mode without root refuses
set +e; OUT="$(env -u LMRL_TEST_ROOT "$S" install --yes 2>&1)"; RC=$?; set -e
[ "$RC" = 1 ] || fail "real run without root: rc $RC"

# no recursive delete, no unguarded rm
others="$(grep -n 'rm -' "$S" | grep -vE '^[0-9]+:[[:space:]]*#' | grep -v 'rm -f --' | grep -v "printf '+ rm -f" || true)"
[ -z "$others" ] || fail "rm outside the guard: $others"

# run shellcheck when available
if sc="$("$here/ci/shellcheck-ensure.sh" 2>/dev/null)" && [ -n "$sc" ]; then
  "$sc" -x "$S" "${BASH_SOURCE[0]}" || fail "shellcheck"
fi
echo "lab-mac-runner-launchd_test: ok"
