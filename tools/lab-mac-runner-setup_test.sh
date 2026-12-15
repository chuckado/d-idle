#!/usr/bin/env bash
# Offline test of tools/lab-mac-runner-setup.sh: bash tools/lab-mac-runner-setup_test.sh
# Fake ssh, gh, sudo, id, dscl, scutil, curl, launchctl, pfctl, gem, chown, ps and sysadminctl on a temp PATH record
# their argv; nothing touches a real host, GitHub or the system. All paths live under a temp LMR_TEST_ROOT.
# tools/lab-mac-runner-remove_test.sh sources this file for lmr_setup_env (the tests below run only when executed).
set -euo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SETUP="$here/lab-mac-runner-setup.sh"
REMOVE="$here/lab-mac-runner-remove.sh"
SECRET="TESTJITSECRETzQ9cGxhY2Vob2xkZXI0Mg+/="

fail() { echo "FAIL: $*"; exit 1; }

# lmr_setup_env: temp root, fake tools, env. Sets T, RT (test root), UB (its Users folder), CALLS.
lmr_setup_env() {
  T="$(cd -P "$(mktemp -d)" && pwd -P)"
  RT="$T/root"; UB="$RT/Users"; CALLS="$T/calls.log"
  mkdir -p "$T/bin" "$T/tmp" "$UB/labby" "$UB/Shared" "$RT/usr/local/libexec" "$RT/usr/local/var" "$RT/var/log" \
    "$RT/Library/LaunchDaemons" "$RT/etc/pf.anchors"
  : >"$CALLS"
  local f
  for f in launchctl gem chown sysadminctl; do
    printf '#!/bin/bash\necho "%s $*" >>"$FAKE_CALLS"\n' "$f" >"$T/bin/$f"
  done
  cat >"$T/bin/pfctl" <<'EOF'
#!/bin/bash
echo "pfctl $*" >>"$FAKE_CALLS"
case "$*" in *"-s info"*) echo "Status: Enabled" ;; *"-s rules"*) echo "block drop out quick inet proto tcp from any to any user = 501" ;; esac
EOF
  cat >"$T/bin/ssh" <<'EOF'
#!/bin/bash
echo "ssh $*" >>"$FAKE_CALLS"
host=""; while [ $# -gt 0 ]; do case "$1" in -o) shift 2 ;; --) shift; host="$1"; shift; break ;; *) host="$1"; shift; break ;; esac; done
echo "$host" >>"$FAKE_HOSTS"
if [ -n "${FAKE_SSH_RACE:-}" ]; then case "$1" in *'ln "$t"'*) echo "x" >"$FAKE_SPOOL/jit" ;; esac; fi
exec sh -c "$1"
EOF
  cat >"$T/bin/gh" <<'EOF'
#!/bin/bash
echo "gh $*" >>"$FAKE_CALLS"
case "$*" in
  *generate-jitconfig*)
    if [ -n "${FAKE_GH_REFUSE_SELFHOSTED:-}" ]; then case "$*" in *self-hosted*) echo "gh: HTTP 422" >&2; exit 1 ;; esac; fi
    printf '4242\n%s\n' "$FAKE_JIT" ;;
  *"-X DELETE"*) ;;
  *actions/runners*) [ -f "$FAKE_RUNNERS" ] && cat "$FAKE_RUNNERS"; true ;;
esac
EOF
  cat >"$T/bin/sudo" <<'EOF'
#!/bin/bash
echo "sudo $*" >>"$FAKE_CALLS"
u=""; while [ $# -gt 0 ]; do case "$1" in -H) shift ;; -u) u="$2"; shift 2 ;; --) shift; break ;; *) break ;; esac; done
case "$1" in
  /bin/kill) rm -f "$FAKE_PS" ;;                     # never really kill -1: only clear the fake process list
  /usr/bin/tar|/bin/bash) export HOME="$FAKE_UB/$u"; exec "$@" ;;
  *) exit 0 ;;
esac
EOF
  cat >"$T/bin/ps" <<'EOF'
