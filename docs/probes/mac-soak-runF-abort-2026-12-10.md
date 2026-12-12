# Mac stand-in soak run-F: abort by tripwire 8 (merc), diagnosis and relaunch plan

> status: current note for gate G3 evidence (0.1.6 rc bundle). Read-only diagnosis; nothing on the Mac was started, stopped or changed. Tags: V = read in the run-F files or repo source this session, S = secondary, U = unverified.

## What happened (V `~/macsoak-0.1.6/run-F/out/samples.log`, `d2bot.log*`, `verdict.txt` on the M4)

- Run F: hero Macsoakf Sorceress, rc bundle sha256 `9860ced3...`, bot `1767faa24`, cfg `bfaf8094fdc6`, `DIDLE_DEV=1 SOAK_TAP_S=1200 TRIP_SHIPPED=0`, 8 h planned (48 x 600 s), start 17:37:29 EST.
- Aborted 21:48:11 EST after 25 of 48 samples: `TRIPWIRE: merc: no merc hired 1802s after Blood Raven died (merc none)`; trip line `merc=none def=20 br=1796955488` (br = 21:18:08 EST). Verdict: criteria 1-7 and 9 PASS, 8 FAIL; deaths 0, max RSS 1,015,680 kB, clvl 10 at the stop (h4 clvl 9 is record-only).
- Bot log: Blood Raven killed 21:09:45 EST (`blood raven: attempt 1/3 end(killed)`, clvl 9). The sampler only wrote `br.first` at 21:18:08 (it looks at the bot log at sample time), so the real gap was about 38 min, the tripwire counted 30 min from the sample.
- After the kill the bot was in the Rogue Encampment at least at 21:27 (shop, chores) and 21:29:57. The string `merc: claiming the free rogue` and `merc: claim` appear nowhere in `d2bot.log`, `.1`, `.2` (V grep). Every 10 min the bot logged `merc: none at clvl N (Sorceress): act 1 rogue hire free rogue pending; no hire window reader wired, so no paid hire can happen`, from minute 0 to the abort (V). `zone entry` kept `"merc":"none"`.

## (1) Why no merc

- The paid hire is impossible by design: `internal/merc/policy.go` `ShouldHire` returns `free rogue pending` for an Act 1 Rogue until Blood Raven is skipped for good, and `d2dmerc.ErrNoOffers` says d2d has no hire window reader (V source). `merc: gold farm on need=...` lines are the policy asking for gold for a hire that cannot happen (S; the gold farm toggles on and off in the log).
- The only route is the free claim: `rogueClaimStep` in `internal/bot/leveling.go` (V source). It logs `merc: claiming the free rogue` before acting, and it returns silently when any of these holds: `Task.ClaimMerc` nil, `merc.enabled` 0 (default 1, V docs/knobs.md), not in the Rogue Encampment, difficulty not Normal, `r.merc.known` set, or `questObjectiveMet(QBurial)` is not (met and known) (needs `Task.QuestsLive` and a readable quest word). It is only called from `claimStep` in town when `c.spec.camp == nil` after the gear step (V `internal/bot/goal.go:86`).
- Which of those gates held in run F cannot be read from the log, because the failing path logs nothing (U). Candidates in order of my suspicion: the QBurial quest word never reads `StageCleared` on the d2d source (Blood Raven kill is logged by the boss runner, not by the quest word), `claimStep` not reached in this goal spec, or `r.merc.known` set from the "none" read. Needs a live probe or a debug log line to decide; not done (no live access in this task).
- Why earlier runs passed tripwire 8 (V `docs/probes/linux-soak-0.1.6-rc-bound-2026-12-10.md`, `macsoak-run-E-note`): run C ran the shipped config (`TRIP_SHIPPED=1` skips merc), the Linux stand-in run D stopped at 4 h by the h4 floor at clvl 9 before Blood Raven (here Blood Raven fell at 3 h 32 min at clvl 9, S). So F is the first stand-in soak to pass Blood Raven; tripwire 8 had never been exercised against a real claim. The 12-09 note in `tools/macsoak.sh` itself says the merc was `none` at 2 h 14 with no Blood Raven attempt (V).
- The free-Rogue claim did work live in earlier docs with the memory reader (V `docs/probes/sorceress-rerun3-2026-12-01.md`, `sorceress-quests-proof-2026-12-02.md`, `merc-revive-live-checklist.md` mention `claim verified`; I did not re-read them for the d2d backend), so a d2d-only gap is plausible (U).

