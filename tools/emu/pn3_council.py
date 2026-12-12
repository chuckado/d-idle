# SPDX-License-Identifier: GPL-3.0-or-later
"""prnext3: the Council's flail and cube rounds, game.exe's real code under the emulator (card prnext3).

    D62_EMU=$EMU $PY pn3_council.py --exe $GAMEEXE            (prints one line per case, then a summary)

Entry: the monster-died event FUN_00543a30 for each of the three Council leaders in turn, which walks the dying unit's
quest-record list (+0x74) and calls record 0x13's slot FUN_005bbc00. What is NOT set by hand (decomp78 correction: the
attachment and the state come from the game's own path):
  * the record: its constructor FUN_005bbeb0 runs;
  * the Council count (+0x34 of the data block) and the made list: FUN_005bb550 runs once per leader, as the maker of a
    superunique calls it;
  * the attach of the record to each leader: FUN_005436b0 with kind 0x13 runs (the call the maker makes at 0x5a4641);
  * the players' needs: FUN_005bb7b0 (per player, native) reads the player's level (act index 2 = Act 3), the word 0x12
    bit 0 and the carried items; the walk FUN_005537d0 is native.
Hooked (inputs, not the claim): bit test / set 0x65c310 / 0x65c360 (a python dict of quest words), the carry test
0x558110 (qf1 / qf2 / box held or not), room and level of a unit, the drop 0x559a30 (recorded, answers "landed"), the pool
allocator 0x40b430, the state sender 0x544300, the quest getter 0x544760 and the rest of the d74 rig.

Cases: the killer in Travincal (83) with state K, an optional second player at level L with state S, the record open
(+9) or closed. States: needs (nothing held), flail (qf1), will (qf2), khalim (word 0x12 bit 0), box (the Cube only),
flail+box. Levels: 83 (same), 75 (Act 3 town), 40 (Act 2 town).
Deaths: the three leaders (classes 345, 346, 345), then a fourth unit that carries no record.
Line: case | per death: code x copies (flail_done, cube_done, members left) | states sent.
"""
import argparse
import itertools
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import d74_orb as d74  # noqa: E402  (sets the emulator paths)
import d62_mephisto_death as d62  # noqa: E402
from unicorn.x86_const import UC_X86_REG_EDX  # noqa: E402

CTOR, MADE, ATTACH = 0x5BBEB0, 0x5BB550, 0x5436B0
ACT3_TOWN, ACT2_TOWN, TRAV = 75, 40, 83
STATES = {
    "needs": dict(held=()),
    "flail": dict(held=("qf1",)),
    "will": dict(held=("qf2",)),
    "khalim": dict(held=(), khalim=True),
    "box": dict(held=("box",)),
    "flail+box": dict(held=("qf1", "box")),
    "needs>box": dict(held=(), later=("box",)),      # picks up a Cube between the first and the second death
}


def build_player(rig, pid, level, state):
    spec = STATES[state]
    flags = {0: [(d74.Q_ACT3, 0)]} if spec.get("khalim") else {}
    p = d74.player_with(rig, flags=flags, level=level, pid=pid)
    for code in spec["held"]:
        rig.has[(p, rig.code(code))] = 1
    return p


def take_later(rig, player, state):
    for code in STATES[state].get("later", ()):
        rig.has[(player, rig.code(code))] = 1


def record(rig, open_):
    e = rig.e
    r = e.alloc(0x100)
    e.w32(r, 0x13)                                       # the kind id: written by the record factory (not run), an input
    e.w32(r + 4, rig.game)
    e.call(CTOR, ecx=r, limit=600000)
    e.mu.mem_write(r + 9, bytes([open_]))                # the quest engine's activation: an input
    ql = e.r32(rig.game + 0x10F4)
    e.w32(ql, r)
    e.w32(ql + 8, 1)
    return r, e.r32(r + 0x18)


def run_case(rig, k_state, s_state, s_level, open_):
    rig.reset()
    e = rig.e
    k = build_player(rig, 1, TRAV, k_state)
    people = [k]
    second = None
    if s_state:
        second = build_player(rig, 2, s_level, s_state)
        people.append(second)
    rig.link_players(people)
    rec, d = record(rig, open_)
    leaders = [rig.monster_unit(c) for c in (345, 346, 345)]
    for m in leaders:
        e.call(ATTACH, 0x13, ecx=rig.game, edx=m, limit=600000)
        e.call(MADE, ecx=rig.game, edx=m, limit=600000)
    fourth = rig.monster_unit(345)
    rows = []
    for i, m in enumerate(leaders + [fourth]):
        if i == 1:
            take_later(rig, k, k_state)
            if second:
                take_later(rig, second, s_state)
        n0 = len(rig.log)
        e.call(d62.DEATH, k, ecx=rig.game, edx=m, limit=600000)
        drops = [x for x in rig.log[n0:] if x[0] == "drop"]
        code = e.read(m + 0xB8, 4).decode("latin1").strip() if drops else ""
        rows.append((code, len(drops), e.read(d + 0xD, 1)[0], e.read(d + 0xE, 1)[0], e.r32(d + 0x34)))
    return rows, [x[1] for x in rig.log if x[0] == "state"]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--exe", required=True)
    a = ap.parse_args()
    rig = d74.Rig(a.exe)
    e = rig.e
    e.hook(0x40B430, lambda c: e.alloc(max(c.mu.reg_read(UC_X86_REG_EDX), 0x10)), 3)
    e.hook(0x681EF0, lambda c: (e.mu.mem_write(c.arg(0), bytes([c.arg(1) & 0xFF]) * c.arg(2)), c.arg(0))[1], 0)    # the CRT memset
    e.hook(0x544300, lambda c: rig.rec("send", c.mu.reg_read(UC_X86_REG_EDX)), 3)
    e.hook(0x544760, lambda c: 0, 1)
    cases = [(k, None, 0, o) for k in STATES for o in (1, 0)]
    cases += [(k, s, lv, 1) for k, s, lv in itertools.product(STATES, STATES, (TRAV, ACT3_TOWN, ACT2_TOWN))]
    for k, s, lv, o in cases:
        rows, st = run_case(rig, k, s, lv, o)
        cell = " ; ".join(f"{c or '-'} x{n} ({f}{b} left {left})" for c, n, f, b, left in rows)
        print(f"K={k} S={s or '-'}@{lv if s else '-'} open{o} | {cell} | state {st}")
    print(f"# cases {len(cases)}")


if __name__ == "__main__":
    main()
