# Night dry runs: keep them off the real folder (2026-12-11)

> status: current note for the 2026-12-12 night; companion of night-final-sheet-2026-12-11.md (agent/nightfinal).

## What went wrong (V: reproduced on a scratch folder)
`andyrecert.sh drain --dry` makes a `<row>-<seed>.claim` dir per slot (mkdir) and removes it right after printing "would run". If the process dies between the two, the claim stays. V: piping the dry run into `head -1` (SIGPIPE on the next echo) leaves three claims; a plain run leaves none. The real drain skips a claimed seed (and `night.sh` refuses a non-empty night folder), so stale claims block or reshuffle tonight's seeds.

## Dry run that cannot touch the real folder
`night.sh` and `night-precheck.sh` point `ANDY_OUT` at `~/.cache/andyrecert/night-<id>` (the id is the date the window ends, EST). `andyrecert.sh` itself reads `ANDY_OUT` (default `~/.cache/andyrecert/sum`), so a direct dry run takes a scratch folder:

    mkdir -p /tmp/night-dry-23-05
    ANDY_OUT=/tmp/night-dry-23-05 ANDY_SLOTS=3 tools/provingground/andyrecert.sh drain --dry
    ls -A /tmp/night-dry-23-05    # must print nothing
    rmdir /tmp/night-dry-23-05

V: run this way into a scratch dir, the folder was empty before and after. Do not pipe it into `head`.
`tools/night.sh drain --dry` and `tools/night-precheck.sh` derive the real folder; run them with `NIGHT_ANDY_BASE=/tmp/night-dry-base` to keep them away from `~/.cache/andyrecert` (U: not run with that override).

## Check before 00:00
    ls -A ~/.cache/andyrecert/night-2026-12-12   # any *.claim: stale
    rmdir ~/.cache/andyrecert/night-2026-12-12/*.claim
`night-precheck.sh` "no stale run folders" row (night-<id> non-empty) fails on them; mv the folder aside as it prints.

## The fix is merged
agent/tapseeds (#2996) added `[ "$dry" = 1 ] && trap "" PIPE` to the `drain` branch of `andyrecert.sh` (V: `grep -n 'trap "" PIPE' tools/provingground/andyrecert.sh`): a piped `--dry` no longer leaves claims. The scratch `ANDY_OUT` command above stays the recommended 23:05 dry run. Tonight's real command is the single drain `ANDY_TAPSKIP_SEEDS=6112:0 ANDY_SLOTS=3 T/night.sh drain --go` (see the final sheet); `drain --dry` prints `tapskip 0` for the 6112 slot only. Fallback: the two-drain plan in the final sheet.
