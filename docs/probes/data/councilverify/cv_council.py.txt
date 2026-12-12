# SPDX-License-Identifier: GPL-3.0-or-later
"""councilverify: independent re-run of the Council rounds oracle with fewer inputs set by hand.
Differences from pn3_council.py:
  * the quest records come from the game's own factory FUN_00545d80 (all records of the quest table, kind id and the
    open byte +9 written by the game; no hand write);
  * the carry test FUN_00558110 runs natively (unhooked) over a real inventory: header 0x1020304, cursor +0x20, the item
    list +0xc linked through item data +0x64, items of the real item classes (FUN_006335f0);
  * the drop FUN_00559a30 is still a recorded call; mode 'noland' answers 0 ("did not land") to show the game's own
    no-landed branch.
Optional third player (P3) for a three-player family.  Usage: cv_council.py --exe EXE [--mode all|noland|closed]"""
import argparse, itertools, os, sys
from pathlib import Path
sys.path.insert(0, os.environ.get("PN3_TOOLS", "tools/emu"))   # the directory with d74_orb.py, d62_mephisto_death.py (agent/prnext3)
import d74_orb as d74  # noqa
import d62_mephisto_death as d62  # noqa
import pefile  # noqa
from unicorn.x86_const import UC_X86_REG_EDX  # noqa

JOIN = os.environ.get("CV_JOIN") == "1"
FACTORY, MADE, ATTACH, CARRY = 0x545D80, 0x5BB550, 0x5436B0, 0x558110
TRAV, A3TOWN, A2TOWN = 83, 75, 40
STATES = {
    "needs": dict(held=()), "flail": dict(held=("qf1",)), "will": dict(held=("qf2",)),
    "khalim": dict(held=(), khalim=True), "box": dict(held=("box",)), "flail+box": dict(held=("qf1", "box")),
    "needs>box": dict(held=(), later=("box",)),
    "cursor-flail": dict(held=(), cursor="qf1"),          # extra: the Flail in hand (FUN_00558110's cursor branch)
}


class Rig(d74.Rig):
    def __init__(self, exe):
        super().__init__(exe)
        e = self.e
        pe = pefile.PE(exe)
        orig = pe.get_memory_mapped_image()[CARRY - pe.OPTIONAL_HEADER.ImageBase:][:5]
        e.mu.mem_write(CARRY, orig)                       # undo the rig's hook: the real carry test runs
        e.mu.ctl_remove_cache(CARRY, CARRY + 5)
        e.hook(0x40B430, lambda c: e.alloc(max(c.mu.reg_read(UC_X86_REG_EDX), 0x10)), 3)
        e.hook(0x681EF0, lambda c: (e.mu.mem_write(c.arg(0), bytes([c.arg(1) & 0xFF]) * c.arg(2)), c.arg(0))[1], 0)
        e.hook(0x544300, lambda c: self.rec("send", c.mu.reg_read(UC_X86_REG_EDX)), 3)
        e.hook(0x544760, lambda c: 0, 1)
        e.hook(0x559A30, self.drop, 5)
        e.hook(0x5531C0, lambda c: self.rec("client", c.arg(0)) or (c.arg(0) | 0x100000), 1)   # ret 4 in game.exe (the d62 rig pops 2)
        e.hook(0x53D670, lambda c: self.rec("flagpkt"), 4)
        for a in (0x53B280,):                             # client packet send (network), infrastructure: recorded
            e.hook(a, lambda c, a=a: self.rec("pkt", a), 2)
        if os.environ.get("CV_SU") == "1":                 # the real superunique test FUN_005a0180 (the d62 rig answers 0)
            img = pe.get_memory_mapped_image()
            a = 0x5A0180 - pe.OPTIONAL_HEADER.ImageBase
            e.mu.mem_write(0x5A0180, img[a:a + 5])
            e.mu.ctl_remove_cache(0x5A0180, 0x5A0185)
        self.land = 1
        self.inv = {}

    def drop(self, c):
        self.log.append(("drop", c.mu.reg_read(UC_X86_REG_EDX), c.arg(0)))
        return self.land

    def give_inventory(self, p, codes, cursor=None):
        e = self.e
        inv = e.alloc(0x40)
        e.w32(inv, 0x1020304)
        prev = 0
        for code in codes:
            it = self.item(code)
            idata = e.alloc(0x80)
            e.w32(it + 0x14, idata)
            if prev:
                e.w32(e.r32(prev + 0x14) + 0x64, it)
            else:
                e.w32(inv + 0xC, it)
            prev = it
        self.inv[p] = (inv, prev)
        if cursor:
            cu = self.item(cursor)
            e.w32(cu + 0x14, e.alloc(0x80))
            e.w32(inv + 0x20, cu)
        e.w32(p + 0x60, inv)

    def add_item(self, p, code):
        e = self.e
        inv, last = self.inv[p]
        it = self.item(code)
        e.w32(it + 0x14, e.alloc(0x80))
        if last:
            e.w32(e.r32(last + 0x14) + 0x64, it)
        else:
            e.w32(inv + 0xC, it)
        self.inv[p] = (inv, it)


