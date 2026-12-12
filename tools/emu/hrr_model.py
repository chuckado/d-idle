# SPDX-License-Identifier: GPL-3.0-or-later
"""hirereader2 (card 56500): the reader's own arithmetic against game.exe's window rows.

    hrr_model.py HIRELING.TXT CHAIN_OUTPUT

The bot-side reader (docs/research/merc-hire-reader-2026-12-11.md section 4) reads the client's list entries (u16 name
id, u32 seed) and recomputes each row from hireling.txt alone, with no game.exe and no d2d. This is that arithmetic in
Python. It takes (seed, act, difficulty, character level) from hrr_chain.py's lines and re-derives, per offer:
    rows = the hireling.txt rows of that act, difficulty and Version 100 that share the FIRST such row's Level (file order)
    rng  = D2 seed {low = seed, high = 666}: next: p = low * 0x6AC690C5 + high; low = p & 0xffffffff; high = p >> 32;
           rand(n) = next; (n a power of two: low & (n-1), else low % n)
    row = rows[rand(len(rows))];  level = max(2, clvl - 5 + rand(5));  d = level - row.Level
    life = max(40, HP + HP/Lvl d);  cost = max(Gold, Gold (15 d + 100) / 100);  def = max(0, Defense + Def/Lvl d)
and compares id, level, life, cost and def with what game.exe's FUN_006637f0 printed (the V run). Prints
`checked N offers, id A, level B, life C, cost D, def E differ` and the first differences.
"""
import re
import sys

M = 0xFFFFFFFF


class Rng:
    def __init__(self, seed):
        self.low, self.high = seed & M, 666

    def next(self):
        p = self.low * 0x6AC690C5 + self.high
        self.low, self.high = p & M, p >> 32
        return self.low

    def __call__(self, n):
        if n < 1:
            return 0
        self.next()
        return self.low & (n - 1) if n & (n - 1) == 0 else self.low % n


def load(path):
    lines = open(path, encoding="latin-1").read().splitlines()
    head = lines[0].split("\t")
    col = {n: i for i, n in enumerate(head)}
    rows = []
    for ln in lines[1:]:
        f = ln.split("\t")
        if len(f) < len(head) // 2:
            continue
        rows.append({n: f[i] if i < len(f) else "" for n, i in col.items()})
    return rows


def offer(rows, seed, act, diff, clvl):
    band = []
    for r in rows:
        if r["Version"] == "100" and r["Act"] == str(act + 1) and r["Difficulty"] == str(diff + 1) and (not band or r["Level"] == band[0]["Level"]):
            band.append(r)
    if not band:
        return None
    rng = Rng(seed)
    row = band[rng(len(band))]
    level = max(2, clvl - 5 + rng(5))
    d = level - int(row["Level"])
    gold = int(row["Gold"])
    return (int(row["Id"]), level, max(40, int(row["HP"]) + int(row["HP/Lvl"]) * d),
            max(gold, gold * (15 * d + 100) // 100), max(0, int(row["Defense"]) + int(row["Def/Lvl"]) * d))


def main():
    rows = load(sys.argv[1])
    n = 0
    bad = dict(id=0, level=0, life=0, cost=0, defense=0)
    first = []
    for ln in open(sys.argv[2]):
        m = re.match(r"case (\d+) seller \S+ diff (\d) clvl (\d+) ", ln)
        if not m:
            continue
        diff, clvl = int(m.group(2)), int(m.group(3))
        for ent in re.findall(r"\[(\d+) ([0-9a-f]{8}) act(\d+) ([^\]]*)\]", ln):
            f = ent[3].split()
            if f[0] == "none":
                continue
            got = (int(f[0]), int(f[1]), int(f[2]), int(f[5]), int(f[7]))
            want = offer(rows, int(ent[1], 16), int(ent[2]), diff, clvl)
            n += 1
            if want is None:
                first.append(f"no band for act {ent[2]} diff {diff}")
                continue
            for k, name in enumerate(("id", "level", "life", "cost", "defense")):
                if got[k] != want[k]:
                    bad[name] += 1
                    if len(first) < 8:
                        first.append(f"{name}: seed {ent[1]} act {ent[2]} diff {diff} clvl {clvl}: game {got} model {want}")
    print(f"checked {n} offers, " + ", ".join(f"{k} {v}" for k, v in bad.items()) + " differ")
    for x in first:
        print(x)


if __name__ == "__main__":
    main()
