#!/usr/bin/env bash
# Offline test of tools/ci/shellcheck-ensure.sh with a fake PATH and a fake pip. Usage: bash tools/ci/shellcheck-ensure_test.sh
set -u
here=$(cd "$(dirname "$0")" && pwd)
ENSURE=$here/shellcheck-ensure.sh
WHEEL=$(sed -n 's/^WHEEL=\([0-9.]*\).*/\1/p' "$ENSURE")
BINVER=$(sed -n 's/^BINVER=//p' "$ENSURE")
fails=0
fail() { echo "FAIL: $*"; fails=$((fails + 1)); }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT

# PATH with only the tools the script needs, so a real system shellcheck never leaks in
base=$tmp/basebin; mkdir -p "$base"
for t in mkdir rm timeout chmod; do p=$(command -v "$t") && ln -s "$p" "$base/$t"; done

fake_sc() { # fake_sc FILE VERSION
	printf '#!/bin/bash\necho "ShellCheck - shell script analysis tool"\necho "version: %s"\n' "$2" > "$1"; chmod +x "$1"
}
mkpip() { # mkpip FILE DIR LOG: fake pip that records calls and installs a fake binary of the pinned version
	cat > "$1" <<EOP
#!/bin/bash
echo "\$*" >> "$3"
mkdir -p "$2/bin"
printf '#!/bin/bash\necho "version: $BINVER"\n' > "$2/bin/shellcheck"; chmod +x "$2/bin/shellcheck"
EOP
	chmod +x "$1"
}
run() { # run PATHVALUE ENV...: sets out, err, rc
	local p=$1; shift
	out=$(env PATH="$p" "$@" "$BASH" "$ENSURE" 2>"$tmp/err"); rc=$?; err=$(cat "$tmp/err")
}

# 1. system shellcheck present: its path, venv untouched
sysbin=$tmp/sysbin; mkdir -p "$sysbin"; fake_sc "$sysbin/shellcheck" 0.0.1
d1=$tmp/venv1
run "$sysbin:$base" SHELLCHECK_ENSURE_DIR="$d1" SHELLCHECK_ENSURE_PIP=/nonexistent
[ "$out" = "$sysbin/shellcheck" ] && [ "$rc" = 0 ] || fail "system: out=[$out] rc=$rc"
[ ! -e "$d1" ] || fail "system: venv dir was touched"

# 2. wheel fallback, then reuse without calling pip again
d2=$tmp/venv2; log2=$tmp/pip2.log; mkpip "$tmp/pip2" "$d2" "$log2"
run "$base" SHELLCHECK_ENSURE_DIR="$d2" SHELLCHECK_ENSURE_PIP="$tmp/pip2"
[ "$out" = "$d2/bin/shellcheck" ] && [ "$rc" = 0 ] && [ -z "$err" ] || fail "fallback: out=[$out] rc=$rc err=[$err]"
grep -q "shellcheck-py==$WHEEL" "$log2" || fail "fallback: pip not asked for the pinned wheel"
run "$base" SHELLCHECK_ENSURE_DIR="$d2" SHELLCHECK_ENSURE_PIP="$tmp/pip2"
[ "$out" = "$d2/bin/shellcheck" ] || fail "reuse: out=[$out]"
[ "$(wc -l < "$log2")" = 1 ] || fail "reuse: pip called again"

# 3. SKIPPED when pip fails
d3=$tmp/venv3; printf '#!/bin/bash\nexit 1\n' > "$tmp/badpip"; chmod +x "$tmp/badpip"
run "$base" SHELLCHECK_ENSURE_DIR="$d3" SHELLCHECK_ENSURE_PIP="$tmp/badpip"
[ -z "$out" ] && [ "$rc" = 0 ] || fail "skipped: out=[$out] rc=$rc"
case $err in "SKIPPED: shellcheck unavailable ("*")") ;; *) fail "skipped: stderr=[$err]" ;; esac

# 4. version mismatch triggers a reinstall
d4=$tmp/venv4; log4=$tmp/pip4.log; mkpip "$tmp/pip4" "$d4" "$log4"
mkdir -p "$d4/bin"; fake_sc "$d4/bin/shellcheck" 0.0.1
run "$base" SHELLCHECK_ENSURE_DIR="$d4" SHELLCHECK_ENSURE_PIP="$tmp/pip4"
[ "$out" = "$d4/bin/shellcheck" ] && [ -s "$log4" ] || fail "mismatch: out=[$out] pip log empty=$([ -s "$log4" ] || echo yes)"

# 5. a wheel that installs the wrong version is SKIPPED, not trusted
d5=$tmp/venv5; printf '#!/bin/bash\nmkdir -p "%s/bin"\nprintf "#!/bin/bash\\necho version: 0.0.1\\n" > "%s/bin/shellcheck"; chmod +x "%s/bin/shellcheck"\n' "$d5" "$d5" "$d5" > "$tmp/wrongpip"; chmod +x "$tmp/wrongpip"
run "$base" SHELLCHECK_ENSURE_DIR="$d5" SHELLCHECK_ENSURE_PIP="$tmp/wrongpip"
[ -z "$out" ] && [ "$rc" = 0 ] && [[ $err == SKIPPED* ]] || fail "wrong version: out=[$out] rc=$rc err=[$err]"

if [ "$fails" = 0 ]; then echo "shellcheck-ensure_test: ok"; else echo "shellcheck-ensure_test: $fails failure(s)"; exit 1; fi
