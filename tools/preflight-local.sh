#!/usr/bin/env bash
# The merge queue's preflight set, run by the agent in its own worktree before it reports done (card mergefix, TASK-1148).
# Catches what the queue would refuse: a dirty tree, a conflict with origin/main the queue cannot resolve, leakcheck, the
# hygiene checks (check.sh --hygiene-only: ownscheck, contracts, dark-launch, ...), the backlog check, gofmt and the Proving
# Ground setup golden files. Exit 0 clean, 1 when any check fails. No game, no network except `git fetch`.
# Usage: tools/preflight-local.sh [--no-fetch] [--base REF]   (default base origin/main)
set -u
# Go temp files on disk, not on a tmpfs /tmp (see tools/agentrun.sh); only when GOTMPDIR is unset.
if [ -z "${GOTMPDIR:-}" ]; then GOTMPDIR=$HOME/.cache/gotmp; mkdir -p "$GOTMPDIR" 2>/dev/null && export GOTMPDIR; fi
cd "$(dirname "$0")/.." || exit 2
base=origin/main fetch=1
while [ $# -gt 0 ]; do
	case $1 in
	--no-fetch) fetch=0 ;;
	--base) base=$2; shift ;;
	*) echo "usage: tools/preflight-local.sh [--no-fetch] [--base REF]" >&2; exit 2 ;;
	esac
	shift
done
fail=0
ok() { echo "ok    $*"; }
bad() { echo "FAIL  $*"; fail=1; }
step() { # step NAME CMD...: runs CMD, prints its output only on failure
	local n=$1 out; shift
	if out=$("$@" 2>&1); then ok "$n"; else bad "$n"; printf '%s\n' "$out" | grep -E '(^|[[:space:]])FAIL' | head -n 8 | sed 's/^/      /'; printf '%s\n' "$out" | tail -n 12 | sed 's/^/      /'; fi
}

# 0. the fast card checks first (under 10 s), so a bad card shows before the slow ones run
tools/precommit-cards.sh --base "$base" || fail=1

# 1. mergeq add refuses a worktree with uncommitted tracked changes
dirty=$(git status --porcelain --untracked-files=no)
if [ -n "$dirty" ]; then bad "uncommitted tracked changes (commit first):"; printf '%s\n' "$dirty" | head -n 10 | sed 's/^/      /'; else ok "tree committed"; fi