def build(rig, pid, level, state):
    spec = STATES[state]
    flags = {0: [(d74.Q_ACT3, 0)]} if spec.get("khalim") else {}
    p = d74.player_with(rig, flags=flags, level=level, pid=pid)
    rig.give_inventory(p, spec["held"], spec.get("cursor"))
    return p


def records(rig):
    e = rig.e
    e.call(FACTORY, ecx=rig.game, limit=20000000)
    head = e.r32(e.r32(rig.game + 0x10F4))
    r = head
    found = {}
    while r:
        found[e.r32(r)] = r
        r = e.r32(r + 0xF4)
    return found


def run(rig, people_spec, close=False):
    rig.reset()
    e = rig.e
    people = [build(rig, i + 1, lv, st) for i, (st, lv) in enumerate(people_spec)]
    rig.link_players(people)
    recs = records(rig)
    rec = recs[0x13]
    if JOIN:
        e.call(0x546270, 1, ecx=rig.game, edx=people[0], limit=20000000)   # the first player's join (0x532673 pushes 1)
    else:
        e.w32(e.r32(rig.game + 0x10F4) + 8, 1)          # the 'first join done' flag (set at 0x5462c0); input
    open_byte = e.read(rec + 9, 1)[0]
    if close:                                            # the game's own closer FUN_00544410 (eax game, ecx kind), as the join path 0x54631e calls it
        e.call(0x544410, ecx=0x13, regs={"eax": rig.game}, limit=100000)
    d = e.r32(rec + 0x18)
    leaders = [rig.monster_unit(c) for c in (345, 346, 345)]
    for m, su in zip(leaders, (26, 27, 29)):             # monster data: flag 2 = superunique (+0x16), its id (+0x26)
        md = e.alloc(0x100)
        e.mu.mem_write(md + 0x16, (2).to_bytes(2, "little"))
        e.mu.mem_write(md + 0x26, su.to_bytes(2, "little"))
        e.w32(m + 0x14, md)
    for m in leaders:
        e.call(ATTACH, 0x13, ecx=rig.game, edx=m, limit=600000)
        e.call(MADE, ecx=rig.game, edx=m, limit=600000)
    out = []
    for i, m in enumerate(leaders):
        if i == 1:
            for p, (st, _lv) in zip(people, people_spec):
                for code in STATES[st].get("later", ()):
                    rig.add_item(p, code)
        n0 = len(rig.log)
        e.call(d62.DEATH, people[0], ecx=rig.game, edx=m, limit=2000000)
        drops = [x for x in rig.log[n0:] if x[0] == "drop"]
        code = e.read(m + 0xB8, 4).decode("latin1").strip() if drops else "-"
        out.append(f"{code}:{len(drops)}:{e.read(d + 0xD, 1)[0]}{e.read(d + 0xE, 1)[0]}")
    out.append(f"a{e.read(rec + 0xA, 1)[0]}")
    return open_byte, e.read(rec + 9, 1)[0], e.r32(rec), out


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--exe", required=True)
    ap.add_argument("--mode", default="all", choices=["all", "noland", "closed", "three"])
    a = ap.parse_args()
    rig = Rig(a.exe)
    base = [s for s in STATES if s != "cursor-flail"]
    if a.mode == "all":
        for k in STATES:
            ob, ob2, kind, out = run(rig, [(k, TRAV)])
            print(k, "-", 0, ob2, *out, f"# kind {kind:#x} factory_open {ob}")
        for k, s, lv in itertools.product(STATES, STATES, (TRAV, A3TOWN, A2TOWN)):
            ob, ob2, kind, out = run(rig, [(k, TRAV), (s, lv)])
            print(k, s, lv, ob2, *out)
    elif a.mode == "closed":
        for k in STATES:
            ob, ob2, kind, out = run(rig, [(k, TRAV)], close=True)
            print(k, "-", 0, ob2, *out, f"# factory_open {ob}")
    elif a.mode == "noland":
        rig.land = 0
        for k, s in (("needs", None), ("needs", "needs"), ("box", None)):
            spec = [(k, TRAV)] + ([(s, TRAV)] if s else [])
            print("noland", k, s, *run(rig, spec)[3])
    elif a.mode == "three":
        for st in itertools.product(base, repeat=3):
            for lv2, lv3 in ((A3TOWN, A2TOWN), (A3TOWN, 101), (TRAV, A3TOWN)):
                print(*st, lv2, lv3, *run(rig, [(st[0], TRAV), (st[1], lv2), (st[2], lv3)])[3])


if __name__ == "__main__":
    main()
