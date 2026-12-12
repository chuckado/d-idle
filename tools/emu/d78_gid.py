# SPDX-License-Identifier: GPL-3.0-or-later
"""NOTE 2026-12-10: `kill` binds record 0x11 by hand to every unit (rig.mon -> monster_unit); it models FUN_005b9980 only, not
"a monster dies" (game.exe binds 0x11 only to class 407 via FUN_005b1cf0). See docs/research/decomp78-correction-2026-12-10.md.

decomp78: the Gidbinn (Blade of the Old Religion) guardian pack, game.exe's real code under the emulator on the d74 rig
(real 1.14d tables booted). Never runs a game.

    D62_EMU=$EMU $PY d78_gid.py --exe $GAMEEXE kill | timer | minions | bossflag

  kill      the monster-died event FUN_00543a30 (the real entry, so the dispatcher prelude and the per-unit record list walk
            FUN_005439a0 run) -> record 0x11's death slot FUN_005b9980: which dying units drop `g33 ` (record open and pack made
            varied; unit class, flags word +0x16 and the unit id varied, the killer a player)
  timer     the altar's 7-tick callback FUN_005b9a30 (the real entry): data +0x18 (altar exists), +3 (used), +2 (pack made),
            a player in the altar room or not; FUN_005b9930 is native and FUN_005a43e0 (the unique maker) is a recorded stub
  minions   FUN_005a0c00 (the minion maker FUN_005a2120 calls with min 3, max 6) on a leader of class 407: how many members,
            of which class (placement and unit set-up stubbed), over many seeds
  bossflag  FUN_0063e9f0 (MonStats +0xc & the mask at 0x6ce280, the second arm of FUN_005b9980's test) for every class

Hooked (infrastructure, not the claim): the d62/d74 hooks (bit test/set, unit lookups, room and level of a unit, mode set, event
add, the drop 0x559a30, the party walk, the unit event 0x553380), plus here 0x5A0180 and 0x63E9F0 restored to the real code
for kill; 0x619DA0 / 0x619790 (room at a spot, near-room list) and 0x5A43E0 (recorded) for timer; 0x5B23C0 / 0x5A0930 /
0x451F50 / 0x58F030 / 0x58F100 / 0x5DD330 for minions.
"""
import argparse
import itertools
import struct
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import d74_orb as d74  # noqa: E402  (imports d62, emu, skill_tips and chdirs into the emulator checkout)
import d62_mephisto_death as d62  # noqa: E402
import emu  # noqa: E402
import skill_tips  # noqa: E402
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX  # noqa: E402

DEATH = 0x543A30
SLOT_KILL, TIMER, MAKE_PACK, MAKE_UNIQUE = 0x5B9980, 0x5B9A30, 0x5B9930, 0x5A43E0
FLAYER = 78
GUARD = 407            # fetish11, MonStats hcIdx 407 (D, monstats.txt)
FETISH3 = None         # resolved from the table in minions()


class Rig(d74.Rig):
    def __init__(self, exe, real=()):
        orig = {}
        boot = skill_tips.boot

        def wrapped():
            e = boot()
            for a in real:
                orig[a] = e.read(a, 5)
            return e
        skill_tips.boot = wrapped
        try:
            super().__init__(exe)
        finally:
            skill_tips.boot = boot
        for a, b in orig.items():
            self.e.mu.mem_write(a, b)
            self.e.mu.ctl_remove_cache(a, a + 5)

    def rec11(self, open_=1, made=1, used=1, altar=1, leader=0x4242):
        e = self.e
        r = e.alloc(0x100)
        d = e.alloc(0x80)
        e.w32(r, 0x11)
        e.w32(r + 4, self.game)
        e.mu.mem_write(r + 9, bytes([open_]))
        e.mu.mem_write(r + 0xA, bytes([1]))
        e.w32(r + 0x18, d)
        e.mu.mem_write(d + 2, bytes([made]))
        e.mu.mem_write(d + 3, bytes([used]))
        e.mu.mem_write(d + 0x18, bytes([altar]))
        e.w32(d + 8, 0x1234)
        e.w32(d + 0xC, 0x5678)
        e.w32(d + 0x24, leader)
        e.w32(r + 0xC0, SLOT_KILL)
        ql = e.r32(self.game + 0x10F4)
        e.w32(ql, r)
        e.w32(ql + 8, 1)
        return r, d

    def mon(self, cls, flags, rec, uid):
        e = self.e
        m = self.monster_unit(cls, rec, uid)
        md = e.alloc(0x80)
        e.mu.mem_write(md + 0x16, struct.pack("<H", flags))
        e.mu.mem_write(md + 0x26, struct.pack("<H", 0xFFFF))
        e.w32(m + 0x14, md)
        return m


