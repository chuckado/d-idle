#!/usr/bin/env bash
# Print on stdout the absolute path of a usable shellcheck: the system one, else a pinned PyPI wheel (shellcheck-py) in a
# venv under the user cache dir, created once and reused. When none can be had print `SKIPPED: shellcheck unavailable (...)`
# on stderr, nothing on stdout, and exit 0 (card shellcheckpf: local preflight must agree with CI, which has shellcheck).
# Env: SHELLCHECK_ENSURE_DIR (venv dir), SHELLCHECK_ENSURE_PIP (pip command; tests fake it and no real venv is made).
# Usage: tools/ci/shellcheck-ensure.sh
set -u
WHEEL=0.11.0.1 # PyPI shellcheck-py release; its binary reports BINVER
BINVER=0.11.0
dir=${SHELLCHECK_ENSURE_DIR:-${XDG_CACHE_HOME:-$HOME/.cache}/d2-shellcheck-venv}
skip() { echo "SKIPPED: shellcheck unavailable ($1)" >&2; exit 0; }

if sys=$(command -v shellcheck 2>/dev/null) && [ -n "$sys" ]; then echo "$sys"; exit 0; fi

bin=$dir/bin/shellcheck
has_pin() { [ -x "$bin" ] && [[ "$("$bin" --version 2>/dev/null)" == *"version: $BINVER"* ]]; }
if has_pin; then echo "$bin"; exit 0; fi

tmo=()
command -v timeout >/dev/null 2>&1 && tmo=(timeout 180)
if [ -n "${SHELLCHECK_ENSURE_PIP:-}" ]; then
	pip=("$SHELLCHECK_ENSURE_PIP")
	mkdir -p "$dir/bin" 2>/dev/null || skip "cannot create $dir"
else
	command -v python3 >/dev/null 2>&1 || skip "no python3"
	if [ ! -x "$dir/bin/pip" ]; then
		rm -rf "$dir" 2>/dev/null
		"${tmo[@]}" python3 -m venv "$dir" >/dev/null 2>&1 || skip "python3 -m venv failed"
	fi
	pip=("$dir/bin/pip")
fi
"${tmo[@]}" "${pip[@]}" install --disable-pip-version-check -q "shellcheck-py==$WHEEL" >/dev/null 2>&1 || skip "pip install shellcheck-py==$WHEEL failed (offline?)"
has_pin || skip "installed wheel is not shellcheck $BINVER"
echo "$bin"
