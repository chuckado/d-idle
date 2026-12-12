# Gear cache schema 2: what it is, what it adds, how to regenerate (2026-12-10)

> status: plan, docs only (TASK-54000). Tags: V = read or run by the author this session (how given), S = secondary (earlier note, branch commit message), U = inferred. Extends `docs/research/gear-schema2-reextract-2026-12-10.md` (same facts, plus the fallback commit, timing and cards).

## 1. What the gear cache is
- V (`internal/gear/tables.go:18-23`): the "gear cache" is the set `gear.json`, `armor.json`, `stamp.json` under `$D2_TABLES_DIR` or `<user cache>/d2lod/tables` (`tables.go:34-40`). It is NOT in the repo and NOT embedded (user MPQ data, THIRD_PARTY.md). `main` has `const tablesSchema = 1` (`tables.go:23`).
- V (`tables.go:124`, `cmd/d2tables/main.go:18-21`): the only generator is `ExtractTables`, run by `go run ./cmd/d2tables --data <dir> [--out <dir>] [--force]` (flags default to `D2_DATA_DIR` / `D2_TABLES_DIR`). It reads itemtypes, weapons, misc, armor, skills, charstats from Patch_D2 over d2exp over d2data and writes stamp.json last.
- V (`tables.go:101-120`): `TablesCurrent` is false on a missing stamp, a schema != `tablesSchema`, any archive size change, or a different Patch_D2 hash. V (`tables.go:409-414`): `loadTables` re-extracts when `D2_DATA_DIR` is set and the cache is not current; without `D2_DATA_DIR` it reads the old cache as is. V (`cmd/d2bot/main.go:267-268`): the app sets `D2_DATA_DIR` from the d2d data dir, so installed apps self-heal; bare test runs and hosts without it do not.

## 2. What schema 2 adds
- V (branch diff `git diff origin/main agent/w-dualwield -- internal/gear`): `tablesSchema = 2`; `skillRow` gains `ItypeB`/`EtypeB` (JSON `itypeb`/`etypeb`) from skills.txt `itypeb1..3` / `etypeb1..2`. Nothing else moves: new fields only.
- The rule that needs them (the answer to "which field"): skills.txt has a second-hand item-type set. V (branch `gear.SkillHandsOK` doc comment, S decomp80 `FUN_00643f80`): one hand fits set a, the other set b, either way round, item types only, so a two-hand sword counts as one-handed; no separate handedness, melee or thrown flag is needed (the types `mele`, `thro`, `h2h` are values of itypeb).
- V (earlier note section 3, scratch extraction): 5 of 210 skill rows have itypeb: Barbarian Double Swing (mele), Double Throw (thro), Frenzy (mele); Assassin Dragon Claw and Weapon Block (h2h). All etypeb empty.
- Schema 1 lacks the column, so `SkillUsable` checks only the main hand (itypea); Frenzy with a shield would pass.

## 3. The schema-1 fallback (e704dddb8, agent/w-dualwield)
- V (`git show e704dddb8 -- internal/gear/tables.go`): when `cacheSchema(cacheDir) < 2` (missing or unreadable stamp counts as 1), `applyLegacyPairs` copies itypea/etypea into itypeb/etypeb for skill ids 133 (Double Swing), 140 (Double Throw), 147 (Frenzy) and logs one line `gear tables schema 1: using the built-in dual-wield fallback; run d2tables --force`. A schema-2 cache never gets the fallback (test `TestSchema2CacheUsesItypeB`).
- U, gap: the fallback covers the three Barbarian ids only. Dragon Claw and Weapon Block (Assassin) get no pair check on a schema-1 cache, but did on a re-extracted one. On main today neither has one, so no regression, only a difference between caches. Re-extraction is for exactness and for Assassin; that matches the stack plan row ("only for exactness", `docs/process/cut-0.1.9-stack-plan-2026-12-10.md:22`).
- V (stack plan l.11, l.22): the 0.1.9 stack plan lists the fallback as built and the re-extraction as not started, with "is the gear table among the 96 hashed files? not checked" as U. Checked below.

## 4. Extraction: where, inputs, reproducibility, cost
- Inputs: `d2data.mpq`, `d2exp.mpq`, `Patch_D2.mpq` of the player's 1.14d install (V: present in the lab data dir). No network, no running game.
- V (run this session, `nice go run ./cmd/d2tables --data <lab data dir> --out <scratch> --force` from this tree, schema 1): wall time 1.3 s including `go run` compile; wrote gear.json 102371 B, armor.json 48226 B, stamp.json 342 B. Scratch deleted.
- Reproducible offline: yes, deterministic from the three archives (stamp records sizes and SHA256; `TablesCurrent` keys on sizes + Patch_D2 hash). S (earlier note): armor.json byte-identical across schemas.
- U: nothing is committed per host; each host (worker hosts, CI, packaged app) has its own cache, so "regenerate" means once per host, not a repo change.