def kill(exe):
    print("# kill: FUN_00543a30 -> FUN_005b9980 ; dying unit (class, flags word +0x16, id) | record open made | drop code, drop calls, found byte, slot cleared")
    rig = Rig(exe, real=(0x5A0180, 0x63E9F0))
    e = rig.e
    boss_cls = 156            # Andariel (MonStats boss row), see bossflag
    units = [("leader_unique", GUARD, 0x02, True), ("leader_noflag", GUARD, 0x00, True), ("minion", 0, 0x10, False),
             ("champion", 141, 0x04, False), ("flag8", 141, 0x08, False), ("plain", 141, 0x00, False),
             ("boss_class_noflag", boss_cls, 0x00, False), ("unique_elsewhere", 141, 0x02, False),
             ("champion_minion", 141, 0x14, False), ("ghostly_only", 141, 0x40, False)]
    mism = 0
    for (name, cls, flags, is_leader), open_, made in itertools.product(units, (1, 0), (1, 0)):
        rig.reset()
        k = d74.player_with(rig, level=FLAYER)
        rig.link_players([k])
        r, d = rig.rec11(open_=open_, made=made, leader=0x4242)
        m = rig.mon(cls, flags, r, 0x4242 if is_leader else 0x4243)
        e.call(DEATH, k, ecx=rig.game, edx=m, limit=600000)
        drops = [x for x in rig.log if x[0] == "drop"]
        code = e.read(m + 0xB8, 4).decode("latin1") if e.r32(m + 0xB8) else ""
        found = e.read(d, 1)[0]
        slot = e.r32(r + 0xC0)
        print(f"{name} cls{cls} flags{flags:#04x} id{'=' if is_leader else '!='}leader | open{open_} made{made} | code '{code}' drops {len(drops)} found {found} slot {'cleared' if slot == 0 else 'kept'} | bits set {sorted((w, b) for (_, w, b) in rig.bits)}")
    return mism


