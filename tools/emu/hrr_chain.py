# SPDX-License-Identifier: GPL-3.0-or-later
"""hirereader2 (card 56500): the hire list from game.exe's server send to the client's memory, then the window row.

    hrr_chain.py N SEED [CLVL]   (CLVL 0 or none: cycles 8 14 20 30 45 60 85)

Runs game.exe's OWN code, nothing set by hand but the inputs (the game seed, the seller class, the character level):
  1. SERVER: FUN_00576770 (SendMercForHireList) for seller class 0x96 / 0xc6 / 0xfc / 0x203. It rolls the list with
     FUN_00576070 when the NPC record's +0x21 is clear, sends state command 0x4f, then one packet 0x4e per offered,
     unhired entry. The packet sends (FUN_0053b320, FUN_0053d7b0) are hooked to RECORD the bytes; the game, client and
     NPC lookups (FUN_005387c0, FUN_00535f10) are hooked to hand back the test's records.
  2. CLIENT: the recorded bytes go through the client's own packet handlers (table 0x711878, 12-byte rows: 0x4e ->
     FUN_0045e3d0 -> FUN_004b3240, 0x4f -> FUN_0045e3c0 -> FUN_004b3290). The list then lives at 0x7c0c85, 16 bytes
     an entry: u16 name id (+0), u32 seed (+4), u32 in-use (+8).
  3. WINDOW: for each in-use entry the sequence FUN_004b5c60 runs at 0x4b5e6a..0x4b5ea7: FUN_00663750(name) gives the
     act word, FUN_0044dcd0 the difficulty byte, then FUN_006637f0(seed, act, diff, out) on the local player (its
     stat 12, FUN_00625480, hooked to CLVL). One line per entry, as the window prints the row's numbers.
Output, one line per case: `case seller names: entry ... ; rows ...` (see main). Hooked only for state, V read of each:
FUN_00625480 (stat get), FUN_00463dd0 (local player), FUN_0044dcc0 (client game type), FUN_0044dcd0 (difficulty).
"""
import struct
import sys

import drlg
from unicorn.x86_const import UC_X86_REG_ESP

SELLERS = (0x96, 0xc6, 0xfc, 0x203)


def main():
    n, seed0 = int(sys.argv[1]), int(sys.argv[2])
    fixed = int(sys.argv[3]) if len(sys.argv) > 3 else 0
    clvls = (8, 14, 20, 30, 45, 60, 85)
    e = drlg.boot()
    sent = []
    cl = [fixed or clvls[0]]
    game = e.alloc(0x2000)
    ptr = e.alloc(0x20)
    e.w32(game + 0x1d24, ptr)
    e.w32(game + 0x70, 1)          # expansion game: FUN_00576770 passes [game+0x70] to FUN_006564d0 (V read 0x5767f0)
    rec = e.alloc(0x40)
    client = e.alloc(0x100)
    player = e.alloc(0x40)
    diff = [0]
    e.hook(0x53b320, lambda m: sent.append(b"\x4f") or 0, 0)                 # state command in EDX (0x4f): recorded
    e.hook(0x5387c0, lambda m: game, 0)
    e.hook(0x535f10, lambda m: rec, 1)
    e.hook(0x53d7b0, lambda m: sent.append(bytes(e.read(e.mu.reg_read(__import__("unicorn.x86_const", fromlist=["x"]).UC_X86_REG_EDX), 7))) or 0, 0)
    e.hook(0x625480, lambda m: cl[0], 3)
    e.hook(0x463dd0, lambda m: player, 0)
    e.hook(0x44dcc0, lambda m: 1, 0)
    e.hook(0x44dcd0, lambda m: diff[0], 0)
    out = e.alloc(0x40)
    for k in range(n):
        seller = SELLERS[k % 4]
        diff[0] = (k // 4) % 3
        cl[0] = fixed or clvls[(k // 12) % len(clvls)]
        gseed = (seed0 * 0x9e3779b1 + k * 0x85ebca6b) & 0xffffffff
        e.w32(ptr + 8, gseed)
        e.w32(ptr + 12, 666)
        e.mu.mem_write(rec, bytes(0x40))                 # +0x21 clear: the first send rolls the list (FUN_00576070)
        e.mu.mem_write(0x7c0c85, bytes(0xa0))            # a client with no list yet
        npc = e.alloc(0x40)
        e.w32(npc + 4, seller)
        sent.clear()
        e.call(0x576770, npc, 0, ecx=game, edx=client)
        # CLIENT: replay the recorded bytes through the real handlers
        for pkt in sent:
            buf = e.put(pkt)
            if pkt[0] == 0x4f:
                e.call(0x45e3c0)
            else:
                e.call(0x45e3d0, ecx=buf)
        ents = []
        for i in range(10):
            a = 0x7c0c85 + 16 * i
            if e.r32(a + 8):
                ents.append((e.r16(a), e.r32(a + 4)))
        rows = []
        for name, seed in ents:
            act = e.call(0x663750, name, ecx=1, edx=0)
            e.mu.mem_write(out, bytes(0x40))
            ok = e.call(0x6637f0, seed, act, diff[0], out, ecx=1, edx=0)
            f = [e.s32(out + 4 * j) for j in range(10)] if ok else None
            rows.append((name, seed, act, f))
        print(f"case {k} seller {seller:#x} diff {diff[0]} clvl {cl[0]} gseed {gseed:08x} packets {len(sent)}:" +
              "".join(f" [{nm} {sd:08x} act{ac} {' '.join(map(str, f)) if f else 'none'}]" for nm, sd, ac, f in rows))


if __name__ == "__main__":
    main()
