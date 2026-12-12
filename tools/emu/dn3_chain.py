#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""dn3: the record a monster's El drain rows make (life, mana, stamina), by game.exe's own melee gate FUN_0057dbf0 -> FUN_0057b7d0.

Copy this file next to upstream's life_apply.py and mana_burn.py (tools/emu) and run it there:

    D2_MPQ_DIR=.. D2_PATCH_INSTALLER=.. D2_BUILD=.. python dn3_chain.py gen > cases.tsv
    python dn3_chain.py game cases.tsv > game.tsv
    test_el_chain cases.tsv | grep -E '^[0-9]+ ' > d2d.tsv     # the fork's scratch driver: rules::monster_blow on the same seed
    python dn3_chain.py compare game.tsv d2d.tsv

The attacker's stats 0x3c..0x41 (life, mana, stamina min and max) hold the El rows' whole points as FUN_005a4f50 stores them
(dn3_drain.py: 3 and 5, not 3 << 8; unlike the Mana Burn mod, which stores `x << 8`). A case is
`llo lhi mlo mhi slo shi seed`. `game` runs the real FUN_0057dbf0 (the physical roll of stats 21 / 22 = 3..5 on the unit's seed
{seed, 666}, then the drain rolls) and prints `case | life mana stamina | seed_low seed_high`: the record's +0x38, +0x3c, +0x40
(256ths) and the attacker's seed after. d2d prints the same from monster_blow. `compare` demands every field equal.
"""
import sys

import mana_burn


def gen():
    # real El rows (dn3_drain.py: Wraith 3..5, 31..62, 152..228; Specter 38..69, Apparition 46..84; Locust 7..9, 31..62, 76..152) and edges
    ranges = ((0, 0), (3, 5), (31, 62), (152, 228), (46, 84), (7, 9), (5, 5), (1, 1), (2, 9), (20, 20), (100, 227), (0, 3))
    for a in ranges:
        for b in ((0, 0), (3, 5), (76, 152)):
            for c in ((0, 0), (7, 9)):
                if a == (0, 0) and b == (0, 0) and c == (0, 0): continue
                for seed in range(1, 41):
                    print(*a, *b, *c, seed)
    for seed in range(41, 141):
        print(31, 62, 31, 62, 31, 62, seed)


def game(path):
    import life_apply
    g = life_apply.Game(real=(0x57aa60, 0x57a980, 0x57aa00, 0x57a8e0, 0x57a880))
    e = g.e
    for a_, k in ((0x57d3d0, 2), (0x5d10c0, 2), (0x57c9f0, 1), (0x57cee0, 2), (0x621e40, 3), (0x554010, 4), (0x5347c0, 0), (0x5c0c30, 3)):
        e.hook(a_, lambda e: 0, k)
    e.hook(0x622c40, lambda e: 1, 3)
    e.hook(0x5a4ee0, lambda e: 1, 0)
    e.hook(0x622d00, lambda e: 0, 1)
    e.hook(0x623c20, lambda e: 0, 0)
    e.hook(0x40b430, lambda e: e.alloc(0x100), 3)
    e.hook(0x63ee90, lambda e: 0, 1)
    e.w32(g.attacker, 1); e.w32(g.attacker + 4, 5)
    e.w32(g.attacker + 0xc, 1234); e.w32(g.target + 0xc, 4321)
    e.w32(g.attacker + 0x10, 3); e.w32(g.target + 0x10, 1)
    e.w32(g.target, 0); e.w32(g.target + 4, 1)
    big = 60000 << 8
    for line in mana_burn.lines(path):
        p = line.split()
        if len(p) != 7 or not all(x.isdigit() for x in p):
            sys.exit(f"malformed case in {path}: {line.strip()!r}")
        v = [int(x) for x in p]
        g.reset(30000, 0, 0)
        g.stats[(g.target, 8)] = big; g.stats[(g.target, 9)] = big
        g.stats[(g.attacker, 6)] = 1000 << 8; g.stats[(g.attacker, 7)] = 2000 << 8
        for st, val in zip(range(0x3c, 0x42), v[:6]): g.stats[(g.attacker, st)] = val       # the El rows' whole points
        g.stats[(g.attacker, 21)] = 3; g.stats[(g.attacker, 22)] = 5
        e.w32(g.attacker + 0x20, v[6]); e.w32(g.attacker + 0x24, 666)
        rec = e.alloc(0x100)
        e.w32(rec, 0); e.w32(rec + 4, 1)
        e.call(0x57dbf0, g.target, rec, 0x80, ecx=g.game, edx=g.attacker)
        print(*v, "|", e.s32(rec + 0x38), e.s32(rec + 0x3c), e.s32(rec + 0x40), "|", e.r32(g.attacker + 0x20), e.r32(g.attacker + 0x24))


def read(path):
    rows = []
    for line in mana_burn.lines(path):
        parts = line.split("|")
        if len(parts) != 3: sys.exit(f"malformed line in {path}: {line.strip()!r}")
        rows.append(tuple(tuple(int(x) for x in part.split()) for part in parts))
    if not rows: sys.exit(f"{path} is empty")
    return rows


def compare(game_path, d2d_path):
    g, d = read(game_path), read(d2d_path)
    if len(g) != len(d): sys.exit(f"{len(g)} game lines, {len(d)} d2d lines")
    bad = {"record": 0, "seed": 0}
    first = []
    for (case, rec, seed), (case2, rec2, seed2) in zip(g, d):
        if case != case2: sys.exit(f"rows out of step: {case} {case2}")
        if rec != rec2: bad["record"] += 1
        if seed != seed2: bad["seed"] += 1
        if (rec != rec2 or seed != seed2) and len(first) < 8: first.append(f"  {case}: game {rec} seed {seed}, d2d {rec2} seed {seed2}")
    print(f"{len(g)} cases: record differs {bad['record']}, seed after differs {bad['seed']}")
    print("\n".join(first))
    if any(bad.values()): sys.exit(1)
    print("ok")


if __name__ == "__main__":
    a = sys.argv[1:]
    if a == ["gen"]: gen()
    elif len(a) == 2 and a[0] == "game": game(a[1])
    elif len(a) == 3 and a[0] == "compare": compare(a[1], a[2])
    else: sys.exit("usage: dn3_chain.py gen | game CASES | compare GAME D2D")