def timer(exe):
    print("# timer: FUN_005b9a30 ; case | pack calls (class, room), made byte, leader id stored, slot, data +5 after")
    rig = Rig(exe)
    e = rig.e
    calls = []
    room = e.alloc(0x100)
    state = {"players": True, "first_monster": False}

    def at_spot(c):          # FUN_00619da0(level, x, y): the room at the altar's spot
        return room
    def near(c):             # FUN_00619790(room, &array, &count)
        arr = e.alloc(8)
        e.w32(arr, room)
        e.w32(c.arg(1), arr)
        e.w32(c.arg(2), 1)
        return 0
    e.hook(0x619DA0, at_spot, 3)
    e.hook(0x619790, near, 3)

    def maker(c):
        u = e.alloc(0x40)
        e.w32(u, 1)
        e.w32(u + 0xC, 0x4242)
        calls.append((c.mu.reg_read(UC_X86_REG_EDX), c.arg(1), c.arg(1)))
        return u
    e.hook(MAKE_UNIQUE, maker, 6)
    for altar, used, made, players, first in itertools.product((1, 0), (1, 0), (0, 1), ("player", "none", "monster_then_player", "monster_only"), (0,)):
        rig.reset()
        calls.clear()
        r, d = rig.rec11(open_=1, made=made, used=used, altar=altar, leader=0)
        e.mu.mem_write(d + 5, bytes([1]))
        e.mu.mem_write(r + 0xC0, struct.pack("<I", 0))
        # room's unit list at +0x74: nodes linked by +0xE8; type word at +0
        ulist = []
        if players.startswith("monster"):
            ulist.append(rig.mon(GUARD, 0, r, 0x7001))
        if players in ("player", "monster_then_player"):
            ulist.append(d74.player_with(rig, level=FLAYER))
        for a, b in zip(ulist, ulist[1:]):
            e.w32(a + 0xE8, b)
        e.w32(room + 0x74, ulist[0] if ulist else 0)
        lvl = e.alloc(0x40)
        e.w32(rig.game + 0xC4, lvl)
        e.call(TIMER, ecx=rig.game, edx=r, limit=600000)
        print(f"altar{altar} used{used} made{made} units={players} | maker calls {len(calls)} {[(x[2]) for x in calls]} | made {e.read(d+2,1)[0]} leader {e.r32(d+0x24):#x} slot {e.r32(r+0xC0):#x} timer_flag {e.read(d+5,1)[0]}")


def minions(exe):
    print("# minions: FUN_005a0c00(0, 3, 6) on a class 407 leader; per seed: members made, class")
    rig = Rig(exe)
    e = rig.e
    made = []
    def place(c):
        made.append(c.arg(0))     # the class pushed first (esi)
        u = e.alloc(0x40)
        e.w32(u, 1)
        e.w32(u + 0x14, e.alloc(0x40))
        return u
    # FUN_005b23c0 takes the class in the first stack word after the return address (push esi; ...): record all of them
    e.hook(0x5B23C0, lambda c: place(c), 4)
    for a, n in ((0x5A0930, 1), (0x58F030, 1), (0x58F100, 1), (0x5DD330, 0), (0x451F50, 3)):
        e.hook(a, lambda c: 0, n)
    hist = {}
    classes = set()
    for seed in range(1, 401):
        made.clear()
        leader = e.alloc(0x200)
        e.w32(leader, 1)
        e.w32(leader + 4, GUARD)
        md = e.alloc(0x80)
        e.mu.mem_write(md + 0x16, struct.pack("<H", 2))
        e.w32(leader + 0x14, md)
        e.w32(leader + 0x20, seed * 2654435761 & 0xFFFFFFFF)
        e.w32(leader + 0x24, 666)
        e.call(0x5A0C00, 0, 3, 6, regs={"ebx": rig.game, "edi": leader}, limit=2000000)
        hist[len(made)] = hist.get(len(made), 0) + 1
        classes.update(made)
    print("members histogram", dict(sorted(hist.items())), "classes passed", sorted(classes))


def bossflag(exe):
    print("# bossflag: FUN_0063e9f0(0, unit of class c) over every MonStats row; mask word at 0x6ce280")
    rig = Rig(exe, real=(0x63E9F0,))
    e = rig.e
    print("mask", hex(e.r32(0x6CE280) & 0xFF))
    n = e.r32(0x744304 + 0)  # unused
    rows = e.r32(e.r32(0x744304) + 0xA80)
    out = []
    for c in range(rows):
        u = e.alloc(0x40)
        e.w32(u, 1)
        e.w32(u + 4, c)
        if e.call(0x63E9F0, 0, u, limit=100000) & 0xFF:
            out.append(c)
    print("rows", rows, "boss classes", out)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--exe", required=True)
    ap.add_argument("mode", choices=["kill", "timer", "minions", "bossflag"])
    a = ap.parse_args()
    {"kill": kill, "timer": timer, "minions": minions, "bossflag": bossflag}[a.mode](a.exe)


if __name__ == "__main__":
    main()
