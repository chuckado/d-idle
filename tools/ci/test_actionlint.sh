#!/usr/bin/env bash
# Offline test for tools/ci/actionlint.sh: the job-level `runner` context bug must be found, the fixed file must not.
# Skips (exit 0) when no actionlint is available.
set -u
cd "$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
bin="${ACTIONLINT:-$(command -v actionlint || true)}"
if [ -z "$bin" ] || [ ! -x "$bin" ]; then
  echo "SKIP: test_actionlint.sh: no actionlint (set ACTIONLINT or put it on PATH)"
  exit 0
fi
export ACTIONLINT="$bin"
d="$(mktemp -d)"; trap 'rm -rf "$d"' EXIT
cat >"$d/bad.yml" <<'Y'
name: bad
on: push
jobs:
  j:
    runs-on: ubuntu-latest
    env:
      X: ${{ runner.temp }}
    steps:
      - run: echo "$X"
Y
cat >"$d/good.yml" <<'Y'
name: good
on: push
jobs:
  j:
    runs-on: ubuntu-latest
    steps:
      - run: echo "$X"
        env:
          X: ${{ runner.temp }}
Y
rc=0
out="$(ACTIONLINT_STRICT=1 bash tools/ci/actionlint.sh "$d/bad.yml")" && { echo "FAIL: bad fixture passed strict"; rc=1; }
echo "$out" | grep -q "WARN: actionlint:.*runner" || { echo "FAIL: bad fixture: no runner finding: $out"; rc=1; }
bash tools/ci/actionlint.sh "$d/bad.yml" >/dev/null || { echo "FAIL: non-strict mode must exit 0"; rc=1; }
out="$(ACTIONLINT_STRICT=1 bash tools/ci/actionlint.sh "$d/good.yml")" || { echo "FAIL: good fixture flagged: $out"; rc=1; }
[ $rc = 0 ] && echo "ok: test_actionlint.sh"
exit $rc