#!/bin/bash
echo "ps $*" >>"$FAKE_CALLS"
[ -f "$FAKE_PS" ] && cat "$FAKE_PS"; true
EOF
  cat >"$T/bin/id" <<'EOF'
#!/bin/bash
args=(); for a in "$@"; do [ "$a" = -- ] || args+=("$a"); done
set -- "${args[@]}"
[ $# -ge 2 ] || exec /usr/bin/id "$@"
case "$2" in
  ghrunner) case "$1" in -u) echo "${FAKE_GHRUNNER_UID:-$(/usr/bin/id -u)}" ;; -Gn) if [ -e "$FAKE_ADMIN" ]; then echo "staff admin"; else echo "staff"; fi ;; esac ;;
  labby) case "$1" in -u) /usr/bin/id -u ;; -Gn) echo "staff admin" ;; esac ;;
  *) exit 1 ;;
esac
EOF
  cat >"$T/bin/dscl" <<'EOF'
#!/bin/bash
echo "dscl $*" >>"$FAKE_CALLS"
echo "NFSHomeDirectory: $3"
EOF
  cat >"$T/bin/scutil" <<'EOF'
#!/bin/bash
echo "scutil $*" >>"$FAKE_CALLS"
echo "  nameserver[0] : 192.0.2.53"
EOF
  cat >"$T/bin/curl" <<'EOF'
