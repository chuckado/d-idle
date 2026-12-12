# SPDX-License-Identifier: GPL-3.0-or-later
"""game.exe's vendor restock rule (FUN_00537230) as the oracle (decompnext2).

    python dp2_restock.py

Runs the real FUN_00537230(game, act, alone) at its entry over a synthetic NPC table
(game+0x1d24, 0x44-byte entries) for every combination of the fields it reads
(+0x1c, +0x20, +0x22, +0x23, +0x27, +0x28, the NPC unit's presence, class and list)
and prints one line per case: the actions it took (reset now / free only / flag) and
the entry bytes after. Hooked: the unit lookup FUN_00552f60 (returns the case's unit),
the three stock functions (FUN_00536d10, FUN_00536580, FUN_0063abd0: recorded only),
GetTickCount (returns the case's clock). Everything else is game.exe's own code.
Run from tools/emu with the MPQ folder env of docs/emu-image.md.
"""
import itertools
import struct
import sys

import drlg

ENTRY = 0x44
ACT = 1


def main():
    e = drlg.boot()
    now = [0]
    for a, (name, fn) in list(e.slots.items()):
        if name == "GetTickCount":
            e.slots[a] = (name, lambda _e: (now[0], 0))
    ev, unit = [], [0]
    e.hook(0x552f60, lambda _e: unit[0], 1)                       # unit lookup: the case's unit
    e.hook(0x536d10, lambda _e: ev.append("reset") or 0, 1)       # reset now (free, +0x20=0, new seed)
    e.hook(0x536580, lambda _e: ev.append("free") or 0, 1)        # free the stock only
    e.hook(0x63abd0, lambda _e: ev.append("seed") or 7, 2)
    g, tab, ents, u, pd, lst, node = (e.alloc(n) for n in (0x2000, 0x20, ENTRY, 0x40, 0x40, 0x10, 0x10))
    e.w32(g + 0x1d24, tab); e.w32(tab, 1); e.w32(tab + 4, ents)
    out = []
    grid = itertools.product((0, 1), (0, 1), (ACT, ACT + 1), (0, 1), (0, 1), (-1, 0, 1, 2, 3), (1, 0), (0, 1))
    for c1, s20, act, v23, f27, un, alone, late in grid:
        # un: -1 no unit, 0 unit of another class, 1 unit idle, 2 unit busy (a live node), 3 unit with a dead node
        e.mu.mem_write(ents, bytes(ENTRY))
        e.w32(ents, 0x94); e.w32(ents + 0x1c, c1); e.mu.mem_write(ents + 0x20, bytes([s20, 0, act, v23, 0, 0, 0, f27]))
        e.w32(ents + 0x28, 1000); e.w32(ents + 0x40, 0x55)
        now[0] = 1000 + 0x3a980 + (1 if late else 0) if late else 1000 + 0x3a980   # late: one ms past the 4 minutes
        e.mu.mem_write(u, bytes(0x40)); e.mu.mem_write(node, bytes(0x10)); e.w32(lst, node if un in (2, 3) else 0)
        e.w32(u, 1); e.w32(u + 4, 0x94 if un != 0 else 0x95); e.w32(u + 0x14, pd); e.w32(pd + 0x30, lst)
        if un == 2: e.w32(node, 1)
        unit[0] = u if un >= 0 else 0
        ev.clear()
        e.call(0x537230, g, ACT, alone)
        b = bytes(e.mu.mem_read(ents + 0x20, 8)); st = e.r32(ents + 0x28)
        out.append(f"c1={c1} s20={s20} act={'=' if act == ACT else '!'} v23={v23} f27={f27} unit={un} alone={alone} late={late}: "
                   f"{'+'.join(ev) or 'none'} | +20={b[0]} +27={b[7]} stamp={'now' if st == now[0] else st}")
    print("\n".join(out))


if __name__ == "__main__":
    main()