## (2) Defect or harness mismatch

Both, and neither blocks 0.1.7 by itself:
- Harness: tripwire 8 (`TRIP_MERC_GRACE_S`, default 1800) assumes the bot claims the free Rogue in about 30 min after Blood Raven. The owner decision recorded in `docs/process/cut-0.1.7-owner-brief-v2-2026-12-10.md` item 4 (V) says the free Rogue claim is a player action, hiring is manual, and the whole merc rework is 0.1.9, "does NOT touch 0.1.7". The tripwire still encodes the old auto-claim promise. The soak preset does not forbid the merc (`merc.enabled` 1); `merc=none` is the observed state, not a preset switch.
- Probable product gap (U): the rc's auto claim does not fire on the stand-in (d2d) path. It is unobserved before F, silent in the log, and consistent with the 0.1.9 decision to leave it to the player. Record it as a known gap for 0.1.8/0.1.9 (needs a one-line log when `rogueClaimStep` bails; a code change, not part of this task).

## (3) Options for G3

Pass rule for G3 (V `docs/process/cut-0.1.7-evidence-collection-2026-12-10.md` line 60): C passes on `parked=true`; the stand-in counts only as a full 8 h run, all samples, clean stop, no `TRIPWIRE:` line, no FAIL in criteria 1-4, 8, 9.

a) Accept run C alone. Does not meet the written rule (no full stand-in run exists: D at 4 h, E stopped, F at 4 h). Only the owner can waive; the owner rule of 2026-12-10 is not quoted here because I did not find its exact text in the evidence doc (U). Cost: nothing to run, but G3 reads PARTIAL until the owner says so.

b) Relaunch as run G on the same bundle with the merc tripwire waived by environment only: `TRIP_MERC_GRACE_S=999999`. The knob exists at the top of `tools/macsoak.sh` (V: `TRIP_MERC_GRACE_S=${TRIP_MERC_GRACE_S:-1800}`, "environment overrides them"), so no harness code change and no bot change; the bundle bytes stay the same. Everything else (gear, h1, torso, h8 clvl 14, stability criteria) stays armed. Record it in the evidence note as an explicit, owner-visible waiver: "merc tripwire grace set to 999999 s in run G; run F showed the auto claim does not fire (U cause); merc is player-managed until 0.1.9 (owner brief v2 item 4)". Note `--verdict-only` or the evidence script re-judging G later must carry the same env or criterion 8 reads FAIL again (V: verdict comes from the same `tripeval` thresholds).
   - Not recommended: a preset that hires (no hire window reader, the paid hire cannot happen), or `TRIP_SHIPPED=1` (skips gear, h4, h8 too, and parks after 60 min, which would not be an 8 h stand-in).
   - Risk to state: a fresh G will pass Blood Raven at roughly 3 to 4 h again, then sit with `merc none` for the other 4 h; that is the same product state as F and is the point of the waiver.

c) Same as (b) but only if the owner prefers the strict rule: first have an agent add the missing log line to `rogueClaimStep` and fix the claim (0.1.8 scope, hash-changing, new bundle, new soak). Out of reach tonight.

### Recommended: (b), run G

