#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""pn3_expect.py OUT.txt: turn pn3_council.py's output into the expect file the d2d test reads.
Line: K S LEVEL OPEN then for each of the three leaders' deaths CODE:COPIES:FLAIL_DONE_CUBE_DONE (CODE '-' none), e.g.
needs flail 83 1 qf1:1:10 box:1:11 -:0:11     (S '-' and LEVEL 0 when there is no second player)."""
import re
import sys

for line in open(sys.argv[1]):
    m = re.match(r"K=(\S+) S=(\S+?)@(\S+) open(\d) \| (.*) \| state", line)
    if not m:
        continue
    k, s, lv, op, rest = m.groups()
    deaths = rest.split(" ; ")[:3]
    cells = []
    for d in deaths:
        c = re.match(r"(\S+) x(\d+) \((\d)(\d) left \d+\)", d)
        cells.append(f"{c.group(1)}:{c.group(2)}:{c.group(3)}{c.group(4)}")
    print(k, s, 0 if s == "-" else lv, op, *cells)
