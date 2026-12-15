#!/usr/bin/env bash
# Lint .github/workflows with actionlint. Non-blocking: findings print as WARN and the exit code is 0
# (ACTIONLINT_STRICT=1 makes findings exit 1; flip check.sh to strict once this is clean, see the card).
# Why: a workflow can parse as YAML and still be rejected by GitHub (2026-12-14: the runner context in a
# job-level env). actionlint knows the context rules.
# Usage: tools/ci/actionlint.sh [workflow.yml ...]   (default: .github/workflows/*.yml)
# Binary: $ACTIONLINT, then PATH. None found: WARN and skip (exit 0).
# Pinned build with no new dependency, offline from the Go module cache (tested version v1.7.12):
#   GOFLAGS=-mod=mod GOBIN=$HOME/.local/bin go install github.com/rhysd/actionlint/cmd/actionlint (version v1.7.12)
# (run it outside this repo so go.mod is untouched; or `go build -o <out> github.com/rhysd/actionlint/cmd/actionlint`
# from a module cache checkout of that version). Do NOT add it to this repo's go.mod.
set -u
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
bin="${ACTIONLINT:-}"
[ -n "$bin" ] || bin="$(command -v actionlint || true)"
if [ -z "$bin" ] || [ ! -x "$bin" ]; then
  echo "WARN: actionlint not found, skipping workflow lint (install: see the header of tools/ci/actionlint.sh)"
  exit 0
fi
if [ $# -eq 0 ]; then set -- .github/workflows/*.yml; fi
# shellcheck and pyflakes integration only when those tools exist (an empty value turns the integration off).
flags=()
command -v shellcheck >/dev/null 2>&1 || flags+=(-shellcheck=)
command -v pyflakes >/dev/null 2>&1 || flags+=(-pyflakes=)
out="$("$bin" "${flags[@]}" "$@" 2>&1)"; rc=$?
if [ $rc -ne 0 ]; then
  echo "$out" | sed 's/^/WARN: actionlint: /'
  [ "${ACTIONLINT_STRICT:-0}" = 1 ] && exit 1
fi
exit 0
