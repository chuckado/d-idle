# Run labels: Unverified, Verified from gate, Verified, Earned

> status: current (owner decision 2026-12-06, card runlabels). Code: `internal/scenario/runlabel.go`. The internal enums (EARNED, SETUP-EQUIPPED, CHEATED, IMPOSSIBLE, the OFFICIAL/DRYRUN/EXPLORATORY label) are unchanged; the labels below are the DISPLAY words derived from them. Wording rules of a claim: [labels-and-claims.md](labels-and-claims.md).

## 1. The labels
Every run result and report prints exactly one. Four since 2026-12-08 (section 6): Unverified, Verified from gate, Verified, Earned.

| label | when | used for |
|---|---|---|
| **Unverified** | Any run that lacks a runner judgment or has any write after the start. Also any CHEATED or IMPOSSIBLE run, a run on an unregistered seed, a dirty tree, a commit not on origin/main, or a result that predates the labels. | Nothing: the claim is the reporter's word and carries no weight. |
| **Verified** (kit) | Clean (below), declared item set: a fixed gear tier (`pre.gear_tier`, `data/gearTiers/<class>.json`) with the worn set confirmed at the run start. Removes drop randomness. | Proving bot behaviour (skill use, pathfinding, "can the bot make it from the start of an act to the finish") and THE comparison when tuning bot behaviour. Maps roughly to the old SETUP-EQUIPPED. |
| **Verified from gate** | Clean (below), setup is a declared fixed gate-state profile (`pre.gate_profile`, tag SETUP-GATE): the gear tier plus level, merc, quest words, waypoints, purse and belt, all written BEFORE the start, identical every run, named in the run record (`gate_profile=<name>`), worn set confirmed at the start. Section 6. | The gate-state certification rows (kit-solid at the gate). Below Verified, above Unverified; reported on its own line, never counted as Verified. |
| **Earned** (play) | Clean (below), a fresh hero or an EARNED-chain save, no premade item set, items only from play, and the bot equips the best drops by a scored comparison: `resource.gearDecisions` 1 and `leveler.gearScore` 1 (internal/gearscore; any scored comparison on the run's own items qualifies). | Overall balance, human-like timings, meta. Maps to the old EARNED, now with the equip requirement. |

Clean means all of: a runner judgment (GREEN or RED; for an official row the record's own verdict; BLOCKED, VOID and PENDING are not judged), zero writes after the start (`writes after start: 0`, observed; unknown is not zero), a registered seed (listed under a `seeds` key, at any depth, in `data/seeds/heldout.json` or `data/seeds/heldout.d/*.json`; the numeric held-out range (1000 and up) does NOT register a seed for the label, an unlisted four-digit seed is Unverified with the reason `seed not registered`; the OFFICIAL axis keeps its own range rule), a clean tree (runner git status and a clean bot binary) and a commit on origin/main.

An EARNED hero without the scored-equip policy, or an EARNED hero that went through a gear verb, is Unverified (it is neither a declared kit nor an earned equip run). The reason is printed.

## 2. The separate axis
OFFICIAL, DRYRUN and EXPLORATORY (official rows: registered seed, clean commit on main, real engine commit and data version, `official.go`) stay a separate axis printed after the label: "Verified, OFFICIAL". It never changes the label. A release claim is e.g. "Verified, OFFICIAL"; a non-official row prints the label alone.

## 3. Mapping from the old words
| internal (unchanged, still parsed) | display |
|---|---|
| CHEATED, IMPOSSIBLE, SETUP, UNBUILT tag | Unverified |
| SETUP-EQUIPPED tag, `gear_tier=`, clean | Verified |
| SETUP-GATE tag, `gear_tier=` and `gate_profile=`, clean | Verified from gate |
| EARNED tag, clean, `gearDecisions` and `gearScore` on | Earned |
| EARNED tag, clean, no scored-equip policy | Unverified (reason printed) |
| any tag, writes after start above 0 or unknown | Unverified |
| status BLOCKED, VOID, PENDING | Unverified |

Where it shows: `d2scenario report` (LABEL column), the ledger line (`run_label`, derived, optional on old lines), `Result.Basis` (`label_basis`: equip policy, seed registered, tree clean, on main) in the result JSON. Results without `label_basis` are Unverified by rule. The runner reads the register from the git root of the checkout it runs in (`exec-one` runs `runBasis` there). A mirror without `.git` (the Mac and Windows labs, `tools/labmac.sh run`, `tools/labwin.sh run`) has no git root, so the dispatcher ships the facts instead (next section); with neither, there are no register bytes, the tree is not clean and the run is Unverified.

### Mirrors without .git (MIRROR_FACTS.json)
`tools/mirrorfacts.sh` runs on the dispatching side, where git works, just before the mirror is sent, and writes `MIRROR_FACTS.json` at the repo root: `commit` (HEAD), `clean` (`git status --porcelain` empty, untracked files count), `on_main` (HEAD is an ancestor of origin/main after a fetch; false when the fetch fails), `register_hash` (sha256 over the sorted `sha256  path` lines of `data/seeds/heldout.json` and `heldout.d/*.json`) and `facts_hash` (sha256 of `commit|clean|on_main|register_hash`). The file is gitignored (it never dirties the tree) and sent explicitly (`labrun --send`; the tar of `labwin.sh`). It never claims clean or on_main it did not see.

When no git root exists, `runBasis` finds `MIRROR_FACTS.json` upward from `-dir` and checks it: the file must parse, `facts_hash` must match its fields, and the register files in the mirror must hash to `register_hash`. Anything else gives a basis that is not clean with no register (Unverified, `Basis.note` says why: stale or edited facts, an edited register). A dirty dispatching tree or a commit off origin/main stays Unverified with that reason. `label_basis.source` is `git` or `mirror`.

Residual limits, stated plainly: the facts are the dispatcher's statement, not a signature (the hash only catches a stale file, an accident and a hand edit that forgets the hash). The run and the bot can write inside the mirror, so a process that recomputes both hashes could forge the file; the label is as honest as the lab account is. The code itself is not hashed on the lab side: `commit` says which commit the dispatcher had checked out and clean, and the mirror is a copy of that tree taken a moment later (an edit between the facts and the rsync is not seen). A file left over from an older launch is caught only through the register hash, so the dispatchers rewrite it on every launch. The OFFICIAL path (`labmac.sh official`) does not use this file: it clones a bundle and has a real git root.

## 4. Rules
- A label is computed by the runner from the result, never typed by an author. The ledger's `setup` tag stays the internal truth.
- Release mapping: "solid against d2d" rests on Verified results; the standalone-app claim also needs Earned.
- Earned results are reported with confidence intervals (drop randomness widens them). The 8-of-10 pass rule stays on strict Verified until Earned has enough data; "Verified from gate" never counts toward it (section 6).
- Quote an old word (EARNED, SETUP-EQUIPPED) only as the internal tag; say Verified or Earned in a claim.

## 5. Declared fixed-kit write (user decision 2026-12-08, option B, card labelrows2)
A declared fixed-kit write counts as Verified, not CHEATED: the gear tier (`pre.gear_tier`, tag SETUP-EQUIPPED) is ALL that is written before the start and nothing is written after (`writes after start: 0`). The rule already lives in `internal/scenario/setup.go` (`gearLabel != "" && !cheated && !otherWrites`) and `RunLabelOf`; no code change was needed. Any other setup write (level, purse, items beyond the kit, skills, merc, quests, waypoints, belt) still tags CHEATED and prints Unverified, and any gameplay write after the start is still CHEATED. Tests: `internal/scenario/labelrows_test.go` (Sorceress and Paladin, shipped official ledger fixtures). Past ledger lines need no regeneration: the label is derived and no line was wrongly tagged.

## 6. Verified from gate (user decision 2026-12-08, "Approved verified from gate", card vfromgate)
Verified stays strict: a fixed gear tier only, or a played/earned save, nothing else written, nothing written after the start. A SEPARATE tier named exactly "Verified from gate" is for runs whose setup is a declared fixed gate-state profile: `pre.gate_profile` names it (needs `pre.gear_tier`), and the row may set only level, purse (and stash), merc and merc level, quest words, waypoints, belt, board, full life and `kit_extra` besides the tier (hero_profile banked or played; the gate state is the same every run). Code: `internal/scenario/gateprofile.go` (`gateFieldsOnly`), `setup.go` (tag SETUP-GATE plus `gear_tier=` and `gate_profile=`), `runlabel.go` (`RunVerifiedFromGate`), `ledger.go` (the line needs `writes_after_start` 0, `worn_start_ok`, both tags).

- Ranking: Verified > Verified from gate > Unverified. It needs every clean condition of section 1 (judgment, `writes after start: 0` observed, registered seed, clean tree, commit on origin/main, worn set confirmed).
- Anything else stays as before: a pre write outside the profile (items beyond the kit, skills, stats, hand binds, difficulty, position, life percent, ether, vault), a row without `gate_profile`, or any gameplay write after the start is Unverified, and the ledger tag is CHEATED.
- Release gate: the Verified 8-of-10 rule (`release_rule`, labels-and-claims.md) needs STRICT Verified results. "Verified from gate" results are reported on a separate line ("Verified from gate: N of M") and are never added to the Verified count nor quoted as "Verified".
- The existing official town rows do not declare a profile yet, so they still read Unverified until a data card adds `gate_profile` to them (and refreshes the Proving Ground setup golden files) and reruns on fresh registered seeds; no past line is relabelled.

- Baseline note (2026-12-16, coordinator): baselines taken up to 2026-12-16, including the 12-16 earned Andariel drain (deaths 41/37, boss-run 44/36), ran with `items.ladderRunewords` 0. From the merge of ladderrw on, d2d starts get `--ladder-runewords` unless a scenario sets the knob to 0; a comparison across that line must say so.
