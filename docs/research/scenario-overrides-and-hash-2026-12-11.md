# Scenario knob overrides and the app config hash (bfaf8094fdc6)

> status: research note, 2026-12-11, docs only, nothing run (no go build/test/run; `cmd/effcfg` not executed, load was above 4). Branch agent/archash, card archash. Tags: V = read in the code or doc at the cited file:line, U = reasoned, not run.

## Answer first

1. A scenario or env knob override is NOT part of the app hash `bfaf8094fdc6`. That hash is `effcfg --app` (mode `app`), which never reads scenario rows or `D2SCEN_KNOBS`. Overrides ARE part of a separate per-row scenario hash (mode `scenario`), recorded in each result.
2. The run record shows the arm: the result JSON carries `config_hash` and a `<result>.effcfg.json` dump listing every knob with its source layer (`scenario-row`, `env D2SCEN_KNOBS`). Run labels (Earned) ignore knob values except the two gear knobs; a softened arm stays Earned if the other rules hold.
3. Smallest safe arm for 0.1.8: a new scenario row (copy of the `-recert` row with `trigger.knobs`) or `D2SCEN_KNOBS=` in the environment of `andyrecert.sh run`. Both leave `bfaf8094fdc6` untouched. 0.1.9 deathrules, which changes defaults or presets, changes the app hash and needs new pins (below).

## 1. What the app hash covers

- `cmd/effcfg --app` sets `in.Mode = effcfg.ModeApp` and calls `effcfg.Resolve` (cmd/effcfg/main.go: the `case *app && !*lab && *row == ""` branch, then `effcfg.Resolve(in)`). V
- In app mode the layers are only `apppreset.PlayerTuning` then `apppreset.DIdleTuning` (internal/effcfg/effcfg.go:144-147), plus optional `--config` and `--state DIR` tuning.json layers (effcfg.go:221-239). `--app --check` passes neither. V
- Scenario rows are loaded only for `--scenario ROW` (cmd/effcfg/main.go, the `*row != ""` branch loads `scenarios/`); app mode never touches `tools/provingground/scenarios`. `D2SCEN_KNOBS` is read only in the `ModeLab, ModeScenario` case (effcfg.go:204). V
- `applyLayers` starts from `env.DefaultTuning()`, applies layers, then emits EVERY registered knob with its value and source (effcfg.go:333-361). So the app hash includes the default of every knob. Consequence: adding a new knob (even dark, default 0) or changing any default changes the app hash; overriding an existing knob in a scenario row does not. V for the mechanism, U for "adding a knob changes it" (not run).
- `hash()` is sha256 of the JSON of the whole Config minus `Hash` and `Warnings`, first 12 hex (effcfg.go:406-412). Config includes mode, row, overlay, engine pin and argv, knobs, env, plan tables hash, unlocks (effcfg.go:101-114). V
- `D2BOT_RUN` / `D2D_MEASURED_RUN` in the shell only add a warning and are not hashed (effcfg.go:152-156; docs/process/effective-config.md:24). `tools/night.sh` and the precheck also run it with `env -u D2BOT_RUN` (night.sh:21, night-precheck.sh:12). V
- Where `bfaf8094fdc6` is pinned and checked: `release/gates.json:3`, `tools/night.sh:20,81-82` (`night.sh pin` greps the effcfg output for it and dies otherwise), `tools/night-precheck.sh:12,45-46` (GO or NO-GO row), ADR 0037 item 5 (docs/adr/0037-release-gates-and-night-window.md:20). All of them run `effcfg --app --check` in the night worktree; none looks at scenario results. V
- Not covered by the hash: shipped Go code and most embedded data (effective-config.md:24; the report-only ship digest is separate). V

## 2. How a scenario or arm override is recorded

- Per-row hash: `d2scenario run` calls `writeEffectiveConfig` (cmd/d2scenario/run.go:335, 1522-1541), which resolves `ModeScenario` for the row and class and writes `<result>.effcfg.json`; `Result.ConfigHash` and `ConfigDump` are in the result JSON (internal/scenario/result.go:58-62). V
- That resolve includes the row's `trigger.knobs` as layer `scenario-row` (effcfg.go:165-201 via `su.Tuning`) and `D2SCEN_KNOBS` as layer `env D2SCEN_KNOBS` (effcfg.go:203-209; parser internal/scenario/d2dargs.go:67-80, numbers only, other tokens silently ignored). The dump's `env` map also records the raw `D2SCEN_KNOBS` string (effcfg.go:210-213, `BehaviourEnv` at :113). So a reader can see the arm in the dump and the per-row hash differs from the control row's. V
- The scenario hash can never equal the app hash: `mode` and `row` are inside it and the layers differ. Nothing compares the two, so a scenario run is never "wrong config" against `bfaf8094fdc6`. I found no "wrong config" flag string in tools, cmd, internal or the process docs (grep `wrong config` empty); the only config-mismatch guards are the `night.sh pin` / precheck greps above and the labdriver per-job hash check (tools/labdriver/core.py:300-302), which compares a job's own resolved config, not the app pin. V (grep) / U (labdriver semantic only skimmed).
- Run labels: `Result.Basis` records `GearDecisions`, `GearScore` (from knobs incl. row and env), seed registered, tree clean, on main (cmd/d2scenario/run.go:1488-1517, `runBasis` merges `Trigger.Knobs` and `D2SCEN_KNOBS`). Earned needs a runner judgment, zero writes after start, registered seed, clean tree on origin/main, plus `resource.gearDecisions` 1 and `leveler.gearScore` 1 (docs/process/run-labels.md:13,15,28). Other knobs such as `route.kitRelaxMin`, `route.roadFloorsOff`, `quests.andarielGateLevel` do not change the label. So an arm stays Earned, but the label says nothing about the arm; only the dump, the row id and the row `notes` do. V
- The existing arms say "Not an official row" in their notes (e.g. `level.fresh-andariel-b-andy11`, tools/provingground/scenarios/levelfresh.json:2215, knob `quests.andarielGateLevel` 11 at ~2200; `route.roadFloorsOff` arm at :723/:740). Two real knobs exist today: `route.kitRelaxMin` (internal/env/tuning_route.go:138) and `route.roadFloorsOff` (:142). V
- `D2SCEN_TAPSKIP` is not in `BehaviourEnv` and not hashed. It is exported by the harness and recorded only as a `tapskip` line in `$W/RUN.txt` (tools/provingground/andyrecert.sh:14-16, 79-80, 84) and in the tap log (cmd/d2scenario/run.go:995). A tapskip arm is therefore visible in RUN.txt, not in `config_hash`. V

