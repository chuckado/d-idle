# SPDX-License-Identifier: GPL-3.0-or-later
"""prnext (card 52500): where game.exe lands a hero that takes an act-hop NPC's travel packet, from the real entry.

Entry: FUN_0054d750 with the 13-byte C->S 0x38 packet {0x38, kind, npc id, 0x28}; the busy gate FUN_0057eec0, FUN_0054bca0,
FUN_00579d60 (class branch), FUN_0054b830, FUN_0053aec0 and FUN_0061b060 (the spawn-index pick FUN_0066b2b0 -> the tile ->
FUN_0064e7b0's free subtile on the real collision of the real DRLG level) all run natively, on a level built by game.exe's own DRLG
(drlg.alloc_act) with every room brought up. The NPC class row is the real MonStats row (data tables loaded by drlg.boot).

NOT native (stubs, listed so a reviewer can attack them): FUN_00620bb0 / FUN_0061a1b0 (the player's room and level: the level is
Kurast Docks, 0x4b, so FUN_0054b830 takes the act-change arm); FUN_005531c0 (the player-data lookup: returns a block whose
+0x1ac byte is the destination's act, so FUN_0053aec0 takes its arm that calls FUN_0061b060 directly; the act-change arm
FUN_0053acc0 calls the same FUN_0061b060 with the same index, V read 0x53ad84..0x53ad87, and is not run); FUN_00554ea0 (the move of
the unit: recorded, its two coordinate arguments are FUN_0061b060's outputs); FUN_005467e0 (act bookkeeping), FUN_00660e00 /
FUN_00547f50 / FUN_00660ec0 (waypoint bit), FUN_00543520 (quest object) and the quest bit test FUN_0065c310 (a Warriv A1 case only).
The act struct handed to FUN_0053aec0 is a block whose +0x48 is the DRLG act (what FUN_0061b060 reads).

    tools/emu/run-on-worker.sh pn_meshif.py CLASS DESTLEVEL SEED [SEED ...]     # class 264 level 40 = Meshif A3 -> Lut Gholein
Prints per seed: `seed S class C: want-level L index I -> subtile X,Y (room R)`; the index is read from FUN_0061b060's own argument
by a passive unicorn code hook at the function's first instruction (reads the stack, changes nothing), the subtile from the
arguments of FUN_00554ea0.
"""
import struct
import sys

import drlg
import emu

PKT = 0x38


def main():
    cls, dest = int(sys.argv[1]), int(sys.argv[2])
    e = drlg.boot()
    game = e.alloc(0x2000)
    player, ppath = e.alloc(0x200), e.alloc(0x40)
    npc, npath, ndata, nlist = e.alloc(0x200), e.alloc(0x40), e.alloc(0x100), e.alloc(16)
    pcdata, packet = e.alloc(0x400), e.alloc(16)
    qobj, qbuf = e.alloc(16), e.alloc(0x60)
    fakeplayerdata = e.alloc(0x400)
    wrapper = e.alloc(0x100)
    e.mu.mem_write(qobj, struct.pack("<I", qbuf))
    e.w32(game + 0x1dc4, 0)
    e.w32(player, 0); e.w32(player + 0xc, 1); e.w32(player + 0x10, 1); e.w32(player + 0x2c, ppath)
    e.w32(npc, 1); e.w32(npc + 0xc, 900); e.w32(npc + 0x14, ndata); e.w32(npc + 4, cls)
    e.w32(ndata + 0x30, nlist); e.w32(npc + 0x2c, npath)
    e.w32(e.r32(0x6e10e0 + 4) + game + (900 & 0x7f) * 4, npc)
    for d in range(3):
        e.w32(pcdata + 0x10 + 4 * d, qobj)
    e.mu.mem_write(qbuf, b"\xff" * 0x60)             # every quest word full: the Warriv/Meshif gates are open
    e.mu.mem_write(ppath + 2, struct.pack("<H", 100)); e.mu.mem_write(ppath + 6, struct.pack("<H", 100))
    e.mu.mem_write(npath + 2, struct.pack("<H", 100)); e.mu.mem_write(npath + 6, struct.pack("<H", 100))
    out = []
    e.hook(0x6221a0, lambda _e: pcdata, 1)
    e.hook(0x620bb0, lambda _e: 0x1000, 1)                      # the player's room (stub)
    e.hook(0x61a1b0, lambda _e: 0x4b, 1)                        # the player's level: Kurast Docks (stub)
    e.hook(0x5531c0, lambda _e: fakeplayerdata, 1)              # player data lookup (stub; +0x1ac = destination act, set per run)
    e.hook(0x5467e0, lambda _e: 0, 3)
    e.hook(0x660e00, lambda _e: _e.w32(_e.arg(1), 7) or 1, 2)
    e.hook(0x547f50, lambda _e: 0x4444, 0)
    e.hook(0x660ec0, lambda _e: 0, 2)
    e.hook(0x554ea0, lambda _e: out.append(("move", _e.arg(0), _e.arg(1), _e.arg(2))) or 1, 5)
    e.hook(0x537340, lambda _e: 0, 2)                            # never reached (act arm not taken)
    from unicorn import UC_HOOK_CODE
    from unicorn.x86_const import UC_X86_REG_ESP

    def entry(name, nargs):
        def cb(mu, addr, size, user):
            sp = mu.reg_read(UC_X86_REG_ESP)
            out.append((name, *(e.r32(sp + 4 + 4 * i) for i in range(nargs))))
        e.mu.hook_add(UC_HOOK_CODE, cb, begin=addr_of[name], end=addr_of[name])
    addr_of = {"54b830(level,index)": 0x54b830, "53aec0(level,index)": 0x53aec0, "61b060(act,level,index)": 0x61b060}
    entry("54b830(level,index)", 2); entry("53aec0(level,index)", 2); entry("61b060(act,level,index)", 3)
    for arg in sys.argv[3:]:
        seed = int(arg, 0)
        act = drlg.alloc_act(e, drlg.act_of(dest), seed, dest)
        lvl = drlg.find_level(e, act, dest)
        r = e.r32(lvl + 0x10)
        while r:
            e.call(0x61b730, ecx=r)
            r = e.r32(r + 0x24)
        actno = e.call(0x6427f0, dest) & 0xff
        e.mu.mem_write(fakeplayerdata + 0x1ac, bytes([actno]))
        e.w32(wrapper + 0x48, act)
        e.w32(game + 0xbc + 4 * actno, wrapper)
        e.mu.mem_write(game + 0x6d, bytes([0]))
        e.mu.mem_write(packet, bytes([PKT]) + struct.pack("<III", 0, 900, 0x28))
        out.clear()
        e.call(0x54d750, packet, 13, ecx=game, edx=player)
        ox, oy = e.s32(lvl + 0x1c), e.s32(lvl + 0x20)
        print(f"seed {seed} class {cls} act {actno}: level origin {ox},{oy}; calls {out}")
        mv = [c for c in out if c[0] == "move"]
        if len(mv) == 1:
            print(f"expect {cls} {seed} {mv[0][2] - 5 * ox} {mv[0][3] - 5 * oy}")


main()
