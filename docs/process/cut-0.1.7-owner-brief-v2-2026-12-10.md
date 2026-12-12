# Owner brief v2: cut stable 0.1.7 (2026-12-10 night, for the morning of 12-11)

> status: decision page, docs only, nothing run by the author. Replaces [v1](cut-0.1.7-owner-brief-2026-12-10.md) (gate table and decisions 1-8 there still hold unless changed below). Tags: V = read in the named file on origin/main this session, S = derived, U = unverified or from the brief. Classic 1.14d. Times EST. Card 52700.

## 1. What changed since v1

1. **G1 meaning** (V [g1-recert-meaning](../probes/g1-recert-meaning-2026-12-10.md)). Recert rows start at fresh clvl 1: no kit, no gold, no potions, no merc, zero setup writes, label Earned only (never Verified). MET is therefore the strong claim. Owner chose 2026-12-10: "run tonight as is, word honestly" (U: from the brief, no file records it).
   - The two earned Act 2 stalls (0 kills in 11 attempts each) are a **harness bug**, not a product signal (V [earned-hero-broke](../research/earned-hero-broke-2026-12-10.md)): the stand-in tapper re-tapped the optional Smith quest (Tools of the Trade) 16 to 19 times, burning 23 to 25k gold on restocks and merc revives. Fix `agent/w-tapskip` 6223c05b7 (U: hash from the brief) is held for the post-pin queue, so tonight's recert rows run WITHOUT it. A miss tonight can still be harness-shaped; read the run logs before calling it a product miss (S).
   - The coordinator's odds statement in g1meaning ("below even" that both classes reach 8 of 10) is a judgment, no model behind it (U).
   - **Exact wording.** MET: "G1 MET: on engine e882f88b, N of 10 fresh heroes per class (Paladin, Sorceress) killed Andariel in Normal with no setup writes, no starting kit, no merc, items and potions only from play (label Earned, writes after start 0). Other classes are not covered." PARTIAL: "An earned hero does not yet reliably kill Andariel on the shipped engine (K of M)." Never write "with the standard setup kit" and never quote a bare "GATE G1: MET". Open: the 8-of-10 rule text in decisions 2026-12-06/08 names strict Verified; confirm once that Earned counts (V g1meaning section 2).
   - Plumbing to check before 00:00 (V g1meaning section 5): four stale empty `level.fresh-andariel-sorc-b-recert-6110..6113.claim` dirs make Sorceress INCOMPLETE (max 6 valid runs) until removed; a dirty drain checkout turns every run Unverified (U whether handled).
