#!/usr/bin/env python3
# SPDX-License-Identifier: GPL-3.0-or-later
"""Player block recovery tick count differential (D2, mode 9 / FBR branch of
FUN_00623f50 + FUN_005539b0): game.exe 1.14d vs d2d (PLAYERDIFF, #24).

Runs game.exe 1.14d's own FUN_00623f50 (from 0x624020, mode 9 block branch
0x62403d..0x624084) and FUN_005539b0 (mode event scheduler, type-1 end event)
natively under Unicorn using upstream d2decomped's `tools/emu/emu.py` helper
(commit `d4533c915`).

Compares native game.exe `(rate, ticks)` against Python ports of:
  - d2d_old (`playerdef-trace.md` D2): `rules::speed_frames(frames, fbr)` (FCR-
    shaped formula, no 50% base rate, no Holy Shield +50 bonus).
  - d2d_current (`d4533c915`, `components/rules/combat/combat.cpp:615-622`, called
    at `components/game/fight/setup.cpp:809-811`): `block_rate` / `block_ticks`.
  - Also exercises `fbr < 0` (`-119..-1`), which `combat.cpp:614` explicitly
    marks `Negative FBR: not read (U)`.

Usage (with PYTHONPATH=<d2decomped>/tools/emu and D2_MPQ_DIR=<mpq dir>):
    python tools/emu/playerdef_blk.py [N_TOTAL] [SEED] [--exe PATH]
    python tools/emu/playerdef_blk.py 100000 20261104
"""
import random
import sys
import time

M32 = 0xFFFFFFFF


def tdiv(a, b):
    q = abs(a) // abs(b)
    return q if (a >= 0) == (b > 0) else -q


def effective_speed(v):
    """Port of d2d::rules::effective_speed (combat.hpp:140) / FUN_00621740."""
    return tdiv(120 * v, 120 + v) if (v != 0 and v != -120) else v


def d2d_old_ticks(frames, fbr):
    """Port of old d2d speed_frames (combat.cpp:350-354) cited in playerdef-trace.md D2."""
    if frames <= 0 or fbr <= 0:
        return max(frames, 0)
    scaled = tdiv(256 * effective_speed(fbr), 100)
    return (frames * 256 + 256 + scaled - 1) // (256 + scaled)


def d2d_current(frames, speed, fbr, holy):
    """Line-for-line port of d2d d4533c915 block_rate / block_ticks (combat.cpp:615-622)."""
    factor = 50 + effective_speed(fbr) + (50 if holy else 0)
    rate = max(tdiv(speed * factor, 100), 1)
    held = (frames * 256 - 1) // rate if frames > 0 else 0
    return rate, max(held, 1) + 1


