#!/bin/bash
# Fails when a lanes/<lane>/CLAUDE.md has more than 80 lines (lanes/README.md).
cd "$(dirname "$0")/.." || exit 2
rc=0
for f in lanes/*/CLAUDE.md; do
	[ -f "$f" ] || continue
	n=$(wc -l <"$f")
	if [ "$n" -gt 80 ]; then echo "check-size: $f has $n lines (max 80)" >&2; rc=1; fi
done
exit $rc