#!/bin/bash
echo "curl $*" >>"$FAKE_CALLS"
out=""; while [ $# -gt 0 ]; do [ "$1" = -o ] && out="$2"; shift; done
cp "$FAKE_TARBALL" "$out"
EOF
  chmod +x "$T"/bin/*
  # fake runner: records whether the config arrived in env and what its argv was, leaves junk in the home
  mkdir -p "$T/src"
  cat >"$T/src/run.sh" <<'EOF'
#!/bin/bash
printf 'jit=%s args=[%s]\n' "${ACTIONS_RUNNER_INPUT_JITCONFIG:+set}" "$*" >"$HOME/../../jobmark"
echo junk >"$HOME/junk"
[ -e "$HOME/../../ttlmode" ] && exec sleep 30
exit 7
EOF
  chmod +x "$T/src/run.sh"
  tar -czf "$T/runner.tgz" -C "$T/src" run.sh
  export PATH="$T/bin:$PATH" TMPDIR="$T/tmp" LMR_TEST_ROOT="$RT" GHRUNNER_USER=ghrunner LMR_MIN_FREE_GB=0 LMR_POLL=0.2 \
    FAKE_CALLS="$CALLS" FAKE_HOSTS="$T/hosts.log" FAKE_JIT="$SECRET" FAKE_RUNNERS="$T/runners" FAKE_PS="$T/ps_out" \
    FAKE_UB="$UB" FAKE_ADMIN="$T/ghrunner_admin" FAKE_TARBALL="$T/runner.tgz" FAKE_SPOOL="$RT/usr/local/var/ghrunner/spool"
  LMR_RUNNER_SHA256="$(sha256sum "$T/runner.tgz" | awk '{print $1}')"; export LMR_RUNNER_SHA256
  unset RUNNER_HOST FAKE_SSH_RACE FAKE_GH_REFUSE_SELFHOSTED FAKE_GHRUNNER_UID LMR_TTL 2>/dev/null || true
  mkdir -m 0700 "$UB/ghrunner"; chmod 0755 "$UB/labby"
}
snapshot() { (cd "$RT" && find . -printf '%p %m %s\n' | sort); }
no_secret() { # where...
  if grep -rqF -- "$SECRET" "$@" 2>/dev/null; then fail "JIT config found in: $(grep -rlF -- "$SECRET" "$@")"; fi
}

[ "${BASH_SOURCE[0]}" = "$0" ] || return 0

lmr_setup_env
trap 'rm -rf "$T"' EXIT

# --- usage and host handling ----------------------------------------------------------------------------------------
set +e
bash "$SETUP" >/dev/null 2>&1; [ $? = 2 ] || fail "no mode should be usage (2)"
bash "$SETUP" arm >/dev/null 2>&1; [ $? = 2 ] || fail "arm without RUNNER_HOST should be usage (2)"
bash "$SETUP" arm -oProxyCommand=x >/dev/null 2>&1; [ $? = 2 ] || fail "option-looking host must be refused"
bash "$SETUP" arm 'a;b' >/dev/null 2>&1; [ $? = 1 ] || fail "host with ';' must be refused"
(unset LMR_TEST_ROOT; GHRUNNER_USER=someone bash "$SETUP" arm --dry-run hostx >/dev/null 2>&1); [ $? = 1 ] || fail "GHRUNNER_USER override outside test mode must be refused"
set -e
[ ! -s "$CALLS" ] || fail "refused arms must not call anything: $(cat "$CALLS")"

# --- arm --dry-run changes nothing and calls nothing ----------------------------------------------------------------
mkdir -p "$RT/usr/local/var/ghrunner/spool"; chmod 0700 "$RT/usr/local/var/ghrunner/spool"
before="$(snapshot)"
out="$(bash "$SETUP" arm --dry-run aliasone)" || fail "arm --dry-run should exit 0"
echo "$out" | grep -q "aliasone" || fail "dry run should name the host"
[ "$before" = "$(snapshot)" ] || fail "arm --dry-run changed files"
[ ! -s "$CALLS" ] || fail "arm --dry-run called: $(cat "$CALLS")"

# --- arm: host only from RUNNER_HOST, config only on stdin ----------------------------------------------------------
out="$(RUNNER_HOST=aliasenv bash "$SETUP" arm 2>&1)" || fail "arm failed: $out"
[ "$(sort -u "$T/hosts.log")" = "aliasenv" ] || fail "ssh went to: $(sort -u "$T/hosts.log")"
jit="$RT/usr/local/var/ghrunner/spool/jit"
[ -f "$jit" ] || fail "spool file not written"
[ "$(stat -c %a "$jit")" = 600 ] || fail "spool file mode $(stat -c %a "$jit")"
sed -n 1p "$jit" | grep -Eq '^labmac-[0-9]{8}T[0-9]{6}Z$' || fail "spool line 1 is not the runner name"
[ "$(sed -n 2p "$jit")" = "$SECRET" ] || fail "spool line 2 is not the config"
echo "$out" | grep -qF -- "$SECRET" && fail "arm printed the config"
no_secret "$CALLS" "$T/hosts.log"
grep -q "labels\[\]=self-hosted" "$CALLS" || fail "first mint should try self-hosted"
grep -q "labels\[\]=labmac" "$CALLS" || fail "mint without labmac label"
grep -q "runner_group_id=1" "$CALLS" || fail "mint without runner_group_id 1"
ls -A "$RT/usr/local/var/ghrunner/spool" | grep -qv '^jit$' && fail "temp file left in spool"

# --- second arm refused before minting ------------------------------------------------------------------------------
n="$(grep -c generate-jitconfig "$CALLS")"
set +e; out="$(bash "$SETUP" arm aliasenv 2>&1)"; rc=$?; set -e
[ $rc != 0 ] || fail "second arm should be refused"
echo "$out" | grep -q "already armed" || fail "second arm message: $out"
[ "$(grep -c generate-jitconfig "$CALLS")" = "$n" ] || fail "second arm minted a config"

# --- active lock refuses arm ----------------------------------------------------------------------------------------
mv "$jit" "$T/jit.saved"; mkdir "$RT/usr/local/var/ghrunner/active"
set +e; bash "$SETUP" arm aliasenv >/dev/null 2>&1; rc=$?; set -e
[ $rc != 0 ] || fail "arm with an active runner should be refused"
rmdir "$RT/usr/local/var/ghrunner/active"; rm -f "$T/jit.saved"

# --- self-hosted label refused by the API: retry without it --------------------------------------------------------
: >"$CALLS"
FAKE_GH_REFUSE_SELFHOSTED=1 bash "$SETUP" arm aliasenv >/dev/null 2>&1 || fail "arm should retry without self-hosted"
[ "$(grep -c generate-jitconfig "$CALLS")" = 2 ] || fail "expected two mint calls"
tail -n 2 "$CALLS" | grep generate-jitconfig | tail -1 | grep -q self-hosted && fail "retry still sent self-hosted"
rm -f "$jit"

# --- race: armed between check and write -> minted runner deleted ---------------------------------------------------
: >"$CALLS"
set +e; FAKE_SSH_RACE=1 bash "$SETUP" arm aliasenv >/dev/null 2>&1; rc=$?; set -e
[ $rc != 0 ] || fail "race arm should fail"
grep -q -- "-X DELETE repos/{owner}/{repo}/actions/runners/4242" "$CALLS" || fail "minted runner not deleted after refused write"
rm -f "$jit"

# --- install: no --yes prints the plan, changes nothing, exits 3 ------------------------------------------------------
: >"$CALLS"; before="$(snapshot)"
set +e; out="$(bash "$SETUP" install --lab-user labby --tighten-lab-home labby 2>&1)"; rc=$?; set -e
[ $rc = 3 ] || fail "install without --yes should exit 3 (got $rc): $out"
echo "$out" | grep -q -- "--yes" || fail "plan should tell to re-run with --yes"
echo "$out" | grep -q "launchctl bootstrap system" || fail "plan should show the daemon load"
echo "$out" | grep -q "chmod 0700 .*labby" || fail "plan should show the home chmod"
[ "$before" = "$(snapshot)" ] || fail "install without --yes changed files"
grep -Eq '^(launchctl|pfctl|gem|chown|sysadminctl|curl)' "$CALLS" && fail "install without --yes ran: $(cat "$CALLS")"

# --- install --dry-run: exit 0, nothing changed, nothing called ----------------------------------------------------
: >"$CALLS"
bash "$SETUP" install --lab-user labby --dry-run >/dev/null || fail "install --dry-run should exit 0"
[ "$before" = "$(snapshot)" ] || fail "install --dry-run changed files"
[ ! -s "$CALLS" ] || fail "install --dry-run called: $(cat "$CALLS")"

# --- install --yes with a wrong sha256 fails closed ----------------------------------------------------------------
set +e; out="$(LMR_RUNNER_SHA256=0000 bash "$SETUP" install --lab-user labby --yes 2>&1)"; rc=$?; set -e
[ $rc = 1 ] || fail "sha mismatch should fail: $out"
echo "$out" | grep -q "sha256 mismatch" || fail "sha mismatch message: $out"
[ "$before" = "$(snapshot)" ] || fail "sha mismatch changed files"
[ -z "$(ls -A "$T/tmp")" ] || fail "sha mismatch left the download"

# --- install refuses an admin runner user ----------------------------------------------------------------------------
touch "$T/ghrunner_admin"
set +e; bash "$SETUP" install --lab-user labby --yes >/dev/null 2>&1; rc=$?; set -e
[ $rc = 1 ] || fail "admin runner user should be refused"
rm -f "$T/ghrunner_admin"
[ "$before" = "$(snapshot)" ] || fail "admin refusal changed files"

# --- install --yes ------------------------------------------------------------------------------------------------
: >"$CALLS"
out="$(bash "$SETUP" install --lab-user labby --tighten-lab-home labby --yes 2>&1)" || fail "install failed: $out"
L="$RT/usr/local/libexec/ghrunner"
[ -x "$L/lab-mac-runner-setup.sh" ] && [ "$(stat -c %a "$L/lab-mac-runner-setup.sh")" = 755 ] || fail "wrapper not installed 0755"
cmp -s "$T/runner.tgz" "$L/actions-runner-osx-arm64.tar.gz" || fail "tarball not installed"
grep -qx "lab_user=labby" "$L/lab.conf" || fail "lab.conf"
grep -q "<string>$RT/usr/local/var/ghrunner/spool</string>" "$RT/Library/LaunchDaemons/labmac.ghrunner.plist" || fail "plist WatchPaths"
grep -q "user ghrunner" "$RT/etc/pf.anchors/labmac.ghrunner" || fail "pf anchor without user rule"
grep -q "192.0.2.53 port 53 user ghrunner" "$RT/etc/pf.anchors/labmac.ghrunner" || fail "pf anchor without DNS exception"
grep -q "fc00::/7" "$RT/etc/pf.anchors/labmac.ghrunner" || fail "pf anchor without IPv6 ULA"
grep -q "launchctl bootstrap system" "$CALLS" || fail "daemon not bootstrapped"
grep -q "gem install .*-v 1.11.3 cocoapods" "$CALLS" || fail "CocoaPods pin not installed"
grep -q "chown labby:staff $RT/usr/local/var/ghrunner/spool" "$CALLS" || fail "spool not owned by the lab user"
[ "$(stat -c %a "$RT/usr/local/var/ghrunner/spool")" = 700 ] || fail "spool not 0700"
[ "$(stat -c %a "$UB/labby")" = 700 ] || fail "lab home not tightened"
echo "$out" | grep -q "home labby mode 700" || fail "home report missing: $out"
echo "$out" | grep -q "home Shared mode" || fail "home report should list every home"

# --- wrapper: one full cycle --------------------------------------------------------------------------------------
W="$L/lab-mac-runner-setup.sh"
echo junk >"$UB/ghrunner/old-junk"
bash "$SETUP" arm aliasenv >/dev/null 2>&1 || fail "arm before wrapper failed"
: >"$CALLS"; echo 999 >"$T/ps_out"
bash "$W" wrapper || fail "wrapper cycle failed"
[ "$(cat "$RT/jobmark")" = "jit=set args=[]" ] || fail "runner saw: $(cat "$RT/jobmark")"
[ ! -e "$jit" ] || fail "spool file not consumed"
[ -d "$UB/ghrunner" ] && [ -z "$(ls -A "$UB/ghrunner")" ] || fail "home not wiped after the job: $(ls -A "$UB/ghrunner")"
[ "$(stat -c %a "$UB/ghrunner")" = 700 ] || fail "home not 0700"
grep -Eq "name=labmac-[0-9T]+Z rc=7 pf=ok" "$RT/var/log/ghrunner-wrapper.log" || fail "log line: $(cat "$RT/var/log/ghrunner-wrapper.log")"
grep -q "sudo -u ghrunner -- /bin/kill -9 -1" "$CALLS" || fail "ghrunner processes not killed"
[ ! -e "$RT/usr/local/var/ghrunner/active" ] || fail "lock left behind"
no_secret "$CALLS" "$RT" "$T/hosts.log"

# --- wrapper: TTL kills the job --------------------------------------------------------------------------------------
bash "$SETUP" arm aliasenv >/dev/null 2>&1 || fail "arm before TTL test failed"
touch "$RT/ttlmode"
LMR_TTL=1 bash "$W" wrapper || fail "wrapper TTL cycle failed"
rm -f "$RT/ttlmode"
tail -1 "$RT/var/log/ghrunner-wrapper.log" | grep -q "rc=ttl" || fail "TTL not logged: $(tail -1 "$RT/var/log/ghrunner-wrapper.log")"
[ -z "$(ls -A "$UB/ghrunner")" ] || fail "home not wiped after TTL"

# --- wrapper: stop file and bad spool files --------------------------------------------------------------------------
touch "$RT/usr/local/var/ghrunner/spool/stop"
bash "$W" wrapper || fail "wrapper stop failed"
[ ! -e "$RT/usr/local/var/ghrunner/spool/stop" ] || fail "stop file not consumed"
tail -1 "$RT/var/log/ghrunner-wrapper.log" | grep -q "rc=stopped" || fail "stop not logged"
echo keep >"$T/target"; ln -s "$T/target" "$jit"
set +e; bash "$W" wrapper; rc=$?; set -e
[ $rc != 0 ] || fail "symlinked spool file should be refused"
[ -f "$T/target" ] && [ ! -e "$jit" ] || fail "symlink handling"
tail -1 "$RT/var/log/ghrunner-wrapper.log" | grep -q "bad-spool-file" || fail "bad spool file not logged"
no_secret "$CALLS" "$RT" "$T/hosts.log"

# --- the guard: every refusal deletes nothing ----------------------------------------------------------------------
guard() { (. "$SETUP"; guarded_rm_rf "$@") >/dev/null 2>&1; }
refused() { # description kind path [user]; the sentinels must survive
  local d="$1"; shift
  if guard "$@"; then fail "guard accepted: $d"; fi
  for s in "$UB/ghrunner/sentinel" "$UB/labby/sentinel" "$UB/Shared/sentinel" "$T/elsewhere/sentinel" "$L/lab.conf"; do
    [ -e "$s" ] || fail "guard case '$d' deleted $s"
  done
}
mkdir -p "$T/elsewhere"
for s in "$UB/ghrunner/sentinel" "$UB/labby/sentinel" "$UB/Shared/sentinel" "$T/elsewhere/sentinel"; do echo s >"$s"; done
refused "empty path" home "" ghrunner
refused "relative path" home "Users/ghrunner" ghrunner
refused "root" home / ghrunner
refused "Users folder" home "$UB" ghrunner
refused "dot-dot" home "$UB/../$(basename "$UB")/ghrunner" ghrunner
refused "dot" home "$UB/./ghrunner" ghrunner
refused "trailing slash" home "$UB/ghrunner/" ghrunner
refused "lab account home" home "$UB/labby" ghrunner
refused "lab account as user" home "$UB/labby" labby
refused "Shared" home "$UB/Shared" ghrunner
refused "var root" home /var/root ghrunner
refused "empty user" home "$UB/ghrunner" ""
refused "other user name" home "$UB/ghrunner" labby
refused "outside Users" home "$T/elsewhere" ghrunner
ln -s "$UB" "$T/usersalias"
refused "parent is a symlink to the Users folder" home "$T/usersalias/ghrunner" ghrunner
mkdir -p "$UB/sub"; ln -s "$T" "$UB/sub/lnk"
refused "parent is a symlink elsewhere" home "$UB/sub/lnk/elsewhere" ghrunner
mv "$UB/ghrunner" "$T/ghrunner.real"; ln -s "$T/elsewhere" "$UB/ghrunner"
refused "home is a symlink" home "$UB/ghrunner" ghrunner
rm "$UB/ghrunner"; mv "$T/ghrunner.real" "$UB/ghrunner"
touch "$T/ghrunner_admin"; refused "admin user" home "$UB/ghrunner" ghrunner; rm -f "$T/ghrunner_admin"
export FAKE_GHRUNNER_UID=54321; refused "home owned by another uid" home "$UB/ghrunner" ghrunner; unset FAKE_GHRUNNER_UID
refused "managed kind, other path" managed "$UB/ghrunner"
refused "managed kind, parent of a managed dir" managed "$RT/usr/local/libexec"
refused "unknown kind" other "$UB/ghrunner" ghrunner
guard home "$UB/ghrunner" ghrunner || fail "guard refused the real runner home"
[ ! -e "$UB/ghrunner" ] || fail "runner home not deleted"
[ -f "$UB/labby/sentinel" ] || fail "lab home touched"

# --- one rm -rf, shellcheck ----------------------------------------------------------------------------------------
others="$(grep -n 'rm -rf' "$SETUP" "$REMOVE" | grep -vE ':[0-9]+:[[:space:]]*#' | grep -v 'x rm -rf -- "\$rp"' | grep -v "printf '+ rm -rf" || true)"
[ -z "$others" ] || fail "rm -rf outside the guarded function: $others"
[ "$(grep -c 'x rm -rf -- "\$rp"' "$SETUP")" = 1 ] || fail "expected exactly one guarded rm -rf"
if command -v shellcheck >/dev/null 2>&1; then
  shellcheck -x "$SETUP" "$REMOVE" || fail "shellcheck"
else
  echo "skip: shellcheck not installed"
fi
echo "ok lab-mac-runner-setup_test"