# 2. conflicts with main. The queue resolves generated files, cards and the union-listed data itself; anything else fails it.
[ "$fetch" = 1 ] && { git fetch -q origin 2>/dev/null || echo "warn  git fetch origin failed; using the local $base"; }
if git rev-parse -q --verify "$base^{commit}" >/dev/null; then
	if mt=$(git merge-tree --write-tree --name-only --no-messages "$base" HEAD 2>/dev/null); then
		ok "merges cleanly onto $base"
	else
		hard=
		while IFS= read -r f; do
			[ -n "$f" ] || continue
			case $f in
			docs/BACKLOG.md|CHANGELOG.md|docs/INDEX.md|docs/OWNERS|docs/plan/STATUS.md|docs/knobs.md|docs/cards.md|docs/coverage/*|docs/research/*|\
			docs/plan/data/*.json|tools/provingground/golden/setup-*.tsv|tools/provingground/scenarios/*.json|data/stepgrounds/verdicts/*.json|\
			cmd/d2scenario/invariants.json|docs/probes/test-characters.md|backlog/tasks/*.md)
				echo "info  conflict in $f: the queue resolves this kind itself (a card or JSON key changed differently on both sides still fails)" ;;
			*) hard="$hard $f" ;;
			esac
		done < <(printf '%s\n' "$mt" | tail -n +2)
		if [ -n "$hard" ]; then bad "conflict with $base the queue cannot resolve:$hard (merge $base into your branch and fix it)"; else ok "conflicts only in files the queue resolves"; fi
	fi
else
	echo "warn  no $base: conflict check skipped"
fi

# 3. the preflight gates
step "leakcheck (changed files vs $base; the queue runs the full scan)" tools/leakcheck.sh -mode fail -base "$base"
step "hygiene (tools/ci/check.sh --hygiene-only)" tools/ci/check.sh --hygiene-only
# a bad card this branch does not touch is a WARN (as in the queue); one it changes fails
# Windows build gate (red main 2026-12-11): a NEW unix-only API or a test file that does not compile on Windows. The hygiene
# step above runs it too; this line names it when it is the one that fails.
if [ -n "$(git diff --name-only "$(git merge-base "$base" HEAD 2>/dev/null || echo HEAD)" HEAD 2>/dev/null | grep -E '\.go$')" ]; then
	step "windows-check (GOOS=windows go vet + test compile)" env WINCHECK_BASE="$base" tools/ci/windows-check.sh
fi
step "backlog check" env CHECK_BASE="$base" python3 -I tools/backlog/check.py
step "contracts check" python3 -I tools/contracts/check.py
changed=$(git diff --name-only "$(git merge-base "$base" HEAD 2>/dev/null || echo HEAD)" HEAD 2>/dev/null)
gofiles=$(printf '%s\n' "$changed" | grep -E '\.go$' | while read -r f; do [ -f "$f" ] && echo "$f"; done)
if [ -n "$gofiles" ]; then
	unf=$(gofmt -l $gofiles)
	if [ -n "$unf" ]; then bad "gofmt: $(echo $unf)"; else ok "gofmt"; fi
fi
if printf '%s\n' "$changed" | grep -qE '^(cmd/d2scenario/|internal/scenario/|internal/plandata/|internal/combat/classdata/|tools/provingground/)'; then
	step "setup golden (go run ./cmd/d2scenario setup-golden; regenerate with -write)" go run ./cmd/d2scenario setup-golden
fi
# The release dry run (packaging/release.sh --dry-run ci, which runs packaging/release_test.sh) is a CI-only step in
# tools/ci/scripts.sh; it turned main red on 2026-12-08 (docs/research/setup-failures-fable-review-2026-12-09.md, R23). Run it
# here when the diff touches what it checks. A cheap path filter, about a minute.
if printf '%s\n' "$changed" | grep -qE '^(CHANGELOG\.md|release/|packaging/|docs/releases/|tools/didle-release)'; then
	step "release dry run (packaging/release.sh --dry-run ci)" bash packaging/release.sh --dry-run ci
fi
# Shell tests of changed scripts (card shellcheckpf): the tests run `shellcheck -x` only when it is on PATH; CI has it, the head
# box may not, which hid findings until CI (main red 2026-12-15). Put an ensured shellcheck on PATH (system, else a pinned pip
# wheel in a cache venv, see tools/ci/shellcheck-ensure.sh); when none can be had say SKIPPED loudly. Fail-safe: the ensure step
# itself never fails preflight, only a changed script's own test does.
shtests=$(
	printf '%s\n' "$changed" | while IFS= read -r f; do
		[ -n "$f" ] && [ -f "$f" ] || continue
		case $f in
		*_test.sh) echo "$f" ;;
		*.sh) [ -f "${f%.sh}_test.sh" ] && echo "${f%.sh}_test.sh" ;;
		esac
	done | sort -u
)
run_shell_tests() {
	local t rc=0
	for t in $shtests; do
		PATH="$scbin:$PATH" timeout 300 bash "$t" </dev/null >"$shout" 2>&1 && continue
		rc=1; echo "FAIL  $t (see below)"; grep -E '^In |SC[0-9]{4}' "$shout" | head -n 6; tail -n 3 "$shout"
	done
	return $rc
}
if [ -z "$shtests" ]; then
	ok "shell tests of changed scripts: no changed shell scripts with tests"
else
	shout=$(mktemp 2>/dev/null || echo /dev/null) scbin=/nonexistent
	sc=$(bash tools/ci/shellcheck-ensure.sh 2>"$shout.err" </dev/null) || sc=
	skipline=$(grep -m1 '^SKIPPED' "$shout.err" 2>/dev/null)
	if [ -n "$sc" ] && [ -x "$sc" ]; then
		# only a `shellcheck` symlink goes on PATH, and only for the test commands: the venv's python/pip must not shadow ours
		scbin=$(mktemp -d 2>/dev/null) && ln -s "$sc" "$scbin/shellcheck"
	else
		echo "warn  ${skipline:-SKIPPED: shellcheck unavailable (shellcheck-ensure.sh printed no path)}: shell tests run WITHOUT shellcheck; CI will run it"
	fi
	step "shell tests of changed scripts (shellcheck via shellcheck-ensure): $(echo $shtests)" run_shell_tests
	rm -rf "$shout" "$shout.err" 2>/dev/null; [ "$scbin" = /nonexistent ] || rm -rf "$scbin"
fi
if [ "$fail" = 0 ]; then echo "preflight-local: clean"; else echo "preflight-local: FAILED (the merge queue would refuse this branch)"; fi
exit $fail
