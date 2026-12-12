#!/usr/bin/env bash
# Windows build gate (docs/process/red-main-prevention-2026-12-11.md, item b1): GOOS=windows go vet and a test compile for the
# packages the Windows CI job covers (read from .github/workflows/ci.yml, so the list never drifts) plus the packages this
# branch changes. Catches a new unix-only API (syscall.Setsid, unix.*) or a test file that no longer compiles on Windows.
# It cannot catch a Windows RUNTIME failure (symlink privilege, path separators): that is the Windows job itself.
# tools/ci/windows-skip.txt lists packages that already fail Windows vet (linux-only, no build tag); they are skipped only
# when changed, never when the Windows job covers them, so a NEW failure is never hidden. Shrink the file, do not grow it.
# Usage: tools/ci/windows-check.sh [PKGDIR...]  (no args: CI packages + changed packages vs WINCHECK_BASE, default origin/main)
# Env: WINCHECK_DIR (module root, default the repo), WINCHECK_CI (the ci.yml path), WINCHECK_SKIP (the skip file).
set -u
root=${WINCHECK_DIR:-$(cd "$(dirname "$0")/../.." && pwd)}
cd "$root" || exit 2
ci=${WINCHECK_CI:-.github/workflows/ci.yml}
skip=${WINCHECK_SKIP:-tools/ci/windows-skip.txt}
export GOOS=windows CGO_ENABLED=0
[ -n "${GOTMPDIR:-}" ] || { GOTMPDIR=$HOME/.cache/gotmp; mkdir -p "$GOTMPDIR" 2>/dev/null && export GOTMPDIR; }

dirs=()
if [ $# -gt 0 ]; then
	dirs=("$@")
else
	# the package arguments of the step that runs `go test` under the Windows job
	if [ -f "$ci" ]; then
		for d in $(awk '/Windows unit tests/{f=1;next} f&&/run:/{print;exit}' "$ci" | grep -oE '\./[A-Za-z0-9_./-]+'); do dirs+=("$d"); done
	fi
	base=$(git merge-base "${WINCHECK_BASE:-origin/main}" HEAD 2>/dev/null || true)
	if [ -n "$base" ] && [ "$base" != "$(git rev-parse HEAD)" ]; then
		for f in $(git diff --name-only "$base" HEAD -- '*.go'); do
			[ -f "$f" ] || continue
			d=./$(dirname "$f")
			case $d in */testdata/*|*/testdata) continue ;; esac
			grep -qxF "${d#./}" "$skip" 2>/dev/null && continue
			dirs+=("$d")
		done
	fi
fi
[ ${#dirs[@]} -gt 0 ] || { echo "windows-check: no packages"; exit 0; }
pkgs=$(printf '%s\n' "${dirs[@]}" | sort -u | xargs go list -e -f '{{if not .Error}}{{.ImportPath}}{{end}}' 2>/dev/null)
[ -n "$pkgs" ] || { echo "windows-check: no Go packages in the list"; exit 0; }

fail=0
out=$(go vet $pkgs 2>&1) || { fail=1; printf 'FAIL windows-check: GOOS=windows go vet\n%s\n' "$out" | head -n 40; }
for p in $pkgs; do
	out=$(go test -c -o /dev/null "$p" 2>&1) || { fail=1; printf 'FAIL windows-check: GOOS=windows go test -c %s\n%s\n' "$p" "$out" | head -n 20; }
done
[ $fail = 0 ] && echo "windows-check ok: $(echo $pkgs | wc -w) package(s)"
exit $fail
