# task.MercAlive wiring audit (2026-12-11)

> status: research note, docs only. Tags: V = read in the cited file on origin/main (bc1eab84d) or the cited branch, U = unverified.

## Verdict

The premise "task.MercAlive has no production assignment" is FALSE (V). The gates design note
(`docs/research/farm-gates-extension-design-2026-12-11.md`, branch agent/gatesdesign) grepped `internal/` only; the
assignments live in `cmd/d2bot/`. Shipped main sets the hook on the d2d backend in both policy modes. No 0.1.8 behaviour
bug follows from this. Remaining gaps are narrower (below).

## 1. Writers on origin/main (V)

| Where | When |
|---|---|
| `cmd/d2bot/d2dwire.go:100` `task.MercAlive = guardMercHook(mercRd, time.Now)` | every d2d stack build, merc policy on or off |
| `cmd/d2bot/mercwire.go:158` `task.MercAlive = w.AliveHook()` | `merc.enabled=1` (knob default 1, `docs/knobs.md:455`); replaces the guard hook |
| `internal/task/gate.go:95` | declaration only, default nil |

Nothing assigns it on the memory (non-d2d) backend: `newMercWireD2D` returns nil unless the env reader is a d2dsrc source
(`mercwire.go:134-140`); `d2dwire.go` is the d2d path. On the mem backend the hook stays nil (V by absence of any other
assignment in `git grep 'MercAlive *='`; whether a mem-backend bot is still shipped is U).

## 2. Readers and what they decide on a nil or unknown hook (V)

| Reader | Decision | Nil or unknown means |
|---|---|---|
| `internal/bot/routeguard.go:114-115` (guardWorld) | route guards (Monastery and the later areas) via `task.routeMercOK` (`internal/task/route.go:210`, `w.HasMerc \|\| (MercKnown && MercAlive)`) | falls back to `d2.FindMerc(s).Alive` from the unit table (`routeguard.go:108`): merc counted only while near the player. This was the Gate 2 bug (`mercwire.go:1222-1226`), fixed by `guardMercHook`. |
| `internal/bot/task.go:367-368` | task World for Andariel and claim gates (`internal/task/claim.go:32-34`: free-Rogue claim only when `!HasMerc && !MercKnown`) | nil: `MercKnown=false`, gate passes (`world.go:179`) |
| `internal/bot/plan.go:101-107` `mercUp()` | picker option `PickOptions.Merc` (row choice) | nil returns false: the stricter no-merc row is taken |
| `cmd/d2bot/boss.go:148-150` | boss `View.MercAlive` from `Fighter.MercState` (set only when `merc.enabled=1`, `mercwire.go:110`) | false: boss stock and merc share assume no merc (`bossstage.go:56`, `internal/boss/encounter.go:437`) |
| `internal/bot/actgate.go:135` | act gate `MercAlive: rt.w.HasMerc` (unit table only, not the hook) | misses a merc away from the player (U: whether that matters, gate cites level offset only) |

The revive decision itself does not read `task.MercAlive`: it reads `mercWire.State()` directly (`mercwire.go:267`).

## 3. Ground truth chain (V on fixtures, live U)

1. d2d dump header: `merc.present` and `merc.dead` flags. Parsed in `internal/d2dsrc/player.go:415-425,460`. d2d drops the unit
   about 120 steps after death but keeps `header.merc_dead`, so a dead merc is still owned (comment cites devctl_dump.hpp; V
   as a source comment, not re-read here).
2. `internal/d2dmerc/d2dmerc.go:84-98` `FromResult`: Known needs `merc.present` in the report (stock d2d without the dump
   verb gives Known=false); Owned = merc extra exists; `Alive = !Dead`; LifePct from `merc.life` only when alive.
3. `merc.AliveHook` (`internal/merc/policy.go:318-326`): returns (Alive, true) only when Known and Owned, else (false, false).
   An unhired merc is "unknown", so no floor is raised while the bot walks to Kashya.
4. `guardMercHook` (`mercwire.go:1227-1245`) wraps it with a 5 s cache (`mercStateTTL`, `mercwire.go:37`).
5. Live proof: `docs/merc-wire.md:14` says V on recorded fixtures through a unix socket; a live dump of a dead merc is U
   (needs the fork dump; not checked here).

## 4. Held 0.1.9 branches (V via `git grep`)

agent/w-mercplayer, w-mercplayer2, w-mercprice: identical assignment sites (`d2dwire.go:100`, `mercwire.go:158`, and
`:167` on w-mercprice after added lines). They inherit main's wiring and add no new writer and no removal. The staged patch
the held w-mercprice staged patch touches only backlog, docs and `internal/task/hiregold_test.go`; it contains
no MercAlive or AliveHook line (V by grep). Fix is therefore not needed to unblock the stack.

## 5. Real gaps (not "never set")

- Unknown is conflated with dead in `mercUp()` (`plan.go:101`) and the boss `View` (`boss.go:148`): an unhired merc, a read
  error or stock d2d (no dump) all read as "no merc", so the stricter rows apply. This is intentional fail-closed (U on
  whether it costs progress on stock d2d).
- `actgate.go:135` uses `HasMerc` (unit table) rather than the hook, so a merc left behind in town is counted dead there.
- The gates design should read `guardMercHook` via `mercUp()`/`task.MercAlive` as the note proposes, but must add a Known
  bit: `(alive, known)` already exists, and `mercUp()` drops `known`.

## 6. Smallest wiring if a farm gate needs it

Nothing new to set. In the farm HeroStats builder call `task.MercAlive()` and map `(alive, known)` to the proposed
`HaveMerc` flag plus `MercAlive`; treat `known=false` as "not read" (fail closed). Add a test with a stub `task.MercAlive`
for a Sorceress and a Paladin (the existing `cmd/d2bot/mercwire_test.go:311` shows the hook under a fake clock). U: live drill.

## Severity

0.1.8 and the 0.1.7 rc: unaffected (V: assignments pre-date both; guardMercHook landed in b02f77cd5, 2026-11-02, tag
didle-v0.1.0 contains it). Held 0.1.9 stack: unaffected. Only the gates design note needs its U corrected.