## 3. Smallest safe softened-rules arm for the 0.1.8 night rows

The recert queue runs rows `level.fresh-andariel-sorc-b-recert` and `level.fresh-andariel-b-recert` (andyrecert.sh:45). Options, safest first:

1. New scenario row `...-recert-soft` that copies the recert row and adds `trigger.knobs` (`route.kitRelaxMin` 5, `route.roadFloorsOff` 1), with a registered seed, `notes` saying "arm, not official", plus a tier map entry like the andy11 rows in tiers.json:1839-1848. Adding a row changes no app input, so `effcfg --app` stays `bfaf8094fdc6` (U: not run; the app mode reads no scenario file, per section 1). The night worktree follows origin/main (night.sh:76-80), so the row must be merged before 22:00 pin, and the merge must not touch `internal/apppreset`, the knob table defaults, `internal/plandata`, `release/fork-pins.json` or `release/features.json`.
2. No repo change: `D2SCEN_KNOBS="route.kitRelaxMin=5,route.roadFloorsOff=1"` exported when calling `andyrecert.sh run ROW CLASS SEED`. The run inherits env (andyrecert.sh run block uses `run.sh` in the same shell; U that `run.sh` forwards the env to `d2scenario`, `runBasis` and effcfg both read `os.Getenv`, so the dump records it either way). Downside: the row id equals the control, so only the dump and the `env` map tell them apart; use a distinct `ANDY_OUT` and say so in RUN.txt notes. `andyrecert.py report` groups by row and seed and does not read config_hash (grep of andyrecert.py found no hash use), so an env arm could be pooled with controls by accident: prefer option 1 or a separate `--out` dir.
3. Do NOT put the arm into `apppreset`, a default in `tuning_route.go`, or `release/features.json`: that changes `bfaf8094fdc6`.

For the evidence line, record in the probe doc: row id, `config_hash` from the result JSON, the dump path, `D2SCEN_TAPSKIP` from RUN.txt, and "app hash bfaf8094fdc6 unchanged (precheck GO)". Do not label arm kills as G1 evidence: G1 counts recert rows (andyrecert.py, "8 or more Earned kills of 10 valid runs per class").

## 4. What the 0.1.9 deathrules branch needs

If agent/deathrules changes a default, a preset knob or adds a knob (even dark), the app hash changes (section 1). Per release/gates.json:3 ("bump it in the same commit that changes the shipped config") and ADR 0037 item 5 (evidence bound to a hash carries over only while it is unchanged), it needs, in the branch:

- New hash from `go run ./cmd/effcfg --app --check` (run on the worker host, not now), written to `release/gates.json` `config_hash` and to `NIGHT_CFG`, `NIGHT_SOAK_CFG` (night.sh:20,24) and `PC_CFG` (night-precheck.sh:12), plus `NIGHT_BASE`/`NIGHT_SOAK_TAG` and `PC_PIN` for the new commit. Also `features.json` rows if a feature is advertised.
- Fresh recert rows: the old G1 table, soaks and gate evidence are bound to bfaf8094fdc6 and 1767faa24 and do not carry over; the Andariel table, G2 and G3 soaks and G4 smoke rerun on the new commit and hash.
- The scenario per-row hashes of the new recert rows will also change (they include every default); pool results only with the same `config_hash` (effective-config.md:31).
- If deathrules is meant to be a toggle rather than a default, shipping it dark as a new knob still changes the app hash (a new default row), which is the ADR 0037 "config-hash-changing branches held until after the cut" case.

## Open questions

- Not run: `effcfg --app --check` before and after adding a scenario row (expect identical; U). The owner can confirm with one run when load allows.
- Whether `tools/provingground/run.sh` forwards `D2SCEN_KNOBS` and `D2SCEN_TAPSKIP` unchanged (TAPSKIP is documented as exported by andyrecert.sh; KNOBS forwarding not read).