2. **G2/G3**: Mac run F hit the record-only h4 tripwire "clvl 9 < 10" at 21:38 (U: from the brief). The soak continues; the floor is record-only by ADR 0037 item 4 (V v1). Pace shortfall, not stability: v1 decision 4 applies (C plus F counts; F may be waived on pace only, with a quote). Check the F evidence file after 01:37.
3. **Upstream** (V `docs/upstream/drafts/baal-credit-pr1041.md`, task 51603 result line): Baal credit PR #1041 is posted under standing approval; CodeRabbit round 1 gave 1 valid finding (fixed, ca68cfa0d, test ok on the worker host) and 1 rejected with a reason. The Gidbinn PR candidate **FAILED** independent verification and is dropped (V [gidbinn-pr-verification](../probes/gidbinn-pr-verification-2026-12-10.md)): its central claim ("runs for every monster that dies") is false, only class-407 units carry quest record 0x11; the oracle fixture caused the 5 "before" mismatches; the patch let more than one Gidbinn drop. Lessons: verify the oracle fixture against game.exe's own binding before trusting a before/after count; check one-shot behaviour. The pack-size (3 to 6 vs 2 to 7) candidate stays separate. Nothing for you to do.
4. **Mercenary decisions** (V memory `d2-merc-player-managed-until-andariel`, spec `docs/research/merc-player-managed-spec-2026-12-10.md` #2825, U not re-read): the player manages the merc at first; auto revive unlocks at the Andariel kill; the free Rogue claim is a player action; hiring is manual; buy-best auto hire unlocks at the Duriel kill; no grandfathering. All of it is 0.1.9 (hash-changing likely) and does NOT touch 0.1.7.
5. **Native UI** (V [ui-fair-pixel-compare](../research/ui-fair-pixel-compare-2026-12-10.md)): toolkit decision still pending. Fair Mac vs Linux software-render compare: Slint 0 to 20 px differ (0.002 %), Flutter 3 to 4 % differ at 1x (the earlier 64 to 80 % was a GPU-vs-software mismatch). Real Retina and paced-scroll runs need you to unlock the lab Mac console and attach a 2x display (doc, steps for the owner). No action needed for 0.1.7.
6. **0.1.8 Group 1** (V [group1-status](didle-0.1.8-group1-status-2026-12-10.md), [held-merge-rehearsal](held-merge-rehearsal-2026-12-10.md)): 8 held branches unmerged (w-hop, w-act4, w-act3, w-act5, w-seals, w-stairs, w-baalrestart, drillrows); a throwaway rehearsal merged 19 branches in the held order with 2 mechanical test-file conflicts (resolutions recorded), gofmt and vet clean, config `bfaf8094fdc6` unchanged, tests not run. They merge in the post-pin queue, after the 0.1.7 cut, with w-tapskip first. Group 2 (hash-changing, incl. mercs, opener1, andyarms) is 0.1.9.
7. **Your own pending items** (V coordinator-handoff): (a) publish the 0.1.6 rc as a pre-release (needed for the real G5 drill); (b) G5 update drill on a real 0.1.5 client; (c) Neo checklist items 11 and 12: you report them; Tidy must be one press (w-tidy1); park banner you report when seen. (c) is yours to report, nothing is chasing you.

## 2. Morning steps (in order; do 1 to 3 first, they decide the rest)

1. Read the two evidence tables: `docs/probes/andariel-table-e882f88b-*.md` (G1) and the Mac F file (G3). G1 MET is no earlier than about 08:30 on 12-12 if night 1 gives about 4 of 10 Sorceress runs (S, v1).
2. Decide G1 wording (section 1 above) and, if PARTIAL, read each miss first (route bug vs fight loss vs harness stall). No 7-of-10 fallback exists; do not waive (V v1 decision 1).
3. Decide G5: (a) publish the 0.1.6 rc pre-release now and run the real 0.1.5 to 0.1.6 drill, or (b) waive and drill after 0.1.7 publishes (v1 decision 5; rec (a)). Fix lines 25, 38, 91 of `docs/releases/0.1.7.md` to the faithful-synthetic Baal wording (v1 decision 7).
4. When the gate check says no MISSING (or you have waived with a quote in the commit message and `docs/releases/0.1.7.md`), run, in order (V CMD, copied from v1 section 3):

```
cd ~/code/d2lod-wt/cut017 && git status --short                  # empty
tools/didle-gate-check.sh didle-v0.1.7                           # exit 0 (no MISSING)
go run ./cmd/effcfg --app --check                                # config bfaf8094fdc6
tools/didle-release-meta.sh didle-v0.1.7 --dry-run               # channel=stable prerelease=false seq=8
git tag didle-v0.1.7 HEAD
git push origin release/0.1.7-prep didle-v0.1.7                  # starts the didle-release workflow
# optional: Actions, didle-release, Run workflow, tag=didle-v0.1.7, dry_run=true
# Mac job: approve the `sign` environment after reading the job summary
# read the draft (SHA256SUMS, MANIFEST.json.sig, assets), then Publish
# then a normal PR: main release.json 0.1.7 seq 8 stable + docs/releases/0.1.7.md
```
   Mac evidence: `MAC_LABRUN_HOST=<mac worker> STANDIN_RUN=F tools/macsoak-gate-evidence.sh --fetch` after 01:37 (an agent normally does it). The release branch is never queued for the merge queue.
5. Go / no-go: all MET, run step 4. One PARTIAL (G2 or G3) on pace only: waive with a quote or rerun; binding mismatch or tripwire for stability: rerun, do not waive. G1 incomplete: wait for night 2, never tag on a partial table. Several MISSING on 12-12: no-go this week (v1 section 4 and 5).
6. After the tag: say "go" for the post-pin queue (w-tapskip first, then the eight Group 1 branches in held order).