def d2d_fixed(frames, speed, fbr, holy):
    """Proposed block_rate / block_ticks: unsigned 32-bit multiply/divide clamped
    to [1, 0x7fff], matching FUN_00623f50's block branch (including speed * factor < 100)."""
    factor = 50 + effective_speed(fbr) + (50 if holy else 0)
    product = ((speed & M32) * (factor & M32)) & M32
    rate = max(1, min(product // 100, 0x7FFF))
    held = (frames * 256 - 1) // rate if frames > 0 else 0
    return rate, max(held, 1) + 1


def gen_cases(n_total, seed):
    """Generate n_total cases: 80% standard (fbr >= 0), 20% negative FBR (-119..-1)."""
    r = random.Random(seed)
    n_std = (n_total * 4) // 5
    n_neg = n_total - n_std

    common_speeds = (128, 176, 192, 200, 224, 240, 256, 288, 320, 384, 512)
    common_fbr = (0, 5, 7, 13, 15, 20, 27, 32, 37, 48, 52, 63, 68, 86, 105, 109, 150, 200, 300)

    std_rows = []
    for _ in range(n_std):
        frames = r.randint(2, 12)
        speed = r.choice(common_speeds) if r.random() < 0.7 else r.randint(64, 512)
        fbr = r.choice(common_fbr) if r.random() < 0.6 else r.randint(0, 300)
        holy = r.randrange(2)
        std_rows.append((frames, speed, fbr, holy))

    neg_rows = []
    for _ in range(n_neg):
        frames = r.randint(2, 12)
        speed = r.choice(common_speeds) if r.random() < 0.7 else r.randint(64, 512)
        fbr = r.choice((-1, -10, -25, -40, -50, -60, -80, -100, -119, r.randint(-119, -1)))
        holy = r.randrange(2)
        neg_rows.append((frames, speed, fbr, holy))

    return std_rows, neg_rows


def run_game_case(e, mu, unit, rec, gamep, stats, state65, events, frame, frames, speed, fbr, holy):
    """Run FUN_00623f50 (from 0x624020, mode 9) + FUN_005539b0 natively on game.exe 1.14d."""
    import emu
    from unicorn.x86_const import (
        UC_X86_REG_EBP, UC_X86_REG_EBX, UC_X86_REG_EDI, UC_X86_REG_ESI, UC_X86_REG_ESP,
    )
    mu.mem_write(unit, b"\x00" * 0x200)
    mu.mem_write(rec, b"\x00" * 0x100)
    e.w32(unit + 0x10, 9)           # PlrMode 9 = BL (block)
    e.w32(unit + 0x50, rec)         # AnimData record pointer
    e.w32(unit + 0x2C, 1)
    e.w32(rec + 0x08, frames)       # AnimData frames
    e.w32(rec + 0x0C, speed)        # AnimData speed
    stats.clear()
    stats[102] = fbr                # stat 102 = item_fasterblockrate
    state65[0] = holy               # state 0x65 = holyshield

    e.w32(frame + 4, emu.RET_MAGIC)
    e.w32(frame + 8, 0)             # unit type 0 = player
    e.w32(frame - 4, 0)
    e.w32(frame - 8, 9)             # mode 9
    e.w32(frame - 0x0C, rec)
    e.w32(frame - 0x14, 0)
    e.w32(frame - 0x18, 0)
    mu.reg_write(UC_X86_REG_EBP, frame)
    mu.reg_write(UC_X86_REG_ESP, frame - 0x18)
    mu.reg_write(UC_X86_REG_ESI, rec)
    mu.reg_write(UC_X86_REG_EDI, unit)
    mu.reg_write(UC_X86_REG_EBX, 0)
    mu.emu_start(0x624020, emu.RET_MAGIC)

    rate = e.r16(unit + 0x4C)
    if rate >= 0x8000:
        rate -= 0x10000

    e.w32(unit + 0x30, 0)
    e.w32(unit + 0x44, 0)
    e.w32(unit + 0x48, frames << 8)
    e.w32(gamep + 0xA8, 1000)
    events.clear()
    e.call(0x5539B0, ecx=gamep, edx=unit)
    ends = [f for (t, f) in events if t == 1]
    if len(ends) != 1:
        raise RuntimeError(f"unexpected end events {events} for {(frames, speed, fbr, holy)} rate={rate}")
    return rate, ends[0] - 1000


def main():
    args = sys.argv[1:]
    exe_path = None
    if "--exe" in args:
        idx = args.index("--exe")
        exe_path = args[idx + 1]
        args = args[:idx] + args[idx + 2:]

    n_total = int(args[0]) if len(args) > 0 else 100000
    seed = int(args[1]) if len(args) > 1 else 20261104

    t0 = time.time()
    import emu
    e = emu.Emu(exe_path) if exe_path else emu.Emu()
    mu = e.mu

    stats, events, state65 = {}, [], [0]
    e.hook(0x625500, lambda e_: stats.get(e_.arg(1), 0) & M32, 3)
    e.hook(0x625480, lambda e_: stats.get(e_.arg(1), 0) & M32, 3)
    e.hook(0x639DF0, lambda e_: state65[0] if e_.arg(1) == 0x65 else 0, 2)
    e.hook(0x5417D0, lambda e_: events.append((e_.arg(0), e_.arg(1))) or 0, 4)

    unit = e.alloc(0x200)
    rec = e.alloc(0x100)
    gamep = e.alloc(0x2000)
    wheel = e.alloc(0x1000)
    e.w32(gamep + 0xB8, wheel)
    frame = emu.STACK + emu.STACK_SIZE - 0x2000

    std_rows, neg_rows = gen_cases(n_total, seed)

    std_old_diff = std_cur_rate_diff = std_cur_tick_diff = 0
    std_old_first = std_cur_first = None
    for i, (frames, speed, fbr, holy) in enumerate(std_rows):
        g_rate, g_ticks = run_game_case(e, mu, unit, rec, gamep, stats, state65, events, frame, frames, speed, fbr, holy)
        old_t = d2d_old_ticks(frames, fbr)
        c_rate, c_ticks = d2d_current(frames, speed, fbr, holy)
        if old_t != g_ticks:
            std_old_diff += 1
            if std_old_first is None:
                std_old_first = (i, (frames, speed, fbr, holy), (g_rate, g_ticks), old_t)
        if c_rate != g_rate:
            std_cur_rate_diff += 1
        if c_ticks != g_ticks:
            std_cur_tick_diff += 1
            if std_cur_first is None:
                std_cur_first = (i, (frames, speed, fbr, holy), (g_rate, g_ticks), (c_rate, c_ticks))

    neg_cur_rate_diff = neg_cur_tick_diff = neg_fix_rate_diff = neg_fix_tick_diff = 0
    neg_samples = []
    neg_fix_samples = []
    for i, (frames, speed, fbr, holy) in enumerate(neg_rows):
        g_rate, g_ticks = run_game_case(e, mu, unit, rec, gamep, stats, state65, events, frame, frames, speed, fbr, holy)
        c_rate, c_ticks = d2d_current(frames, speed, fbr, holy)
        f_rate, f_ticks = d2d_fixed(frames, speed, fbr, holy)
        if c_rate != g_rate:
            neg_cur_rate_diff += 1
        if c_ticks != g_ticks:
            neg_cur_tick_diff += 1
            if len(neg_samples) < 5:
                neg_samples.append((i, (frames, speed, fbr, holy), (g_rate, g_ticks), (c_rate, c_ticks), (f_rate, f_ticks)))
        if f_rate != g_rate:
            neg_fix_rate_diff += 1
        if f_ticks != g_ticks:
            neg_fix_tick_diff += 1
            if len(neg_fix_samples) < 5:
                neg_fix_samples.append((i, (frames, speed, fbr, holy), (g_rate, g_ticks), (f_rate, f_ticks)))

    # Hand-crafted boundary cases where speed * factor < 100 (fbr=-35 -> eff=-49, factor=1, holy=0)
    hand_rows = [
        (frames, speed, -35, 0)
        for frames in (2, 6, 12)
        for speed in (64, 99, 100)
    ]
    hand_cur_diff = hand_fix_diff = 0
    for frames, speed, fbr, holy in hand_rows:
        g_rate, g_ticks = run_game_case(e, mu, unit, rec, gamep, stats, state65, events, frame, frames, speed, fbr, holy)
        if d2d_current(frames, speed, fbr, holy) != (g_rate, g_ticks):
            hand_cur_diff += 1
        if d2d_fixed(frames, speed, fbr, holy) != (g_rate, g_ticks):
            hand_fix_diff += 1

    elapsed = time.time() - t0
    print(f"# playerdef_blk.py N={n_total} seed={seed} elapsed={elapsed:.2f}s")
    print(f"standard (fbr>=0) | cases={len(std_rows)} | old_speed_frames_tick_diff={std_old_diff} | cur_d4533c915_rate_diff={std_cur_rate_diff} tick_diff={std_cur_tick_diff}")
    print(f"neg_fbr (-119..-1)| cases={len(neg_rows)} | cur_d4533c915_rate_diff={neg_cur_rate_diff} tick_diff={neg_cur_tick_diff} | fix_rate_diff={neg_fix_rate_diff} tick_diff={neg_fix_tick_diff}")
    print(f"hand_low (fbr=-35)| cases={len(hand_rows)} | cur_d4533c915_diff={hand_cur_diff} | fix_diff={hand_fix_diff}")
    if std_old_first:
        print(f"# first_diff old: case={std_old_first[0]} in={std_old_first[1]} game={std_old_first[2]} old_ticks={std_old_first[3]}")
    if std_cur_first:
        print(f"# first_diff std_cur: case={std_cur_first[0]} in={std_cur_first[1]} game={std_cur_first[2]} cur={std_cur_first[3]}")
    for s in neg_samples:
        print(f"# neg_diff: case={s[0]} in={s[1]} game={s[2]} cur={s[3]} fix={s[4]}")
    for s in neg_fix_samples:
        print(f"# neg_fix_diff: case={s[0]} in={s[1]} game={s[2]} fix={s[3]}")

    return 1 if (std_cur_rate_diff > 0 or std_cur_tick_diff > 0 or neg_fix_rate_diff > 0 or neg_fix_tick_diff > 0 or hand_fix_diff > 0) else 0


if __name__ == "__main__":
    sys.exit(main())
