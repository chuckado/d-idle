#!/usr/bin/env bash
# The 1 MB file rule in tools/ci/check.sh has no exemption: a 1.1 MB docs/BACKLOG.md fails like any other file.
# Runs the real check.sh --hygiene-only in a scratch git repo that holds a copy of it and 1.1 MB files.
src=$(git -C "$(dirname "$0")" rev-parse --show-toplevel) || exit 1
grep -q 'size_exempt' "$src/tools/ci/check.sh" && { echo "FAIL: check.sh still mentions size_exempt"; exit 1; }
d=$(mktemp -d) || exit 1
trap 'rm -rf "$d"' EXIT
mkdir -p "$d/tools/ci" "$d/docs" "$d/sub/docs"
cp "$src/tools/ci/check.sh" "$d/tools/ci/check.sh"
git -C "$d" init -q || exit 1
run() { # file: run the rule with only that file at 1.1 MB, print the output
  rm -f "$d/docs/BACKLOG.md" "$d/docs/other.md" "$d/sub/docs/BACKLOG.md"
  head -c 1153434 /dev/zero > "$d/$1"
  bash "$d/tools/ci/check.sh" --hygiene-only 2>&1
}
for f in docs/BACKLOG.md docs/other.md sub/docs/BACKLOG.md; do
  run "$f" | grep -qF "file over 1 MB outside testdata: $f" || { echo "FAIL: 1.1 MB $f is not flagged"; exit 1; }
done
echo "ok: checksize"
