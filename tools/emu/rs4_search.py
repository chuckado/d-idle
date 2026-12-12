# SPDX-License-Identifier: GPL-3.0-or-later
"""prnext4: the Greater Mummy think's search (Radament's and an Unraveler's) from game.exe's own entry FUN_005f2b10, per
difficulty, with the candidate's boss flags made by game.exe's own roll FUN_005a0760 and printed as the input of d2d's test.

    python3 rs4_search.py > rs4_search.expect          (needs the upstream emu checkout, see D2_UP_EMU, and tools/emu/d63_search.py)

Entry (decomp58c rule): the think FUN_005f2b10 runs from its first instruction in a real booted game (Sewers level 3 up)
with real units made by FUN_00555230; the run stops after the search call at 0x5f2c85 and reads the search block at ebp-0x40
(corpse, hurt one, corpse count, in-reach count). Nothing of the search is hooked (the callback FUN_005f2a00, FUN_005dd0b0,
FUN_00650d70, FUN_006259b0, FUN_0063a770 / 63a320, FUN_005b0bd0, FUN_00625480 / 625d10, FUN_0063e990, FUN_005a0180 run as
game.exe has them); the three quest-hook outputs of FUN_00599420 are recorders (d63_search.py). New against d63_search.py:
the candidate's boss flags carry the values game.exe's own makers leave (champion 0xd, unique 0x9, superunique 0xb, see
Rig.made) instead of d63_search.py's synthetic 2 and 4.

Line: `who diff cand boss state dist aip5 sqdist inreach corpse aid flags` where who is radament or unraveler, cand
skeleton (lUndead), vampire (hUndead only) or panther (not undead), boss none / champion / unique / superunique, state
full / hurt / corpse / spent (a corpse with the state corpse_nodraw), aip5 the row's value for that difficulty (the reach is
aip5 + 10 for Radament), flags the candidate's data word +0x16.
"""
import itertools
import os
import sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import d63_search as d  # noqa: E402  (chdirs into the upstream emu directory)

BOSS = ("none", "champion", "unique", "superunique")
STATES = ("full", "hurt", "corpse", "spent")
AIP5 = (24, 27, 31)                     # the MonStats rows of Radament and of the Unraveler class 103 per difficulty (read back from the game below and checked)
CAND = {"skeleton": 3, "vampire": 131, "panther": 83}
WHO = {"radament": 229, "unraveler": 103}


class Rig(d.Rig):
    FLAGS = {"none": 0, "champion": 0xD, "unique": 0x9, "superunique": 0xB}

    def made(self, cls, kind, dx):
        """the candidate: FUN_00555230's plain unit, its monster data word +0x16 set to what game.exe's own makers leave on a
        champion (0xd), a unique (0x9) and a superunique (0xb): V run, tools/emu/gidbinn_pack.py (the boss maker FUN_005a43e0
        on a real level: 396 leaders, flags 0x9 in 333 and 0xd in 63, bit 8 in every one, plus mod bits 0x20 / 0x40) and
        d63_spawn.py (FUN_005a49b0: 0xb). The maker chain itself needs a fully populated level (it aborts in the thin level of
        the d63 rig, 0x64c02c), so the flags are the one state written by hand; the callback reads them with the real
        FUN_005a0180 (bit 8 only)."""
        u = self.mk(cls, dx)
        if kind != "none":
            self.e.mu.mem_write(self.e.r32(u + 0x14) + 0x16, self.FLAGS[kind].to_bytes(2, "little"))
        return u

    def run(self, who, diff, cand, boss, state, dist):
        e = self.e
        e.mu.mem_write(self.g + 0x6D, bytes([diff]))
        r_u = self.mk(WHO[who], -15)
        c_u = self.made(CAND[cand], boss, -15 + dist)
        data = e.r32(c_u + 0x14)
        flags = e.r16(data + 0x16)
        maxhp = e.call(0x625D10, c_u)
        if state == "hurt":
            e.call(0x627260, c_u, 6, maxhp - 256, 0)
        if state in ("corpse", "spent"):
            e.call(0x627260, c_u, 6, 0, 0)
            e.w32(c_u + 0x10, 12)
        if state == "spent":
            e.call(0x639DB0, c_u, d.STATE_NODRAW, 1)
        ctrl = e.alloc(0x40)
        e.w32(ctrl + 8, c_u)
        e.w32(ctrl + 0x14, 5)
        e.w32(ctrl + 0x18, 0)
        e.w32(ctrl + 0x1C, self.rows + WHO[who] * 0x1A8)
        self.cap.clear()
        e.call(d.THINK, ctrl, ecx=self.g, edx=r_u)
        pre, post = self.cap["pre"], self.cap["post"]
        sq = e.call(0x5B0BD0, ecx=r_u, edx=c_u)
        self.inert(r_u, c_u)
        reach = pre[4]
        aip5 = int(round(reach ** 0.5)) - (10 if who == "radament" else 0)
        return aip5, sq, post[3], int(post[0] == c_u), int(post[1] == c_u), flags


def main():
    quick = "--quick" in sys.argv
    rig = Rig()
    n = 0
    for who, diff, cand, boss, state, step in itertools.product(WHO, (0, 1, 2), CAND, BOSS, STATES, (0, 1, 2)):
        if quick and step:
            continue
        edge = AIP5[diff] + (10 if who == "radament" else 0)        # the reach in subtiles: one unit inside it, one outside
        dist = (10, edge, edge + 1)[step]
        aip5, sq, inreach, corpse, aid, flags = rig.run(who, diff, cand, boss, state, dist)
        assert aip5 == AIP5[diff], (who, diff, aip5)
        print(f"{who} {diff} {cand} {boss} {state} {dist} {aip5} {sq} {inreach} {corpse} {aid} {flags:#x}")
        sys.stdout.flush()
        n += 1
    print(f"# cases {n}", file=sys.stderr)


if __name__ == "__main__":
    main()