## 5. Hash impact
- V (`internal/effcfg/effcfg.go:88`, `:379-395`): `tables_hash` is a SHA-256 over `plandata.FS` (the embedded plan data) only. The gear cache is not read by it. Answers the stack plan's U: the gear table is NOT among the hashed files.
- S (earlier note, run `cmd/effcfg --app`): config hash `bfaf8094fdc6`, tables_hash `013b1325d246`, identical with schema-1 and schema-2 `D2_TABLES_DIR`. So re-extraction is hash-neutral; the behaviour change (Barbarian shield kits can no longer pick Frenzy) is by design and arrives with the code, not the cache.

## 6. Expected diff size
- S (earlier note): gear.json 102371 -> 107439 B (+5068 B, +5%); armor.json unchanged; all 210 skill rows gain the keys `itypeb` and `etypeb` (empty on 205). With the two keys dropped every row equals schema 1. Nothing is committed to git, so the "diff" is local to each cache.

## 7. Plan and migration
1. Land code (card A): `tablesSchema = 2` plus the extractor fields and the fallback, as on the branch. Readers accept both: schema 1 loads and gets the fallback, schema 2 uses itypeb; unknown higher schema is U (today `TablesCurrent` treats any mismatch as stale and re-extracts; a downgraded binary reading a schema-3 cache with no data dir would just ignore unknown fields, V by encoding/json behaviour, U for this repo).
2. Regenerate on each host (card B, ops): `go run ./cmd/d2tables --data <mpq dir> --force` (every worker host, the CI cache dir, mac dev). Check `cat $D2_TABLES_DIR/stamp.json` shows `"schema": 2` and the log line above no longer appears.
3. Guard (card C, optional): make a schema-1 cache with no `D2_DATA_DIR` loud (the one log line exists; escalate to a start-of-run warning in `cmd/d2bot` and in the tier validator) so no gate counts on a stale cache.
4. Extend the fallback or retire it (card D): once all hosts are schema 2 and CI proves it, keep the fallback one release, then delete `legacyPairIDs`.
- Untrusted cache: V (earlier note section 3 side note) the default user-cache gear.json has itypeb keys but a schema-1 stamp and 207 differing rows; re-run `d2tables --force` there before trusting any result.

## 8. Tests
- Exists on the branch (V names from the diff): `TestSchema1CacheKeepsTheDualWieldGate`, `TestSchema2CacheUsesItypeB`, `TestSkillUsableNeedsBothHands`, combat `TestDualWieldSkillsNeedAPair`, `TestGearFilterBarbarianDoubleSwing`, scenario `TestCheckTierMainAttackNamedError`.
- Add: extractor fixture test with made-up skill rows carrying itypeb (`internal/gear/fixture_test.go` pattern, `t.Setenv("D2_TABLES_DIR", ...)`, l.120); a two-build check (Barbarian Frenzy and Assassin Dragon Claw) on a schema-2 fixture; a stale-stamp test (`TablesCurrent` false for schema 1 once the constant is 2); a skip-guarded real-MPQ test (like `legacy_test.go`, needs `D2_DATA_DIR`) asserting the 5 itypeb rows; a test that effcfg `tables_hash` does not change when `D2_TABLES_DIR` changes.
- Per package only (`go test -p 1 ./internal/gear ./internal/combat ./internal/scenario`), whole-repo on the worker host.

## 9. Cards
| id | title | owns | size |
|---|---|---|---|
| A | gear schema 2: extractor itypeb/etypeb, schema constant, schema-1 fallback (land the w-dualwield gear part) | internal/gear/tables.go, internal/gear/*_test.go | S |
| B | regenerate the gear cache on every host and CI; record stamp schema 2 | docs/process/gear-cache-regen.md (new) | S (ops) |
| C | loud stale-cache warning when schema 1 and no data dir (start-of-run and tier validator) | cmd/d2bot, internal/scenario | S |
| D | retire the legacy pair fallback after one release | internal/gear/tables.go | XS |
| E | hash-neutrality test (tables_hash vs D2_TABLES_DIR) | internal/effcfg/*_test.go | XS |

## 10. Open questions
- Does 0.1.9 want A without the combat change? A alone is behaviour-neutral for Barbarian (fallback) and adds Assassin pair rules on re-extraction only; U whether that is wanted (not on a card).
- Mac and Windows packaged apps: V that the app sets `D2_DATA_DIR`; U that every packaged path has the MPQs in that dir.
