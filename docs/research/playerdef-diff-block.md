# Player defence differential: block recovery tick count (D2, mode 9 / FBR branch) (`PLAYERDIFF`)

> **Status:** current (2026-12-17, contributor work item [#24 (`PLAYERDIFF`)](https://github.com/shatteredeagle/d-idle/issues/24), D2 group; follows `docs/research/playerdef-trace.md`, `docs/research/playerdef-diff-20261104.md`, and `docs/research/playerdef-diff-resist-dr.md`). Differential of real `game.exe` 1.14d (`V`) against a Python port of upstream `psi29a/d2decomped` `d4533c915`; compiled C++ `d2d` probe is still unverified (`U`).
> **Author:** Chuck (@chuckado) with Antigravity
> **Environment:** `game.exe` 1.14d (`SHA256 631066c1649c4ea9ffe48bf97e24c00bca1f7a6759c21150f1a79982589adaaf`, image base `0x00400000`); upstream `psi29a/d2decomped` `tools/emu/emu.py` at commit `d4533c915e9a479e9f92439d6ced138357d9a859` (`d4533c915`).
> **Tags:**
> - **V** (`V run (game)`) — `game.exe` 1.14d's own `FUN_00623f50` (from `0x624020`, mode 9 block branch `0x62403d..0x624084`) and `FUN_005539b0` (mode-end type-1 event) executed natively under Unicorn using upstream `d2decomped`'s `tools/emu/emu.py` (`d4533c915`) (`tools/emu/playerdef_blk.py`, 100,000 cases × 2 seeds = 200,000 cases).
> - **V read** — read in upstream `psi29a/d2decomped` commit `d4533c915` (`file:line` cited) or `game.exe` 1.14d disassembly (`FUN_xxxxxxxx`).
> - **Port (d2d)** — line-for-line Python port of `d2decomped` `d4533c915` (`block_rate`, `block_ticks`, `effective_speed`) and the pre-fix `speed_frames` formula cited in `playerdef-trace.md`, **not** a compiled C++ `d2d` probe.
> - **S** — secondary source (`docs/research/playerdef-trace.md`, `docs/research/playerdef-diff-20261104.md`, upstream `tools/emu/block_len.py`).
> - **U** — unverified (compiled C++ `d2d` probe, live game, and `fbr == -120` divide-by-zero).

---

## 1. Verdict

| Group | `game.exe` 1.14d (`V`) | `d2d` (`V read` + `Port (d2d)`) | Cases (2 seeds) | Diffs vs `d2d_old` (`speed_frames`) | Diffs vs `d2d` `d4533c915` | Diffs after `fix` | Verdict |
|---|---|---|---:|---:|---:|---:|---|
| **Standard FBR (`fbr >= 0`, `holy in {0, 1}`)** | `FUN_00623f50` mode 9 (`0x62403d..0x624084`): `rate = speed * (50 + E(fbr) + 50*holy) / 100`, `FUN_005539b0`: `ticks = max((256 * frames - 1) / rate, 1) + 1`. | `d4533c915` `combat/combat.cpp:615-622` (`block_rate` / `block_ticks`), wired in `fight/setup.cpp:809-811`. Replaces the old `speed_frames` formula from `playerdef-trace.md` D2. | 160,000 | **126,733** (`63,448` / `63,285`) | **0** (`0` / `0`) | **0** | **D2 closed in `d4533c915`** (`V` game, `Port` d2d, compiled d2d `U`) |
| **Negative FBR (`fbr in -119..-1`, `holy in {0, 1}`)** | Unsigned 32-bit multiply/divide clamped to `[1, 0x7fff]`: when `50 + E(fbr) + 50*holy < 0`, product wraps to `0x7fff` (`32,767`) → **`2` ticks**; when `0 <= speed * factor < 100` (e.g. `fbr = -35, holy = 0, speed in 64..99`), rate floors at **`1`**. | `combat.cpp:614` explicitly marks `Negative FBR: not read (U)`; `combat.cpp:616` does signed `std::max(speed * factor / 100, 1)` → `rate = 1` (`768..3072` ticks). | 40,000 + 9 hand | — | **22,604** (`11,250` / `11,354`) | **0** (`0` / `0`) | **Edge-case deviation (`D2b`)** (`V` game, `Port` d2d; unreachable in vanilla play is inferred `I`) |

---

## 2. Upstream `d2d` Code Paths (`d4533c915`, `V read`)

| Location (`d4533c915`) | Behavior | Tag |
|---|---|---|
| `components/rules/combat/combat.hpp:140` (`effective_speed`) | `speed != 0 && speed != -120 ? 120 * speed / (120 + speed) : speed` (C integer truncation toward zero, matching `FUN_00621740`). | V read |
| `components/rules/combat/combat.cpp:584-588` (`get_hit_rate`) | Uses `std::uint32_t(speed) * std::uint32_t(50 + recovery)` divided by `100`, clamped to `0x7fff`, matching `FUN_00623f50`'s unsigned multiply/divide. | V read |
| `components/rules/combat/combat.cpp:612-622` (`block_rate`, `block_ticks`) | `block_rate`: `std::max(speed * (50 + effective_speed(fbr) + (holy_shield ? 50 : 0)) / 100, 1)` (signed; comment at line 614 notes `Negative FBR: not read (U)`). `block_ticks`: `std::max((frames * 256 - 1) / rate, 1) + 1`. | V read |
| `components/game/fight/setup.cpp:809-811` (`Fight::set_pmode`) | On `kModeBL`, sets `len = block_ticks(anim.frames, anim.speed ? anim.speed : 256, actor->player_combat.fbr, state_of("holyshield") != nullptr) * 40` ms. | V read |
| `components/game/fight/tick.cpp:1377` | Triggers `set_pmode(kModeBL, now_ms)` when `foe.blocked && actor->pmode < 0`. | V read |

---

## 3. Native Differential Results (`tools/emu/playerdef_blk.py`)

### 3.1 Reproduction Command & Harness Details

Run from this repo root with upstream `psi29a/d2decomped` (`d4533c915e9a479e9f92439d6ced138357d9a859`, `tools/emu/emu.py`) on `PYTHONPATH` and your 1.14d MPQ directory in `D2_MPQ_DIR` (tested on `Game.exe` 1.14d `SHA256 631066c1649c4ea9ffe48bf97e24c00bca1f7a6759c21150f1a79982589adaaf`):

```sh
PYTHONPATH=<d2decomped>/tools/emu D2_MPQ_DIR=<mpq_dir> \
    python tools/emu/playerdef_blk.py 100000 20261104 --exe <path/to/Game.exe>

PYTHONPATH=<d2decomped>/tools/emu D2_MPQ_DIR=<mpq_dir> \
    python tools/emu/playerdef_blk.py 100000 20261105 --exe <path/to/Game.exe>
```

- **Native calls & stubbed hooks:** Enters `FUN_00623f50` at `0x624020` (after the cast-mode test, same entry as upstream `tools/emu/block_len.py`) with player unit (`type = 0`, `mode = 9`), AnimData record `(frames, speed)`, then calls `FUN_005539b0` (`gamep+0xa8 = 1000`) and reads the type-1 end event tick minus `1000`. Hooks are stubbed: `FUN_00625500` / `FUN_00625480` serve only `stat 102` (`item_fasterblockrate`), `FUN_00639df0` serves only `state 0x65` (`holyshield`), and `FUN_005417d0` records queued mode events.
- **Case split (100,000 random + 9 hand cases per seed):** `80,000` standard cases (`frames in 2..12`, `speed in 64..512`, `fbr in 0..300`, `holy in {0, 1}`), `20,000` negative-FBR cases (`fbr in -119..-1`, excluding `-120` where `game.exe`'s behaviour is untested `U`, `holy in {0, 1}`), plus `9` deterministic hand-crafted boundary cases (`frames in {2, 6, 12}` × `speed in {64, 99, 100}`, `fbr = -35`, `holy = 0`, where `factor = 1` and `speed * factor < 100` for `speed in {64, 99}`) confirming `game.exe` floors `rate` at `1` (`ticks = 512 / 1536 / 3072`), NOT `0` → `1` tick.
- **Exit code:** Exits `0` when `standard` (`d4533c915`), `neg_fbr` (`fix`), and `hand_low` (`fix`) all have `0` rate and `0` tick mismatches against `game.exe`, and `1` otherwise.

### 3.2 Seed `20261104` (100,000 random + 9 hand cases, `12.05s`, `V` game vs `Port (d2d)`)

| Suite | Cases | Old `speed_frames` tick diff | `d4533c915` rate diff | `d4533c915` tick diff | `fix` rate diff | `fix` tick diff |
|---|---:|---:|---:|---:|---:|---:|
| `standard` (`fbr >= 0`) | 80,000 | 63,448 | 0 | 0 | 0 | 0 |
| `neg_fbr` (`-119..-1`) | 20,000 | — | 11,250 | 11,250 | 0 | 0 |
| `hand_low` (`fbr = -35`, `speed 64/99/100`) | 9 | — | 0 | 0 | 0 | 0 |
| **TOTAL** | **100,009** | — | **11,250** | **11,250** | **0** | **0** |

First differing cases (seed `20261104`):
- `old` (`case 0`): `frames=12, speed=240, fbr=0, holy=0` -> `game=(rate=120, ticks=26)`, `old_ticks=12`.
- `neg_fbr` (`case 1`): `frames=9, speed=345, fbr=-50, holy=0` -> `game=(rate=32767, ticks=2)`, `d4533c915=(rate=1, ticks=2304)`, `fix=(rate=32767, ticks=2)`.

### 3.3 Seed `20261105` (100,000 random + 9 hand cases, `12.33s`, `V` game vs `Port (d2d)`)

| Suite | Cases | Old `speed_frames` tick diff | `d4533c915` rate diff | `d4533c915` tick diff | `fix` rate diff | `fix` tick diff |
|---|---:|---:|---:|---:|---:|---:|
| `standard` (`fbr >= 0`) | 80,000 | 63,285 | 0 | 0 | 0 | 0 |
| `neg_fbr` (`-119..-1`) | 20,000 | — | 11,354 | 11,354 | 0 | 0 |
| `hand_low` (`fbr = -35`, `speed 64/99/100`) | 9 | — | 0 | 0 | 0 | 0 |
| **TOTAL** | **100,009** | — | **11,354** | **11,354** | **0** | **0** |

First differing cases (seed `20261105`):
- `old` (`case 0`): `frames=4, speed=467, fbr=13, holy=1` -> `game=(rate=518, ticks=2)`, `old_ticks=4`.
- `neg_fbr` (`case 0`): `frames=9, speed=384, fbr=-55, holy=0` -> `game=(rate=32767, ticks=2)`, `d4533c915=(rate=1, ticks=2304)`, `fix=(rate=32767, ticks=2)`.

---

## 4. Proposed Upstream `d2d` Fix (Optional Parity Only)

D2 is **already closed** for all `fbr >= 0` in upstream `d4533c915` (`combat.cpp:615-622`, `setup.cpp:809-811`). If upstream wants `block_rate` to match `FUN_00623f50`'s unsigned wrap on negative FBR (settling `Negative FBR: not read (U)` at `combat.cpp:614`) while keeping `game.exe`'s floor of `1` verified by the `hand_low` cases (`fbr = -35`, `speed 64/99`):

```cpp
int block_rate(int speed, int fbr, bool holy_shield) {
    const std::uint32_t product = std::uint32_t(speed) * std::uint32_t(50 + effective_speed(fbr) + (holy_shield ? 50 : 0));
    return int(std::clamp(product / 100, std::uint32_t{ 1 }, std::uint32_t{ 0x7fff }));
}
```
(`block_ticks` needs no `rate <= 0` guard because `block_rate` is clamped to `[1, 0x7fff]`.)

---

## 5. Bot Findings

None (`B1`–`B4` in `docs/research/playerdef-trace.md` are unchanged).

---

## 6. Live Drill Recipe (`U`)

Unchanged from `docs/research/playerdef-trace.md` section 7 (`R6`; `U`, maintainer lab only).

---

## 7. Limits (`U`)

1. **Compiled `d2d` probe not run (`U`):** The `d2d` arm in `tools/emu/playerdef_blk.py` is a line-for-line Python port of `d4533c915`, not a compiled C++ `d2d` binary (upstream's `tools/emu/block_len.py` already runs `test_hit_recovery --block-length` on compiled `d2d`).
2. **Stubbed hooks & untested `fbr == -120` (`U`):** Only `stat 102` and `state 0x65` are hooked; `game.exe`'s behaviour at `fbr == -120` is excluded and untested (`U`).
3. **AnimData table lookup (`U`):** `(frames, speed)` are supplied directly to the record struct rather than loaded from `AnimData.d2`.