Commands, run on the M4 (user `~`; same pattern as `run-F.sh`, U for the copy steps because I read `run-F.sh` and the directory names, not how F's bundle and game copy were first created). Do not run them until the owner approves the waiver wording; this note starts nothing.

    cd ~/macsoak-0.1.6
    # 1. the same bytes: check the tarball against SHA256SUMS, then expect 9860ced3...
    shasum -a 256 didle-0.1.6-darwin-arm64.tar.gz     # must print 9860ced38cffd8a9781777bede1fcdaad470b29ae0765015be9a67ffaa5b89fc
    mkdir -p run-G/bundle run-G/home run-G/out
    tar -xzf didle-0.1.6-darwin-arm64.tar.gz -C run-G/bundle      # gives run-G/bundle/didle-0.1.6 (same layout as run-F, V ls)
    # 2. the game copy, MPQs only (no F save): copy then delete any Macsoakf* character files
    cp -R "$HOME/Games/Diablo II soak-F" "$HOME/Games/Diablo II soak-G"     # U: remove the Macsoakf.* save files if present
    # 3. the same macsoak.sh as F (6fb9d04fe line; V tools-F/macsoak.sh)
    mkdir -p tools-G && cp tools-F/macsoak.sh tools-G/macsoak.sh
    # 4. launcher: run-F.sh with r=G, n=Macsoakg and the waiver
    sed -e 's/^r=F;/r=G;/' -e 's/n=Macsoakf/n=Macsoakg/' -e 's#tools-F#tools-G#' \
        -e 's/TRIP_SHIPPED=0$/TRIP_SHIPPED=0 TRIP_MERC_GRACE_S=999999/' run-F.sh > run-G.sh
    grep -n "r=G\|Macsoakg\|tools-G\|TRIP_MERC" run-G.sh      # check all four edits landed before starting
    # 5. start under the repo's agent runner (registers it for reaping)
    nohup bash run-G.sh >/dev/null 2>&1 &

Check the `export DIDLE_DEV=1 SOAK_TAP_S=1200 TRIP_SHIPPED=0` line of `run-F.sh` after the sed (it is one line, V): the pattern `TRIP_SHIPPED=0$` matches only if the line ends there; otherwise add `TRIP_MERC_GRACE_S=999999` to the exports by hand. The launch must go through `tools/agentrun.sh <agent> --ttl 32400 -- bash run-G.sh` per AGENTS.md (the earlier runs used agent `macsoak016e`; reuse a new name such as `macsoak016g`).

Timing: start 22:20 EST gives the first sample at 22:30 and a planned end of 06:20 EST on 12-11 (480 min plus the 20 s settle and the stop, S: F started 17:37:29 and planned end 01:37:29). Evidence fetch after that: `MAC_LABRUN_HOST=<mac worker> STANDIN_RUN=G tools/macsoak-gate-evidence.sh --fetch`, then `tools/macsoak-gate-evidence.sh ~/.cache/g3prep/final/run-C ~/.cache/g3prep/final/run-G` with the waiver written in the note.

## Slot and capacity on the M4 (V live check 22:00 EST)

- No bundle process of F is left (`didle`, `d2d`, `d2bot` all gone, V `ps`); load average was 17 on 10 cores from a Slint renderer experiment in `~/maclab/slintmac` (not ours), which can slow the bot and push clvl below the hard h1 floor (clvl 4 at 60 min) or the h8 floor (clvl 14; Linux plateau runs reached 13, V) (S).
- Free disk on the data volume 13 GiB (98% used): run F logs were 22 MB and RSS about 1 GB; G needs the game copy (MPQs, size not measured, U) plus the bundle. Enough, but delete `Diablo II soak-D` and `soak-E` copies only with the owner's go.
- The earned Paladin run 3801 was not visible in `ps` at 22:00 under the patterns used (didle, d2d, d2bot, macsoak); I could not confirm whether it is queued or running (U). The act2m4 launcher keys on run-C and run-D "stop exit" (V run-E note), so run G does not delay it; two game instances at once is the question to ask whoever owns run 3801 (one game per instance rule, one core each, S: capacity says one core per instance).
- Run F's `out/` and `home/` stay as the record of this abort; G must not reuse them.

## Open questions

1. Owner: waive the merc tripwire for run G by environment (option b), or accept C and write G3 PARTIAL (option a)?
2. Which `rogueClaimStep` gate held in run F (needs a probe or a log line; belongs to a code task for 0.1.8/0.1.9)?
3. Is the M4 free for a second game instance while earned run 3801 is active?
