#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""councilre: which units of a level's real room population get quest record 0x13 (or any record) attached by game.exe itself.

Copy next to monsters.py in upstream tools/emu and run there (cr_attach.sh does):  cr_attach.py SEED LEVEL [DIFFICULTY]

Method: monsters.dump (the same oracle as decomp68: the real room population, FUN_0052d0f0 per room, quest calls stubbed as
diff_drlg.py does) with three observation hooks that change nothing:
  0x552df0  FUN_00552df0(ECX unit): the unit just made (type 1 = monster) -> table unit -> class
  0x5b1cf0  the act-boss prelude (EAX spawn params, ECX unit); logged, not altered
  0x5436b0  FUN_005436b0 (ECX game, EDX unit, stack: record kind): THE attach of a quest record to a unit; the real code runs.
Nothing is attached by hand. Output: one line per attach (kind, class, superunique word at monster data +0x26, unit flags
+0xc4) and, at the end, per class: units made, units that got 0x13.
"""
import collections
import sys

import drlg
import monsters
import objgroups
from unicorn import UC_HOOK_CODE
from unicorn.x86_const import UC_X86_REG_ECX, UC_X86_REG_EDX, UC_X86_REG_ESP

seed, lid = int(sys.argv[1], 0), int(sys.argv[2])
diff = int(sys.argv[3]) if len(sys.argv) > 3 else 0
e = drlg.boot()
made, attach, boss = {}, [], []


def on_made(mu, addr, size, _):
    u = mu.reg_read(UC_X86_REG_ECX)
    if e.r32(u) == 1:
        made[u] = e.r32(u + 4)


def on_boss(mu, addr, size, _):
    u = mu.reg_read(UC_X86_REG_ECX)
    boss.append((u, e.r32(u + 4)))


def on_attach(mu, addr, size, _):
    sp = mu.reg_read(UC_X86_REG_ESP)
    kind, u = e.r32(sp + 4), mu.reg_read(UC_X86_REG_EDX)
    if u and e.r32(u) == 1:
        md = e.r32(u + 0x14)
        attach.append((kind, u, e.r32(u + 4), e.r32(md + 0x26) & 0xffff if md else -1, e.r32(u + 0xc4)))


hooks = [e.mu.hook_add(UC_HOOK_CODE, f, begin=a, end=a) for f, a in ((on_made, 0x552df0), (on_boss, 0x5b1cf0), (on_attach, 0x5436b0))]
try:
    text = objgroups.quest_stubbed(e, monsters.dump, seed, lid, diff)
finally:
    for h in hooks:
        e.mu.hook_del(h)
print("# level %d difficulty %d seed %d: %d monster units made, %d through the act-boss prelude, %d record attaches" % (lid, diff, seed, len(made), len(boss), len(attach)))
for kind, u, cls, sui, fl in attach:
    print("attach kind 0x%x class %d superunique-word %d unit %x flags 0x%x" % (kind, cls, sui, u, fl))
bycls, got = collections.Counter(made.values()), collections.Counter()
for kind, u, cls, sui, fl in attach:
    if kind == 0x13:
        got[made.get(u, cls)] += 1
listed = collections.Counter(made[u] for u in made if e.r32(u + 0x74))   # unit +0x74: the unit's record list (non-empty = a record landed)
for c in sorted(bycls):
    print("class %d made %d got_0x13 %d record_list_nonempty %d" % (c, bycls[c], got.get(c, 0), listed.get(c, 0)))
for u, c in boss:
    print("prelude class %d" % c)
