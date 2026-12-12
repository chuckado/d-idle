# SPDX-License-Identifier: GPL-3.0-or-later
"""prnext: game.exe's spawn list of a level (DS1 special walls 30..33, entries inline from level +0x2c, count +0x1d8, 12-byte
{x, y, index} entries) after every room is brought up (FUN_0061b730, as drlg.tiles_dump does), for the seeds given.

    tools/emu/run-on-worker.sh pn_spawns.py LEVEL SEED [SEED ...]
"""
import sys

import drlg

e = drlg.boot()
lid = int(sys.argv[1])
for arg in sys.argv[2:]:
    seed = int(arg, 0)
    act = drlg.alloc_act(e, drlg.act_of(lid), seed, lid)
    lvl = drlg.find_level(e, act, lid)
    r = e.r32(lvl + 0x10)
    while r:
        e.call(0x61b730, ecx=r)
        r = e.r32(r + 0x24)
    n, lst = e.r32(lvl + 0x1d8), lvl + 0x2c
    ox, oy = e.s32(lvl + 0x1c), e.s32(lvl + 0x20)
    ents = [(e.s32(lst + 12 * i), e.s32(lst + 12 * i + 4), e.s32(lst + 12 * i + 8)) for i in range(n)]
    print(f"seed {seed} level {lid}: {n} spawn entries (level origin {ox},{oy})")
    for x, y, idx in ents:
        print(f"  index {idx} tile {x},{y}")
